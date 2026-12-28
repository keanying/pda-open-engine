/**
 * [INPUT]: 同源 runtime-config.json 和浏览器 HTTP 接口。
 * [OUTPUT]: readJSON 统一请求超时及错误。serviceJSON 使用运行时 API 前缀请求模块。
 * [POS]: 服务状态和 SQL 编辑辅助共用。只缓存成功读取的路由配置。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export async function readJSON(path,options={}){
 const response=await fetch(path,{signal:AbortSignal.timeout(5000),...options})
 if(!response.ok){
  const reason=[400,413,422].includes(response.status)?(await response.text()).trim():''
  throw new Error(reason||'服务暂不可用，请稍后重试')
 }
 return response.json()
}

let config
export async function serviceJSON(module,path,body){
 config??=readJSON('/runtime-config.json').catch(e=>{config=null;throw e})
 const {api}=await config
 const options=body===undefined?{}:{
  method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)
 }
 return readJSON(api+'/'+module+path,options)
}
