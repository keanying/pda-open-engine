/**
 * [INPUT]: 独立联调容器、StarRocks 对账 SQL、平台会话与专用应用凭据。
 * [OUTPUT]: 校验跨粒度组合、上卷下钻、行权限、真实定时换批、失败回退、分片与无会话 GET/POST。
 * [POS]: 仅在本机专用项目执行。异常日期使用空闲主键。变更已知样本先核对原值，测试结束恢复并等下一轮调度。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import {execFileSync} from 'node:child_process'
import {readFileSync} from 'node:fs'
import {join,resolve} from 'node:path'
import {setTimeout as wait} from 'node:timers/promises'
import {session,prepare,geography,targets,job,monthlyJob,closingJob,closingQuery,work} from './starrocksClient.js'

const kit=resolve(import.meta.dirname,'../../backend/test/starrocks')
function sql(text){
  const cmd=['compose','--project-name','pda-starrocks-local','--env-file',join(work,'docker.env'),'-f',join(kit,'compose.yaml'),
    'exec','-T','starrocks','mysql','-h127.0.0.1','-P9030','-uroot','-N','-B','--default-character-set=utf8mb4','pda_sr_analytics']
  return execFileSync('docker',cmd,{input:text+'\n',encoding:'utf8',windowsHide:true,timeout:30000}).trim()
}
const live=(api,input)=>api.post('pdq/metrics/query',{query:geography,...input})
const fixed=(api,input)=>api.post('pdq/metrics/batch',{...job,...input})
const region=(api,input)=>api.invoke('GET',{apiId:'region_batch',...input})
const postLive=(api,input)=>api.invoke('POST',{apiId:'region_net',...input})

async function scheduled(api,previous=0,expected='ready',target=job){
  const deadline=Date.now()+110000
  let state
  while(Date.now()<deadline){
    const entry=(await api.catalog()).jobs.find(x=>x.code===target.code)
    assert.ok(entry?.mode==='scheduled'&&entry.interval===1&&entry.revision===target.revision&&!entry.disabled&&!entry.stale)
    state=entry.refresh
    if(state?.claim>previous&&state.state!=='running'){
      // 重启后先等新的整分钟结果，跳过上次手动刷新或已失败的批次。
      if(!previous&&(state.state!=='ready'||state.claim%60000!==0)){
        previous=state.claim
        continue
      }
      assert.equal(state.state,expected,'请核对调度状态 '+JSON.stringify(state))
      assert.equal(state.claim%60000,0,'不是整分钟调度的计算')
      assert.ok(state.batch)
      console.log(target.code,new Date(state.claim).toISOString(),state.state,state.batch.slice(0,12))
      return state
    }
    await wait(2000)
  }
  throw Error('未等到 PDG 自动计算 '+JSON.stringify(state))
}

// 预留下一次调度前的稳定窗口，避免两次有意跨批。
async function stable(api,target=job){
  const s=await scheduled(api,0,'ready',target)
  return Date.now()-s.claim>30000?scheduled(api,s.claim,'ready',target):s
}

function truth(){
  const rows=sql(readFileSync(join(kit,'oracle.sql'),'utf8')).split(/\r?\n/).map(line=>{
    const [level,province,city,scenic,net,buyers,per]=line.split('\t')
    const row={province,net:Number(net),buyers:Number(buyers),per:Number(per)}
    if(city!=='NULL')row.city=city
    if(scenic!=='NULL')row.scenic=scenic
    return {level,row}
  })
  assert.equal(rows.length,9)
  assert.deepEqual(rows.find(x=>x.level==='province'&&x.row.province==='贵州').row,
    {province:'贵州',net:27500,buyers:3,per:9166.6666666667})
  return level=>rows.filter(x=>x.level===level).map(x=>x.row)
}

async function verifyGeo(api){
  const oracle=truth()
  const state=await stable(api)
  for(const level of ['province','city','scenic']){
    const nav={level,batch:state.batch}
    const q=await live(api,{level})
    for(const response of [q,await postLive(api,{level}),await fixed(api,nav),await region(api,nav)]){
      assert.equal(response.code,0)
      assert.deepEqual(response.data,oracle(level),level)
      assert.deepEqual(response.units,q.units)
      assert.deepEqual(response.hierarchy,q.hierarchy)
      if(response.batch)assert.equal(response.batch,state.batch)
    }
  }
  const path={province:'贵州',city:'贵阳'}
  const nav={level:'scenic',path}
  const a=await postLive(api,nav)
  const b=await region(api,nav)
  assert.deepEqual(a.data,b.data)
  assert.deepEqual(a.data.map(r=>r.net),[13000,7000])
  const page2=await region(api,{...nav,batch:b.batch,pageSize:1,page:2})
  assert.deepEqual(page2.data,[b.data[1]])
  assert.equal((await region(api,{...nav,pageSize:1,page:2})).code,4002)
  assert.equal((await postLive(api,{level:'province',path})).code,4002)
  assert.equal((await postLive(api,{...nav,path:{province:'云南',city:'贵阳'}})).total,0)
  assert.equal((await region(api,{...nav,path:{province:'云南',city:'贵阳'}})).total,0)
  assert.equal(JSON.parse(await api.app('GET','pdd/invoke?apiId=region_batch',undefined,{status:401})).code,4011)
  console.log('独立 SQL 对照 9 个分组，实时、定时、GET 和 POST 一致。路径和翻页校验通过。')
}

async function verifyScope(api){
  const user=await api.scoped()
  const expected=[{province:'贵州',net:13000,buyers:2,per:6500}]
  assert.deepEqual((await live(user,{})).data,expected)
  assert.deepEqual((await live(user,{level:'scenic'})).data.map(r=>r.scenic),['A'])
  await user.post('pdq/metrics/batch',job,{status:409})
  await user.post('pdq/metrics/query',{query:targets},{status:403})
  const subscribe=(apiId,remove=false)=>api.admin('POST','pdd/metrics/subscription',{
    apiId,revision:1,account:user.id,remove
  })
  const {key}=await user.post('pdd/metrics/key',{action:'rotate'})
  const options={headers:{xpftkey:key}}
  const view=(nav={})=>api.app('POST','pdd/invoke',{apiId:'region_net',...nav},options)
  try{
    await subscribe('region_net')
    await subscribe('region_batch')
    assert.deepEqual((await view()).data,expected)
    assert.equal((await view({level:'city',path:{province:'云南'}})).total,0)
    assert.equal((await api.app('GET','pdd/invoke?apiId=region_batch',undefined,options)).code,4091)
    await subscribe('region_net',true)
    assert.equal((await view()).code,4031)
  }finally{
    await user.post('pdd/metrics/key',{action:'revoke'})
    await subscribe('region_net',true)
    await subscribe('region_batch',true)
  }
  console.log('景区 A 只统计 130 元和 2 名买家。全量批次、未授权指标和已撤销的订阅均不可读。')
}

async function verifyMixed(api,months){
  const q=query=>api.post('pdq/metrics/query',{query})
  const rawDate=await q({metrics:['trade'],group:['period'],where:{period:['2026-11-30']}})
  assert.deepEqual(rawDate.data,[{period:'2026-11-30',trade:118.75}])
  const province=await q(targets)
  assert.deepEqual(province.data.find(r=>r.province==='贵州'),{province:'贵州',paid:30000,goal:50000})
  const cities=await api.invoke('GET',{apiId:'region_target',level:'city',path:{province:'贵州'}})
  assert.deepEqual(cities.data.map(r=>[r.city,r.paid,r.goal]),[['安顺',8000,20000],['贵阳',22000,30000]])
  assert.equal(cities.hierarchy.down,undefined)
  assert.equal((await api.invoke('GET',{apiId:'region_target',level:'scenic'})).code,4002)
  await api.post('pdq/metrics/query',{query:targets,level:'scenic'},{status:422})
  const params={biz_date:['2026-11']}
  const expected=[{province:'贵州',biz_date:'2026-11',trade:242.20,budget:260,balance:-17.80}]
  for(const periods of [{},{biz_date:'month'}]){
    assert.deepEqual((await q({...months,periods,where:params})).data,expected)
  }
  const read=(params,options)=>api.invoke('POST',{apiId:'monthly_sales',params},options)
  assert.deepEqual((await read(params)).data,expected)
  assert.equal((await read({biz_date:['2026-11-30']})).code,4002)
  assert.match(await api.post('pdq/metrics/query',{query:{...months,periods:{biz_date:'day'}}},{status:422}),/按月/)
  const annual=await q({...months,periods:{biz_date:'year'},where:{biz_date:['2026'],province:['贵州']}})
  assert.deepEqual(annual.data,[{province:'贵州',biz_date:'2026',trade:392.21,budget:362.01,balance:30.2}])
  const day=await q({...months,metrics:['trade'],periods:{biz_date:'day'},where:{biz_date:['2026-11-30']}})
  assert.deepEqual(day.data,[{province:'贵州',biz_date:'2026-11-30',trade:118.75}])
  const precise=await api.post('pdq/metrics/query',{query:months},{headers:{'X-PDA-Metric-Numbers':'text'}})
  assert.equal(precise.data.find(row=>row.province==='云南').trade,'9007199254740993.17')
  const raw=await read({biz_date:['2026-12']},{raw:true})
  assert.match(raw,/"trade":9007199254740993\.17\b/)
  assert.match(raw,/"balance":0\.07\b/)
  console.log('明细与城市目标、原始日期、日月对齐、年度汇总、筛选和高精度金额通过。')
}

async function verifyPrecomputed(api,months){
  const refresh=()=>api.post('pdt/metrics/jobs/refresh',{jobId:monthlyJob.code,revision:monthlyJob.revision})
  const {batch}=await refresh()
  assert.ok(batch)
  const read=(options,raw=false)=>api.invoke('GET',{apiId:'monthly_batch',batch,...options},{raw})
  const snapshot=await read({},true)
  assert.match(snapshot,/"trade":9007199254740993\.17\b/)
  const nav={level:'city',path:{province:'贵州'}}
  const expected=await api.post('pdq/metrics/query',{query:months,...nav})
  const cached=await api.post('pdq/metrics/batch',{...monthlyJob,batch,...nav})
  const output=await read(nav)
  assert.equal(expected.total,4)
  assert.equal(output.batch,batch)
  assert.deepEqual(cached.data,expected.data)
  assert.deepEqual(output.data,expected.data)
  assert.notEqual((await refresh()).batch,batch)
  assert.equal((await read(nav)).code,4091)
  console.log('日月混合的手动预计算、实时查询、按批次下钻和 GET 输出一致。')
}

const closingReport=(api,nav)=>api.invoke('GET',{apiId:'november_report',...nav})

async function verifyClosing(api,months,state,raised=false){
  const {batch}=state
  const query=closingQuery(months)
  const province={province:'贵州',biz_date:'2026-11',trade:raised?244.20:242.20,budget:260,balance:raised?-15.80:-17.80}
  const cities=[
    {province:'贵州',city:'安顺',biz_date:'2026-11',trade:42.19,budget:40,balance:2.19},
    {province:'贵州',city:'贵阳',biz_date:'2026-11',trade:raised?202.01:200.01,budget:220,balance:raised?-17.99:-19.99}
  ]
  for(const [nav,expected] of [[{level:'province'},[province]],[{level:'city',path:{province:'贵州'}},cities]]){
    const live=await api.post('pdq/metrics/query',{query,...nav})
    const cached=await api.post('pdq/metrics/batch',{...closingJob,batch,...nav})
    const result=await closingReport(api,{batch,...nav})
    assert.equal(result.batch,batch)
    assert.equal(cached.batch,batch)
    for(const item of [live,cached,result]){
      assert.equal(item.code,0)
      assert.deepEqual(item.data,expected)
    }
  }
  assert.equal((await closingReport(api,{batch,level:'scenic'})).code,4002)
  console.log('11 月日成交对月计划，实时、整分钟批次与 GET 省市下钻一致。贵州成交',province.trade,'元。')
}

function amount(payload){
  assert.equal(payload.code,0)
  return payload.data.find(r=>r.province==='贵州').net
}

// 月计划主键是年月与城市。异常月份不与正常月份共用主键。
async function verifyInvalidMonth(api,months){
  const where="month_key='2099-13' AND city='贵阳'"
  const count=()=>sql("SELECT COUNT(*) FROM month_plan WHERE "+where+";")
  assert.equal(count(),'0','异常日期用例的样本键已占用')
  const refresh=()=>api.post('pdt/metrics/jobs/refresh',{jobId:monthlyJob.code,revision:monthlyJob.revision})
  const query={...months,where:{biz_date:['2099']},periods:{biz_date:'year'}}
  const get=()=>api.invoke('GET',{apiId:'monthly_batch'})
  const saved=await get()
  assert.ok(saved.batch)
  try{
    sql("INSERT INTO month_plan VALUES('2099-13','贵阳',321.12);")
    assert.match(await api.post('pdq/metrics/query',{query},{status:422}),/时间来源/)
    assert.equal((await api.invoke('POST',{apiId:'monthly_sales'})).code,5001)
    await api.post('pdt/metrics/jobs/refresh',{jobId:monthlyJob.code,revision:monthlyJob.revision},{status:422})
    const retained=await get()
    assert.equal(retained.batchState,'failed')
    assert.equal(retained.batch,saved.batch)
  }finally{
    sql("DELETE FROM month_plan WHERE "+where+";")
    assert.equal(count(),'0')
    await refresh()
  }
  assert.equal((await get()).batchState,'ready')
  assert.equal((await api.post('pdq/metrics/query',{query})).total,0)
  console.log('不存在的第 13 月不会进入年度，预计算保留原批次。移除异常行后刷新恢复。')
}

async function verifySchedule(api,months){
  const initial=await stable(api,closingJob)
  const old=await scheduled(api,initial.claim-1)
  assert.equal(old.claim,initial.claim)
  const day="sold_on='2026-11-30' AND city='贵阳'"
  const readDay=()=>sql('SELECT amount FROM day_trade WHERE '+day+';')
  const restoreDay="INSERT INTO day_trade VALUES('2026-11-30','贵阳',76.56);"
  assert.equal(readDay(),'76.56','只允许修改专用日成交样本')
  const restoreCode="INSERT INTO codes VALUES('001','A');"
  const restoreRefund="INSERT INTO returned VALUES('A',2000);"
  const sample="SELECT c.scenic,r.cents FROM codes c JOIN returned r ON c.scenic=r.scenic WHERE c.poi='001';"
  assert.equal(sql(sample),'A\t2000','仅修改预期的专用样本')
  let last=old
  try{
    sql("INSERT INTO returned VALUES('A',2300);INSERT INTO day_trade VALUES('2026-11-30','贵阳',78.56);")
    assert.equal((await closingReport(api,{batch:initial.batch})).data[0].trade,242.20)
    const immediate=await api.invoke('POST',{apiId:'monthly_sales',params:{biz_date:['2026-11']}})
    assert.equal(immediate.data[0].trade,244.20)
    assert.equal(amount(await postLive(api,{})),27200)
    assert.equal(amount(await region(api,{batch:old.batch})),27500)
    last=await scheduled(api,old.claim)
    const current=await scheduled(api,initial.claim,'ready',closingJob)
    assert.notEqual(current.batch,initial.batch)
    await verifyClosing(api,months,current,true)
    assert.equal((await closingReport(api,{batch:initial.batch})).code,4091)
    assert.notEqual(last.batch,old.batch)
    assert.equal(amount(await region(api,{batch:last.batch})),27200)
    assert.equal(amount(await fixed(api,{batch:last.batch})),27200)
    assert.equal((await region(api,{page:2,pageSize:1,batch:old.batch})).code,4091)
    await api.post('pdq/metrics/batch',{...job,batch:old.batch,page:2,pageSize:1},{status:409})
    assert.match(old.batch,/^[0-9a-f]{64}$/)
    assert.equal(sql("SELECT COUNT(*) FROM src_opr_pdt_result_f WHERE batch_id='"+old.batch+"';"),'0')
    console.log('退款增加 3 元，实时先变，下一批变为 272 元。旧批次续页被拒绝，旧分片已回收。')
    sql("INSERT INTO codes VALUES('001','');")
    await api.post('pdq/metrics/query',{query:geography},{status:422})
    const failed=await scheduled(api,last.claim,'failed')
    assert.equal(failed.batch,last.batch)
    const independent=await scheduled(api,current.claim,'ready',closingJob)
    assert.notEqual(independent.batch,current.batch)
    assert.equal((await closingReport(api,{batch:independent.batch})).data[0].trade,244.20)
    last=failed
    const retained=await region(api,{batch:last.batch})
    assert.equal(retained.batchState,'failed')
    assert.equal(amount(retained),27200)
    console.log('空编码触发调度失败，保留最后完整批次。')
  }finally{
    sql(restoreDay+restoreCode+restoreRefund)
    assert.equal(readDay(),'76.56')
    assert.equal(sql(sample),'A\t2000')
  }
  const recovered=await scheduled(api,last.claim)
  await verifyClosing(api,months,await scheduled(api,last.claim,'ready',closingJob))
  assert.notEqual(recovered.batch,last.batch)
  assert.equal(amount(await region(api,{batch:recovered.batch})),27500)
  assert.equal(amount(await live(api,{})),27500)
  console.log('恢复样本后自动重算，贵州净额回到 275 元。')
}

const api=await session()
try{
  const months=await prepare(api)
  await verifyMixed(api,months)
  await verifyPrecomputed(api,months)
  await verifyGeo(api)
  await verifyScope(api)
  await verifyClosing(api,months,await stable(api,closingJob))
  if(!process.argv.includes('--quick')){
    await verifyInvalidMonth(api,months)
    await verifySchedule(api,months)
  }
  console.log('StarRocks 联调通过')
}finally{
  await api.close()
}
