/**
 * [INPUT]: 专用 StarRocks 样本、PDT 固定模型和标签、PDG 整分钟调度及应用凭据。
 * [OUTPUT]: 验证采集冲突、日月对齐、公式、自动计算、版本订阅、固定批次分页及金额原文。
 * [POS]: 独立聚合源表作为真值。专用分析师临时获取单项授权。脚本仅新增缺少的联调记录，不改写既有版本和密钥。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import {verifyReader} from './pdtReader.js'
import {session,definitions,scheduled} from './starrocksClient.js'
import {model,daily,gap,job,apiId,precision,sample,getModel,checkModel,checkTag,truth} from './pdtFixture.js'

const api=await session()
const post=api.post
const find=async(key,code)=>(await api.catalog())[key].find(x=>x.code===code)

async function collect(){
  const path='pdt/metrics/models'
  const source=await getModel(api)
  const data={...model,stamp:source.stamp,revision:source.revision}
  assert.equal(source.editable,true)
  await post(path,{...data,stamp:'outdated'},{status:409})
  await post(path,{...data,business:' '},{status:422})
  if(!source.revision)await post(path,data)
  checkModel(await getModel(api))
  await post(path,{...data,revision:0},{status:409})
  await post(path,{...data,revision:1},{status:422})
  const preview=await post(path+'/preview',{code:model.code})
  assert.deepEqual(preview.columns,['sold_on','city','amount'])
  assert.equal(preview.rows.length,6)
  assert.ok(preview.rows.some(r=>r.includes(sample)))
  await post(path+'/preview',{code:'src_opr_pdt_result_f'},{status:403})
  console.log('真实字段、独立版本、冲突、物理表预览和内部表隔离通过')
}

async function register(definition,versions={}){
  const input={definition,versions,revision:0}
  const old=await find('metrics',definition.code)
  if(!old)await post('pdt/metrics',input)
  checkTag(await find('metrics',definition.code),definition)
  await post('pdt/metrics',input,{status:409})
}

async function labels(){
  const trial=definition=>({definition,group:['city','sold_on']})
  const preview=(definition,options)=>post('pdt/metrics/preview',trial(definition),options)
  const data=await preview(daily,precision)
  assert.equal(data.total,6)
  assert.ok(data.data.some(r=>r[daily.code]===sample))
  await preview({...daily,modelRevision:2},{status:409})
  await preview({...daily,schema:{amount:'DOUBLE'}},{status:409})
  await preview({...daily,field:'city'},{status:422})
  await register(daily)
  await register(gap,{[daily.code]:1,budget:1})
  const book=await api.catalog()
  assert.equal(book.names[daily.code],daily.name)
  assert.equal(book.names[gap.code],gap.name)
  const q={
    metrics:[daily.code,'budget',gap.code],group:['city','biz_date'],
    concepts:Object.fromEntries(['city','biz_date'].map(k=>[k,book.concepts.find(c=>c.code===k).revision])),
    periods:{biz_date:'month'}
  }
  const bad=await post('pdq/metrics/query',{query:{...q,periods:{biz_date:'day'}}},{status:422})
  assert.match(bad,/按月/)
  await post('pdq/metrics/query',{query:{...q,versions:{[daily.code]:2,budget:1,[gap.code]:1}}},{status:409})
  console.log('日级标签与差额公式通过，拒绝过期模型、伪造类型、文本求和和不兼容日粒度')
  return q
}

function unpack(result){
  assert.equal(result.code,0)
  return result.data.map(r=>[r.city,r.biz_date,r[daily.code],r.budget,r[gap.code]])
}

async function waitForCalculation(query){
  const plan={code:job.code,name:'城市成交差额 · 每分钟',interval:1,mode:'scheduled',query}
  let saved=await find('jobs',job.code)
  if(!saved){
    await post('pdt/metrics/jobs',{...plan,revision:0})
    saved=await find('jobs',job.code)
  }
  assert.equal(saved.owner,'alice')
  assert.equal(saved.revision,1)
  for(const k of Object.keys(query))assert.deepEqual(saved.query[k],query[k])
  const previous=saved.refresh?.claim||0
  const state=await scheduled(api,previous,'ready',job)
  assert.notEqual(state.batch,saved.refresh?.batch)
  return state.batch
}

async function publish(batch,expected){
  const input={apiId,name:'城市成交差额月报',mode:'materialized',method:'POST',job,revision:0}
  let service=await find('services',apiId)
  if(!service){
    await post('pdd/metrics/publish',input)
    service=await find('services',apiId)
  }
  assert.equal(service.owner,'alice')
  assert.ok(!service.disabled&&!service.stale)
  assert.deepEqual(service.job,job)
  assert.equal(service.revision,1)
  const subscribe=(account,revision,status=200)=>api.admin('POST','pdd/metrics/subscription',{apiId,revision,account},{status})
  await subscribe('alice',2,409)
  if(!service.subscribed){
    assert.equal((await api.invoke('POST',{apiId})).code,4031)
    await subscribe('alice',service.revision)
  }
  const scoped=await api.scoped()
  await subscribe(scoped.id,1,403)
  const paged=[]
  for(let page=1;page<=3;page++){
    const payload={apiId,batch,page,pageSize:2}
    const raw=await api.invoke('POST',payload,{raw:true})
    // JSON.parse 的 source 保留小数原文，包含超过安全整数范围的金额。
    const value=JSON.parse(raw,(key,v,ctx)=>[daily.code,'budget',gap.code].includes(key)&&typeof v==='number'?ctx.source:v)
    assert.equal(value.batch,batch)
    assert.equal(value.total,5)
    assert.deepEqual(value.units,{[daily.code]:'元',budget:'元',[gap.code]:'元'})
    paged.push(...unpack(value))
  }
  assert.deepEqual(paged,expected)
  assert.equal((await api.invoke('GET',{apiId})).code,4005)
  assert.equal((await api.invoke('POST',{apiId,page:2})).code,4002)
  assert.equal((await api.invoke('POST',{apiId,batch:'0'.repeat(64)})).code,4091)
  console.log('订阅越权与版本校验通过，PDD 正式调用三页结果与 PDQ、独立 SQL 一致',apiId,batch.slice(0,12))
}

try{
  await definitions(api)
  await collect()
  const query=await labels()
  await verifyReader(api)
  const expected=truth()
  assert.deepEqual(unpack(await post('pdq/metrics/query',{query},precision)),expected)
  const batch=await waitForCalculation(query)
  const actual=await post('pdq/metrics/batch',{...job,batch},precision)
  assert.equal(actual.batch,batch)
  assert.deepEqual(unpack(actual),expected)
  await publish(batch,expected)
}finally{await api.close()}
