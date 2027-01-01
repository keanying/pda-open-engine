/**
 * [INPUT]: 运行时 API 前缀、当前环境、普通接口定义和调试输入。
 * [OUTPUT]: 区分会话操作与无 Cookie 的正式请求。保留 JSON 数值原文，生成可直接替换密钥的 cURL。
 * [POS]: 只向同源版本路径发送应用密钥。请求体原样送达，浏览器不重算参数。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {applicationRequest,serviceRequest} from './http.js'
import {identity} from '../store/identity.js'
import {parseJsonNumbersAsText} from '../components/editor/highlightJson.js'

const pathPattern=/^\/v[0-9]+(?:\/[A-Za-z0-9_-]+)+$/
export function endpointPath(full,prefix){
 if(!full.startsWith(prefix+'/')||full.length-prefix.length>256||!pathPattern.test(full.slice(prefix.length)))throw Error('路径格式如 '+prefix+'/v1/sales/summary')
 return full.slice(prefix.length)
}

const options=body=>({
 signal:AbortSignal.timeout(70000),
 ...(body===undefined?{}:{method:'POST',headers:{'Content-Type':'application/json'},body})
})
export function endpointRequest(action='',value){
 return serviceRequest('pdd','/endpoints'+(action?'/'+action:''),options(JSON.stringify(value)))
}

// GET 空值视为未传。试运行、线上请求与 cURL 使用同一组参数。
const queryEntries=query=>Object.entries(query).filter(([,v])=>v!=null&&v!=='')
const queryString=query=>new URLSearchParams(queryEntries(query)).toString()

export function debugEndpoint(row,args){
 const argsJSON=typeof args==='string'?args:JSON.stringify(Object.fromEntries(queryEntries(args)))
 const {apiId,revision}=row.endpoint
 const control=JSON.stringify({apiId,revision,published:row.published})
 const body=control.slice(0,-1)+',"args":'+argsJSON+'}'
 return serviceRequest('pdd','/endpoints/debug',options(body),'text')
}

export function invokeEndpoint({path,method,query,body,key}){
 if(!pathPattern.test(path)||!['GET','POST'].includes(method))throw Error('请重新选择已发布的接口')
 const request=options(method==='POST'?body:undefined)
 request.headers={...request.headers,'X-PDA-Environment':identity.environment,xpftkey:key.trim()}
 return applicationRequest(path+(method==='GET'?'?'+queryString(query):''),request)
}

const quoted=value=>"'"+value.replaceAll("'","'\\''")+"'"
export function endpointCurl({path,method,query,body}){
 const url=location.origin+path+(method==='GET'?'?'+queryString(query):'')
 const lines=['curl -X '+method+' '+quoted(url),
  '-H '+quoted('X-PDA-Environment: '+identity.environment),
  '-H "xpftkey: $PDA_API_KEY"']
 if(method==='POST')lines.push("-H 'Content-Type: application/json'",'--data-raw '+quoted(body))
 return lines.join(' \\\n  ')
}

// 仅调整空白。大整数与小数、转义字符和 JSON 字符串都保持原值。
export function endpointResult(text){
 const parsed=parseJsonNumbersAsText(text)
 if(!Array.isArray(parsed?.data)||!parsed.traceId||!Number.isInteger(Number(parsed.code)))throw Error('响应格式异常，请重新调用')
 let depth=0
 const indent=()=>'\n'+'  '.repeat(depth)
 const json=text.trim().replace(/"(?:[^"\\]|\\.)*"|\[\]|\{\}|[{}[\],:]|\s+/g,token=>{
  if(!token.trim())return ''
  if(token==='['||token==='{'){depth++;return token+indent()}
  if(token===']'||token==='}'){depth--;return indent()+token}
  if(token===',')return ','+indent()
  if(token===':')return ': '
  return token
 })
 return {...parsed,code:Number(parsed.code),json}
}
