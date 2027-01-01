/**
 * [INPUT]: 本机 8089 独立环境、StarRocks 七张表、开发与受限账号、PDQ 模型生成器。
 * [OUTPUT]: 用独立 SQL 核对查询、快照分页、模型选列、授权与精度。逐行比对普通 API 和跨粒度指标调用。
 * [POS]: 仅为本轮创建临时普通 API。沿用专用实例的指标、账号和密钥，最后清理临时接口。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import {randomBytes} from 'node:crypto'
import {setTimeout as pause} from 'node:timers/promises'
import {session,sql,prepare,closingQuery} from './starrocksClient.js'
import {chooseModel,modelQuery} from '../src/modules/pdq/modelQuery.js'

const api=await session()
const prefix='pdq_it_'+randomBytes(5).toString('hex')
const created=new Set()
const endpoint=(action,input)=>api.post('pdd/endpoints/'+action,input)
const options=async client=>{
 const opts=await client.get('pdq/queries/options')
 assert.equal(opts.mode,'starrocks','请启用专用环境的 StarRocks 执行端')
 assert.equal(opts.engine,'StarRocks')
 return opts.models
}
const joinSQL=`SELECT c.scenic AS scenic, SUM(t.cents) AS revenue_cents, COUNT(DISTINCT t.buyer) AS buyers
FROM ticket t JOIN codes c ON t.poi=c.poi
GROUP BY c.scenic ORDER BY revenue_cents DESC`

async function run(client,sql,parameters,denied=false){
 const job=await client.post('pdq/queries',{mode:'starrocks',sql,parameters},{status:202})
 const url='pdq/queries/'+job.id
 for(let n=0;n<240;n++){
  const state=await client.get(url)
  assert.equal(state.mode,'starrocks')
  if(state.status==='running'){await pause(80);continue}
  if(denied){
   assert.equal(state.status,'failed')
   assert.match(state.error,denied)
   await client.get(url+'/rows',{status:409})
   return
  }
  assert.equal(state.status,'success',state.error)
  const result=await client.get(url+'/rows')
  assert.equal(result.total,state.total)
  assert.equal(result.truncated,false)
  return {...result,url}
 }
 throw Error('StarRocks 查询超时')
}

async function verifySQL(scoped){
 const actual=await run(api,joinSQL)
 const oracle=sql('SELECT scenic,SUM(cents),COUNT(DISTINCT buyer) FROM codes JOIN ticket ON ticket.poi=codes.poi GROUP BY scenic ORDER BY 2 DESC;')
 assert.deepEqual(actual.rows,oracle.split('\n').map(line=>line.split('\t')))
 assert.deepEqual(actual.rows,[['A','15000','2'],['C','8000','2'],['B','7000','1'],['D','4000','1']])
 const read=offset=>api.get(actual.url+'/rows?offset='+offset+'&limit=2')
 assert.deepEqual([...(await read(0)).rows,...(await read(2)).rows],actual.rows)
 assert.deepEqual((await read(4)).rows,[])
 await api.get(actual.url+'/rows?offset=5',{status:400})
 await scoped.get(actual.url+'/rows',{status:404})
 await scoped.post(actual.url+'/cancel',{},{status:404})
 await api.post('pdq/queries',{sql:'SELECT 1',mode:'local'},{status:409})
 await api.post('pdq/queries',{sql:'SELECT 1'},{status:409})
 await api.post(actual.url+'/exports',{},{status:403})
 const small=await run(scoped,joinSQL)
 assert.deepEqual(small.rows,[actual.rows[0]])
 for(const stmt of ['SELECT * FROM day_trade','SELECT missing FROM ticket']){
  await run(scoped,stmt,undefined,/未授权/)
 }
 await run(scoped,'SELECT 1; SELECT 2',undefined,/一条 SQL/)
 await run(scoped,'DELETE FROM ticket WHERE 1=0',undefined,/只允许 SELECT|禁止写入/)
 const bound=await run(api,"SELECT poi,cents FROM ticket WHERE poi=${poi}",[{name:'poi',type:'string',value:'001'}])
 assert.deepEqual(bound.rows,[['001','10000']])
 assert.deepEqual((await run(api,'SELECT 1, NULL AS missing')).rows,[['1',null]])
 const empty=await run(api,'SELECT poi FROM ticket WHERE cents>99999')
 assert.deepEqual(empty.columns,['poi'])
 assert.deepEqual(empty.rows,[])
 console.log('SQL 关联与独立 SQL 一致，快照翻页、旧模式拒绝、参数、空值、导出和跨会话隔离通过')
 await asEndpoint('joined',actual,{kind:'sql',sql:joinSQL},'POST')
 const rankedSQL='WITH tickets AS (SELECT poi,cents FROM ticket) SELECT poi,cents FROM tickets ORDER BY cents DESC LIMIT 3'
 const ranked=await run(api,rankedSQL)
 assert.deepEqual(ranked.rows,[['001','10000'],['003','7000'],['002','5000']])
 await asEndpoint('ranked',ranked,{kind:'sql',sql:rankedSQL},'GET')
}

async function asEndpoint(name,query,source,method){
 const id=prefix+'_'+name
 const spec={id,name:'PDQ 对账 · '+name,path:'/v1/pdq/'+id,method,source,params:[],fields:query.columns.map(name=>({name})),paging:true}
 const saved=await endpoint('save',{spec,revision:0})
 created.add(id)
 const args={apiId:id}
 const compare=raw=>{
  // 转成数字前读取原始十进制文本，防止浏览器舍入后两个错误结果碰巧相等。
  const out=JSON.parse(raw,(k,v,ctx)=>typeof v==='number'?ctx.source:v)
  assert.equal(out.code,'0',out.msg)
  assert.equal(out.total,String(query.total))
  assert.deepEqual(out.data.map(row=>query.columns.map(key=>row[key])),query.rows)
  assert.deepEqual(Object.keys(out.data[0]).sort(),[...query.columns].sort())
  return out.traceId
 }
 const debug=compare(await api.post('pdd/endpoints/debug',{apiId:id,revision:saved.revision,args},{raw:true}))
 const online=await endpoint('publish',{apiId:id,revision:saved.revision})
 assert.equal((await api.call(method,spec.path,args)).code,4031)
 await endpoint('subscription',{apiId:id,version:online.version})
 const trace=compare(await api.call(method,spec.path,args,{raw:true}))
 assert.ok(trace&&trace!==debug)
 console.log(name,method,query.total+' 行，PDQ、草稿调试、发布订阅与独立 HTTP 实调一致',trace)
}

async function verifyModel(models){
 const draft=chooseModel('ticket',models)
 draft.selected=['poi','cents']
 const initial=modelQuery(models,draft)
 assert.equal(initial.model,'ticket')
 const projection=await run(api,initial.sql)
 assert.equal(projection.rows.length,6)
 await asEndpoint('ticket',projection,{kind:'model',models:[initial.model]},'GET')
 const one=await run(api,modelQuery(models,{...draft,selected:['cents']}).sql)
 assert.deepEqual(one.rows.map(row=>row[0]),['3000','4000','5000','5000','7000','10000'])
 await asEndpoint('cents',one,{kind:'model',models:['ticket']},'GET')
 draft.filters=[{field:'cents',op:'>=',type:'number',value:'5000'}]
 draft.order='cents'
 draft.desc=true
 const filtered=modelQuery(models,draft)
 const q=await run(api,filtered.sql)
 assert.deepEqual(q.rows,[['001','10000'],['003','7000'],['002','5000'],['004','5000']])
 await asEndpoint('filter',q,{kind:'sql',sql:filtered.sql},'POST')
 const decimal=modelQuery(models,chooseModel('day_trade',models))
 const precise=await run(api,decimal.sql)
 assert.ok(precise.rows.some(row=>row.includes('9007199254740993.17')))
 await asEndpoint('decimal',precise,{kind:'model',models:[decimal.model]},'GET')
}

async function verifyTags(months){
 const query=closingQuery(months)
 const expected=[{province:'贵州',biz_date:'2026-11',trade:242.2,budget:260,balance:-17.8}]
 for(const nav of [{},{level:'city',path:{province:'贵州'}}]){
  const live=await api.post('pdq/metrics/query',{query,...nav})
  const actual=await api.invoke('POST',{apiId:'monthly_sales',params:query.where,...nav})
  assert.equal(actual.code,0)
  assert.deepEqual(actual.data,live.data)
  if(!nav.level)assert.deepEqual(live.data,expected)
  else assert.deepEqual(live.data.map(x=>[x.city,x.trade,x.budget,x.balance]),[['安顺',42.19,40,2.19],['贵阳',200.01,220,-19.99]])
 }
 await api.post('pdq/metrics/query',{query:{...query,periods:{biz_date:'day'}}},{status:422})
 console.log('每日成交与月度计划按月对齐，省市下钻、差额、非法日粒度与接口结果通过')
}

try{
 const models=await options(api)
 assert.deepEqual(models,(await api.endpoints()).models)
 assert.equal(Object.keys(models).length,7)
 const scoped=await api.scoped()
 const limited=await options(scoped)
 assert.deepEqual(Object.keys(limited).sort(),['codes','region','returned','ticket'])
 assert.deepEqual(Object.keys(limited.ticket).sort(),['fields','name'])
 assert.equal((await scoped.get('pdd/endpoints')).editable,false)
 await scoped.post('pdd/endpoints/save',{revision:0,spec:{id:prefix+'_denied',name:'受限对账',path:'/v1/pdq/'+prefix+'_denied',method:'POST',source:{kind:'sql',sql:joinSQL},fields:[{name:'scenic'}]}},{status:403})
 await scoped.post('pdd/metrics/publish',{},{status:403})
 await verifySQL(scoped)
 await verifyModel(models)
 await verifyTags(await prepare(api))
}finally{
 try{
  for(const item of (await api.endpoints()).items){
   const {apiId,owner,revision,version,online,subscribed}=item
   if(!created.has(apiId)||owner!=='alice')continue
   if(subscribed)await endpoint('subscription',{apiId,version,remove:true})
   const offline=online?await endpoint('disable',{apiId,revision}):item
   await endpoint('delete',{apiId,revision:offline.revision})
  }
  assert.ok(!(await api.endpoints()).items.some(item=>created.has(item.apiId)))
 }finally{await api.close()}
}
