/**
 * [INPUT]: 同源 runtime-config.json、当前账号、全站环境和浏览器 HTTP 接口。
 * [OUTPUT]: serviceJSON 支持登录时指定环境头。登录后统一附带账号与环境。拒绝环境不一致的响应。支持文件与原文响应。应用调用隔离登录态。
 * [POS]: 服务状态、SQL 编辑和 PDG 项目共用。只缓存成功读取的路由配置。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {identity} from '../store/identity.js'

async function request(path,options={},application=false){
 let response
 try {
  response=await fetch(path,{signal:AbortSignal.timeout(5000),...options})
 } catch(error) {
  if(error.name==='TimeoutError')throw new Error('请求超时，请稍后重试',{cause:error})
  if(error instanceof TypeError)throw new Error('无法连接服务，请检查网络或确认服务已启动',{cause:error})
  throw error
 }
 const requested=options.headers?.['X-PDA-Environment']
 const actual=response.headers?.get?.('X-PDA-Environment')
 if(actual && requested && actual!==requested)throw new Error('响应环境不一致，已停止加载')
 const revision=response.headers?.get?.('X-PDA-Revision')
 const scope=response.headers?.get?.('X-PDA-Scope')
 if(!application && identity.user && (!requested || requested===identity.environment) && ((revision!=null && Number(revision)!==identity.user.revision) ||
     (scope && identity.user.scope && scope!==identity.user.scope))){
  window.dispatchEvent(new Event('pda-access-changed'))
  throw new Error('账号权限已调整，正在刷新页面')
 }
 if(application&&response.status===401&&response.headers.get('Content-Type')?.includes('application/json'))return response
 if(!response.ok){
  if(!application && response.status===401 && identity.user)window.dispatchEvent(new Event('pda-unauthorized'))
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
export async function apiPrefix(){
 config??=readJSON('/runtime-config.json').catch(e=>{config=null;throw e})
 return (await config).api
}
export async function servicePath(module,path){
 return (await apiPrefix())+'/'+module+path
}
export async function serviceRequest(module,path,options,format='json'){
 if(identity.user)options={...options,headers:{
  ...(identity.environment?{'X-PDA-Environment':identity.environment}:{}),
  ...options?.headers,'X-PDA-Account':identity.user.id
 }}
 const url=await servicePath(module,path)
 if(format==='text')return (await request(url,options)).text()
 if(format==='blob')return (await request(url,options)).blob()
 return readJSON(url,options)
}
export async function serviceJSON(module,path,body,headers){
 const options=body===undefined?{}:{
  method:'POST',headers:{...headers,'Content-Type':'application/json'},body:JSON.stringify(body)
 }
 return serviceRequest(module,path,options)
}

export async function applicationRequest(path,options){
 const url=(await apiPrefix())+path
 if(new URL(url,location.origin).origin!==location.origin)throw Error('密钥仅可用于当前站点的接口')
 return (await request(url,{...options,credentials:'omit',redirect:'error',cache:'no-store'},true)).text()
}
