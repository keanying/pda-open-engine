/**
 * [INPUT]: pdgFixture 的独立账号入口、双环境业务库、真实分钟时钟和本地 DLC 回执。
 * [OUTPUT]: 用浏览器创建任务、编排、检查选区操作、运行、保存周期、提交审批和发布。对账隔离、锁、失败、取消及跨环境执行记录。
 * [POS]: pnpm test:pdg 显式运行。只连接当次创建的回环服务，不接收外部地址和凭据。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import {test} from 'node:test'
import {setTimeout as wait} from 'node:timers/promises'
import {chromium} from 'playwright-core'
import {pdgFixture} from './pdgFixture.js'

const flowName='营业额日报'
const first='原始金额', last='汇总金额'
const sourceSQL='SELECT 21 AS source_total;'
const reportSQL='SELECT 21 * 2 AS report_total;'
const dialog=page=>page.locator('dialog[open]').last()
const button=(scope,name)=>scope.getByRole('button',{name,exact:true})
  .or(scope.locator('button:visible').filter({hasText:new RegExp('^\\s*'+name+'\\s*$')}))
const tab=(page,name)=>page.locator('.file-tab .truncate').filter({hasText:name})
const node=(page,name)=>page.locator('.dg-node').filter({hasText:name})
const input=(page,name)=>page.getByRole('textbox',{name})
const runsPath=w=>'workspace/'+w.id+'/runs'
const runRequest=(w,extra={})=>({target:w.workspace.flows[0].id,revision:w.revision,mode:'dlc',...extra})

function client(url,stage){
  return async(path,body,expected=200,method=body?'POST':'GET')=>{
    const response=await fetch(url+'/api/pdg/'+path,{
      method,headers:{'Content-Type':'application/json','X-PDA-Environment':stage},
      body:body&&JSON.stringify(body),signal:AbortSignal.timeout(12000)
    })
    const text=await response.text()
    assert.equal(response.status,expected,method+' '+stage+'/'+path+' '+response.status+' '+text.slice(0,200))
    return response.ok?JSON.parse(text):text
  }
}

async function eventually(label,read,timeout=16000){
  const end=Date.now()+timeout
  do{
    const value=await read()
    if(value)return value
    await wait(300)
  }while(Date.now()<end)
  assert.fail('等待超时 '+label)
}

async function action(page,button,path,status=200,method='POST'){
  const [response]=await Promise.all([
    page.waitForResponse(r=>r.request().method()===method && new URL(r.url()).pathname==='/api/pdg/'+path,{timeout:15000}),
    button.click()
  ])
  const text=await response.text()
  assert.equal(response.status(),status,path+' '+response.status()+' '+text.slice(0,220))
  return response.ok()?JSON.parse(text):text
}

async function open(page,url,route,stage='dev'){
  await page.goto(url+'/#/'+route)
  if(stage==='pre'){
    const stageBox=page.getByRole('combobox',{name:'切换环境'})
    if(await stageBox.inputValue()!=='pre')await stageBox.selectOption({label:'预发环境'})
    await page.locator('select').filter({has:page.locator('option:checked[value="pre"]')}).first().waitFor({state:'attached'})
  }
}

async function sql(page,id,name,code,replace=false){
  const editor=input(page,'任务代码编辑器')
  if(replace)await tab(page,name).click()
  else{
    await button(page,'新建节点').first().click()
    const form=dialog(page)
    await input(form,'任务名称').fill(name)
    await input(form,'标识').fill(name===first?'sales_source':'sales_report')
    await button(form,'确定').click()
    await page.locator('.dg-node').filter({hasText:name}).dblclick()
  }
  await editor.waitFor()
  await editor.press(replace?'Control+a':'Control+End')
  if(!replace)await editor.press('Enter')
  await page.keyboard.insertText(code)
  await action(page,page.locator('.studio-bar button').filter({hasText:'提交'}),'workspace/'+id+'/workspace',200,'PUT')
  await tab(page,flowName).click()
  await node(page,name).waitFor()
}

async function build(page,dev){
  const initial=await dev('workspace')
  assert.equal(initial.taskCount,0)
  await button(page,'创建第一个工作流').click()
  await input(dialog(page),'工作流名称').fill(flowName)
  await button(dialog(page),'确定').click()
  await sql(page,initial.id,first,sourceSQL)
  await sql(page,initial.id,last,reportSQL)
  await button(page,'连接节点').click()
  await node(page,first).click()
  await node(page,last).click()
  await button(page.locator('.canvas-foot'),'取消').click()
  await page.getByText('2 个任务 · 1 条依赖',{exact:false}).waitFor()
  await action(page,page.locator('.studio-bar button').filter({hasText:'提交'}),'workspace/'+initial.id+'/workspace',200,'PUT')
  const w=await dev('workspace')
  const [a,b]=[first,last].map(name=>w.workspace.tasks.find(t=>t.name===name))
  assert.equal(a.engine,'spark')
  assert.equal(b.engine,'spark')
  assert.ok(a.code.includes(sourceSQL) && b.code.includes(reportSQL))
  assert.deepEqual(w.workspace.flows[0].edges,[[a.id,b.id]])
  await node(page,first).click()
  await page.getByText(/仅支持完整运行/).first().waitFor()
  assert.equal(await button(page,'运行选中').count(),0)
  assert.ok(await button(page,'运行 DLC').isDisabled())
  await page.keyboard.press('Control+Enter')
  await page.getByText('DLC 仅支持完整运行，请先取消选择',{exact:true}).first().waitFor()
  await button(page,'取消选择').click()
  assert.ok(await button(page,'运行 DLC').isEnabled())
  await node(page,first).click()
  await node(page,first).click({button:'right'})
  await page.getByText('从工作流移除',{exact:true}).waitFor()
  assert.equal(await page.getByText('运行选中',{exact:true}).count(),0)
  await page.keyboard.press('Escape')
  await page.getByText('从工作流移除',{exact:true}).waitFor({state:'hidden'})
  assert.ok(await button(page,'运行 DLC').isEnabled())
  assert.equal((await dev(runsPath(w))).runs.length,0)
  await dev(runsPath(w),runRequest(w,{selection:[a.id]}),422)
  await dev(runsPath(w),runRequest(w,{draft:w.workspace}),422)
  await dev(runsPath(w),runRequest(w,{revision:w.revision-1}),409)
  return w
}

async function finish(api,w,id){
  return eventually('实例结束',async()=>{
    const run=await api(runsPath(w)+'/'+id)
    return run.end&&run
  })
}

async function exerciseErrors(page,dev,w){
  for(const [probe,status] of [['fail','failed'],['unknown','unknown'],['wait','stopped']]){
    await sql(page,w.id,first,'SELECT 1 AS '+probe+'_probe;',true)
    w=await dev('workspace')
    const path=runsPath(w)
    const {id}=await dev(path,runRequest(w),202)
    if(probe==='wait'){
      await eventually('DLC 接收待取消任务',async()=>{
        const r=await dev(path+'/'+id)
        return r.nodes[r.order[0]].taskId
      })
      await dev(path+'/'+id+'/cancel',{})
    }
    const result=await finish(dev,w,id)
    assert.equal(result.status,status)
    const [a,b]=result.order.map(k=>result.nodes[k])
    assert.equal(a.status,status)
    assert.equal(a.attempt,1)
    assert.ok(['skipped','stopped'].includes(b.status))
    assert.ok(!b.taskId)
  }
  await sql(page,w.id,first,sourceSQL,true)
  return dev('workspace')
}

function verifyRun(run,w,stage,initiator,total=42){
  assert.equal(run.status,'success')
  assert.equal(run.mode,'dlc')
  assert.equal(run.environment,stage)
  assert.equal(run.revision,w.revision)
  assert.equal(run.opsRevision,w.opsRevision)
  assert.equal(run.target,w.workspace.flows[0].id)
  assert.equal(run.trigger,initiator?'manual':'schedule')
  assert.equal(run.initiator?.id,initiator)
  assert.equal(run.partial,false)
  assert.equal(run.draft,false)
  assert.equal(run.order.length,2)
  const [a,b]=run.order.map(k=>run.nodes[k])
  assert.deepEqual([a.name,b.name],[first,last])
  assert.deepEqual(a.parents,[])
  assert.deepEqual(b.parents,[a.id])
  assert.ok(a.end<=b.start)
  for(const [n,result] of [[a,21],[b,total]]){
    assert.equal(n.status,'success')
    assert.match(n.taskId,new RegExp('^local-'+stage+'-[0-9]+-'+result+'$'))
    assert.equal(n.batchId,'batch-'+n.taskId)
    assert.equal(n.requestId,'request-'+n.taskId)
  }
}

async function schedule(page,dev,w){
  await button(page,'调度').click()
  const form=dialog(page)
  await form.getByRole('combobox',{name:'调度周期'}).selectOption({label:'自定义 Cron'})
  await input(form,'Cron 表达式').fill('* * * * *')
  await form.getByRole('spinbutton',{name:'重试次数'}).fill('0')
  await action(page,button(form,'保存调度'),'workspace/'+w.id+'/ops',200,'PUT')
  const saved=await dev('workspace')
  assert.equal(saved.ops.schedules.length,1)
  const policy=saved.ops.schedules[0]
  assert.equal(policy.enabled,true)
  assert.equal(policy.execution,'dlc')
  assert.equal(policy.timezone,'Asia/Shanghai')
  assert.equal(policy.target,w.workspace.flows[0].id)
  return saved
}

async function scheduled(api,w,stage){
  const run=await eventually(stage+' 周期实例',async()=>{
    const list=await api(runsPath(w))
    assert.ok(list.scheduler)
    return list.runs.find(r=>r.trigger==='schedule'&&r.end)
  },80000)
  assert.equal(run.schedule,w.ops.schedules[0].id)
  assert.match(run.planned,/:00\+08:00$/)
  verifyRun(run,w,stage)
  const {runs}=await api(runsPath(w))
  assert.equal(runs.filter(r=>r.schedule===run.schedule&&r.planned===run.planned&&r.trigger==='schedule').length,1)
  return run
}

function selection(src,dst){
  return {source:'dev',target:'pre',revision:src.revision,targetRevision:dst.revision,
    opsRevision:src.opsRevision,targetOpsRevision:dst.opsRevision,flows:src.workspace.flows.map(f=>f.id),
    tasks:src.workspace.tasks.map(t=>t.id),reason:'联调验证'}
}

async function release(page,urls,w,target,timed,report){
  const dev=client(urls.developer,'dev'), pre=client(urls.ops,'pre')
  const manager=client(urls.manager,'pre'), root=client(urls.admin,'pre')
  const pack=selection(w,target), lockPath='workspace/'+w.id+'/locks'
  const task=w.workspace.tasks[0].id
  const locks=async ticket=>{
    const {locks}=await dev(lockPath)
    for(const id of [...pack.tasks,...pack.flows])assert.equal(locks[id]?.releaseId,ticket?.id)
  }

  await client(urls.ops,'dev')('releases',pack,403)
  await client(urls.analyst,'dev')('releases/preview',pack,403)
  const draft=await dev('releases',{...pack,reason:'确认驳回解锁'})
  await locks(draft)
  await manager('releases/'+draft.id+'/reject',{comment:'请重新核对范围'})
  await locks()
  const sourceManager=client(urls.manager,'dev')
  const again=await sourceManager('releases',{...pack,reason:'确认不能自审及撤回解锁'})
  await manager('releases/'+again.id+'/approve',{},403)
  await sourceManager('releases/'+again.id+'/withdraw',{})
  await locks()
  report('驳回、撤回均已解锁')

  await page.reload()
  await page.locator('button:visible').filter({hasText:flowName}).first().click()
  await button(page,'打包上线').click()
  const form=dialog(page)
  const manifest=await action(page,button(form,'检查依赖与变更'),'releases/preview')
  assert.equal(manifest.changed,4)
  assert.equal(manifest.verification.timezone,'Asia/Shanghai')
  assert.equal(manifest.verification.runs[0].runId,timed.id)
  await input(form,'变更说明').fill('本机联调，核对两个 SQL 节点依赖和调度')
  const ticket=await action(page,button(form,'提交审批'),'releases')
  assert.equal(ticket.status,'pending')
  assert.equal(ticket.timezone,'Asia/Shanghai')
  assert.equal(ticket.applicant,'developer')
  await locks(ticket)
  const path='releases/'+ticket.id
  await client(urls.admin,'dev')(lockPath,{action:'acquire',client:'lease-test',ids:[task]},423)
  await dev(path+'/approve',{},403)
  await client(urls.developer,'pre')(path+'/approve',{},403)
  await client(urls.other,'pre')(path,null,403)
  await client(urls.manager,'dev')(path+'/approve',{},403)
  await pre(path+'/approve',{},403)
  await root(path+'/deploy',{},409)
  assert.equal((await pre('workspace')).revision,target.revision)
  report('上线锁、越权、错环境及未审批发布均已拦截')

  async function details(role){
    await open(page,urls[role],'releases','pre')
    const row=page.locator('tbody tr').filter({hasText:ticket.reason})
    await button(row,'查看详情').click()
    await form.getByText('运行依据',{exact:true}).click()
    await form.getByText(timed.id,{exact:true}).waitFor()
    const when=new Date(timed.end).toLocaleString('zh-CN',{timeZone:'Asia/Shanghai',hour12:false})
    await form.getByText(when+' · Asia/Shanghai',{exact:true}).waitFor()
  }
  await details('manager')
  await button(form,'审批通过').click()
  await input(form,'通过意见').fill('已核对预发调度、完整实例及节点回执')
  const approved=await action(page,button(form,'确认通过'),path+'/approve')
  assert.equal(approved.status,'approved')
  await locks(ticket)
  await manager(path+'/approve',{},409)
  await pre(path+'/deploy',{},403)
  await client(urls.other,'pre')(path+'/deploy',{},403)
  await details('admin')
  const published=await action(page,button(form,'发布到预发'),path+'/deploy')
  assert.equal(published.status,'deployed')
  assert.deepEqual(published.events.map(e=>[e.action,e.user,e.stage]),[
    ['submit','developer','dev'],['approve','manager','pre'],['deploy','admin','pre']
  ])
  await root(path+'/deploy',{},409)
  await locks()
  const next=await pre('workspace')
  assert.equal(next.revision,target.revision+1)
  assert.equal(next.opsRevision,target.opsRevision+1)
  // 本地编辑时间不随计划发布。其余字段逐一比对。
  assert.deepEqual(next.ops.schedules,w.ops.schedules.map(({updatedAt,...policy})=>policy))
  assert.deepEqual(next.workspace.flows,w.workspace.flows)
  assert.deepEqual(next.workspace.tasks,w.workspace.tasks)
  await pre(runsPath(next),runRequest(next,{selection:[task]}),403)
  await client(urls.developer,'pre')(runsPath(next),runRequest(next),403)
  report('管理员审批、超级管理员发布通过，预发版本只增加一次')

  await open(page,urls.ops,'operations','pre')
  const {id}=await action(page,button(page,'运行 DLC'),runsPath(next),202)
  const manual=await finish(pre,next,id)
  verifyRun(manual,next,'pre','ops')
  const fired=await scheduled(pre,next,'pre')
  assert.notEqual(fired.id,timed.id)
  await dev(runsPath(w)+'/'+fired.id,null,404)
  await pre(runsPath(next)+'/'+timed.id,null,404)
  report('预发运维手动与定时运行均成功 '+fired.planned+'，实例记录按环境隔离')
  await revise(urls,w,next)
  report('仅改 SQL 的第二版通过。旧回执不可复用，审批后开发可发布本人单，预发保留原调度')
}

async function revise(urls,w,pre){
  const dev=client(urls.developer,'dev'), ops=client(urls.ops,'pre')
  const base='workspace/'+w.id, data=structuredClone(w.workspace)
  const target=data.tasks.find(t=>t.name===last)
  const {locks}=await dev(base+'/locks',{action:'acquire',ids:[target.id],client:'revise-pdg'})
  const save=status=>dev(base+'/workspace',{revision:w.revision,data,locks:{[target.id]:locks[target.id].token}},status,'PUT')
  // 新版本破坏已启用的计划时必须拒绝提交，原 SQL 和开发版本都保留。
  target.code='SELECT 1; SELECT 2;'
  await save(422)
  assert.deepEqual((await dev('workspace')).workspace,w.workspace)
  target.code='SELECT 21 * 3 AS report_total;'
  await save(200)
  const edited=await dev('workspace')
  assert.equal(edited.revision,w.revision+1)
  const pack=selection(edited,pre)
  await dev('releases/preview',pack,422)
  const path=runsPath(edited)
  const {id}=await dev(path,runRequest(edited),202)
  verifyRun(await finish(dev,edited,id),edited,'dev','developer',63)
  const ticket=await dev('releases',{...pack,reason:'只调整下游 SQL'})
  assert.equal(ticket.changed,1)
  const review='releases/'+ticket.id
  await client(urls.manager,'pre')(review+'/approve',{})
  await client(urls.other,'pre')(review+'/deploy',{},403)
  await client(urls.developer,'pre')(review+'/deploy',{})
  const next=await ops('workspace')
  assert.equal(next.revision,pre.revision+1)
  assert.equal(next.opsRevision,pre.opsRevision)
  assert.deepEqual(next.ops.schedules,pre.ops.schedules)
  const run=await ops(runsPath(next),runRequest(next),202)
  verifyRun(await finish(ops,next,run.id),next,'pre','ops',63)
}

async function verifyPDG({urls,origin},report=console.log){
  const browser=await chromium.launch({channel:process.env.PDA_TEST_BROWSER||'chrome',headless:true})
  const errors=[]
  const context=await browser.newContext({timezoneId:'America/New_York',viewport:{width:1580,height:980}})
  const page=await context.newPage()
  page.on('pageerror',err=>errors.push(err.message))
  const activity=[]
  page.on('response',r=>{
    if(r.request().method()!=='GET'||!r.ok())activity.push(r.status()+' '+new URL(r.url()).pathname)
  })
  page.setDefaultTimeout(9000)
  const dev=client(urls.developer,'dev'), pre=client(urls.ops,'pre')
  try{
    assert.equal((await fetch(origin+'/api/pdg/workspace')).status,401)
    for(const role of ['ordinary','business','product','analyst']){
      await client(urls[role],'dev')('workspace',null,403)
      await client(urls[role],'pre')('releases',null,403)
    }
    await open(page,urls.developer,'development')
    let w=await build(page,dev)
    report('开发创建、连线、选区限制和草稿检查通过')
    const target=await pre('workspace')
    await dev('releases/preview',selection(w,target),422)
    w=await exerciseErrors(page,dev,w)
    report('失败、待核对、取消均未派发下游')
    const {id}=await action(page,button(page,'运行 DLC'),runsPath(w),202)
    verifyRun(await finish(dev,w,id),w,'dev','developer')
    w=await schedule(page,dev,w)
    report('调试成功，等待真实分钟调度')
    const timed=await scheduled(dev,w,'dev')
    report('开发定时运行 '+timed.planned)
    await release(page,urls,w,target,timed,report)
    assert.deepEqual(errors,[])
  }catch(error){
    const screen=await page.locator('body').innerText({timeout:2000}).catch(()=>'')
    report('页面摘要 '+screen.slice(0,270)+' '+screen.slice(-330)+' '+errors.join(' ')+' '+activity.slice(-9).join(' '))
    throw error
  }finally{
    await browser.close()
  }
}

test('PDG 双环境 DLC 离线联调与跨角色审批发布',{timeout:300000},async t=>{
  const fixture=await pdgFixture()
  try{await verifyPDG(fixture,value=>t.diagnostic(value))}
  finally{await fixture.close()}
})
