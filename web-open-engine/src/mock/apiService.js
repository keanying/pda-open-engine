/**
 * [INPUT]: 当前环境和账号、ledger 的 API 和订阅、catalog 的模型与标签、sqlrun 的只读查询和 apiParams 的请求参数树。
 * [OUTPUT]: 按已有 API 规格校验本地数据预览。SQL 按勾选的列名与顺序返回。
 *   apiSpecOf 读取模型、标签或 SQL 来源，兼容旧的单键关联。每个 LEFT JOIN 的 conditions 全部命中才算匹配；
 *   addSqlParams 和 fillSql 共用嵌套路径，支持对象子字段和 IN 列表；
 *   默认请求参数 apiId / page / pageSize。POST 参数可嵌套，调试按字段路径校验和过滤，示例按相同结构生成。
 *   saveApi 新建或更新。apiKey、createApiKey 和 revokeApiKey 按环境和账号隔离本地调试 Key。subscribed 和 subscribe 维护订阅。
 *   API_KEY_HEADER 统一本机预览请求、curl 和 OpenAPI 的请求头名。API_KEY_HINT 供弹窗和订阅页使用。
 *   tagPlan 解析多字段分组。callApi 校验请求头、订阅与参数并返回标准输出。curlOf 生成 GET 和 POST 示例。sampleEnvelope 统一详情、文档与 OpenAPI 的标准输出。
 * [POS]: PDD 新建 API 弹窗、API 详情、调试弹窗共用；本机预览只读取已授权的现有记录。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {list,commit} from '../store/ledger.js'
import {identity,environmentKey} from '../store/identity.js'
import {resources} from './resources.js'
import {modelSpec,tags,metricGroups,metricDefinition} from './catalog.js'
import {copyParams,newParam,paramFilter,paramRows,sampleParams,validateArgs} from './apiParams.js'
import {dimensions} from './metric.js'
import {runSql} from './sqlrun.js'

export const CODES={0:'成功',3001:'查询结果为空',4001:'必填参数为空',4002:'参数类型错误',4005:'请求方法不匹配',4011:'API Key 无效',4031:'未订阅该 API',4041:'API 不存在或未上线',5001:'执行失败'}
export {PARAM_TYPES} from './apiParams.js'
export const SCHEMA_VERSION='1.0.0'
export const BASE_URL=globalThis.location?.origin || ''
export const DEFAULT_PARAMS=[
 {name:'apiId',type:'string',nullable:false,desc:'API ID，默认带上',fixed:true},
 {name:'page',type:'number',nullable:true,desc:'页码，默认 1',fixed:true,paging:true},
 {name:'pageSize',type:'number',nullable:true,desc:'每页条数，默认 50',fixed:true,paging:true},
]
const rows=()=>list('endpoints',resources.endpoints.seed)
// 旧版在关联上直接保存 left / right，读取时转成独立的条件列表。
export function joinConditions(join){
 return join.conditions??[{left:join.left||'',right:join.right||''}]
}
export function joinText(join){
 return joinConditions(join).map(c=>c.left+' = '+c.right).join(' AND ')
}
export const activeFields=name=>name?modelSpec(name).fields.filter(f=>f.change!=='已删除'):[]
export function joinError(source){
 if(source.kind==='sql')return ''
 const main=source.models[0],left=new Set(activeFields(main).map(f=>f.field))
 const used=new Set([main])
 for(const j of source.joins||[]){
  if(!j.model||used.has(j.model))return '请选择不同的关联模型'
  used.add(j.model)
  const right=new Set(activeFields(j.model).map(f=>f.field))
  const pairs=new Set(),conditions=joinConditions(j)
  if(!conditions.length)return '请为「'+j.model+'」添加 ON 条件'
  for(const [i,c] of conditions.entries()){
   const label='「'+j.model+'」第 '+(i+1)+' 个 ON 条件'
   if(!left.has(c.left)||!right.has(c.right))return label+' 需要选择有效的左右字段'
   const pair=JSON.stringify([c.left,c.right])
   if(pairs.has(pair))return label+' 与已有条件重复'
   pairs.add(pair)
  }
 }
 return ''
}

const idOf=row=>'API'+String(row.id).slice(-6).padStart(6,'0')
export function apiSpecOf(row){
 if(!row)return null
 const base=row.spec||{source:{kind:'model',models:[],joins:[]},params:[],paging:true}
 const spec={id:row.spec?.id||idOf(row),method:row.values[2],...base}
 if(base.source.kind!=='sql')spec.source={...base.source,joins:(base.source.joins||[]).map(j=>({
  model:j.model,conditions:joinConditions(j).map(c=>({...c}))
 }))}
 spec.params=copyParams(base.params||[])
 spec.fields=base.fields||fieldsOf(spec.source)
 return spec
}
// 返回字段：标签来源为维度字段 + 标签；模型来源为主模型字段 + 关联模型字段；SQL 来源按执行结果的列
export function fieldsOf(source){
 if(source.kind==='sql'){const r=runSql(fillSql(source.sql,{},[]));return r.ok?r.columns.map(c=>({name:c,from:'SQL'})):[]}
 const main=source.models?.[0]
 if(!main)return []
 if(source.kind==='tag'){
  const plan=tagPlan(source)
  if(plan.issue)return []
  return [...plan.keys.map(name=>({name,from:main+' · 维度'})),...plan.columns.map(({name})=>({name,from:'标签'}))]
 }
 const result=new Map()
 for(const name of [main,...(source.joins||[]).map(j=>j.model)]){
  for(const f of activeFields(name))if(!result.has(f.field))result.set(f.field,{name:f.field,from:name})
 }
 return [...result.values()]
}
export function saveApi({name,path,method,dir,spec,status},id){
 const old=rows().find(r=>r.id===id)
 const row={id:old?.id||Date.now(),values:[name,path,method,old?.values[3]||'v1',status||old?.values[4]||'草稿',old?.values[5]||identity.user?.name||''],spec:{...spec,id:old?apiSpecOf(old).id:spec.id}}
 if(!row.spec.id)row.spec.id=idOf(row)
 commit('endpoints',row);return row
}
export const newApiId=()=>'API'+String(Date.now()).slice(-6)

// ---------- 当前环境的 API Key 与订阅 ----------
export const API_KEY_HEADER='xpftkey'
export const API_KEY_HINT=`一个 API Key 适用于当前环境内已订阅的 API。调用时放在请求头 ${API_KEY_HEADER}，再在参数里带上 API ID。`
const keyName=()=>environmentKey(identity.user ? 'pda.user.'+identity.mode+':'+identity.user.id+':pda.apiKey' : 'pda.apiKey')
export const apiKey=()=>localStorage.getItem(keyName())||''
export function createApiKey(){
 const bytes=crypto.getRandomValues(new Uint8Array(16))
 const value='pk_'+Array.from(bytes,n=>n.toString(16).padStart(2,'0')).join('')
 localStorage.setItem(keyName(),value)
 return value
}
export function revokeApiKey(){localStorage.removeItem(keyName())}
const subs=()=>list('apiSubs')
export const subscribed=id=>subs().some(s=>s.values[0]===id)
export function subscribe(id,on=true){const s=subs().find(x=>x.values[0]===id);if(on&&!s)commit('apiSubs',{id:Date.now(),values:[id]});if(!on&&s)commit('apiSubs',s,true)}
export const findApi=apiId=>rows().find(r=>apiSpecOf(r).id===apiId)

// ---------- 本机预览 ----------
const trace=()=>Array.from({length:26},()=>'abcdefghijklmnopqrstuvwxyz0123456789'[Math.floor(Math.random()*36)]).join('')
// 识别和替换共用占位符语法，跳过字符串和行注释。例：:filters.city、:items[].storeId。
const slots=/'(?:''|[^'])*'|--[^\n]*|:([A-Za-z_]\w*(?:(?:\[\])?\.[A-Za-z_]\w*)*)/g
export function addSqlParams(sql,params){
 for(const match of sql.matchAll(slots)){
  const path=match[1]
  if(!path)continue
  const parts=path.split('.')
  let group=params
  for(const [i,key] of parts.entries()){
   const name=key.replace(/\[\]$/,''),leaf=i===parts.length-1
   const many=key.endsWith('[]')||leaf&&!path.includes('[]')&&/\bIN\s*\(\s*$/i.test(sql.slice(0,match.index))
   let p=group.find(p=>p.name===name)
   if(!p){
    const type=leaf?(/amt|cnt|num|size|count/i.test(name)?'number':'string'):'object'
    p={...newParam(),name,type:many?'array':type}
    if(many)p.itemType=type
    if(!leaf)p.children=[]
    group.push(p)
   }
   if(!p.children)break
   group=p.children
  }
 }
}
function sqlValue(args,path){
 let values=[args]
 for(const key of path.split('.')){
  const name=key.replace(/\[\]$/,'')
  values=values.flatMap(obj=>{
   const v=obj!=null&&Object.hasOwn(obj,name)?obj[name]:null
   return v==null||v===''?[]:Array.isArray(v)?v:[v]
  })
 }
 return values
}
const lit=v=>typeof v==='number'?String(v):"'"+(typeof v==='object'?JSON.stringify(v):String(v)).replace(/'/g,"''")+"'"
// 空值省略所在条件，示例 SQL 的每个可选条件放在单独一行。
export function fillSql(sql,args,params){
 const paths=new Set(paramRows(params).map(p=>p.path))
 const lines=(sql||'').split('\n').flatMap(line=>{
  let missing=false
  const bound=line.replace(slots,(token,path)=>{
   if(!path)return token
   const values=paths.has(path)?sqlValue(args,path):[]
   if(!values.length)missing=true
   return values.map(lit).join(', ')
  })
  if(!missing)return [bound]
  const head=line.match(/^(.+?\bFROM\s+\w+.*?)\s+WHERE\b/i)
  return head?[head[1]]:[]
 })
 let s=lines.join('\n')
 s=s.replace(/WHERE\s*\n\s*GROUP/i,'\nGROUP').replace(/WHERE\s*$/i,'').replace(/\bWHERE\s+AND\b/i,'WHERE')
 return s.replace(/(FROM\s+\w+\s*)\n\s*AND\b/i,'$1\nWHERE')
}
// 左侧始终引用主模型。缺字段或空值不能因两个 undefined 相等而误匹配。
function prepareJoin(join){
 const {fields,rows}=modelSpec(join.model)
 const keys=joinConditions(join).map(({left,right})=>({left,index:fields.findIndex(f=>f.field===right&&f.change!=='已删除')}))
 const matches=(main,row)=>keys.length>0&&keys.every(({left,index})=>
  index>=0&&main[left]!=null&&main[left]!==''&&main[left]===row[index])
 return {fields,rows,matches}
}
// 各指标先从原始行独立汇总，再按完整输出键对齐。不能用返回列顺序推断粒度。
export function tagPlan(source) {
 const main=source.models[0], columns=[], groups=[]
 for(const name of source.tags||[]){
  const tag=tags().find(t=>t.values[0]===name)
  if(!tag) return {issue:'标签不存在或无权查看 · '+name}
  const model=tag.values[3]
  let def
  try{def=metricDefinition(tag.spec,model)}catch(e){return {issue:name+' · '+e.message}}
  if(def.fn==='FLAG')return {issue:'逐行标记需使用明细查询，无法和汇总指标对齐'}
  const join=source.joins?.find(j=>j.model===model)
  if(model!==main&&!join)return {issue:'请确认关联键 · '+model}
  const pairs=join?joinConditions(join):[]
  const keys=dimensions(def.grain)
  if(pairs.some(p=>!keys.includes(p.right))||new Set(pairs.map(p=>p.left)).size!==pairs.length||new Set(pairs.map(p=>p.right)).size!==pairs.length)
   return {issue:'关联键须一一对应，且属于关联模型的分组字段'}
  const mapping=new Map(keys.flatMap(k=>{
   const key=model===main?k:pairs.find(p=>p.right===k)?.left
   return key?[[key,k]]:[]
  }))
  columns.push({name,model,def,mapping})
  groups.push([...mapping.keys()])
 }
 const common=(groups[0]||[]).filter(k=>groups.every(g=>g.includes(k)))
 const keys=source.dimensions??groups[0]??[]
 if(!Array.isArray(keys)||new Set(keys).size!==keys.length||keys.some(k=>!common.includes(k))||
    (!source.dimensions&&columns.some(c=>dimensions(c.def.grain).length!==keys.length)))
  return {issue:'标签粒度不一致，请调整分组或移除不兼容的标签',common}
 if(columns.some(c=>keys.includes(c.name)))return {issue:'标签名与分组字段重名，请修改名称'}
 return {columns,keys,common}
}

function groupedData(spec,args){
 const plan=tagPlan(spec.source)
 if(plan.issue)throw Error(plan.issue)
 const {keys,columns}=plan
 if(keys.some(k=>!spec.fields.some(f=>f.name===k)))throw Error('请在返回字段中保留完整的分组键')
 const result=new Map()
 const matches=paramFilter(spec.params,args)
 const required=paramRows(spec.params).map(p=>p.field).filter(Boolean)
 for(const {model,name,def,mapping} of columns){
  const fields=new Set(activeFields(model).map(f=>f.field))
  const translated=Object.fromEntries([...mapping].map(([k,v])=>[k,v]))
  if(required.some(k=>!fields.has(translated[k]??k)))throw Error('筛选字段无法应用于所有标签，请调整参数')
  const accept=matches?row=>matches({...row,...Object.fromEntries([...mapping].map(([k,v])=>[k,row[v]]))}):null
  const {buckets}=metricGroups(def,model,accept,keys.map(k=>mapping.get(k)))
  for(const [id,{tuple,value}] of buckets){
   if(!result.has(id))result.set(id,new Map(keys.map((k,i)=>[k,tuple[i]])))
   result.get(id).set(name,value)
  }
 }
 return [...result.keys()].sort().map(id=>Object.fromEntries(spec.fields.map(f=>[f.name,result.get(id).get(f.name)??null])))
}

function dataOf(spec,args){
 const src=spec.source
 if(src.kind==='sql'){
  const result=runSql(fillSql(src.sql,args,spec.params))
  if(!result.ok)throw new Error(result.error)
  const indexes=new Map(result.columns.map((name,i)=>[name,i]))
  const fields=spec.fields.map(({name})=>{
   if(!indexes.has(name))throw new Error('返回字段已失效，请重新配置 '+name)
   return [name,indexes.get(name)]
  })
  return result.rows.map(row=>Object.fromEntries(fields.map(([name,index])=>[name,row[index]])))
 }
 if(src.kind==='tag')return groupedData(spec,args)
 const main=src.models?.[0],ms=modelSpec(main)
 let out=ms.rows.map(r=>Object.fromEntries(ms.fields.map((f,i)=>[f.field,r[i]])))
 const joins=new Map((src.joins||[]).map(j=>[j.model,prepareJoin(j)]))
 for(const join of joins.values()){
  out=out.flatMap(row=>{
   const hits=join.rows.filter(other=>join.matches(row,other))
   // LEFT JOIN 保留未命中的主行，同一主行的多个匹配各返回一行。
   return (hits.length?hits:[null]).map(hit=>{
    const result={...row}
    join.fields.forEach((f,i)=>{if(!(f.field in result)&&f.change!=='已删除')result[f.field]=hit?.[i]??''})
    return result
   })
  })
 }
 const matches=paramFilter(spec.params,args)
 if(matches)out=out.filter(matches)
 const shaped=out.map(r=>Object.fromEntries(spec.fields.map(f=>[f.name,r[f.name]??''])))
 return shaped
}
// 从请求头读取当前环境的 Key。GET 从 query 读取 apiId，POST 从 JSON 正文读取。
export function callApi(req){
 const env=(code,msg,extra={})=>({traceId:trace(),code,msg:msg||CODES[code],schemaVersion:SCHEMA_VERSION,data:[],...extra})
 const args=req.method==='GET'?{...req.query}:{...(req.body||{})}
 const key=req.headers?.[API_KEY_HEADER]
 if(!key||key!==apiKey())return env(4011,'API Key 无效或未创建，请在 API 目录创建 API Key')
 const row=findApi(args.apiId)
 if(!row||row.values[4]!=='已发布')return env(4041,args.apiId?`API ${args.apiId} 不存在或未上线`:'缺少 apiId')
 const spec=apiSpecOf(row)
 if(!subscribed(spec.id))return env(4031,`未订阅 API ${spec.id}，请先订阅`)
 if(req.method!==spec.method)return env(4005,`该 API 只支持 ${spec.method}`)
 const error=validateArgs(spec.params,args,spec.method)
 if(error)return env(error.code,error.msg)
 const page=Math.max(1,Number(args.page)||1),size=Math.min(500,Math.max(1,Number(args.pageSize)||50))
 let data
 try{data=dataOf(spec,args)}catch(e){return env(5001,'执行失败：'+e.message)}
 const paging=spec.paging?{page,pageSize:size}:{}
 const sliced=spec.paging?data.slice((page-1)*size,page*size):data
 return sliced.length?env(0,'成功',{data:sliced,...paging,...(spec.paging?{total:data.length}:{})}):env(3001,'查询结果为空',paging)
}
// 文档和导出只使用字段结构，不读取业务行。
export function sampleEnvelope(spec){
 const row=Object.fromEntries(spec.fields.map(f=>[f.name,'…']))
 return {traceId:'<traceId>',code:0,msg:'成功',schemaVersion:SCHEMA_VERSION,data:[row],...(spec.paging?{page:1,pageSize:50}:{})}
}

// 预览跳过 Key、订阅及输入条件，展示来源的关联结果和返回字段。
export function previewEnvelope(spec){
 const data=dataOf(spec,{})
 const paging=spec.paging?{page:1,pageSize:50}:{}
 const shown=(spec.paging?data.slice(0,50):data).slice(0,3)
 return {traceId:trace(),code:data.length?0:3001,msg:data.length?'成功':'查询结果为空',schemaVersion:SCHEMA_VERSION,data:shown,...paging,...(data.length>3?{_note:`预览只显示前 3 行，共 ${data.length} 行`}:{})}
}
// 优先取模型首行作为示例，方便在调试框直接验证字段映射。
export function sampleArgs(spec){
 const hints={}
 for(const name of [spec.source?.models?.[0],...(spec.source?.joins||[]).map(j=>j.model)]){
  if(!name)continue
  const {fields,rows}=modelSpec(name)
  fields.forEach((f,i)=>{
   if(f.change!=='已删除'&&!Object.hasOwn(hints,f.field))hints[f.field]=rows[0]?.[i]
  })
 }
 return {apiId:spec.id,...(spec.paging?{page:1,pageSize:50}:{}),...sampleParams(spec.params,hints)}
}
export function curlOf({apiKey:key,method,path,args}){
 const url=BASE_URL+path,header=`-H '${API_KEY_HEADER}: ${key}'`
 if(method==='GET'){
  const q=Object.entries(args).filter(([,v])=>v!==''&&v!=null).map(([k,v])=>`${encodeURIComponent(k)}=${encodeURIComponent(v)}`).join('&')
  return `curl -X GET '${url}${q?'?'+q:''}' \\\n  ${header}`
 }
 return `curl -X POST '${url}' \\\n  -H 'Content-Type: application/json' \\\n  ${header} \\\n  -d '${JSON.stringify(args)}'`
}
