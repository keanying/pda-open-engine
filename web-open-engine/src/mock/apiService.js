/**
 * [INPUT]: ledger 的 API 列表（endpoints）、订阅（apiSubs）；mock/catalog 的模型样例、标签值；mock/sqlrun 的 runSql。
 * [OUTPUT]: API 规格与模拟调用：
 *   apiSpecOf(row) 取或生成规格 {id, source:{kind:'tag'|'model'|'sql', tags, models, joins, sql}, method, paging, params, fields}；
 *   默认请求参数 apiId / page / pageSize（page 默认 1、pageSize 默认 50）；参数类型 number / string / bool，可设不可为空；
 *   saveApi 新建或更新；全局 API Key（apiKey / createApiKey，创建后对全部 API 生效）；订阅 subscribed / subscribe；
 *   callApi 校验并返回标准输出 {traceId, code, msg, schemaVersion, data, page, pageSize}（关闭分页时不返回 page / pageSize）；curlOf 生成 curl。
 * [POS]: PDD 新建 API 弹窗、API 详情、调试弹窗共用；只在浏览器里模拟。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {list,commit} from '../store/ledger.js'
import {resources} from './resources.js'
import {models,modelSpec,tags,tagValues,M} from './catalog.js'
import {runSql} from './sqlrun.js'

export const CODES={0:'成功',3001:'查询结果为空',4001:'必填参数为空',4002:'参数类型错误',4005:'请求方法不匹配',4011:'API Key 无效',4031:'未订阅该 API',4041:'API 不存在或未上线',5001:'执行失败'}
export const PARAM_TYPES=['string','number','bool']
export const SCHEMA_VERSION='1.0.0'
export const BASE_URL='http://pda.intra.local'
export const DEFAULT_PARAMS=[
 {name:'apiId',type:'string',nullable:false,desc:'API ID，默认带上',fixed:true},
 {name:'page',type:'number',nullable:true,desc:'页码，默认 1',fixed:true,paging:true},
 {name:'pageSize',type:'number',nullable:true,desc:'每页条数，默认 50',fixed:true,paging:true},
]
const rows=()=>list('endpoints',resources.endpoints.seed)
const tableOf=name=>models().find(m=>m.values[0]===name)?.values[M.table]||''

// 早期样例没有规格：按路径给一份
const SEEDS={
 '/api/v1/sales/store-daily':{source:{kind:'tag',tags:['支付金额合计','客单价','复购人数'],models:['订单明细模型'],joins:[]},params:[{name:'storeId',type:'string',nullable:true,desc:'门店编号',field:'store_id'},{name:'payStatus',type:'string',nullable:false,desc:'支付状态',field:'pay_status'}],paging:true},
 '/api/v1/member/first':{source:{kind:'model',models:['订单明细模型','会员档案'],joins:[{model:'会员档案',left:'member_id',right:'member_id'}]},params:[{name:'memberId',type:'string',nullable:false,desc:'会员编号',field:'member_id'}],paging:false},
 '/api/v1/sales/summary':{source:{kind:'sql',sql:"SELECT store_id, SUM(pay_amt) AS pay_amt_sum, COUNT(order_id) AS order_cnt\nFROM dwd_order_detail\nWHERE channel = :channel\nGROUP BY store_id\nORDER BY pay_amt_sum DESC"},params:[{name:'channel',type:'string',nullable:true,desc:'下单渠道，为空不过滤'}],paging:true},
 '/api/v1/orders':{source:{kind:'model',models:['订单明细模型'],joins:[]},params:[{name:'storeId',type:'string',nullable:true,desc:'门店编号',field:'store_id'},{name:'minAmt',type:'number',nullable:true,desc:'实付金额下限',field:'pay_amt',op:'>='}],paging:true},
}
const idOf=row=>'API'+String(row.id).slice(-6).padStart(6,'0')
export function apiSpecOf(row){
 if(!row)return null
 const base=row.spec||SEEDS[row.values[1]]||{source:{kind:'model',models:['订单明细模型'],joins:[]},params:[{name:'storeId',type:'string',nullable:true,desc:'门店编号',field:'store_id'}],paging:true}
 const spec={id:row.spec?.id||idOf(row),method:row.values[2],...base}
 spec.fields=base.fields||fieldsOf(spec.source)
 return spec
}
// 返回字段：标签来源为维度字段 + 标签；模型来源为主模型字段 + 关联模型字段；SQL 来源按执行结果的列
export function fieldsOf(source){
 if(source.kind==='sql'){const r=runSql(fillSql(source.sql,{},[]));return r.ok?r.columns.map(c=>({name:c,from:'SQL'})):[]}
 const main=source.models?.[0]
 if(!main)return []
 const mf=modelSpec(main).fields.filter(f=>f.change!=='已删除')
 if(source.kind==='tag'){
  const key=mf.find(f=>/store_id|member_id/.test(f.field))||mf[0]
  return [{name:key.field,from:main+' · 维度'},...(source.tags||[]).map(t=>({name:t,from:'标签'}))]
 }
 return [...mf.map(f=>({name:f.field,from:main})),...(source.joins||[]).flatMap(j=>modelSpec(j.model).fields.filter(f=>!mf.some(x=>x.field===f.field)).map(f=>({name:f.field,from:j.model})))]
}
export function saveApi({name,path,method,dir,spec,status},id){
 const old=rows().find(r=>r.id===id)
 const row={id:old?.id||Date.now(),values:[name,path,method,old?.values[3]||'v1',status||old?.values[4]||'草稿',old?.values[5]||'林晓'],spec:{...spec,id:old?apiSpecOf(old).id:spec.id}}
 if(!row.spec.id)row.spec.id=idOf(row)
 commit('endpoints',row);return row
}
export const newApiId=()=>'API'+String(Date.now()).slice(-6)

// ---------- 全局 API Key 与订阅 ----------
const KEY='pda.apiKey'
export const apiKey=()=>localStorage.getItem(KEY)||''
export function createApiKey(){const k='pk_'+Array.from({length:32},()=>'abcdef0123456789'[Math.floor(Math.random()*16)]).join('');localStorage.setItem(KEY,k);return k}
const subs=()=>list('apiSubs',[['API000001'],['API000003']])
export const subscribed=id=>subs().some(s=>s.values[0]===id)
export function subscribe(id,on=true){const s=subs().find(x=>x.values[0]===id);if(on&&!s)commit('apiSubs',{id:Date.now(),values:[id]});if(!on&&s)commit('apiSubs',s,true)}
export const findApi=apiId=>rows().find(r=>apiSpecOf(r).id===apiId)

// ---------- 模拟调用 ----------
const trace=()=>Array.from({length:26},()=>'abcdefghijklmnopqrstuvwxyz0123456789'[Math.floor(Math.random()*36)]).join('')
const lit=v=>typeof v==='number'||/^-?\d+(\.\d+)?$/.test(String(v))?String(v):"'"+String(v).replace(/'/g,'')+"'"
// SQL 占位符 :param；参数为空且允许为空时，去掉含该占位符的条件行
export function fillSql(sql,args,params){
 let lines=(sql||'').split('\n')
 for(const p of params){
  const v=args[p.name],empty=v==null||v===''
  if(empty)lines=lines.filter(l=>!l.includes(':'+p.name))
  else lines=lines.map(l=>l.split(':'+p.name).join(lit(v)))
 }
 // 没有对应参数的占位符（新建时预览）也去掉
 lines=lines.filter(l=>!/:\w+/.test(l.replace(/'[^']*'/g,'')))
 let s=lines.join('\n')
 s=s.replace(/WHERE\s*\n\s*GROUP/i,'\nGROUP').replace(/WHERE\s*$/i,'').replace(/\bWHERE\s+AND\b/i,'WHERE')
 return s.replace(/WHERE\s*\n(\s*)AND\b/i,'WHERE\n$1')
}
const typeOk=(t,v)=>t==='array'?Array.isArray(v):t==='object'?v!==null&&typeof v==='object'&&!Array.isArray(v):t==='number'?typeof v==='number'||/^-?\d+(\.\d+)?$/.test(String(v)):t==='bool'?typeof v==='boolean'||/^(true|false)$/.test(String(v)):true
const num=v=>Number(String(v).replace(/,/g,''))
function dataOf(spec,args){
 const src=spec.source
 if(src.kind==='sql'){const r=runSql(fillSql(src.sql,args,spec.params));if(!r.ok)throw new Error(r.error);return r.rows.map(x=>Object.fromEntries(r.columns.map((c,i)=>[c,x[i]])))}
 const main=src.models?.[0],ms=modelSpec(main)
 let out=ms.rows.map(r=>Object.fromEntries(ms.fields.map((f,i)=>[f.field,r[i]])))
 if(src.kind==='tag'){
  // 主模型上的标签直接按行取值；其他模型上的标签按关联键找到对应行
  const own=(src.tags||[]).map(t=>[t,tags().find(x=>x.values[0]===t)?.values[3]])
  const vals=Object.fromEntries(own.map(([t,m])=>[t,{m,v:tagValues(t,m)||[]}]))
  out=out.map((r,i)=>{const o={...r};for(const [t,{m,v}] of Object.entries(vals)){if(m===main)o[t]=v[i]??'';else{const j=(src.joins||[]).find(x=>x.model===m);const os=modelSpec(m);const k=j?os.rows.findIndex(x=>x[os.fields.findIndex(f=>f.field===j.right)]===r[j.left]):-1;o[t]=k>=0?v[k]??'':''}}return o})
 }else for(const j of src.joins||[]){
  const os=modelSpec(j.model),ki=os.fields.findIndex(f=>f.field===j.right)
  out=out.map(r=>{const hit=os.rows.find(x=>x[ki]===r[j.left]);const o={...r};os.fields.forEach((f,i)=>{if(!(f.field in o))o[f.field]=hit?hit[i]:''});return o})
 }
 // 参数过滤：参数映射到字段，按运算符比较
 for(const p of spec.params){
  const v=args[p.name];if(v==null||v===''||!p.field)continue
  const op=p.op||'='
  out=out.filter(r=>{const x=r[p.field];if(x==null)return false;if(Array.isArray(v))return v.map(String).includes(String(x));if(op==='=')return String(x)===String(v);const a=num(x),b=num(v);return {'>=':a>=b,'<=':a<=b,'>':a>b,'<':a<b,'!=':String(x)!==String(v)}[op]})
 }
 const shaped=out.map(r=>Object.fromEntries(spec.fields.map(f=>[f.name,r[f.name]??''])))
 // 标签按维度汇总：同一维度值只返回一行
 if(src.kind==='tag'){const k=spec.fields[0]?.name,seen=new Set();return shaped.filter(r=>!seen.has(r[k])&&seen.add(r[k]))}
 return shaped
}
// 调用：req = {apiKey, method, body(POST JSON) 或 query(GET 参数)}
export function callApi(req){
 const env=(code,msg,extra={})=>({traceId:trace(),code,msg:msg||CODES[code],schemaVersion:SCHEMA_VERSION,data:[],...extra})
 const args=req.method==='GET'?{...req.query}:{...(req.body||{})}
 if(!req.apiKey||req.apiKey!==apiKey())return env(4011,'API Key 无效或未创建，请在 API 目录创建 API Key')
 const row=findApi(args.apiId)
 if(!row||row.values[4]!=='已发布')return env(4041,args.apiId?`API ${args.apiId} 不存在或未上线`:'缺少 apiId')
 const spec=apiSpecOf(row)
 if(!subscribed(spec.id))return env(4031,`未订阅 API ${spec.id}，请先订阅`)
 if(req.method!==spec.method)return env(4005,`该 API 只支持 ${spec.method}`)
 for(const p of spec.params){
  const v=args[p.name]
  if(!p.nullable&&(v==null||String(v).trim()===''))return env(4001,`参数 ${p.name} 不能为空`)
  if(v!=null&&v!==''&&!typeOk(p.type,v))return env(4002,`参数 ${p.name} 应为 ${p.type}`)
 }
 const page=Math.max(1,Number(args.page)||1),size=Math.min(500,Math.max(1,Number(args.pageSize)||50))
 let data
 try{data=dataOf(spec,args)}catch(e){return env(5001,'执行失败：'+e.message)}
 const paging=spec.paging?{page,pageSize:size}:{}
 const sliced=spec.paging?data.slice((page-1)*size,page*size):data
 return sliced.length?env(0,'成功',{data:sliced,...paging,...(spec.paging?{total:data.length}:{})}):env(3001,'查询结果为空',paging)
}
// 新建 / 编辑时预览：跳过 Key、订阅与上线校验，用示例参数执行
export function previewEnvelope(spec){
 const data=dataOf(spec,{})
 const paging=spec.paging?{page:1,pageSize:50}:{}
 const shown=(spec.paging?data.slice(0,50):data).slice(0,3)
 return {traceId:trace(),code:data.length?0:3001,msg:data.length?'成功':'查询结果为空',schemaVersion:SCHEMA_VERSION,data:shown,...paging,...(data.length>3?{_note:`预览只显示前 3 行，共 ${data.length} 行`}:{})}
}
// 默认请求参数：apiId 和分页参数之外，业务参数按类型给示例值
export function sampleArgs(spec){
 const o={apiId:spec.id}
 if(spec.paging){o.page=1;o.pageSize=50}
 for(const p of spec.params)o[p.name]=p.type==='number'?(p.nullable?null:0):p.type==='bool'?false:p.type==='array'?[]:p.type==='object'?{}:(p.name==='payStatus'?'SUCCESS':'')
 return o
}
export function curlOf({apiKey:key,method,path,args}){
 const url=BASE_URL+path
 if(method==='GET'){const q=Object.entries(args).filter(([,v])=>v!==''&&v!=null).map(([k,v])=>`${encodeURIComponent(k)}=${encodeURIComponent(v)}`).join('&');return `curl -X GET '${url}${q?'?'+q:''}' \\\n  -H 'X-API-Key: ${key}'`}
 return `curl -X POST '${url}' \\\n  -H 'Content-Type: application/json' \\\n  -H 'X-API-Key: ${key}' \\\n  -d '${JSON.stringify(args)}'`
}
