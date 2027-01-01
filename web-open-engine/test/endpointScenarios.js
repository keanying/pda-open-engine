/**
 * [INPUT]: 8089 联调主程序、本机专用账号和 StarRocks 景区与成交样本。
 * [OUTPUT]: 从零登记普通接口，比较会话调试、无会话调用与独立查询。核对权限、精度、日月粒度和生命周期。
 * [POS]: 只清理本次创建的接口。调用方不使用开发会话，不替换已有开发者密钥。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import {randomBytes} from 'node:crypto'
import {session,definitions,sql} from './starrocksClient.js'

const api=await session()
const prefix='it_'+randomBytes(6).toString('hex')
const items=new Set()
const post=(action,body,opts)=>api.post('pdd/endpoints/'+action,body,opts)
const select=async id=>(await api.endpoints()).items.find(item=>item.apiId===id)
const fields=(...names)=>names.map(name=>({name}))
const spec=(suffix,method,source,...names)=>({
 id:prefix+'_'+suffix,name:'联调核对 · '+suffix,path:'/v1/test/'+prefix+'/'+suffix,
 method,source,paging:true,params:[],fields:fields(...names)
})
const subscribe=(s,version=1,remove=false)=>post('subscription',{apiId:s.id,version,remove})
const debug=(s,args={},revision=1,opts)=>post('debug',{apiId:s.id,revision,args:{apiId:s.id,...args}},opts)
const call=(s,params={},options)=>api.call(s.method,s.path,{apiId:s.id,...params},options)
function expect(out,code){
 assert.ok(out.traceId&&out.schemaVersion==='1.0.0')
 assert.equal(out.code,code,out.msg+' · '+out.traceId)
 assert.ok(Array.isArray(out.data))
 if(code!==0)assert.deepEqual(out.data,[])
 return out
}
async function create(s){
 const {fields:available}=await post('inspect',s)
 for(const field of s.fields)assert.ok(available.some(f=>f.name===field.name))
 const saved=await post('save',{revision:0,spec:s})
 items.add(s.id)
 assert.equal(saved.revision,1)
 assert.equal((await select(s.id)).online,false)
 expect(await call(s),4041)
}
async function release(s,args,expected){
 const result=expect(await debug(s,args),0)
 assert.deepEqual(result.data,expected)
 const live=await post('publish',{apiId:s.id,revision:1})
 assert.ok(live.online&&live.version===1)
 expect(await call(s,args),4031)
 await subscribe(s)
 assert.equal((await select(s.id)).subscribed,true)
 const actual=expect(await call(s,args),0)
 assert.deepEqual(actual.data,expected)
 assert.equal(actual.total,result.total)
 assert.notEqual(actual.traceId,result.traceId)
 return actual
}
async function totals(){
 const query='SELECT poi, SUM(cents) AS sales FROM ticket WHERE cents >= :min GROUP BY poi ORDER BY sales DESC'
 const s=spec('sales','GET',{kind:'sql',sql:query},'poi','sales')
 s.params=[{name:'min',type:'number',nullable:true}]
 const rows=sql('SELECT poi, SUM(cents) AS sales FROM ticket WHERE cents>=1 GROUP BY poi ORDER BY sales DESC;')
   .split(/\r?\n/).map(line=>{const [poi,total]=line.split('\t');return {poi,sales:Number(total)}})
 await create(s)
 const actual=await release(s,{min:1},rows)
 assert.equal(actual.total,5)
 const paged=expect(await call(s,{page:2,pageSize:2}),0)
 assert.deepEqual(paged.data,rows.slice(2,4))
 assert.equal(expect(await call(s,{page:4,pageSize:2}),3001).total,5)
 expect(await call(s,{min:'bad'}),4002)
 expect(await call(s,{min:99999}),3001)
 expect(await call({...s,path:s.path+'-wrong'}),4041)
 expect(await call({...s,method:'POST'}),4005)
 expect(await api.call('GET',s.path,{}),4001)
 const unauthorized=await api.app('GET',s.path.slice(1)+'?apiId='+s.id,undefined,{status:401})
 expect(JSON.parse(unauthorized),4011)
 console.log('GET 独立 SQL 对账通过',rows,'traceId',actual.traceId)
 const limited=await api.scoped()
 const {key}=await limited.post('pdd/metrics/key',{action:'create'})
 const scoped=()=>call(s,{}, {headers:{xpftkey:key}})
 try{
   expect(await scoped(),4031)
   await limited.post('pdd/endpoints/subscription',{apiId:s.id,version:1})
   assert.deepEqual(expect(await scoped(),0).data,rows.filter(r=>['001','002'].includes(r.poi)))
   await limited.post('pdd/endpoints/debug',{apiId:s.id,revision:2,args:{apiId:s.id}},{status:403})
   await limited.post('pdd/endpoints/subscription',{apiId:s.id,version:1,remove:true})
   expect(await scoped(),4031)
 }finally{
   await limited.post('pdd/metrics/key',{action:'revoke'})
 }
 const next={...s,source:{kind:'sql',sql:query.replace('SUM(cents)','COUNT(*)')}}
 await post('save',{revision:2,spec:next})
 await post('save',{revision:2,spec:next},{status:409})
 assert.deepEqual(expect(await call(s),0).data,rows)
 assert.deepEqual(expect(await debug(next,{},3),0).data[0],{poi:'004',sales:2})
 await post('publish',{apiId:s.id,revision:3})
 expect(await call(s),4031)
 await subscribe(s,2)
 assert.equal(expect(await call(s),0).version,2)
 await subscribe(s,2,true)
 expect(await call(s),4031)
 console.log('按调用人过滤两条售票点，编辑不影响旧版，重新发布与取消订阅均已复核。')
}
async function complex(){
 const s=spec('joins','POST',{kind:'model',models:['ticket'],joins:[
   {model:'codes',conditions:[{left:'poi',right:'poi'}]}
 ]},'scenic','buyer','cents')
 s.params=[{name:'pairs',type:'array',itemType:'object',children:[
   {name:'site',field:'poi',type:'string'},{name:'user',field:'buyer',type:'string'}
 ]}]
 const pairs=[{site:'001',user:'U1'},{site:'004',user:'U3'}]
 await create(s)
 const live=await release(s,{pairs},[{scenic:'A',buyer:'U1',cents:10000},{scenic:'C',buyer:'U3',cents:5000}])
 expect(await call(s,{pairs:[]}),4001)
 const wrong=expect(await call(s,{pairs:[pairs[0],{site:4,user:'U3'}]}),4002)
 assert.match(wrong.msg,/pairs\[1\].site/)
 console.log('POST 关联模型按对象成组过滤，返回',live.data,'traceId',live.traceId)
}
async function decimal(){
 const s=spec('decimal','POST',{kind:'sql',sql:`SELECT city, SUM(amount) AS turnover
 FROM day_trade WHERE city IN (:items[].city) AND sold_on >= :range.start GROUP BY city ORDER BY turnover DESC`},'city','turnover')
 s.params=[{name:'items',type:'array',itemType:'object',children:[{name:'city',type:'string'}]},
 {name:'range',type:'object',children:[{name:'start',type:'string'}]}]
 const input={items:[{city:'昆明'},{city:'贵阳'}],range:{start:'2026-12-01'}}
 await create(s)
 const result=await release(s,input,[{city:'昆明',turnover:Number('9007199254740993.17')},{city:'贵阳',turnover:150}])
 const raw=await call(s,input,{raw:true})
 const amount=sql("SELECT SUM(amount) FROM day_trade WHERE city='昆明' AND sold_on>='2026-12-01';")
 assert.equal(amount,'9007199254740993.17')
 for(const body of [raw,await debug(s,input,2,{raw:true})]){
  assert.ok(body.includes('"turnover":'+amount),'金额必须按原值返回')
 }
 console.log('POST 金额原文与 SQL 一致',amount,'traceId',result.traceId)
}
async function tags(){
 const s=spec('net','GET',{kind:'tag',tags:['net','buyers'],dimensions:['scenic'],concepts:{scenic:1}},'scenic','net','buyers')
 s.params=[{name:'site',type:'string',field:'scenic'}]
 await create(s)
 const actual=await release(s,{site:'A'},[{scenic:'A',net:13000,buyers:2}])
 assert.deepEqual(expect(await call(s,{site:'C'}),0).data,[{scenic:'C',net:7500,buyers:2}])
 console.log('PDT 组合标签按景区计算',actual.data,'traceId',actual.traceId)
}

async function monthly(){
 const {concepts}=await api.catalog()
 const versions=Object.fromEntries(concepts.filter(c=>['city','biz_date'].includes(c.code)).map(c=>[c.code,c.revision]))
 const source={kind:'tag',tags:['trade','budget','balance'],dimensions:['biz_date','city'],concepts:versions,periods:{biz_date:'month'}}
 const s=spec('monthly','POST',source,'biz_date','city','trade','budget','balance')
 s.params=[{name:'pairs',type:'array',itemType:'object',children:[
   {name:'month',field:'biz_date',type:'string'},{name:'city',field:'city',type:'string'}
 ]},{name:'skip',field:'city',type:'array',itemType:'string',op:'!=',nullable:true}]
 const pairs=[{month:'2026-11',city:'贵阳'},{month:'2026-12',city:'安顺'}]
 const rows=[
  {biz_date:'2026-11',city:'贵阳',trade:200.01,budget:220,balance:-19.99},
  {biz_date:'2026-12',city:'安顺',trade:0.01,budget:2.01,balance:-2}
 ]
 await create(s)
 const actual=await release(s,{pairs},rows)
 assert.deepEqual(expect(await call(s,{pairs,skip:['安顺']}),0).data,rows.slice(0,1))
 expect(await call(s,{pairs:[{month:'2026-11-30',city:'贵阳'}]}),4002)
 await post('inspect',{...s,source:{...source,periods:{biz_date:'day'}}},{status:422})
 console.log('日成交与月计划按月对齐，月份和城市保留成对筛选',actual.data,'traceId',actual.traceId)
}

async function groupedSQL(){
 const s=spec('cte','POST',{kind:'sql',sql:`WITH sold AS (SELECT poi, SUM(cents) AS sales FROM ticket WHERE cents >= :min GROUP BY poi)
 SELECT c.scenic, SUM(s.sales) AS cents FROM sold s JOIN codes c ON s.poi=c.poi
 GROUP BY c.scenic HAVING SUM(s.sales) > 4000 ORDER BY cents DESC`},'scenic','cents')
 s.params=[{name:'min',type:'number',nullable:true}]
 await create(s)
 const actual=await release(s,{},[{scenic:'A',cents:15000},{scenic:'C',cents:8000},{scenic:'B',cents:7000}])
 assert.deepEqual(expect(await call(s,{min:7500}),0).data,[{scenic:'A',cents:10000}])
 console.log('WITH、聚合后筛选和关联查询通过','traceId',actual.traceId)
}

try{
 assert.equal((await api.endpoints()).engine,'StarRocks','须使用专用 StarRocks 联调程序')
 await definitions(api)
 await totals()
 await complex()
 await decimal()
 await tags()
 await monthly()
 await groupedSQL()
}finally{
 try{
  for(const id of items){
   const item=await select(id)
   if(!item)continue
   if(item.subscribed)await subscribe({id},item.version,true)
   if(item.online){
    await post('disable',{apiId:id,revision:item.revision})
    expect(await call(item.published),4041)
   }
   await post('delete',{apiId:id,revision:(await select(id)).revision})
   assert.ok(!await select(id))
  }
 }finally{await api.close()}
}
console.log('普通 API 联调通过。已下线并移除本轮临时接口。')
