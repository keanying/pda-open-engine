/**
 * [INPUT]: 固定回环 8089、StarRocks 本机样本和角色联调账号。沿用 starrocksClient 的会话与独立对账连接。
 * [OUTPUT]: 核对三环境的数据、权限、快照、实例与审批记录。显式 --publish 才新增专用工作流并逐级上线。PDQ 单独对账节点 SQL。
 * [POS]: 本机集成验收。只选择两个常量 SQL 节点。拒绝修改同名资产或触发云端调度。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import {randomBytes} from 'node:crypto'
import {readFileSync} from 'node:fs'
import {join} from 'node:path'
import {setTimeout as wait} from 'node:timers/promises'
import {request} from 'playwright-core'
import {client,work,sql} from './starrocksClient.js'

const publish=process.argv.includes('--publish')
const stages=['dev','pre','prod']
const roles=['developer','admin','ops','analyst','ordinary','superadmin']
const contexts=[],users={}
const id=role=>role==='superadmin'?'admin':'pdq_it_'+role
const path=w=>'pdg/workspace/'+w.id
const runPath=w=>path(w)+'/runs'
const folderId='root',flowId='pda_stage_it',name='三环境发布验收'
const tasks=['来源校验','结果核对'].map((label,i)=>({
  id:flowId+'_'+i,name:name+' · '+label,folderId,table:'',layer:'',type:'sql',engine:'hive',mode:'batch',
  code:i?'SELECT 20 + 22 AS accepted_total':'SELECT 42 AS source_total',jar:{uri:'',mainClass:'',args:''},parameters:[]
}))
const ids=tasks.map(t=>t.id)
const flow={id:flowId,name,folderId,nodes:ids.map((taskId,i)=>({taskId,x:160+i*290,y:180})),edges:[ids],groups:[],parameters:[]}

async function login(role){
  const ctx=await request.newContext()
  contexts.push(ctx)
  const send=client(ctx)
  const api=stage=>(route,data,status=200,method=data?'POST':'GET')=>
    send(method,route,data,{headers:{'X-PDA-Environment':stage},status})
  const read=file=>readFileSync(join(work,file),'utf8').trim()
  const password=role==='superadmin'?JSON.parse(read('access.json')).admin:read(id(role)+'.local')
  await api('dev')('pdg/session',{id:id(role),password})
  for(const stage of stages){
    const s=await api(stage)('pdg/session')
    assert.equal(s.environment,stage)
    assert.deepEqual(s.stages,stages)
    assert.deepEqual(s.user.roles,[role])
    if(role!=='superadmin'&&role!=='ordinary'){
      assert.deepEqual(s.user.data.models||[],stage==='dev'?['ticket']:[])
      assert.equal(s.user.data.allModels,false)
    }
  }
  users[role]=api
}

async function poll(read){
  for(let i=0;i<180;i++){
    const result=await read()
    if(result)return result
    await wait(200)
  }
  throw Error('等待本机任务完成超时')
}

async function query(api,text){
  const result=await api('pdq/queries',{mode:'starrocks',sql:text},202)
  const url='pdq/queries/'+result.id
  const job=await poll(async()=>{
    const j=await api(url)
    return j.status!=='running'&&j
  })
  assert.equal(job.status,'success',job.error)
  return {url,rows:(await api(url+'/rows')).rows}
}

// 两个目标库临时写入同键不同值，查询结束只删除本次随机主键。
async function checkData(){
  const marker='it'+randomBytes(7).toString('hex')
  const where="poi='"+marker+"' AND buyer='stage_check'"
  const values={dev:0,pre:71,prod:93}
  const sources={dev:'pda_sr_analytics',pre:'pda_sr_analytics_pre',prod:'pda_sr_analytics_prod'}
  const targets=stages.slice(1)
  const clean=targets.map(stage=>'DELETE FROM '+sources[stage]+'.ticket WHERE '+where+';').join('\n')
  try{
    if(publish)sql(targets.map(stage=>"INSERT INTO "+sources[stage]+".ticket VALUES ('"+marker+"','stage_check',"+values[stage]+");").join('\n'))
    for(const stage of stages){
      const root=users.superadmin(stage),analyst=users.analyst(stage)
      const options=await analyst('pdq/queries/options')
      assert.equal(options.mode,'starrocks')
      assert.deepEqual(Object.keys(options.models||{}),stage==='dev'?['ticket']:[])
      await users.ordinary(stage)('pdg/workspace',null,403)
      await analyst('pdg/workspace',null,403)
      await users.ordinary(stage)('pdq/queries/options',null,403)
      const w=await root('pdg/workspace')
      assert.equal((await root(runPath(w))).mode,'preview')
      const total=await query(root,'SELECT COUNT(*) AS n FROM ticket')
      assert.equal(total.rows[0][0],sql('SELECT COUNT(*) FROM '+sources[stage]+'.ticket'))
      const result=await query(root,'SELECT cents FROM ticket WHERE '+where)
      assert.deepEqual(result.rows,publish&&stage!=='dev'?[[String(values[stage])]]:[])
      for(const other of stages.filter(e=>e!==stage))await users.superadmin(other)(total.url,null,404)
      console.log(stage,'StarRocks 独立对账、角色范围、跨环境快照隔离通过')
    }
  }finally{
    if(publish){
      sql(clean)
      for(const stage of targets)assert.equal(sql('SELECT COUNT(*) FROM '+sources[stage]+'.ticket WHERE '+where),'0')
    }
  }
}

function present(w){
  const items=[...w.workspace.flows,...w.workspace.tasks]
  const existing=items.filter(row=>[...tasks,flow].some(ref=>row.id===ref.id||row.name===ref.name))
  if(!existing.length)return false
  // 只忽略画布样式与坐标。名称、代码、依赖或编排参数发生变化时保留现场。
  assert.equal(existing.length,3)
  for(const ref of tasks)assert.deepEqual(existing.find(row=>row.id===ref.id),ref)
  const definition=({view,nodes,...rest})=>({...rest,nodes:nodes.map(({x,y,...node})=>node)})
  assert.deepEqual(definition(existing.find(row=>row.id===flowId)),definition(flow))
  return true
}

async function prepare(){
  const dev=users.developer('dev')
  const w=await dev('pdg/workspace')
  if(present(w))return w
  assert.ok(publish,'首次运行请显式加 --publish')
  const data=structuredClone(w.workspace)
  data.flows.push(flow)
  data.tasks.push(...tasks)
  const lease=path(w)+'/locks'
  const client='stage-'+randomBytes(8).toString('hex')
  const {locks}=await dev(lease,{action:'acquire',client,ids})
  const tokens=Object.fromEntries(ids.map(key=>[key,locks[key].token]))
  try{
    await dev(path(w)+'/workspace',{revision:w.revision,data,locks:tokens},200,'PUT')
  }finally{
    await dev(lease,{action:'release',client,ids,tokens})
  }
  const next=await dev('pdg/workspace')
  assert.ok(present(next))
  assert.deepEqual(next.workspace,data)
  return next
}

async function verifyRun(stage,w,release){
  const role=stage==='dev'?'developer':'ops'
  const actor=users[role](stage)
  const route=runPath(w),body={target:flowId,revision:w.revision,opsRevision:w.opsRevision,mode:'preview'}
  if(stage!=='dev'){
    await users.developer(stage)(route,body,403)
    await actor(route,{...body,selection:ids},403)
    await users.developer(stage)(path(w)+'/workspace',{revision:w.revision,data:w.workspace},403,'PUT')
  }
  let key,revision=w.revision
  if(publish)key=(await actor(route,body,202)).id
  else if(release){
    // 再次验收核对包内冻结的运行依据。后续编辑和其他账号试跑不改变发布内容。
    revision=release.ticket.revision
    key=release.manifest.verification.runs.find(r=>r.target===flowId)?.runId
  }else key=(await actor(route)).runs.find(r=>r.target===flowId&&r.status==='success'&&r.revision===revision&&r.initiator?.id===id(role))?.id
  assert.ok(key,'缺少本机完整实例')
  const run=await poll(async()=>{
    const j=await actor(route+'/'+key)
    return j.end&&j
  })
  assert.equal(run.status,'success')
  assert.equal(run.mode,'preview')
  assert.equal(run.environment,stage)
  assert.equal(run.revision,revision)
  assert.equal(run.initiator.id,id(role))
  assert.deepEqual(run.order,ids)
  assert.ok(!run.partial&&!run.draft)
  // 本机 PDG 仅做预演。只把已比对过的两条常量 SQL 交给当前环境的 PDQ 实库核算。
  for(const task of tasks){
    const {rows}=await query(users.superadmin(stage),task.code)
    assert.deepEqual(rows,[['42']])
  }
  for(const other of stages.filter(e=>e!==stage)){
    const reader=users.superadmin(other)
    const dest=await reader('pdg/workspace')
    await reader(runPath(dest)+'/'+key,null,404)
  }
  console.log(stage,role,'预演成功，PDQ 两条 SQL 独立对账均为 42',key)
  return key
}

function checkRelease(ticket,source,target){
  assert.equal(ticket.status,'deployed')
  assert.deepEqual(ticket.flows,[flowId])
  assert.deepEqual([...ticket.tasks].sort(),ids)
  assert.deepEqual(ticket.events.map(e=>[e.action,e.user,e.stage]),[
    ['submit',id('developer'),source],['approve',id('admin'),target],['deploy',id('admin'),target]
  ])
}

async function previousRelease(source,target){
  const manager=users.admin(target)
  const dst=await manager('pdg/workspace')
  if(!present(dst))return
  const existing=(await manager('pdg/releases')).find(t=>t.source===source&&t.target===target&&t.status==='deployed'&&t.reason===name+' · '+source+' → '+target)
  assert.ok(existing,'目标存在同名任务，未找到验收发布记录')
  const detail=await manager('pdg/releases/'+existing.id)
  checkRelease(detail.ticket,source,target)
  console.log(target,'已核对发布记录',existing.id)
  return {...detail,dst}
}

async function promote(source,target,src,runId){
  const dev=users.developer(source),manager=users.admin(target),ops=users.ops(target)
  const dst=await manager('pdg/workspace')
  assert.ok(!present(dst),'目标已发生变化，请重新核对')
  assert.ok(publish,'未上线，请显式加 --publish')
  const pack={source,target,revision:src.revision,targetRevision:dst.revision,opsRevision:src.opsRevision,
    targetOpsRevision:dst.opsRevision,flows:[flowId],tasks:ids,reason:name+' · '+source+' → '+target}
  if(source==='dev')await dev('pdg/releases/preview',{...pack,target:'prod'},403)
  await users.ops(source)('pdg/releases',pack,403)
  await users.analyst(source)('pdg/releases/preview',pack,403)
  const manifest=await dev('pdg/releases/preview',pack)
  assert.equal(manifest.verification.runs[0].runId,runId)
  const ticket=await dev('pdg/releases',pack)
  const url='pdg/releases/'+ticket.id
  const locks=async expected=>{
    if(source!=='dev'){
      // 受控环境不开放编辑锁。通过在途单拒绝重复打包来核对上线锁。
      await dev(path(src)+'/locks',null,403)
      if(expected)await dev('pdg/releases',pack,423)
      return
    }
    const {locks}=await dev(path(src)+'/locks')
    for(const k of [flowId,...ids])assert.equal(locks[k]?.releaseId,expected)
  }
  try{
    assert.equal(ticket.status,'pending')
    await locks(ticket.id)
    await users.developer(target)(url+'/approve',{},403)
    await users.admin(source)(url+'/approve',{},403)
    await ops(url+'/approve',{},403)
    await manager(url+'/deploy',{},409)
    assert.equal((await manager('pdg/workspace')).revision,dst.revision)
    const approved=await manager(url+'/approve',{comment:'已核对完整运行及两节点范围'})
    assert.equal(approved.status,'approved')
    await ops(url+'/deploy',{},403)
    const deployed=await manager(url+'/deploy',{})
    checkRelease(deployed,source,target)
    await locks(undefined)
    await manager(url+'/deploy',{},409)
  }catch(error){
    const current=(await dev('pdg/releases?scope=mine')).find(t=>t.id===ticket.id)
    if(current?.status==='pending')await dev(url+'/withdraw',{})
    throw error
  }
  const next=await manager('pdg/workspace')
  assert.ok(present(next))
  assert.equal(next.revision,dst.revision+1)
  assert.deepEqual(next.workspace.tasks.filter(t=>!ids.includes(t.id)),dst.workspace.tasks)
  assert.deepEqual(next.workspace.flows.filter(t=>t.id!==flowId),dst.workspace.flows)
  assert.deepEqual(next.ops,dst.ops)
  console.log(source,'→',target,'打包、审批、发布及越权拦截通过',ticket.id)
  return next
}

try{
  for(const role of roles)await login(role)
  await checkData()
  let w=await prepare()
  for(const [i,stage] of stages.entries()){
    const target=stages[i+1]
    const existing=target&&await previousRelease(stage,target)
    const run=await verifyRun(stage,w,existing)
    if(target)w=existing?.dst||await promote(stage,target,w,run)
  }
}finally{
  await Promise.all(contexts.map(c=>c.dispose()))
}
