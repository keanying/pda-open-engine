/**
 * [INPUT]: PDT 授权模型、指标、任务与账号领域树。identity 判断条目归属。
 * [OUTPUT]: 追溯指标来源，生成分享与异常标记、任务状态和领域筛选树。
 * [POS]: 仅展示可见依赖。计算和授权在服务端执行，浏览器不拼接结果行。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {aggregates} from '../../components/data/metricPlan.js'
import {isShared} from '../../store/identity.js'

export function assetFlag(item){
  return [isShared(item)&&'已分享',item.issue].filter(Boolean).join(' · ')
}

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

// 账号文件夹保留原键。授权模型只按业务域和数据域归入树，不写回账号记录。
export function mergeDomainTree(folders,groups){
  const roots=[],nodes=new Map(),domains=new Map()
  function add(folder,parent,key,local){
    const business=parent?.business||folder.name
    const node={...folder,key,business,local,depth:parent?parent.depth+1:1,
      path:[...(parent?.path||[]),key],codes:[],children:[]}
    nodes.set(key,node)
    if(parent){
      parent.children.push(node)
      domains.set(JSON.stringify([business,node.name]),node)
    }else roots.push(node)
    for(const child of folder.children||[])add(child,node,'d:'+child.name,true)
    return node
  }
  for(const folder of folders)add(folder,null,'b:'+folder.name,true)
  for(const group of groups){
    const key='b:'+group.business
    const root=nodes.get(key)||add({name:group.business},null,key,false)
    const domain=domains.get(group.id)||add({name:group.domain},root,'g:'+group.id,false)
    for(const ancestor of domain.path)nodes.get(ancestor).codes.push(...group.codes)
  }
  return {roots,nodes}
}

export function canEditModel(model){
  return model.editable&&model.status!=='missing'
}
