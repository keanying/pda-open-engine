/**
 * [INPUT]: pdgFixture 的独立账号入口、三环境样本库、真实分钟时钟和本地 DLC 回执。
 * [OUTPUT]: 用浏览器创建任务、编排、检查选区操作、运行、保存周期、提交审批和发布。验证锁、取消、基线状态、跨时区负责人通知、已读与确认隔离、跨标签实例定位、重跑后地址清理与通知恢复、按计划补数和临时运维执行与撤销。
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
  await page.goto(url+'/?env='+stage+'#/'+route)
  await page.locator('select').filter({has:page.locator('option:checked[value="'+stage+'"]')}).first().waitFor({state:'attached'})
  assert.equal(new URL(page.url()).search,'?env='+stage)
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

function verifyRun(run,w,stage,initiator,total=42,trigger=initiator?'manual':'schedule'){
  // 这里的小样本固定使用上海时间，先取报表的本地日期，再回退一个日历日。
  const day=new Date(Date.parse(run.planned.slice(0,10))-86400000).toISOString().slice(0,10)
  assert.equal(run.status,'success')
  assert.equal(run.mode,'dlc')
  assert.equal(run.environment,stage)
  assert.equal(run.revision,w.revision)
  assert.equal(run.opsRevision,w.opsRevision)
  assert.equal(run.target,w.workspace.flows[0].id)
  assert.equal(run.trigger,trigger)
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
    assert.match(n.taskId,new RegExp('^local-'+stage+'-[0-9]+-'+result+(result===63?'-'+day:'')+'$'))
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
  const updated=await revise(urls,w,next)
  report('调整下游 SQL 与日期参数的第二版通过。旧回执不可复用，审批后开发可发布本人单，预发保留原调度')
  return updated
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
  target.parameters=[{name:'bizday',type:'date',unit:'day',relative:true,value:'T-1',format:'yyyy-MM-dd'}]
  target.code='SELECT 21 * 3 AS report_total, ${bizday} AS biz_date;'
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
  return next
}

const rowByName=(page,name)=>page.locator('tbody tr').filter({hasText:name})
const baseName='日报就绪', childName='汇总就绪'
const range={from:'2024-02-29T23:59',to:'2024-03-01T00:00'}
const minutes=['2024-02-29T23:59:00+08:00','2024-03-01T00:00:00+08:00']
function recoveryRequest(w,extra={}){
  return runRequest(w,{opsRevision:w.opsRevision,scheduleId:w.ops.schedules[0].id,...extra})
}

async function inboxPage(page,url,stage,name){
  await open(page,url,'messages',stage)
  await page.getByRole('button',{name:/基线告警 1/}).click()
  return page.getByRole('listitem').filter({hasText:name})
}

async function follow(page,link,stage,notice,run){
  const from=page.url()
  const [dest]=await Promise.all([page.waitForEvent('popup'),link.click()])
  dest.setDefaultTimeout(10000)
  await dest.waitForURL(u=>u.hash.startsWith('#/operations?'))
  const url=new URL(dest.url()), params=new URLSearchParams(url.hash.split('?')[1])
  assert.equal(url.origin,new URL(from).origin)
  assert.equal(url.search,'?env='+stage)
  assert.equal(params.get('run'),run || null)
  assert.equal(params.get('baseline'),notice.baseline)
  assert.equal(params.get('target'),notice.target)
  assert.equal(page.url(),from)
  assert.ok(await dest.evaluate(()=>window.opener===null))
  return dest
}

async function checkTimeout(context,urls,w){
  const dev=client(urls.developer,'dev'), other=client(urls.other,'dev')
  const path='workspace/'+w.id+'/ops'
  const item={name:'零点未就绪',id:'late_demo',target:w.workspace.flows[0].id,
    time:'00:00',enabled:true,events:['failed','late'],ownerId:'other',owner:'同名伪造'}
  const save=async b=>dev(path,{revision:w.opsRevision,data:{...w.ops,baselines:[b]}},422,'PUT')
  await save({...item,ownerId:'ordinary'})
  await save({...item,ownerId:''})
  await save({...item,ownerId:'unknown'})
  await save({...item,OwnerId:'admin'})
  await save({...item,enabled:'true'})
  await dev(path,{revision:w.opsRevision,data:{...w.ops,baselines:[item]}},200,'PUT')
  const latest=await dev('workspace')
  assert.equal(latest.ops.baselines[0].owner,'另一开发')
  const [n]=await other('baseline-notices')
  assert.equal(n.alert,'超时未就绪')
  assert.ok(!n.runId && !n.readAt)
  assert.deepEqual(await dev('baseline-notices'),[])
  assert.deepEqual(await client(urls.other,'pre')('baseline-notices'),[])
  await dev('baseline-notices/read',[{id:n.id,changedAt:n.changedAt}])
  assert.equal((await other('baseline-notices'))[0].readAt,0)
  const viewer=await context.newPage()
  viewer.setDefaultTimeout(10000)
  const entry=await inboxPage(viewer,urls.other,'dev',item.name)
  const target=await follow(viewer,entry.getByRole('link',{name:/查看基线/}),'dev',n)
  await rowByName(target,item.name).getByText('已超时',{exact:true}).waitFor()
  await target.getByRole('button',{name:'待确认告警 1'}).waitFor()
  await eventually('负责人阅读告警',async()=>(await other('baseline-notices'))[0].readAt)
  await viewer.reload()
  await viewer.getByRole('button',{name:'未读 0',exact:true}).waitFor()
  for(const stage of ['prod','pre','dev']){
    await target.getByRole('combobox',{name:'切换环境'}).selectOption(stage)
    await target.waitForURL(url=>url.search==='?env='+stage&&url.hash==='#/operations')
    await target.reload()
    await target.getByRole('heading',{name:'数据运维'}).waitFor()
    assert.equal(await target.getByRole('combobox',{name:'切换环境'}).inputValue(),stage)
    assert.equal(new URL(viewer.url()).search,'?env=dev')
  }
  await target.close()
  await viewer.close()
  await dev(path,{revision:latest.opsRevision,data:w.ops},200,'PUT')
}

async function validateNotices(page,urls,failed){
  const ops=client(urls.ops,'pre'), dev=client(urls.developer,'pre')
  const [n]=await ops('baseline-notices'), [base]=await dev('baseline-notices')
  assert.equal(n.name,childName)
  assert.match(n.alert,/上游阻塞/)
  assert.equal(base.name,baseName)
  assert.match(base.alert,/运行失败/)
  for(const entry of [base,n]){
    assert.equal(entry.runId,failed.id)
    assert.equal(entry.readAt,0)
    assert.ok(!entry.recoveryRun)
    assert.doesNotMatch(JSON.stringify(entry),/SELECT |source_total|taskId/i)
  }
  for(const role of ['manager','admin','other'])assert.deepEqual(await client(urls[role],'pre')('baseline-notices'),[])
  for(const role of ['ordinary','business','product','analyst']){
    const denied=client(urls[role],'pre')
    await denied('baseline-notices',null,403)
    await denied('baseline-notices/read',[{id:n.id,changedAt:n.changedAt}],403)
    await denied('baseline-owners',null,403)
  }
  await dev('baseline-owners',null,403)
  await ops('baseline-notices/read',[{id:n.id,changedAt:n.changedAt,account:'developer'}],400)
  await ops('baseline-notices/read',[],422)
  assert.deepEqual(await client(urls.ops,'prod')('baseline-notices'),[])
  const reader=await inboxPage(page,urls.developer,'pre',baseName)
  assert.equal(base.timezone,'Asia/Shanghai')
  const stamp=new Date(base.changedAt).toLocaleString('zh-CN',{hour12:false,timeZone:base.timezone})
  await reader.getByText(stamp,{exact:false}).waitFor()
  const monitor=await follow(page,reader.getByRole('link',{name:/查看实例/}),'pre',base,failed.id)
  await dialog(monitor).getByText(new RegExp(failed.id)).waitFor()
  assert.equal(await button(dialog(monitor),'重跑').count(),0)
  await monitor.close()
  const inbox=await inboxPage(page,urls.ops,'pre',childName)
  const target=await follow(page,inbox.getByRole('link',{name:/查看实例/}),'pre',n,failed.id)
  await dialog(target).getByText(new RegExp(failed.id)).waitFor()
  await eventually('已读阻塞告警',async()=>(await ops('baseline-notices'))[0].readAt)
  return {target,n}
}

async function baselines(page,urls,w){
  const ops=client(urls.ops,'pre'), save='workspace/'+w.id+'/ops'
  const form=dialog(page)
  await open(page,urls.ops,'baselines','pre')
  await page.reload()
  async function add(name,target){
    await button(page,'新建基线').click()
    await input(form,'基线名称').fill(name)
    await form.getByRole('combobox',{name:'负责人'}).selectOption(name===baseName?'developer':'ops')
    await form.getByRole('combobox',{name:'保障对象'}).selectOption({value:target})
    await action(page,button(form,'保存'),save,200,'PUT')
    await rowByName(page,name).getByText(/已就绪|延迟就绪/).waitFor()
  }
  await add(baseName,w.workspace.flows[0].id)
  await add(childName,w.workspace.tasks.find(t=>t.name===last).id)
  const current=await ops('workspace')
  assert.equal(current.ops.baselines.length,2)
  assert.ok(current.ops.baselines.every(b=>b.originStage==='pre'&&b.events.includes('failed')))
  assert.equal((await client(urls.developer,'dev')('workspace')).ops.baselines.length,0)
  const base=rowByName(page,baseName)
  await action(page,button(base,'暂停'),save,200,'PUT')
  await base.getByText('已暂停',{exact:true}).waitFor()
  await action(page,button(base,'启用'),save,200,'PUT')
  const stale={revision:current.opsRevision,data:current.ops}
  await client(urls.manager,'pre')(save,stale,409,'PUT')
  await client(urls.developer,'pre')(save,stale,403,'PUT')
  await client(urls.ops,'dev')(save,stale,403,'PUT')
  await open(page,urls.developer,'baselines','pre')
  await rowByName(page,baseName).waitFor()
  assert.ok(await button(page,'新建基线').isDisabled())
  await open(page,urls.ops,'operations','pre')
  await button(page,'运行 DLC').waitFor()
}

async function failedSchedule(page,urls,w,failNextSource,report){
  const ops=client(urls.ops,'pre'), save='workspace/'+w.id+'/ops'
  failNextSource()
  report('两条基线已就绪，等待下一次预发分钟调度的上游失败')
  const failed=await eventually('上游失败',async()=>{
    const {runs}=await ops(runsPath(w))
    return runs.find(r=>r.trigger==='schedule'&&r.revision===w.revision&&r.status==='failed'&&r.end)
  },80000)
  await action(page,button(page,'暂停'),save,200,'PUT')
  const [a,b]=failed.order.map(id=>failed.nodes[id])
  assert.equal(a.status,'failed')
  assert.equal(b.status,'skipped')
  assert.ok(!b.taskId)
  const {members}=await ops(runsPath(w))
  assert.equal(members.find(m=>m.target===b.id&&m.id===failed.id)?.status,'blocked')
  await button(page,'刷新运维数据').click()
  await page.locator('tbody button').filter({hasText:'失败'}).first().click()
  const form=dialog(page)
  await form.getByText(new RegExp(failed.id)).waitFor()
  await form.locator('.node-status').filter({hasText:'失败'}).waitFor()
  assert.equal(await form.locator('.node-status progress').count(),0)
  await button(form,'任务列表').click()
  await rowByName(form,first).getByText('失败',{exact:true}).waitFor()
  await rowByName(form,last).getByText('跳过',{exact:true}).waitFor()
  await button(rowByName(form,first),'日志').click()
  await form.getByText('DLC 任务 '+a.taskId,{exact:true}).waitFor()
  await page.keyboard.press('Escape')
  await page.getByRole('button',{name:/基线监控/}).click()
  await page.getByRole('button',{name:'待确认告警 2'}).waitFor()
  const child=rowByName(page,childName)
  await child.getByText('上游阻塞',{exact:true}).first().waitFor()
  await action(page,button(child,'确认告警'),save,200,'PUT')
  await page.getByRole('button',{name:'待确认告警 1'}).waitFor()
  await open(page,urls.manager,'baselines','pre')
  await child.getByText('已确认',{exact:true}).waitFor()
  await button(child,'设置').click()
  await form.locator('#dg-owner:enabled option[value="ops"]').waitFor({state:'attached'})
  assert.equal(await form.getByRole('combobox',{name:'负责人'}).inputValue(),'ops')
  await action(page,button(form,'保存'),save,200,'PUT')
  await child.getByText('已确认',{exact:true}).waitFor()
  report('真实分钟派发的上游失败，下游未提交。基线区分失败与阻塞，跨账号确认保留')
  return failed
}

async function rerun(page,urls,w,failed){
  const ops=client(urls.ops,'pre'), reader=client(urls.developer,'pre'), path=runsPath(w)
  const data=recoveryRequest(w,{rerunOf:failed.id})
  for(const account of ['developer','business','ordinary','analyst','product']){
    const denied=client(urls[account],'pre')
    await denied(path+'/preview',data,403)
    await denied(path,data,403)
    await denied(path,recoveryRequest(w,{backfill:range}),403)
  }
  await reader(path+'/'+failed.id+'/cancel',{},403)
  await ops(path,{...data,opsRevision:w.opsRevision-1},409)
  await ops(path,{...data,backfill:range},422)
  await ops(path,{...data,initiator:{id:'admin'}},400)
  const {target,n}=await validateNotices(page,urls,failed)
  const form=dialog(target)
  await form.locator('.log-selection').getByText(last,{exact:true}).waitFor()
  const preview=await action(target,button(form,'重跑'),path+'/preview')
  assert.deepEqual(preview.planned,[failed.planned])
  assert.equal(preview.nodes,2)
  assert.equal(preview.writes,false)
  const result=await action(target,button(form,'确认重跑'),path,202)
  assert.deepEqual(result.ids,[result.id])
  const rerun=await finish(ops,w,result.id)
  verifyRun(rerun,w,'pre','ops',63,'rerun')
  assert.equal(rerun.planned,failed.planned)
  assert.equal(rerun.rerunOf,failed.id)
  assert.ok(!rerun.historical)
  await ops(path,data,422)
  await ops(path,{...data,rerunOf:rerun.id},422)
  await target.waitForURL(u=>u.search==='?env=pre'&&u.hash==='#/operations')
  await target.close()
  const recovered=await eventually('恢复消息',async()=>{
    const list=await ops('baseline-notices')
    assert.equal(list.length,1)
    return list[0].recoveryRun&&list[0]
  })
  assert.equal(recovered.id,n.id)
  assert.equal(recovered.recoveryRun,rerun.id)
  assert.equal(recovered.runId,failed.id)
  assert.equal((await reader('baseline-notices'))[0].recoveryRun,rerun.id)
  await ops('baseline-notices/read',[{id:n.id,changedAt:n.changedAt}])
  assert.equal((await ops('baseline-notices'))[0].readAt,0)
  await button(page,'刷新').click()
  const link=page.getByRole('link',{name:/查看恢复实例/})
  const updated=new Date(recovered.changedAt).toLocaleString('zh-CN',{hour12:false,timeZone:'Asia/Shanghai'})
  await link.getByText(updated,{exact:false}).waitFor()
  const restored=await follow(page,link,'pre',recovered,rerun.id)
  await dialog(restored).getByText(new RegExp(rerun.id)).waitFor()
  await restored.close()
  await open(page,urls.ops,'baselines','pre')
  await button(page,'刷新基线').click()
  await page.getByRole('button',{name:'待确认告警 0'}).waitFor()
  for(const name of [baseName,childName])await rowByName(page,name).getByText(/已就绪|延迟就绪/).waitFor()
  return rerun
}

async function fillMinute(form,label,value){
  const field=form.getByRole('combobox',{name:label})
  await field.fill(value.replace('T',' '))
  await field.press('Tab')
}

async function backfill(page,urls,w,restored,report){
  const ops=client(urls.ops,'pre'), root=client(urls.admin,'pre')
  const path=runsPath(w), payload=recoveryRequest(w,{backfill:range})
  const tooMany={from:range.from,to:'2024-03-01T00:15'}
  await ops(path,{...payload,backfill:tooMany},422)
  await ops(path,{...payload,backfill:{from:'2099-01-01T00:00'}},422)
  const before=await root(path)
  await open(page,urls.admin,'operations','pre')
  await button(page,'补数').click()
  const form=dialog(page)
  await fillMinute(form,'开始时间',range.from)
  await fillMinute(form,'结束时间',tooMany.to)
  await action(page,button(form,'预览时点'),path+'/preview',422)
  assert.ok(await button(form,'确认补数').isDisabled())
  await fillMinute(form,'结束时间',range.to)
  const preview=await action(page,button(form,'预览时点'),path+'/preview')
  assert.equal(preview.timezone,'Asia/Shanghai')
  assert.deepEqual(preview.planned,minutes)
  // 修改已预览的时间后，旧结果不能再提交。
  await fillMinute(form,'结束时间',range.from)
  assert.ok(await button(form,'确认补数').isDisabled())
  await fillMinute(form,'结束时间',range.to)
  assert.deepEqual((await action(page,button(form,'预览时点'),path+'/preview')).planned,minutes)
  assert.equal((await ops(path)).runs.length,before.runs.length)
  const result=await action(page,button(form,'确认补数'),path,202)
  assert.equal(result.ids.length,2)
  await ops(path,payload,422)
  let prior=0
  for(const [i,id] of result.ids.entries()){
    const run=await finish(ops,w,id)
    verifyRun(run,w,'pre','admin',63,'backfill')
    assert.equal(run.planned,minutes[i])
    assert.equal(run.historical,true)
    assert.ok(run.nodes[run.order[0]].start>=prior)
    prior=run.end
  }
  await ops(path,payload,422)
  const list=await ops(path)
  assert.equal(list.runs.length,before.runs.length+2)
  assert.equal(list.members.find(m=>m.target===restored.order[1]).id,restored.id)
  assert.equal((await ops('workspace')).ops.schedules[0].enabled,false)
  await button(page,'刷新实例').click()
  await page.getByRole('searchbox',{name:'搜索运维记录'}).fill('补数')
  await page.locator('tbody tr').filter({hasText:'2024-03-01'}).waitFor()
  assert.equal(await page.locator('tbody tr').count(),2)
  report('超限与未来时点被拒。预览不派发，补数按上海时间串行提交。两个 SQL 回执日期为 2024-02-28、2024-02-29，重复提交未增加实例')
}

async function temporaryDuty(urls,w){
  const reader=client(urls.developer,'pre'), ops=client(urls.ops,'pre')
  const path=runsPath(w)+'/preview'
  const request=recoveryRequest(w,{backfill:{from:'2024-03-01T00:01'}})
  const apply='session/requests'
  const ticket=await reader(apply,{kind:'ops',asset:'pre',days:1,reason:'预发节假日值班'})
  const base=apply+'/'+ticket.id
  await client(urls.manager,'pre')(base+'/approve',{},403)
  await ops(base+'/approve',{comment:'预发值班一天'})
  assert.equal((await reader(path,request)).nodes,2)
  await client(urls.other,'pre')(path,request,403)
  const {id}=await reader(runsPath(w),request,202)
  verifyRun(await finish(ops,w,id),w,'pre','developer',63,'backfill')
  const later=recoveryRequest(w,{backfill:{from:'2024-03-01T00:02'}})
  assert.equal((await reader(path,later)).nodes,2)
  await ops(base+'/revoke',{comment:'值班结束'})
  await reader(path,later,403)
  await reader(runsPath(w),later,403)
  assert.ok(!(await ops(runsPath(w))).runs.some(r=>r.planned?.startsWith(later.backfill.from)))
}

async function operations(page,urls,w,failNextSource,report){
  await baselines(page,urls,w)
  const failed=await failedSchedule(page,urls,w,failNextSource,report)
  const ops=client(urls.ops,'pre'), current=await ops('workspace')
  const restored=await rerun(page,urls,current,failed)
  report('开发只读打开失败实例，运维从本人消息进入阻塞节点重跑，全链恢复。原时点保留、重复重跑被拒、两条告警解除')
  await backfill(page,urls,current,restored,report)
  await temporaryDuty(urls,current)
  report('临时运维由运维审批，开发在预发完成补数。撤销后已预检的请求也不能提交')
  await open(page,urls.ops,'baselines','pre')
  await button(rowByName(page,childName),'删除').click()
  await action(page,button(dialog(page),'删除'),'workspace/'+w.id+'/ops',200,'PUT')
  assert.equal((await ops('workspace')).ops.baselines.length,1)
  assert.equal((await ops(runsPath(w)+'/'+restored.id)).status,'success')
}

async function verifyPDG({urls,origin,failNextSource},report=console.log){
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
    await checkTimeout(context,urls,w)
    w=await dev('workspace')
    report('零点未就绪通知仅负责人可读，无实例跳基线，开发、预发、生产地址刷新保留且原标签不变')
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
    const updated=await release(page,urls,w,target,timed,report)
    await operations(page,urls,updated,failNextSource,report)
    assert.deepEqual(errors,[])
  }catch(error){
    const screen=await page.locator('body').innerText({timeout:2000}).catch(()=>'')
    report('页面摘要 '+screen.slice(0,270)+' '+screen.slice(-330)+' '+errors.join(' ')+' '+activity.slice(-9).join(' '))
    throw error
  }finally{
    await browser.close()
  }
}

test('PDG 三环境地址、DLC 离线联调、跨角色审批发布、基线告警与运维恢复',{timeout:420000},async t=>{
  const fixture=await pdgFixture()
  try{await verifyPDG(fixture,value=>t.diagnostic(value))}
  finally{await fixture.close()}
})
