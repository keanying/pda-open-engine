/**
 * [INPUT]: 本机联调实例、八类角色与独立的浏览器会话。--ai 复核目录检索、PDT 单表生成、PDQ 问数、行列权限和转 API 上限。
 * [OUTPUT]: 校验 PDS 菜单、超级管理员全量目录、管理员的受限范围与服务端拒绝。核对 PDA 同页搜索、PDQ 新标签重连、PDG 开发目录和旧链接转入 PDQ 的行列权限。拒绝把无权标签改查其他模型。核对手写 SQL 缺权时的原页申请、窄屏选期限和取消。仅在申请弹窗截图。
 * [POS]: 仅 --setup 为本机专用实例建号。开发者只撤回本次申请，删除本次临时查询。保留原授权。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import {randomBytes} from 'node:crypto'
import {existsSync,mkdirSync,readFileSync,writeFileSync} from 'node:fs'
import {join} from 'node:path'
import {chromium} from 'playwright-core'
import {session,client,work,baseURL,devURL,openModule} from './starrocksClient.js'
import {roleChat} from './aiQuery.js'
import {checkTools} from './agentTools.js'
import rules from '../../shared/permissions.json' with {type:'json'}

const setup=process.argv.includes('--setup')
const api=await session()
const accounts='pdg/session/accounts'
const scope={models:['ticket'],fields:{ticket:['poi','cents']},rows:{ticket:{field:'poi',values:['001','002']}}}
const full=['PDA','PDT','PDQ','PDD','PDG']
const expected={
 ordinary:[],developer:full,business:['PDT','PDQ'],product:['PDT','PDQ'],analyst:['PDT','PDQ'],
 admin:full,superadmin:full,ops:full
}
async function fixture(role,profile){
 if(role==='superadmin'){
  const credentials=JSON.parse(readFileSync(join(work,'access.json'),'utf8'))
  return {id:'admin',password:credentials.admin}
 }
 const id='pdq_it_'+role,name='PDQ 联调 · '+profile.name
 const file=join(work,id+'.local')
 let user=(await api.admin('GET',accounts)).find(u=>u.id===id)
 if(!user&&!setup)throw Error('请先在专用实例使用 --setup 初始化角色')
 if(!existsSync(file)){
  assert.ok(!user&&setup,'已有同名账号，停止初始化')
  writeFileSync(file,randomBytes(22).toString('hex'),{flag:'wx',mode:0o600})
 }
 const password=readFileSync(file,'utf8').trim()
 if(!user)user=await api.admin('POST',accounts,{id,name,password,role})
 assert.ok(user.managed&&user.name===name&&user.roles.join()===role,'账号与测试样本不一致 '+id)
 assert.deepEqual(user.modules,expected[role])
 if(role!=='ordinary'){
  if(user.revision===1&&setup){
   assert.ok(!user.data.allModels&&!user.data.models?.length)
   user=await api.admin('PUT',accounts+'/'+id,{revision:1,roles:[role],modules:profile.modules,data:scope})
  }
  assert.equal(user.revision,2,'请保留专用测试账号的授权')
  assert.deepEqual(user.data.models,scope.models)
  assert.deepEqual(user.data.fields,scope.fields)
  assert.deepEqual(user.data.rows,scope.rows)
  assert.ok(!user.data.allModels&&!user.data.allTags&&!user.data.export&&!user.data.dlc)
 }
 return {id,password}
}

async function assetQuery(page){
 const context=page.context()
 await page.goto(baseURL)
 await page.waitForURL(devURL('home'))
 const input=page.getByRole('searchbox',{name:'全局搜索',exact:true})
 const submit=page.getByRole('search').filter({has:input}).getByRole('button',{name:'搜索',exact:true})
 const search=async()=>{await input.fill('ticket');await submit.click()}
 await search()
 await page.waitForURL(devURL('catalog'))
 assert.equal(context.pages().length,1,'工作台搜索资产应留在原标签')
 const results=page.locator('#results')
 await results.getByRole('heading',{name:'资产列表',exact:true}).waitFor()
 const ticket=results.getByRole('row').filter({has:page.getByText('ticket',{exact:true})})
 await ticket.getByText('门票售票明细',{exact:true}).waitFor()
 const tabs=page.getByRole('tablist',{name:'资产分类'})
 await tabs.getByRole('tab',{name:'数据模型'}).click()
 // 清空关键词后检查完整模型范围，避免关键词遮住越权条目。
 await page.getByRole('button',{name:'清除关键词',exact:true}).click()
 assert.deepEqual(await results.locator('tbody .c-name code').allTextContents(),scope.models)
 await tabs.getByRole('tab',{name:'数据标签'}).click()
 await results.getByText('没有找到匹配的资产',{exact:true}).waitFor()
 await search()
 await tabs.getByRole('tab',{name:'全部',exact:true,selected:true}).waitFor()
 await page.getByText('关键词：ticket',{exact:true}).waitFor()
 // 仅当前浏览器首个选项请求失败。没有 SQL 文件时也必须能重试。
 const options='**/api/pdq/queries/options*'
 await context.route(options,route=>route.fulfill({status:503,json:{error:'第一次连接失败'}}),{times:1})
 const submitted=[]
 const track=request=>{
  if(request.method()==='POST'&&request.url().endsWith('/api/pdq/queries'))submitted.push(request.url())
 }
 context.on('request',track)
 const query=await openModule(page,'query',()=>ticket.getByRole('button',{name:'模型查询',exact:true}).click())
 await query.getByRole('button',{name:/重新连接/}).click()
 await query.getByRole('button',{name:'模型查询',exact:true,pressed:true}).waitFor()
 assert.equal(await query.getByRole('combobox',{name:'数据模型',exact:true}).inputValue(),'ticket')
 assert.ok(await ticket.isVisible(),'原页保留资产搜索结果')
 context.off('request',track)
 assert.deepEqual(submitted,[],'重连只恢复选择，不能执行查询')
 return query
}

async function requestFromSQL(page,request,user,models){
 const path='pdg/session/requests'
 const directory=join(work,'screens','analysis')
 mkdirSync(directory,{recursive:true})
 const capture=name=>page.screenshot({path:join(directory,name+'.png'),animations:'disabled'})
 const mine=()=>request('GET',path+'?box=mine')
 const prior=await mine()
 const choices=[['day_trade','city'],['returned','scenic'],['month_plan','city'],['target','city']]
 const sample=choices.find(([code])=>!models[code]&&!prior.some(r=>r.kind==='model'&&r.asset===code&&['pending','approved'].includes(r.state)))
 assert.ok(sample,'没有可申请的未授权样本模型，请核对已有申请')
 const [asset,field]=sample
 const name='PDQ 权限联调 '+randomBytes(8).toString('hex')
 const file=page.getByRole('navigation',{name:'查询文件夹'}).getByText(name,{exact:true})
 const editor=page.locator('#editor .cm-content')
 const modal=page.getByRole('dialog',{name:'申请数据权限',exact:true})
 const click=(name,root=page)=>root.getByRole('button',{name,exact:true}).click()
 const cancel=async()=>{await click('取消',modal);await modal.waitFor({state:'hidden'})}
 async function run(sql,access){
  await editor.press('Control+End')
  await editor.press('Shift+Home')
  await page.keyboard.insertText(sql)
  const [done]=await Promise.all([
   page.waitForResponse(async r=>r.request().method()==='GET'&&r.url().startsWith(baseURL+'/api/pdq/queries/')&&(await r.json()).status==='failed'),
   editor.press('Control+Enter')
  ])
  assert.deepEqual((await done.json()).access,access,sql)
  if(access){
   await modal.waitFor()
   assert.ok(await modal.getByLabel(access.fields[0],{exact:true}).isChecked(),'应预选 SQL 中的缺权字段')
  }
  else{
   await page.locator('#result').getByText('失败',{exact:true}).first().waitFor()
   assert.equal(await modal.count(),0,sql)
  }
 }
 await click('SQL 查询')
 assert.equal(await file.count(),0)
 await click('新建查询',page.getByRole('group',{name:'即席目录'}))
 const title=page.getByLabel('新查询名称',{exact:true})
 await title.fill(name)
 await title.press('Enter')
 let submitting=false
 try{
  await file.waitFor()
  assert.ok((await editor.innerText()).includes(name),'只能在本次新建的查询文件中输入')
  assert.equal(await page.getByText('申请数据权限',{exact:true}).count(),0)
  await run('SELECT missing FROM ticket')
  await run('SELECT FROM ticket')
  await run('SELECT buyer FROM ticket',{kind:'field',asset:'ticket',fields:['buyer']})
  assert.equal(await modal.getByText('限定行范围',{exact:true}).count(),0)
  assert.equal(await modal.getByRole('checkbox').count(),1,'单个缺权字段无需全选')
  await capture('SQL缺少字段')
  await modal.getByLabel('使用用途').fill('   ')
  await click('提交申请',modal)
  await modal.getByRole('alert').filter({hasText:'填写用途'}).waitFor()
  assert.ok(await modal.getByLabel('buyer',{exact:true}).isChecked())
  await page.keyboard.press('Escape')
  await modal.waitFor({state:'hidden'})
  await editor.and(page.locator(':focus')).waitFor()
  const sql='SELECT '+field+' FROM '+asset
  const access={kind:'model',asset,fields:[field]}
  await run(sql,access)
  const original=await editor.innerText()
  await cancel()
  assert.equal(await editor.innerText(),original)
  await run(sql,access)
  const desktop=page.viewportSize()
  try{
   await page.setViewportSize({width:375,height:640})
   assert.ok(await modal.evaluate(el=>el.scrollWidth<=el.clientWidth&&el.getBoundingClientRect().right<=innerWidth))
   const duration=modal.getByLabel('有效期',{exact:true})
   await duration.click()
   await page.locator('.choice-list').getByRole('option',{name:'30 天',exact:true}).click()
   assert.equal(await duration.inputValue(),'30')
   await capture('SQL申请-375')
  }finally{await page.setViewportSize(desktop)}
  await capture('SQL申请模型')
  await modal.getByLabel('使用用途',{exact:true}).fill(name)
  submitting=true
  const [reply]=await Promise.all([
   page.waitForResponse(r=>r.request().method()==='POST'&&r.url().endsWith('/session/requests')),
   click('提交申请',modal)
  ])
  assert.equal(reply.status(),200)
  const submitted=await reply.json()
  await modal.waitFor({state:'hidden'})
  await page.getByText(/申请已提交/).first().waitFor()
  assert.equal(page.url(),devURL('query'))
  assert.equal(await editor.innerText(),original)
  const row=(await mine()).find(r=>r.id===submitted.id)
  assert.equal(row.owner,user.id)
  assert.equal(row.state,'pending')
  assert.equal(row.kind,'model')
  assert.equal(row.asset,asset)
  assert.deepEqual(row.fields,[field])
  assert.equal(row.days,30)
  assert.equal(row.reason,name)
  assert.deepEqual((await request('GET','pdq/queries/options')).models,models)
 }finally{
  try{
   // 即使页面丢失提交回执，也只能撤回本人本次新建的待审单。
   const pending=submitting&&(await mine()).find(r=>r.owner===user.id&&r.reason===name&&r.asset===asset&&r.kind==='model'&&
    r.state==='pending'&&!prior.some(old=>old.id===r.id))
   if(pending){
    const withdrawn=await request('POST',path+'/'+pending.id+'/withdraw',{})
    assert.equal(withdrawn.state,'withdrawn')
   }
  }finally{
   if(await modal.isVisible())await cancel()
   await file.click({button:'right'})
   const [removed]=await Promise.all([
    page.waitForResponse(r=>r.request().method()==='PUT'&&r.url().endsWith('/session/records')&&
     r.request().postDataJSON().changes.some(c=>c.name==='queryTasks'&&!c.rows.some(t=>t.values[0]===name))),
    page.getByRole('menuitem',{name:'删除',exact:true}).click()
   ])
   assert.ok(removed.ok())
   await file.waitFor({state:'detached'})
  }
 }
}

async function runModel(page){
 await page.locator('.query-tools .primary').click()
 const results=page.locator('#query-result tbody tr')
 await results.first().waitFor()
 return results.evaluateAll(rows=>rows.map(row=>[...row.querySelectorAll('.field-copy span')].map(v=>v.textContent)))
}
async function legacyQuery(page,expectedRows){
 const modules=page.getByRole('navigation',{name:'模块切换'})
 const tab=await openModule(page,'development',()=>modules.getByRole('link',{name:/^PDG /}).click())
 await tab.getByRole('button',{name:'新建目录内容',exact:true}).waitFor()
 assert.equal(await tab.getByRole('link',{name:'数据查询',exact:true}).count(),0)
 assert.equal(await tab.locator('a[href="#/projectQuery"]').count(),0)
 const count=tab.context().pages().length
 await tab.goto(baseURL+'/#/projectQuery')
 await tab.waitForURL(devURL('query'))
 await tab.getByRole('button',{name:'模型查询',exact:true}).click()
 assert.equal(tab.context().pages().length,count,'直接打开旧链接应在原标签转入 PDQ')
 assert.equal(await tab.getByRole('combobox',{name:'数据模型',exact:true}).inputValue(),'ticket')
 assert.deepEqual(await runModel(tab),expectedRows)
 await tab.close()
 console.log('PDG 开发目录移除数据查询，旧链接在 PDQ 复验授权两列两行')
}
async function check(role,browser){
 const profile=rules.roles[role]
 const login=await fixture(role,profile)
 const ctx=await browser.newContext({locale:'zh-CN',viewport:{width:1366,height:768}})
 const request=client(ctx.request)
 const hasQuery=role!=='ordinary'
 const edit=['admin','developer'].includes(role)
 const manage=role==='admin'||role==='superadmin'
 const ops=role==='ops'||role==='superadmin'
 const dev=role==='developer'
 const get=(route,ok)=>request('GET',route,undefined,{status:ok?200:403})
 try{
  const {user}=await request('POST','pdg/session',login)
  assert.deepEqual(user.roles,[role])
  assert.deepEqual(user.modules,expected[role])
  assert.deepEqual(user.features,profile.features)
  await get('pdg/session/requests?box=mine',true)
  await get(accounts,manage)
  await get('pdg/session/requests?box=review',manage)
  await get('pdg/session/requests?box=ops',ops)
  await get('pdg/releases?scope=mine',manage||dev)
  if(!manage)await request('POST','pdg/releases/pdq_it_nonexistent/approve',{comment:'test'},{status:403})
  if(!manage&&!dev)await request('POST','pdg/releases/pdq_it_nonexistent/deploy',{comment:'test'},{status:403})
  const modelBook=await get('pdt/metrics/models',hasQuery)
  const ai=await get('pdq/metrics/assist',hasQuery)
  await get('pdt/metrics/assist',edit||role==='superadmin')
  if(process.argv.includes('--ai')&&(edit||role==='superadmin')){
   assert.ok(ai.local&&ai.model==='pda-coder','只在本机联调模型上生成标签')
   const path='pdt/metrics/assist'
   const input={model:'ticket',question:'按售票点 poi 汇总金额 cents'}
   const {draft,tools}=await request('POST',path,input)
   if(ai.toolCalling){
    assert.deepEqual(tools.map(f=>f.tool),['list_fields'])
    assert.deepEqual(tools[0].items.map(t=>t.code),['ticket'])
    if(edit)assert.deepEqual(tools[0].items[0].fields,['poi','cents'])
   }
   assert.match(draft.replace(/\s+/g,' '),/^SELECT poi,\s*SUM\(cents\) AS tag_value FROM ticket GROUP BY poi$/i)
   if(edit){
    await request('POST',path,{...input,model:'day_trade'},{status:403})
    await request('POST',path,{...input,current:'SELECT buyer FROM ticket'},{status:403})
   }
  }
  if(role==='superadmin'){
   assert.ok(user.data.allModels&&user.data.allTags&&user.data.export&&user.data.dlc)
   assert.deepEqual(Object.keys(user.data.rows||{}),[])
   assert.deepEqual(Object.keys(user.data.fields||{}),[])
   assert.deepEqual(modelBook.models.map(m=>m.code).sort(),['codes','day_trade','month_plan','region','returned','target','ticket'])
   const book=await get('pdt/metrics',true)
   const visible=book.metrics.map(m=>m.code)
   for(const m of (await api.catalog()).metrics)assert.ok(visible.includes(m.code),'超管应包含联调开发者可用的 '+m.code)
   for(const m of book.metrics.filter(m=>m.code==='per')){
    const view=await request('POST','pdt/metrics/lineage',{kind:'metric',code:m.code})
    assert.deepEqual(view.upstream.map(n=>n.code),['net','buyers'])
   }
  }
  else if(hasQuery){
   assert.equal(modelBook.models.length,1)
   const [ticket]=modelBook.models
   assert.equal(ticket.code,'ticket')
   assert.equal(ticket.editable,false)
   assert.deepEqual(ticket.columns.map(c=>c.name),['poi','cents'])
   const preview=await request('POST','pdt/metrics/models/preview',{code:'ticket'})
   assert.deepEqual(preview.columns,['poi','cents'])
   assert.deepEqual(preview.rows,[['001','10000'],['002','5000']])
   await request('POST','pdt/metrics/models/preview',{code:'day_trade'},{status:403})
   await request('POST','pdt/metrics/models',{code:'ticket',stamp:ticket.stamp,revision:ticket.revision,business:'景区',domain:'受限'},{status:403})
   if(ai.enabled){
    await request('POST','pdq/metrics/assist',{question:'查询成交',model:'day_trade'},{status:403})
    const answer=await request('POST','pdq/metrics/assist',{chat:true,question:'按景区查退款金额和售票记录数'})
    assert.deepEqual(Object.keys(answer),['ask'])
    assert.doesNotMatch(answer.ask,/refund|returned|退款金额/)
   }
   await request('POST','pdt/metrics',{definition:{code:'limited_value',name:'受限口径',aggregate:'SUM',model:'ticket',field:'cents'},revision:0},{status:403})
   if(!edit)await request('POST','pdt/metrics/assist',{model:'ticket',question:'统计票价'},{status:403})
  }
  const opts=await get('pdq/queries/options',hasQuery)
  if(hasQuery){
   assert.equal(opts.mode,'starrocks')
   if(role!=='superadmin')assert.deepEqual(opts.models,{ticket:{name:'门票售票明细',fields:['poi','cents']}})
  }else await request('POST','pdq/queries',{sql:'SELECT 1',mode:'starrocks'},{status:403})
  const pdd=await get('pdd/endpoints',full===expected[role])
  if(full===expected[role])assert.equal(pdd.editable,edit||role==='superadmin')
  if(!edit&&role!=='superadmin'){
   await request('POST','pdd/endpoints/inspect',{},{status:403})
   await request('POST','pdd/metrics/publish',{},{status:403})
  }
  const errors=[]
  ctx.setDefaultTimeout(8000)
  ctx.on('page',tab=>tab.on('pageerror',err=>errors.push(err.message)))
  let page=await ctx.newPage()
  if(dev)page=await assetQuery(page)
  else await page.goto(devURL('query'))
  if(!hasQuery){
   await page.getByText(/没有权限/).first().waitFor()
   assert.equal(await page.locator('#editor').count(),0)
   await page.goto(devURL('home'))
   await page.locator('main').waitFor()
  }else if(role!=='superadmin'){
   if(!dev)await page.getByRole('button',{name:'模型查询',exact:true}).click()
   assert.equal(await page.getByRole('button',{name:'转为 API',exact:true}).count(),edit?1:0)
   assert.equal(await page.getByRole('checkbox',{name:'buyer'}).count(),0)
   const values=await runModel(page)
   assert.deepEqual(values,[['001','10000'],['002','5000']])
   assert.equal(await page.getByRole('button',{name:'申请导出',exact:true}).count(),0)
   if(dev){
    await requestFromSQL(page,request,user,opts.models)
    await legacyQuery(page,values)
   }
  }else{
   await page.getByRole('button',{name:'转为 API',exact:true}).waitFor()
   assert.deepEqual(Object.keys(opts.models).sort(),modelBook.models.map(m=>m.code).sort())
   assert.ok(opts.models.ticket.fields.includes('buyer'))
  }
  if(process.argv.includes('--ai')){
   await roleChat(page,request,role,ai,edit)
   if(!hasQuery||ai.toolCalling)await checkTools(page,request,role,ai,opts.models,full===expected[role]?pdd:null)
  }
  assert.deepEqual(errors,[])
  console.log(profile.name,'通过',role==='ordinary'?'工作台与本人申请':role==='superadmin'?'全部模型、字段与指标可见':edit?'受限两列两行，可转接口':'受限两列两行，禁止创建接口')
 }finally{
  try{await request('DELETE','pdg/session')}finally{await ctx.close()}
 }
}

let browser
try{
 assert.equal((await api.endpoints()).engine,'StarRocks')
 assert.ok((await api.admin('GET',accounts)).some(a=>a.id==='admin'&&a.name==='联调管理员'))
 browser=await chromium.launch({channel:process.env.PDA_TEST_BROWSER||'chrome',headless:true})
 for(const role of Object.keys(expected))await check(role,browser)
}finally{await browser?.close();await api.close()}
