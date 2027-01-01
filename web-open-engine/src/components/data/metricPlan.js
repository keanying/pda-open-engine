/**
 * [INPUT]: ontology.js 的有效映射、本环境已授权的指标依赖和本地单表标签口径。
 * [OUTPUT]: 在单表 SQL 和模型聚合之间转换，保留维度别名和精确常量。比较调用口径，查找引用链，按依赖顺序列出计算口径和所用映射。校验共同分组和多值条件，识别同名字段已确认的映射。统一分组摘要、时间列名、精确金额和批次提示。
 * [POS]: 指标编辑、即席查询和服务发布共用。最终校验在 Go 端执行。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {relevantConcepts,timeLimit,periods} from './ontology.js'
import {dimensions,predicates,parseSql} from '../../mock/metric.js'

const valid = name => /^[A-Za-z_]\w{0,127}$/.test(name)
export const aggregates = {SUM:'求和',COUNT:'计数',COUNT_DISTINCT:'去重计数',AVG:'平均值',MAX:'最大值',MIN:'最小值'}
export const modes = {scheduled:'定时计算',precomputed:'手动预计算',realtime:'实时计算',materialized:'引用计算任务'}

// 已执行的查询和已冻结的服务都只对比实际引用。任务版本冻结了其指标，不跟随最新指标变更。
export function planChanges(plan,book){
  const changes=[]
  function compare(items,versions,label){
    if(!versions)return
    const index=new Map((items||[]).map(item=>[item.code,item]))
    for(const [code,revision] of Object.entries(versions)){
      const item=index.get(code)
      const active=item&&!item.stale&&!item.disabled&&!item.body?.disabled
      if(!active||item.revision!==revision){
        changes.push(label+code+' v'+revision+' → '+(active?'v'+item.revision:'不可用'))
      }
    }
  }
  const {job,query}=plan
  if(job){
    compare(book.jobs,{[job.code]:job.revision},'任务 ')
    return changes
  }
  compare(book.metrics,query?.versions,'')
  compare(book.concepts,query?.concepts,'概念 ')
  const ref=query?.hierarchy
  if(ref)compare(book.hierarchies,{[ref.code]:ref.revision},'层级 ')
  return changes
}

// 不转为 JS 数字。补足元的两位小数，保留来源提供的更高精度。
export function metricCell(value,unit){
  if(value==null)return 'NULL'
  const text=String(value)
  if(unit!=='元'||!/^[-]?\d+(?:\.\d*)?$/.test(text))return text
  const [whole,part='']=text.split('.')
  return whole+'.'+part.padEnd(2,'0')
}

const grainAt=(source,key)=>Object.hasOwn(source||{},key)?source[key]:''
export function groupingText(q,timeGrains={}){
  return [q.hierarchy?.level,...(q.group||[]).map(k=>
    k+({day:'（日）',month:'（月）',year:'（年）'}[grainAt(timeGrains,k)||grainAt(q.periods,k)]||'')
  )].filter(Boolean).join(' × ')||'总计'
}

export function groupLabels(q,concepts,timeGrains={}){
  return Object.fromEntries((q.group||[]).map(k=>{
    const source=Object.hasOwn(q.concepts||{},k)&&Object.hasOwn(concepts,k)?concepts[k].body:null
    const period=grainAt(q.periods,k)||grainAt(timeGrains,k)||timeLimit(source)
    return [k,(source?.name||k)+(period?'（'+periods[period]+'）':'')]
  }))
}

export function groupSummary(query,concepts,grains){
  const headers=groupLabels(query,concepts,grains)
  const groups=query.group?.map(k=>headers[k])||[]
  const level=query.hierarchy?.level
  if(level)groups.unshift(concepts[level]?.body?.name||level)
  return groups.join('、')||'总计'
}

export function batchNotice(state,hasBatch){
  if(state==='scope_changed')return '当前行范围与批次不一致。请核对授权范围，再由负责人重新计算。'
  if(state==='failed')return hasBatch?'最近一次计算失败，当前沿用上次成功批次。':'计算失败，尚无可读批次。请核对来源和映射后重试。'
  if(state==='running')return hasBatch?'正在计算，当前沿用上次成功批次。':'正在首次计算，请稍后刷新。'
  return ''
}

// 从当前可见公式逆向查找直接与间接引用。编辑时排除会形成环的操作数。
export function dependentMetrics(assets,code){
  const users=new Map()
  for(const m of assets){
    const f=m.body.formula
    if(!f)continue
    for(const input of [f.left,f.right]){
      if(!users.has(input))users.set(input,[])
      users.get(input).push(m.code)
    }
  }
  const found=new Set([code])
  for(const k of found)for(const parent of users.get(k)||[])found.add(parent)
  found.delete(code)
  return found
}

export function commonKeys(assets,selected,concepts){return inspectMetrics(assets,selected,concepts).keys}

export function inspectMetrics(assets, selected, concepts=[]) {
  const index = new Map(assets.map(x=>[x.code,x]))
  const active = new Set(), seen = new Set()
  const leaves=[]
  let keys
  function visit(code) {
    if (active.has(code)) throw Error('组合指标存在循环引用，请重新选择')
    if (seen.has(code)) return
    const d = index.get(code)?.body
    if (!d) throw Error('请先在标签中心登记并获得所有依赖指标的权限')
    active.add(code)
    if (d.formula) {
      visit(d.formula.left)
      visit(d.formula.right)
    } else {
      leaves.push(d)
      const available = Object.keys(d.dimensions || {})
      keys = keys ? keys.filter(k=>available.includes(k)) : available
    }
    active.delete(code)
    seen.add(code)
  }
  selected.forEach(visit)
  const raw=(keys||[]).filter(k=>new Set(leaves.map(d=>d.model+'.'+d.dimensions[k])).size===1)
  const mapped=relevantConcepts(leaves,concepts).filter(m=>!seen.has(m.code))
  const models=new Set(leaves.map(d=>d.model))
  const byCode=Object.fromEntries(mapped.map(m=>[m.code,{
    ...m,body:{...m.body,bindings:m.body.bindings.filter(b=>models.has(b.model))}
  }]))
  const supported=[...new Set([...raw,...mapped.map(m=>m.code)])].filter(k=>!seen.has(k))
  // 一个公共概念可能使用与两个模型都不同的编码。按实际物理字段判断是否已经对齐。
  const covered=k=>mapped.some(item=>leaves.every(d=>item.body.bindings.some(
    b=>b.model===d.model&&b.field===d.dimensions[k]
  )))
  const conflicts=(keys||[]).filter(k=>!supported.includes(k)&&!covered(k))
  const dependencies=[...seen].map(code=>index.get(code))
  return {keys:supported,concepts:byCode,conflicts,dependencies,versions:Object.fromEntries(dependencies.map(m=>[m.code,m.revision]))}
}

export function baseDefinition(code,model,spec) {
  if (!model || spec.join?.model || spec.join?.table || !Object.hasOwn(aggregates,spec.fn)) {
    throw Error('仅能导入单模型聚合，请分别登记各模型的指标后组合')
  }
  return {code, model,field:spec.field,aggregate:spec.fn,
    dimensions:Object.fromEntries(dimensions(spec.grain).map(k=>[k,k])),
    filters:predicates(spec.filter,true).map(f=>({...f,value:String(f.value)}))}
}

export function definitionFromSql(code,model,sql,entries) {
  const parsed=parseSql(sql,model)
  if(!parsed || parsed.join)throw Error('请使用当前单表、一个聚合列、常量条件和一致的分组列')
  const definition=baseDefinition(code,model,parsed)
  const aliases=new Map(entries.map(({name,field})=>[field,name]))
  definition.dimensions=dimensionMap(Object.keys(definition.dimensions).map(field=>({field,name:aliases.get(field)??field})))
  return definition
}

export function definitionSql(form,entries) {
  if(!form.model||!form.field||!form.aggregate)return ''
  const aggregate=form.aggregate==='COUNT_DISTINCT'?'COUNT(DISTINCT '+form.field+')':form.aggregate+'('+form.field+')'
  const group=entries.map(e=>e.field)
  const where=form.filters.map(c=>c.field+' '+c.op+" '"+String(c.value).replaceAll("'","''")+"'")
  return 'SELECT '+[...group,aggregate+' AS tag_value'].join(', ')+'\nFROM '+form.model+
    (where.length?'\nWHERE '+where.join(' AND '):'')+(group.length?'\nGROUP BY '+group.join(', '):'')
}

export function dimensionMap(entries) {
  const names = entries.map(r=>r.name.trim())
  if (new Set(names).size!==names.length || !names.every(valid)) throw Error('维度名需唯一，使用字母、数字或下划线，首位不能是数字')
  return Object.fromEntries(entries.map(({field},i)=>[names[i],field]))
}

export function conceptVersions(keys,concepts){
  return Object.fromEntries([...new Set(keys)].filter(k=>Object.hasOwn(concepts,k)).map(k=>[k,concepts[k].revision]))
}

// 同一个维度的多个候选值按行填写。按 UTF-8 字节数对齐服务端限制。
export function filterValues(text) {
  const values=[...new Set(text.split('\n').map(s=>s.trim()).filter(Boolean))]
  if(values.length>100)throw Error('每个筛选字段最多提供 100 个值')
  const encoder=new TextEncoder()
  if(values.some(v=>encoder.encode(v).length>512))throw Error('每个筛选值最多 512 字节')
  return values
}

export function queryBody(draft, keys, filterKeys=keys) {
  const {metrics,group,filters,periods} = draft
  if (!metrics.length) throw Error('请至少选择一个指标')
  const invalid = [...group.filter(k=>!keys.includes(k)),...filters.map(f=>f.key).filter(k=>!filterKeys.includes(k))]
  if (invalid.length) throw Error('请调整分组或筛选，当前组合不支持 '+invalid.join('、'))
  if(filters.length>24)throw Error('最多选择 24 个筛选字段')
  const pairs = filters.map(({key,value})=>[key,filterValues(value)])
  if (pairs.some(p=>!p[1].length)) throw Error('请填写筛选值，每行一个')
  if (new Set(pairs.map(([k])=>k)).size!==pairs.length) throw Error('每个维度只能筛选一次，多个值请分行填写')
  return {metrics:[...metrics],group:[...group],
    periods:Object.fromEntries(group.filter(k=>Object.hasOwn(periods,k) && periods[k]).map(k=>[k,periods[k]])),
    where:Object.fromEntries(pairs)}
}

export function queryDraft(query = {}) {
  const {metrics=[], group=[], periods={}, where={}} = query
  return {metrics:[...(metrics||[])], group:[...(group||[])],
    periods:Object.assign(Object.create(null),periods), filters:Object.entries(where).map(([key,values])=>({key,value:values.join('\n')}))}
}
