/**
 * [INPUT]: 普通接口的路径、请求封装、精确 JSON 呈现与共享目录。
 * [OUTPUT]: 核对无会话正式请求、密钥保护、同名接口、草稿隔离与跨页检索。
 * [POS]: 用内存响应核对前端契约。实际 StarRocks 由 endpointScenarios.js 与 endpointBrowser.js 对账。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {test} from 'node:test'
import assert from 'node:assert/strict'
import {identity} from '../src/store/identity.js'
import {directory,endpointRows,onlineRows,directoryKey,endpointAssets} from '../src/store/endpointIndex.js'
import {invokeEndpoint,endpointPath,endpointCurl,endpointResult,debugEndpoint} from '../src/api/endpoints.js'

globalThis.location={origin:'http://127.0.0.1:8089'}
const raw='{"traceId":"abc","code":0,"msg":"成功","data":[{"money":9007199254740993.17,"name":"[ { } ] , : \\"门票\\"","delta":-1.00}]}'
Object.assign(identity,{mode:'local',environment:'dev',user:{id:'author',name:'开发者',revision:1,scope:'dev'}})

test('普通接口 · 原文格式化不改金额、转义符和字符串中的括号',()=>{
 const {data,json}=endpointResult(raw)
 assert.equal(data[0].money,'9007199254740993.17')
 assert.equal(data[0].delta,'-1.00')
 assert.match(json,/9007199254740993\.17/)
 assert.match(json,/-1\.00/)
 assert.equal(JSON.parse(json).data[0].name,'[ { } ] , : "门票"')
 assert.throws(()=>endpointResult('{}'),/响应格式/)
})

test('普通接口 · 自定义前缀和 cURL 示例不泄露密钥',()=>{
 const path='/svc/v2/store-name/orders'
 assert.equal(endpointPath(path,'/svc'),'/v2/store-name/orders')
 for(const invalid of ['//bad/v2/x','/svc/v2/../login','/svc/v2','/svc/pdd/serve','/svc/v2/a?x']){
  assert.throws(()=>endpointPath(invalid,'/svc'))
 }
 const post=endpointCurl({path,method:'POST',key:'never-print',body:`{"name":"O'Brien"}`})
 assert.match(post,/\$PDA_API_KEY/)
 assert.ok(!post.includes('never-print')&&post.includes("O'\\''Brien"))
 const get=endpointCurl({path,method:'GET',query:{page:1,draft:false,site:'a b',skip:''}})
 assert.match(get,/orders\?page=1&draft=false&site=a\+b'/)
})

test('普通接口 · 正式调用独立鉴权，试运行保持会话，返回不同环境时拒绝显示',async t=>{
 const calls=[]
 let stage='dev'
 t.mock.method(globalThis,'fetch',async(url,opts)=>{
  if(url==='/runtime-config.json')return Response.json({api:'/svc'})
  calls.push([url,opts])
  const headers={'X-PDA-Environment':stage,'Content-Type':'application/json'}
  if(opts.headers.xpftkey==='bad'){
   return Response.json({code:4011,traceId:'rejected',data:[]},{headers:{...headers,'X-PDA-Revision':'2'},status:401})
  }
  return new Response(raw,{headers})
 })
 const payload={path:'/v1/ticket',method:'POST',body:'{"apiId":"id","amount":9007199254740993.17}',key:'test-only'}
 assert.equal(await invokeEndpoint(payload),raw)
 const [url,options]=calls[0]
 assert.equal(url,'/svc/v1/ticket')
 assert.equal(options.body,payload.body)
 assert.equal(options.credentials,'omit')
 assert.equal(options.redirect,'error')
 assert.equal(options.headers['X-PDA-Account'],undefined)
 assert.equal(options.headers['X-PDA-Environment'],'dev')
 assert.equal(options.headers.xpftkey,'test-only')
 assert.equal(endpointResult(await invokeEndpoint({...payload,key:'bad'})).code,4011)
 assert.throws(()=>invokeEndpoint({...payload,path:'//outside.invalid'}))
 await debugEndpoint({endpoint:{apiId:'id',revision:2},published:false},payload.body)
 const [debugURL,opts]=calls.at(-1)
 assert.equal(debugURL,'/svc/pdd/endpoints/debug')
 assert.equal(opts.headers['X-PDA-Account'],'author')
 assert.equal(opts.headers.xpftkey,undefined)
 assert.ok(opts.body.includes(payload.body))
 const query={apiId:'id',page:'',pageSize:'',site:'',min:'0',include:'false'}
 await debugEndpoint({endpoint:{apiId:'id',revision:2},published:true},query)
 const preview=JSON.parse(calls.at(-1)[1].body).args
 await invokeEndpoint({...payload,method:'GET',query})
 assert.deepEqual(preview,{apiId:'id',min:'0',include:'false'})
 assert.deepEqual(Object.fromEntries(new URL(calls.at(-1)[0],location.origin).searchParams),preview)
 stage='pre'
 await assert.rejects(invokeEndpoint(payload),/环境不一致/)
})

test('普通接口 · API ID 区分同名接口，保存新草稿不替换线上文档',()=>{
 const spec={name:'景区购票',method:'GET',path:'/v1/ticket',source:{kind:'model',models:['ticket']},fields:[{name:'poi'}]}
 const item={apiId:'ticket1',version:1,owner:'author',online:true,subscribed:true,published:spec,draft:{...spec,path:'/v2/ticket'}}
 Object.assign(directory,{engine:'StarRocks',loaded:true,items:[item,{...item,apiId:'ticket2'}],prefix:'/svc'})
 const [one,two]=endpointRows.value
 assert.notEqual(directoryKey(one),directoryKey(two))
 assert.equal(one.values[1],'/svc/v2/ticket')
 assert.equal(onlineRows.value[0].values[1],'/svc/v1/ticket')
 assert.equal(endpointAssets()[0].id,'ticket1')
 directory.error='读取失败'
 assert.deepEqual(endpointAssets(),[])
})
