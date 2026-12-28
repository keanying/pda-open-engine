/**
 * [INPUT]: 同源 runtime-config.json 和浏览器 HTTP 接口。
 * [OUTPUT]: readJSON 统一超时及错误。servicePath 和 serviceRequest 复用运行时前缀。
 * [POS]: 服务状态、SQL 编辑和 PDG 项目共用。只缓存成功读取的路由配置。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export async function readJSON(path,options={}){
 const response=await fetch(path,{signal:AbortSignal.timeout(5000),...options})
 if(!response.ok){
  const reason=[400,409,413,422].includes(response.status)?(await response.text()).trim():''
  throw Object.assign(new Error(reason||'服务暂不可用，请稍后重试'),{status:response.status})
 }
 return response.json()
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
