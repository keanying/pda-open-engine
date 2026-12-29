/**
 * [INPUT]: 同源 runtime-config.json、当前账号和浏览器 HTTP 接口。
 * [OUTPUT]: 统一处理会话失效、永久与临时授权变更、超时和响应错误。serviceRequest 支持 JSON 和文件响应。
 * [POS]: 服务状态、SQL 编辑和 PDG 项目共用。只缓存成功读取的路由配置。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {identity} from '../store/identity.js'

async function request(path,options={}){
 let response
 try {
  response=await fetch(path,{signal:AbortSignal.timeout(5000),...options})
 } catch(error) {
  if(error.name==='TimeoutError')throw new Error('请求超时，请稍后重试',{cause:error})
  if(error instanceof TypeError)throw new Error('无法连接服务，请检查网络或确认服务已启动',{cause:error})
  throw error
 }
 const revision=response.headers?.get?.('X-PDA-Revision')
 const scope=response.headers?.get?.('X-PDA-Scope')
 if(identity.user && ((revision!=null && Number(revision)!==identity.user.revision) ||
     (scope && identity.user.scope && scope!==identity.user.scope))){
  window.dispatchEvent(new Event('pda-access-changed'))
  throw new Error('账号权限已调整，正在刷新页面')
 }
 if(!response.ok){
  if(response.status===401 && identity.user)window.dispatchEvent(new Event('pda-unauthorized'))
  const reason=[400,401,403,409,413,422,423,429,503].includes(response.status)?(await response.text()).trim():''
  throw Object.assign(new Error(reason||'服务暂不可用，请稍后重试'),{status:response.status})
 }
 return response
}

export async function readJSON(path,options){
 const response=await request(path,options)
 try {
  return await response.json()
 } catch(error) {
  if(error instanceof SyntaxError)throw new Error('服务响应格式异常，请检查接口地址',{cause:error})
  throw error
 }
}

let config
export async function servicePath(module,path){
 config??=readJSON('/runtime-config.json').catch(e=>{config=null;throw e})
 const {api}=await config
 return api+'/'+module+path
}
export async function serviceRequest(module,path,options,format='json'){
 if(identity.user)options={...options,headers:{...options?.headers,'X-PDA-Account':identity.user.id}}
 const url=await servicePath(module,path)
 if(format==='blob')return (await request(url,options)).blob()
 return readJSON(url,options)
}
export async function serviceJSON(module,path,body){
 const options=body===undefined?{}:{
  method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)
 }
 return serviceRequest(module,path,options)
}
