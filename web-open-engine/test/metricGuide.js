/**
 * [INPUT]: 关系画布手册中的请求、响应、独立验算 SQL 和隔离浏览器实例。
 * [OUTPUT]: 从手册保存层级并调用服务。逐行比对实时查询、批次查询、POST 和 GET。返回测试任务、接口名和首批次。
 * [POS]: 由 metricScenarios.js 调用。只读取手册中的数据块，不执行 Shell 命令。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import {DatabaseSync} from 'node:sqlite'

const read=path=>readFileSync(new URL('../../'+path,import.meta.url),'utf8').replaceAll('\r','')
const guide=read('docs/本体关系画布与层级查询.md')

function documentedSQL(){
  const db=new DatabaseSync(':memory:')
  try{
    db.exec(read('shared/samples/geography.sql'))
    db.exec('PRAGMA query_only = ON')
    const sql=guide.match(/\x60{3}sql\n([\s\S]*?)\n\x60{3}/)?.[1]
    assert.ok(sql,'手册缺少独立验算 SQL')
    return db.prepare(sql).all()
  }finally{db.close()}
}

function examples(){
  const blocks=[...guide.matchAll(/\x60{3}json\n([\s\S]*?)\n\x60{3}/g)].map(m=>JSON.parse(m[1]))
  function select(label,test){
    const matches=blocks.filter(test)
    assert.equal(matches.length,1,'手册应包含一项'+label)
    return matches[0]
  }
  const query=select('贵州各市查询',b=>b.query&&!b.apiId&&b.path?.province==='贵州')
  const publication=select('实时发布',b=>b.apiId==='region_net'&&b.mode==='realtime')
  const invoke=level=>select('实时调用 '+level,b=>b.apiId===publication.apiId&&b.level===level)
  const getParams=new URLSearchParams()
  for(const [,k,v] of guide.matchAll(/--data-urlencode "([^="]+)=([^"]+)"/g))getParams.append(k,v)
  return {
    hierarchy:select('保存层级',b=>b.definition?.code==='geo'),query,publication,
    batch:select('批次发布',b=>b.apiId==='region_batch'&&b.mode==='materialized'),
    expected:select('贵州各市响应',b=>b.hierarchy?.level==='city'&&b.data),
    invoke,getParams
  }
}

export async function verifyGuide({post,subscribe,get}){
  const {hierarchy,query,publication,batch,expected,invoke,getParams}=examples()
  const rows=documentedSQL()
  assert.equal(rows.length,9)
  await post('pdt/metrics/hierarchies',hierarchy)
  const verifyCities=actual=>{
    for(const [key,value] of Object.entries(expected))assert.deepEqual(actual[key],value,key)
  }
  verifyCities(await post('pdq/metrics/query',query))
  await post('pdd/metrics/publish',publication)
  await post('pdt/metrics/jobs',{code:batch.job.code,name:'分区批次',mode:'precomputed',query:query.query})
  await post('pdt/metrics/jobs/refresh',{jobId:batch.job.code,revision:batch.job.revision})
  await post('pdd/metrics/publish',batch)
  const xpftkey=(await post('pdd/metrics/key',{action:'rotate'})).key
  for(const {apiId} of [publication,batch])await subscribe(apiId)
  const live=body=>post('pdd/invoke',body,{xpftkey})
  const fixed=params=>get('?'+new URLSearchParams(params),xpftkey)
  verifyCities(await live(invoke('city')))
  const scenic=await fixed(getParams)
  assert.equal(scenic.total,2)
  assert.ok(scenic.batch)
  assert.deepEqual((await live(invoke('scenic'))).data,scenic.data)
  assert.equal((await live(invoke('province'))).total,2)

  for(const [level,count] of [['province',2],['city',3],['scenic',4]]){
    const truth=rows.filter(r=>r.lvl===level).map(({lvl,...r})=>
      Object.fromEntries(Object.entries(r).filter(([,v])=>v!==null)))
    assert.equal(truth.length,count)
    const pdq=await post('pdq/metrics/query',{query:query.query,level})
    const reads={
      pdq,
      pdqBatch:await post('pdq/metrics/batch',{...batch.job,level,batch:scenic.batch}),
      pddLive:await live({apiId:publication.apiId,level}),
      pddBatch:await fixed({apiId:batch.apiId,level,batch:scenic.batch})
    }
    for(const [label,res] of Object.entries(reads)){
      const name=label+' '+level
      assert.equal(res.code,0,name)
      assert.deepEqual(res.data,truth,name)
      assert.deepEqual(res.hierarchy,pdq.hierarchy,name)
      assert.deepEqual(res.units,pdq.units,name)
      if(label.endsWith('Batch'))assert.equal(res.batch,scenic.batch,name)
    }
  }
  return {job:batch.job,name:batch.name,batch:scenic.batch}
}
