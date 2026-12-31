/**
 * [INPUT]: http.js 的环境与身份校验、用户确认的指标或任务请求。
 * [OUTPUT]: 请求当前环境的指标目录、任务、查询和发布。示例只用密钥变量。
 * [POS]: PDT、PDQ、PDD 共用。接口地址由运行时前缀生成。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {serviceRequest,servicePath} from './http.js'
import {identity} from '../store/identity.js'

export function metricRequest(module, path = '', body) {
  const options = {signal:AbortSignal.timeout(70000)}
  if (body !== undefined) Object.assign(options, {
    method:'POST', headers:{'Content-Type':'application/json'}, body:JSON.stringify(body)
  })
  return serviceRequest(module, '/metrics'+path, options)
}

export async function invocationExample(service) {
  const url = new URL(await servicePath('pdd','/invoke'),location.origin)
  const headers = '-H "xpftkey: $PDA_API_KEY" -H "X-PDA-Environment: '+identity.environment+'"'
  if (service.method === 'GET') {
    url.searchParams.set('apiId',service.code)
    for (const key of service.parameters || []) url.searchParams.set('params.'+key,'VALUE')
    return "curl "+headers+" '"+url.href+"'"
  }
  const body = {apiId:service.code,page:1,pageSize:50}
  if (service.parameters?.length) body.params = Object.fromEntries(service.parameters.map(k=>[k,['VALUE']]))
  return "curl "+headers+" -H 'Content-Type: application/json' -d '"+JSON.stringify(body)+"' '"+url.href+"'"
}
