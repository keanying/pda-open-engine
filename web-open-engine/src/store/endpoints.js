/**
 * [INPUT]: 普通 API 目录响应、环境与账号标识，以及未配置分析库时的个人草稿。
 * [OUTPUT]: 按账号与环境刷新接口目录。离线创建也核验开发权限。执行版本操作、订阅和密钥状态同步。
 * [POS]: 不持久化应用密钥。请求失败不回退本机数据。草稿与线上数据按稳定 ID 分开读取。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {onMounted} from 'vue'
import {identity,canCreateApi} from './identity.js'
import {directory,empty} from './endpointIndex.js'
export {directory,endpointRows,onlineRows} from './endpointIndex.js'
import {apiPrefix} from '../api/http.js'
import {endpointRequest} from '../api/endpoints.js'
import {metricRequest} from '../api/metrics.js'
import {apiSpecOf,apiKey,subscribe,subscribed,createApiKey,revokeApiKey} from '../mock/apiService.js'

let generation=0
let owner=''
const account=()=>JSON.stringify([identity.mode,identity.user?.id,identity.environment])

export function isSubscribed(row){
 return row.endpoint?row.endpoint.subscribed:subscribed(apiSpecOf(row).id)
}

export async function reloadEndpoints(){
 const seq=++generation,scope=account()
 if(owner!==scope){Object.assign(directory,empty());owner=scope}
 directory.loading=true
 directory.error=''
 try{
  const [data,prefix]=await Promise.all([endpointRequest(),apiPrefix()])
  if(seq!==generation||scope!==account())return
  if(!Array.isArray(data.items)||!['StarRocks','SQLite',''].includes(data.engine))throw Error('接口目录格式异常')
  Object.assign(directory,{...data,prefix,loaded:true,
   items:[...data.items].sort((a,b)=>b.updated-a.updated),
   editable:canCreateApi()&&(!data.engine||data.editable),hasKey:data.engine?data.hasKey:!!apiKey()})
 }catch(e){
  if(seq===generation&&scope===account())directory.error=e.message
 }finally{
  if(seq===generation)directory.loading=false
 }
}

export function useEndpointDirectory(){
 onMounted(reloadEndpoints)
 return directory
}

export async function setSubscription(row,on){
 if(!row.endpoint){subscribe(apiSpecOf(row).id,on);return}
 const {apiId,version}=row.endpoint
 await endpointRequest('subscription',{apiId,version,remove:!on})
 const current=directory.items.find(item=>item.apiId===apiId&&item.version===version)
 if(current)current.subscribed=on
}

export async function changeEndpoint(action,row){
 const {apiId,revision}=row.endpoint
 await endpointRequest(action,{apiId,revision})
 await reloadEndpoints()
}

export async function endpointKey(action){
 if(!directory.loaded)throw Error('请先读取当前环境的密钥状态')
 const value=directory.engine?(await metricRequest('pdd','/key',{action})).key:
  action==='revoke'?revokeApiKey():createApiKey()
 directory.hasKey=!!value
 return value||''
}
