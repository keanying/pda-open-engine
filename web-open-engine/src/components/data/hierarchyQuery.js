/**
 * [INPUT]: 已展开的指标、可见的概念和层级、当前层级选择及结果路径。
 * [OUTPUT]: 取所有来源都能达到的层级，过滤重复维度，组装翻页、上下钻取、转接口、分页调用示例与预览共用的多值参数。
 * [POS]: PDT、PDQ 和 PDD 共用。后端独立检查层级版本、方向和字段权限。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {filterValues} from './metricPlan.js'

export function hierarchyOptions(book,dependencies=[]) {
  const byCode=new Map(book.concepts.map(c=>[c.code,c]))
  const sources=dependencies.filter(d=>!d.body.formula)
  return (book.hierarchies||[]).filter(h=>!h.stale&&!h.body.disabled).map(h=>{
    const levels=h.body.levels.map(l=>({...l,name:byCode.get(l.code)?.body.name||l.code}))
    const origins=sources.map(({body:d,code})=>{
      const start=levels.findIndex(l=>byCode.get(l.code)?.body.bindings.some(
        b=>b.model===d.model&&Object.values(d.dimensions||{}).includes(b.field)))
      return {code,start}
    })
    const missing=origins.filter(m=>m.start<0).map(m=>m.code)
    const floor=Math.max(0,...origins.map(m=>m.start))
    const limiting=origins.filter(m=>m.start===floor).map(m=>m.code)
    const collision=levels.find(l=>dependencies.some(d=>d.code===l.code))
    const error=missing.length?'指标 '+missing.join('、')+' 缺少此层级的维度':collision?'层级和指标编码重复 '+collision.code:''
    return {code:h.code,name:h.body.name,revision:h.revision,levels,floor,limiting,error}
  })
}

export function planHierarchy(option,ref) {
  if(!ref?.code)return null
  if(!option)return {error:'层级已停用或需要复核，请在 PDT 确认连线或移除层级'}
  if(option.error)return {...option,error:option.error+'，请调整指标或层级'}
  const {code,revision,levels,floor}=option
  const idx=k=>levels.findIndex(l=>l.code===k)
  const limit=ref.finest?idx(ref.finest):floor
  const min=Math.max(limit,floor)
  const allowed=levels.slice(min).reverse()
  let error=''
  if(limit<floor)error='当前组合最细只能到'+levels[floor].name+'，请调整下钻范围'
  else if(idx(ref.level)<min)error='请选择已开放的默认层级'
  return {...option,allowed,error,query:{code,revision,level:ref.level,finest:levels[min].code}}
}

export function hierarchyGrouping(info,selection,assets) {
  if(!selection?.levels)return {...info,filterKeys:info.keys}
  const members=new Set(selection.levels.map(l=>l.code))
  const concepts=new Map(assets.map(a=>[a.code,a]))
  const fields=new Set()
  const mark=via=>{
    if(!via)return
    fields.add(via.model+'.'+via.from)
    fields.add(via.model+'.'+via.to)
  }
  for(const level of selection.levels){
    mark(level.via)
    for(const b of concepts.get(level.code)?.body.bindings||[]){
      fields.add(b.model+'.'+b.field)
      mark(b.via)
    }
  }
  const used=key=>members.has(key)||
    (Object.hasOwn(info.concepts,key)&&info.concepts[key].body.bindings.some(b=>fields.has(b.model+'.'+b.field)))||
    info.dependencies.some(({body:d})=>!d.formula&&d.dimensions?.[key]&&fields.has(d.model+'.'+d.dimensions[key]))
  const keys=info.keys.filter(k=>!used(k))
  const mapped=Object.fromEntries(Object.entries(info.concepts).filter(([k])=>keys.includes(k)))
  return {...info,keys,concepts:mapped,conflicts:info.conflicts.filter(k=>!used(k)),
    filterKeys:[...(selection.allowed||[]).map(l=>l.code),...keys]}
}

export function hierarchyColumns(view) {
  return view ? view.levels.slice(0,view.levels.findIndex(l=>l.code===view.level)+1).map(l=>l.code) : []
}

// 选取结果行时带上整条祖先路径。上卷只保留新层级之上的范围。
export function goToLevel(view,level,row=view.path||{}) {
  const ancestors=view.levels.slice(0,view.levels.findIndex(l=>l.code===level))
  return {level,path:Object.fromEntries(ancestors.filter(l=>Object.hasOwn(row,l.code)).map(l=>[l.code,row[l.code]]))}
}

// 点击查询不传页码。翻回第一页仍要保留已选路径及固定批次。
export function resultPage(data,page,position) {
  if(page==null)return {page:1}
  const view=data?.hierarchy
  const nav=position||(view?{level:view.level,path:view.path}:{})
  return {...nav,page,...(data?.batch?{batch:data.batch}:{})}
}

export function scopeForPublication(spec,view) {
  if(!view)return spec
  if(spec.job){
    if(Object.keys(view.path||{}).length)throw Error('当前只查看部分批次，请先返回全部范围再发布任务')
    return spec
  }
  const where={...spec.query.where}
  for(const [k,v] of Object.entries(view.path||{}))where[k]=[v]
  return {query:{...spec.query,where,hierarchy:{...spec.query.hierarchy,level:view.level}}}
}

export function publishedLevels(book,ref) {
  const h=ref&&book.hierarchies?.find(a=>a.code===ref.code&&a.revision===ref.revision&&!a.stale&&!a.body.disabled)
  if(!h)return []
  const levels=h.body.levels
  const floor=levels.findIndex(l=>l.code===ref.finest)
  if(floor<0)return []
  return levels.slice(floor).reverse().map(({code})=>({code,name:book.concepts.find(c=>c.code===code)?.body.name||code}))
}

// 翻页示例复用当前可读批次。调用方以第一页实际返回的 batch 为准。
export function examplePage(service,page,size) {
  if(!Number.isInteger(page)||page<1||page>10000)throw Error('页码须为 1 至 10000 的整数')
  if(!Number.isInteger(size)||size<1||size>500)throw Error('每页行数须为 1 至 500 的整数')
  const result={page,pageSize:size}
  if(service.mode!=='realtime'&&page>1){
    if(!service.refresh?.batch)throw Error('暂无可用批次，请刷新状态后重试')
    result.batch=service.refresh.batch
  }
  return result
}

// 请求示例、复制的 cURL 和会话预览共用相同的输入。未填写的开放参数不参与过滤。
export function exampleRequest(service,nav,page,size,values){
  const entries=[]
  for(const key of service.parameters||[]){
    const items=filterValues(Object.hasOwn(values,key)?values[key]:'')
    if(items.length)entries.push([key,items])
  }
  if(Object.keys(service.query?.where||{}).length+entries.length>24)throw Error('固定和动态筛选合计不能超过 24 个字段')
  const request={apiId:service.code,...nav,...examplePage(service,page,size)}
  if(entries.length)request.params=Object.fromEntries(entries)
  return request
}

export function examplePosition(query,levels,level,values={}) {
  if(!level||!query?.hierarchy)return {}
  const index=levels.findIndex(l=>l.code===level)
  if(index<0)return {}
  const path=Object.fromEntries(levels.slice(0,index).map(({code})=>{
    const fixed=Object.hasOwn(query.where||{},code)?query.where[code]:null
    const value=values[code]
    if(typeof value==='string'&&value&&(!fixed||fixed.includes(value)))return [code,value]
    return [code,fixed?.[0]||code.toUpperCase()+'_CODE']
  }))
  return index?{level,path}:{level}
}
