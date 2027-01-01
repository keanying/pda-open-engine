/**
 * [INPUT]: PDT 按会话投影的物理模型、指标、任务与 API 版本。
 * [OUTPUT]: 解析组合指标的所有来源，标记字段变化，生成域分组与任务列表状态。
 * [POS]: 仅展示可见依赖。计算和授权在服务端执行，浏览器不拼接结果行。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {aggregates} from '../../components/data/metricPlan.js'

export const modelStatus={available:'待采集',missing:'来源缺失',changed:'结构变化',registered:'已采集'}
export function jobStatus(job){
  if(job.disabled)return '已停用'
  if(!job.query)return '无数据权限'
  if(job.stale)return '需复核'
  return {ready:'计算成功',failed:'计算失败',running:'计算中',scope_changed:'范围已变更'}[job.refresh?.state]||'待计算'
}

export function lineage(book,physical){
  const items=[...book.metrics,...(book.reviewMetrics||[])]
  const index=new Map(items.map(m=>[m.code,m]))
  const tables=new Map(physical.map(m=>[m.code,m]))
  const mapped=new Map()
  function visit(code,active=new Set()){
    if(mapped.has(code))return mapped.get(code)
    const m=index.get(code)
    if(!m||active.has(code))return {sources:[],issue:'依赖不可用'}
    active.add(code)
    const d=m.body
    let sources=[],issue=m.problem||'',expression=''
    if(d.formula){
      const {left,op,right}=d.formula
      const parts=[visit(left,active),visit(right,active)]
      sources=[...new Set(parts.flatMap(p=>p.sources))]
      issue=issue||parts.find(p=>p.issue)?.issue||''
      expression=[book.names?.[left]||left,op,book.names?.[right]||right].join(' ')
    }else{
      sources=[d.model]
      const t=tables.get(d.model)
      if(t?.status==='missing')issue='来源缺失'
      else if(d.schema&&(!t||Object.entries(d.schema).some(([k,v])=>!t.columns.some(c=>c.name===k&&c.type===v))))issue='字段变化'
      expression=(aggregates[d.aggregate]||d.aggregate)+' · '+d.field
      if(d.filters?.length)expression+=' · '+d.filters.length+' 项筛选'
    }
    active.delete(code)
    const info={...m,sources,issue,expression,name:book.names?.[code]||d.name||code}
    mapped.set(code,info)
    return info
  }
  return items.map(m=>visit(m.code))
}

export function groupDomains(models){
  const groups=new Map()
  for(const item of models){
    if(!item.revision)continue
    const id=JSON.stringify([item.business,item.domain])
    if(!groups.has(id))groups.set(id,{id,business:item.business,domain:item.domain,codes:[]})
    groups.get(id).codes.push(item.code)
  }
  return [...groups.values()].sort((a,b)=>a.business.localeCompare(b.business,'zh')||a.domain.localeCompare(b.domain,'zh'))
}

export function canEditModel(model){
  return model.editable&&model.status!=='missing'
}
