/**
 * [INPUT]: 本环境已授权的指标依赖和本地单表标签口径。
 * [OUTPUT]: 找出全部来源可用的分组，保留顺序，校验别名和多值条件。
 * [POS]: 指标编辑、即席查询和服务发布共用。最终校验在 Go 端执行。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {dimensions,predicates} from '../../mock/metric.js'

const valid = name => /^[A-Za-z_]\w{0,127}$/.test(name)
export const aggregates = {SUM:'求和',COUNT:'计数',COUNT_DISTINCT:'去重计数',AVG:'平均值',MAX:'最大值',MIN:'最小值'}
export const modes = {scheduled:'定时计算',precomputed:'手动预计算',realtime:'实时计算',materialized:'引用计算任务'}

export function commonKeys(assets,selected){return inspectMetrics(assets,selected).keys}

export function inspectMetrics(assets, selected) {
  const index = new Map(assets.map(x=>[x.code,x.body]))
  const active = new Set(), seen = new Set()
  let keys
  function visit(code) {
    if (active.has(code)) throw Error('组合指标存在循环引用，请重新选择')
    if (seen.has(code)) return
    const d = index.get(code)
    if (!d) throw Error('请先在标签中心登记并获得所有依赖指标的权限')
    active.add(code)
    if (d.formula) {
      visit(d.formula.left)
      visit(d.formula.right)
    } else {
      const available = Object.keys(d.dimensions || {})
      keys = keys ? keys.filter(k=>available.includes(k)) : available
    }
    active.delete(code)
    seen.add(code)
  }
  selected.forEach(visit)
  return {keys:(keys || []).filter(k=>!seen.has(k)),versions:Object.fromEntries(assets.filter(m=>seen.has(m.code)).map(m=>[m.code,m.revision]))}
}

export function baseDefinition(code,model,spec) {
  if (!model || spec.join?.model || spec.join?.table || !Object.hasOwn(aggregates,spec.fn)) {
    throw Error('仅能导入单模型聚合，请分别登记各模型的指标后组合')
  }
  return {code, model,field:spec.field,aggregate:spec.fn,
    dimensions:Object.fromEntries(dimensions(spec.grain).map(k=>[k,k])),
    filters:predicates(spec.filter).map(f=>({...f,value:String(f.value)}))}
}

export function dimensionMap(entries) {
  const names = entries.map(r=>r.name.trim())
  if (new Set(names).size!==names.length || !names.every(valid)) throw Error('维度名需唯一，使用字母、数字或下划线，首位不能是数字')
  return Object.fromEntries(entries.map(({field},i)=>[names[i],field]))
}

export function queryBody(draft, keys) {
  const {metrics,group,filters,periods} = draft
  if (!metrics.length) throw Error('请至少选择一个指标')
  const invalid = [...group,...filters.map(f=>f.key)].filter(k=>!keys.includes(k))
  if (invalid.length) throw Error('请调整分组或筛选，当前组合不支持 '+invalid.join('、'))
  const pairs = filters.map(({key,value})=>[key,[...new Set(value.split('\n').map(s=>s.trim()).filter(Boolean))]])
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
