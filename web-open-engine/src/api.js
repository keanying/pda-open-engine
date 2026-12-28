/**
 * [INPUT]: 同源 runtime-config.json 和浏览器 HTTP 接口。
 * [OUTPUT]: readJSON 区分连接失败、超时、请求过多和接口响应错误。servicePath 和 serviceRequest 复用运行时前缀。
 * [POS]: 服务状态、SQL 编辑和 PDG 项目共用。只缓存成功读取的路由配置。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export async function readJSON(path,options={}){
 let response
 try {
  response=await fetch(path,{signal:AbortSignal.timeout(5000),...options})
 } catch(error) {
  if(error.name==='TimeoutError')throw new Error('请求超时，请稍后重试',{cause:error})
  if(error instanceof TypeError)throw new Error('无法连接服务，请检查网络或确认服务已启动',{cause:error})
  throw error
 }
 if(!response.ok){
  const reason=response.status===403?'当前身份未获执行授权':[400,409,413,422,429].includes(response.status)?(await response.text()).trim():''
  throw Object.assign(new Error(reason||'服务暂不可用，请稍后重试'),{status:response.status})
 }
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
export async function serviceRequest(module,path,options){
 return readJSON(await servicePath(module,path),options)
}
export async function serviceJSON(module,path,body){
 const options=body===undefined?{}:{
  method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)
 }
 return serviceRequest(module,path,options)
}
