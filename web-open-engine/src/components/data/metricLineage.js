/**
 * [INPUT]: 指标服务已按字段权限裁剪的口径、版本、相邻节点和冻结引用。
 * [OUTPUT]: 统一公式、空值规则、来源、问数摘要和追问上下文。只携带当前指标和依赖版本进入问数。
 * [POS]: PDT 详情与 PDQ 对话共用展示逻辑。口径与单位由服务端计算。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {aggregates,definitionSql} from './metricPlan.js'

const symbols={'+':'+','-':'−','*':'×','/':'÷'}
export const usageNames={job:'计算任务',service:'指标 API',endpoint:'普通 API'}
export const fieldName=node=>node.code+'.'+node.field

export function calculation({definition:d,upstream,focus}){
  if(!d)return ''
  if(!d.formula)return focus.name+' = '+(aggregates[d.aggregate]||d.aggregate)+'（'+d.model+'.'+d.field+'）'
  const {left,right,op}=d.formula
  const name=code=>{
    const node=upstream.find(n=>n.code===code)
    if(!node)return '不可用'
    return upstream.some(n=>n.code!==code&&n.name===node.name)?node.name+'（'+code+'）':node.name
  }
  return focus.name+' = '+name(left)+' '+symbols[op]+' '+name(right)
}

export function conditions(d){
  return (d.filters||[]).map(f=>f.field+' '+f.op+' '+JSON.stringify(f.value)).join(' AND ')
}

export function rule(d){
  if(d.formula?.op==='/')return '先按查询粒度分别计算，再相除。分母为 0 或任一项为空时返回空值。'
  if(d.formula?.zeroMissing)return '一侧缺行时按 0 计算。已有记录中的空值仍保留为空。'
  if(d.formula)return '先按查询粒度分别计算。任一项缺行或为空时返回空值。'
  if(d.aggregate==='COUNT_DISTINCT')return '按当前分组去重计数，忽略空值。上卷后重新去重。'
  if(d.aggregate==='COUNT')return '只统计该字段非空的记录。'
  return ''
}

export function sourceSQL(d){
  return definitionSql({...d,filters:d.filters||[]},Object.values(d.dimensions||{}).map(field=>({field})))
}

export function summary(view){
  const {focus,definition,downstream,uses=[],sources=[]}=view
  const names=downstream.slice(0,3).map(n=>n.name).join('、')
  const result=[]
  if(definition){
    result.push(calculation(view)+(view.unit?' · '+view.unit:''))
    if(definition.description)result.push(definition.description)
    if(rule(definition))result.push(rule(definition))
    if(conditions(definition))result.push('固定条件 · '+conditions(definition))
    if(definition.formula)result.push('来源 · '+sources.map(fieldName).join('、'))
  }else result.push(focus.name+' · '+focus.code)
  const used=uses.filter(u=>!u.historical&&!u.stale)
  result.push(names?'直接下游 · '+names+(downstream.length>3?' 等 '+downstream.length+' 个指标':''):'暂无可见的下游指标')
  if(used.length){
    const cited=used.slice(0,2).map(u=>u.name).join('、')
    result.push('任务与 API · '+cited+(used.length>2?' 等 '+used.length+' 项':''))
  }
  if(uses.length>used.length)result.push((uses.length-used.length)+' 项历史或失效引用，详情见血缘。')
  return result
}

// 解释口径后可以继续按原条件追问。只传计划，血缘与定义不进入模型上下文。
export function followMetric(view,previous){
  if(view.focus.kind!=='metric')return
  const code=view.focus.code
  if(previous?.query.metrics.includes(code))return previous
  return {query:{metrics:[code],group:[],versions:view.versions}}
}

export function checkIntent(intent,result){
  const versions=result.lineage?.versions||result.query?.versions
  if(!intent||result.ask)return
  if(!versions||Object.entries(intent.versions).some(([k,v])=>versions[k]!==v)){
    throw new Error('当前方案与所选指标的口径不一致。请重新查看口径并确认指标编码。')
  }
}

export function metricIntent({focus,versions}){
  return {code:focus.code,name:focus.name,versions}
}
