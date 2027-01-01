/**
 * [INPUT]: PDD 可见接口、当前环境的业务记录、授权目录与登录身份。
 * [OUTPUT]: 列出可访问的模型、标签、字段和接口。保留本人草稿。
 * [POS]: 历史页面共用的检索适配层。不生成账号、示例资产或查询结果。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {endpointAssets} from '../store/endpointIndex.js'
import {resources} from './resources.js'
import {list,commit} from '../store/ledger.js'
import {tagDomain,assetAccess,models,modelSpec,findDomain} from './catalog.js'
import {identity,rolesOf,scoped,canModel,canTag,canModule} from '../store/identity.js'

function assets(){
 const result=[]
 for(const {values:v} of models()){
  for(const column of modelSpec(v[0]).fields){
   result.push({type:'字段',name:column.cn||column.field,code:column.field,description:column.desc||v[0],
    domain:v[4]||'未划分',owner:findDomain(v[4])?.owner||'',level:v[5]})
  }
 }
 for(const [key,type] of Object.entries({definition:'标签',models:'模型',endpoints:'API'})){
  const rows=key==='endpoints'?endpointAssets():list(key,resources[key].seed)
  for(const row of rows){
   const v=row.values
   if(key==='models'&&!canModel(v[1]) || key==='definition'&&!canTag(v[1]) ||
      key==='endpoints'&&identity.user&&!canModule('PDD'))continue
   const [name]=v
   const domain=key==='models'?(v[7]==='待确认'?'':v[4]):key==='definition'?tagDomain(name):''
   const level=key==='definition'?v[4]:key==='models'?v[5]:'F2'
   const endpoint=row.endpoint
   result.push({name,type,values:v,code:v[1],level,...(key==='endpoints'?{api:row,apiId:endpoint?.apiId}:{}),
    domain:domain||'未划分',owner:key==='endpoints'?(endpoint&&endpoint.owner===identity.user?.id?identity.user.name:v[5]):findDomain(domain)?.owner||'',
    description:key==='definition'?v[5]:key==='models'?'物理表模型 · '+v[2]+'.'+v[1]:v[2]+' '+v[1]})
  }
 }
 return result
}
const key = scoped('pda.drafts.v1')
export const mock = {
 currentUser:{name:identity.user?.name||'',role:identity.user?rolesOf(identity.user):'',team:'数据平台'},
 search(term,type,level,records=this.list()) {
  return assets().map(item=>({...item,access:assetAccess(item,records)})).filter(item=>(type==='全部'||type===item.type) && (!level||item.level===level)
   && Object.values(item).join(' ').toLowerCase().includes(term.trim().toLowerCase()))
 },
 list(){
  const saved=localStorage.getItem(key)
  const rows=saved?JSON.parse(saved):[]
  return rows.map(r=>r.kind?.endsWith('申请')&&!r.applicantName?{...r,applicantName:this.currentUser.name}:r)
 },
 remove(id){
  const rows=this.list().filter(row=>row.id!==id)
  localStorage.setItem(key,JSON.stringify(rows))
  return rows
 },
 save(entry){
  const data={id:Date.now(),time:new Date().toLocaleString(),...entry}
  if(data.kind?.endsWith('申请'))data.applicantName??=this.currentUser.name
  const source={API:'endpoints',查询方案:'plans',查询:'history'}[data.kind]
  if(source){
   list(source,resources[source].seed)
   const values=source==='endpoints'?[data.name,data.path,data.method,'v1',data.status,this.currentUser.name]:
    source==='plans'?[data.name,data.page==='sql'?'SQL':'标签','本人',this.currentUser.name]:
    resources.history.columns.map(c=>/时间/.test(c)?data.time:/状态/.test(c)?data.status:c==='行数'?String(data.count??0):c==='模式'?(data.page==='sql'?'SQL':'可视化'):/耗时/.test(c)?data.duration||'—':data.name)
   commit(source,{id:data.id,values,sql:data.detail})
  }
  localStorage.setItem(key,JSON.stringify([data,...this.list().filter(row=>row.id!==data.id)]))
  return this.list()
 }
}
