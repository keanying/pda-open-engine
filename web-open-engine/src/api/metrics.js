/**
 * [INPUT]: http.js 的环境与身份校验、用户确认的指标、AI 草稿或任务请求。
 * [OUTPUT]: 支持中止草稿请求。请求当前环境的物理模型、指标目录、任务、查询和发布。表格读取精确数值文本。按层级、路径、页码、批次和多值筛选生成 cURL 和 POST 请求体，只用密钥变量。
 * [POS]: PDT、PDQ、PDD 共用。接口地址由运行时前缀生成。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {serviceRequest,servicePath} from './http.js'
import {mergeLabels} from '../store/catalog.js'
import {identity} from '../store/identity.js'

export async function metricRequest(module, path = '', body, signal) {
  const options = {signal:signal||AbortSignal.timeout(70000)}
  if (body !== undefined) Object.assign(options, {
    method:'POST', headers:{'Content-Type':'application/json'}, body:JSON.stringify(body)
  })
  if (body!==undefined && ((module==='pdt'&&path==='/preview')||(module==='pdq'&&['/query','/batch'].includes(path)))) {
    options.headers['X-PDA-Metric-Numbers']='text'
  }
  const result=await serviceRequest(module, '/metrics'+path, options)
  if (!path && body===undefined && result?.names) mergeLabels(result.names)
  return result
}

export async function invocationExample(service, body) {
  const url = new URL(await servicePath('pdd','/invoke'),location.origin)
  const headers = '-H "xpftkey: $PDA_API_KEY" -H "X-PDA-Environment: '+identity.environment+'"'
  if (service.method === 'GET') {
    url.searchParams.set('apiId',body.apiId)
    if(body.level) url.searchParams.set('level',body.level)
    for (const [key,value] of Object.entries(body.path||{})) url.searchParams.set('path.'+key,value)
    for (const k of ['page','pageSize','batch']) if(body[k]!=null) url.searchParams.set(k,body[k])
    for (const [key,items] of Object.entries(body.params||{})) for(const value of items)url.searchParams.append('params.'+key,value)
    return {curl:"curl "+headers+" '"+url.href+"'"}
  }
  const curl="curl "+headers+" -H 'Content-Type: application/json' -d '"+JSON.stringify(body).replaceAll("'","'\\''")+"' '"+url.href+"'"
  return {curl,body:JSON.stringify(body,null,2)}
}
