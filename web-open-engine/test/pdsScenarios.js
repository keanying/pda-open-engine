/**
 * [INPUT]: 本机独立 StarRocks 联调实例、受限的分析师账号和八角色测试中的管理员、运维账号。
 * [OUTPUT]: 验证 SQL 补列、模型申请、驳回、撤回、重跑、CSV 与 Excel 导出、回收和审计。核对审批资格、旧快照和行过滤。
 * [POS]: 复用 starrocksClient。只在 --setup 建立专用分析师。清理只触及本轮查询文件和单据。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import {randomBytes} from 'node:crypto'
import {existsSync, mkdirSync, readFileSync, writeFileSync} from 'node:fs'
import {join} from 'node:path'
import {chromium} from 'playwright-core'
import {baseURL, client, sql, work} from './starrocksClient.js'

const analyst = 'pds_it_analyst', manager = 'pdq_it_admin'
const accounts = 'pdg/session/accounts', requests = 'pdg/session/requests'
const run = '权限联调 ' + randomBytes(6).toString('hex')
const statement = 'SELECT poi, buyer, cents FROM ticket ORDER BY poi'
const screens = join(work, 'screens', 'pds')
const credential = id => join(work, id + '.local')
const scope = {models:['ticket'], fields:{ticket:['poi','cents']}, rows:{ticket:{field:'poi', values:['001','002']}}, export:true}
const btn = (root, name) => root.getByRole('button', {name, exact:true})
const field = (root, name) => root.getByLabel(name, {exact:true})
const capture = (page, id) => page.screenshot({path:join(screens, id + '.png'), animations:'disabled'})
const signers = [], errors = []
mkdirSync(screens, {recursive:true})

async function prepare(admin) {
  const directory = await admin('GET', accounts)
  assert.ok(directory.some(u => u.id==='admin' && u.name==='联调管理员'), '仅允许独立联调实例')
  const setup = process.argv.includes('--setup'), name = 'PDS 联调 · 分析师'
  let user = directory.find(u => u.id===analyst)
  if (!user) {
    assert.ok(setup, '请先在本机独立实例使用 --setup')
    if (!existsSync(credential(analyst))) {
      writeFileSync(credential(analyst), randomBytes(22).toString('hex'), {flag:'wx', mode:0o600})
    }
    user = await admin('POST', accounts, {id:analyst, name, role:'analyst', password:readFileSync(credential(analyst),'utf8').trim()})
  }
  assert.ok(user.managed && user.name===name && user.roles.join()==='analyst', '已有账号不符，停止测试')
  if (user.revision===1 && setup) {
    assert.ok(!user.data.allModels && !user.data.models?.length && !user.data.export)
    user = await admin('PUT', accounts+'/'+analyst, {revision:1, roles:user.roles, modules:user.modules, data:scope})
  }
  assert.equal(user.revision, 2)
  for (const [key,value] of Object.entries(scope)) assert.deepEqual(user.data[key], value)
  assert.ok(!user.data.dlc && !user.data.allModels && !user.data.allTags && !user.data.tags?.length)
}

async function login(browser, id, role) {
  const ctx = await browser.newContext({locale:'zh-CN', viewport:{width:1366,height:810}})
  const api = client(ctx.request)
  const {user} = await api('POST', 'pdg/session', {id, password:readFileSync(credential(id),'utf8').trim()})
  signers.push(api)
  assert.deepEqual(user.roles, [role])
  const page = await ctx.newPage()
  page.setDefaultTimeout(8000)
  page.on('pageerror', e => errors.push(e.message))
  return {page, api}
}

async function reply(page, suffix, trigger, status=200) {
  const [response] = await Promise.all([
    page.waitForResponse(r => r.request().method()==='POST' && r.url().endsWith(suffix)),
    trigger()
  ])
  assert.equal(response.status(), status, suffix)
  // 即使页面误刷新中断了响应体，也要进入 finally 释放本轮临时授权。
  let timeout
  try {
    return await Promise.race([response.json(), new Promise((_, reject) => {
      timeout = setTimeout(() => reject(new Error('响应体超时 '+suffix)), 8000)
    })])
  } finally { clearTimeout(timeout) }
}

async function handle(page, row, action, label, comment) {
  const entry = page.getByRole('row').filter({has:page.getByText(row.reason, {exact:true})})
  await btn(entry, label).click()
  const dialog = page.getByRole('dialog')
  await dialog.getByText(row.id, {exact:true}).waitFor()
  const confirm = btn(dialog, '确认'+label)
  if (['revoke','reject'].includes(action)) assert.ok(await confirm.isDisabled())
  if (row.kind==='model') await dialog.getByText(row.fieldOnly?'追加字段 buyer · 保持原行范围':'city · 全部行', {exact:true}).waitFor()
  if (row.kind==='export') await dialog.getByText(row.fields.join('、'), {exact:true}).waitFor()
  if (comment) await field(dialog,'处理意见').fill(comment)
  if (action==='download') {
    const [file] = await Promise.all([page.waitForEvent('download'),confirm.click()])
    assert.ok(file.suggestedFilename().endsWith(row.format==='CSV'?'.csv':'.xml'))
    const result = readFileSync(await file.path(),'utf8')
    await file.delete()
    return result
  }
  const res = await reply(page, '/'+row.id+'/'+action, () => confirm.click())
  await dialog.waitFor({state:'hidden'})
  assert.equal(res.trail.at(-1).actor, manager)
  assert.equal(res.trail.at(-1).comment, comment)
  return res
}

const permissions = id => requests+'/'+id
const mine = api => api('GET', requests+'?box=mine')
const ledger = 'pdg/session/data-audit'
async function verifyAudit({review,admin,api,ops,denied,grant,result,exp,again}) {
  for (const viewer of [api,ops]) await viewer('GET', ledger, undefined, {status:403})
  const eventsFor = async key => (await admin('GET',ledger+'?key='+key)).entries
  const permitted = (action,actor=analyst) => row => row.action===action && row.actor===actor && row.result==='success'
  for (const id of [denied.id,again.id]) {
    const [rejected] = await eventsFor(id)
    assert.equal(rejected.action,'query')
    assert.equal(rejected.object,'ticket')
    assert.equal(rejected.result,'denied')
    assert.equal(rejected.rows,0)
  }
  const orders = await eventsFor(grant.id)
  assert.ok(orders.some(permitted('submit')))
  assert.ok(orders.some(permitted('approve',manager)))
  assert.ok(orders.some(permitted('revoke',manager)))
  assert.ok(orders.every(row=>row.requestId===grant.id && row.kind==='field' && row.account===analyst))
  const timeline = await eventsFor(result.id)
  const query = timeline.find(permitted('query'))
  assert.equal(query.kind,'starrocks')
  assert.equal(query.object,'ticket')
  assert.equal(query.fields,3)
  assert.equal(query.rows,2)
  assert.ok(timeline.every(row=>row.queryId===result.id && row.account===analyst))
  const downloads = timeline.filter(row=>row.action==='download' && row.requestId===exp.id)
  assert.equal(downloads.filter(permitted('download')).length,1)
  assert.deepEqual(downloads.filter(r=>r.result==='denied').map(r=>r.actor).sort(),[analyst,analyst,manager,'pdq_it_ops'].sort())
  assert.ok(downloads.every(row=>row.kind==='export' && row.fields===2 && row.rows===2 && row.object==='CSV'))
  assert.doesNotMatch(JSON.stringify([orders,timeline]),/SELECT |buyer|10000|核对售票点|权限联调/i)
  await review.goto(baseURL+'/#/audit')
  await btn(review,'查询与审批').click()
  const key = field(review,'账号或编号')
  await key.fill(result.id)
  await key.press('Enter')
  const table = review.getByRole('table',{name:'查询与审批记录'})
  const entry = table.getByRole('row').filter({hasText:'StarRocks'}).filter({hasText:result.id.slice(0,8)})
  await entry.getByText(/2 行 · 3 列/).waitFor()
  await table.getByRole('button',{name:'申请 '+exp.id.slice(0,8)}).first().click()
  await entry.waitFor({state:'detached'})
  assert.equal(await key.inputValue(),exp.id)
  assert.equal(await table.locator('tbody tr').count(),timeline.length-1)
  await capture(review,'03-导出审计')
  await review.setViewportSize({width:375,height:750})
  assert.ok(await review.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),'窄屏页面横向溢出')
  await capture(review,'04-窄屏审计')
  await review.setViewportSize({width:1366,height:810})
  console.log('5. 审计区分拒绝和成功，按查询编号关联导出，按单号复查下载和审批，记录不含 SQL 及行值')
}

async function verifyModelFlow({page,editor,modal,review,admin,api,execute,options,oldFile}) {
  const changeSQL = async statement => {
    await editor.press('Control+End')
    await editor.press('Shift+Home')
    await page.keyboard.insertText(statement)
  }
  const request = async purpose => {
    await execute()
    await modal.waitFor()
    assert.ok(await field(modal,'city').isChecked())
    await field(modal,'使用用途').fill(run+' '+purpose)
    const order = await reply(page,'/session/requests',()=>btn(modal,'提交申请').click())
    await modal.waitFor({state:'hidden'})
    assert.ok(!order.fieldOnly && order.asset==='day_trade')
    assert.deepEqual(order.fields,['city'])
    return order
  }
  const cities = 'SELECT city FROM day_trade GROUP BY city ORDER BY city'
  await changeSQL(cities)
  const rejected = await request('首次申请')
  await review.goto(baseURL+'/#/review')
  const decision = await handle(review,rejected,'reject','驳回','补充对账周期')
  assert.equal(decision.state,'rejected')
  assert.equal((await options()).models.day_trade,undefined)
  const withdrawn = await request('主动撤回')
  await api('POST',permissions(withdrawn.id)+'/withdraw',{})
  await admin('POST',permissions(withdrawn.id)+'/approve',{}, {status:409})
  const grant = await request('城市去重核对')
  await btn(review,'刷新').click()
  const granted = await handle(review,grant,'approve','通过','逐月核对')
  assert.deepEqual((await options()).models.day_trade.fields,['city'])
  const result = await execute()
  await page.locator('#query-result tbody tr').first().waitFor()
  const actual = await page.locator('#query-result tbody .field-copy span').allTextContents()
  assert.deepEqual(actual,sql(cities+';').split('\n'))
  assert.equal(actual.length,3)
  await api('GET',oldFile,undefined,{status:403})
  console.log('6. 缺模型申请经驳回、撤回后重新提交，审批仅开放城市列，去重结果与 StarRocks 相同')

  await btn(page,'申请导出').click()
  await field(page,'文件格式').click()
  await page.locator('.choice-list').getByRole('option',{name:'Excel XML',exact:true}).click()
  await field(page,'导出用途').fill(run+' 城市列表')
  const sheet = await reply(page, '/'+result.id+'/exports', ()=>btn(page,'提交审批').click())
  assert.equal(sheet.format,'Excel')
  assert.ok(sheet.until<=granted.until)
  await btn(review,'刷新').click()
  await handle(review,sheet,'approve','通过','仅核对城市')
  await btn(page,'刷新').click()
  const xml = await handle(page,sheet,'download','下载')
  assert.ok(xml.includes('<Workbook') && xml.includes('>city<') && actual.every(city=>xml.includes('>'+city+'<')))
  assert.equal(xml.match(/<Row>/g).length,4)
  await review.goto(baseURL+'/#/revoke')
  await handle(review,sheet,'revoke','回收','文件已核对')
  await api('GET',permissions(sheet.id)+'/download',undefined,{status:403})
  await api('GET','pdq/queries/'+result.id+'/rows')
  await page.goto(baseURL+'/#/query')
  await btn(page,'模型查询').waitFor()
  await changeSQL('SELECT amount FROM day_trade')
  await execute()
  await page.getByText(/该模型已有临时授权/).waitFor()
  assert.ok(!await modal.isVisible())
  await handle(review,grant,'revoke','回收','城市核对完成')
  assert.equal((await options()).models.day_trade,undefined)
  await api('GET','pdq/queries/'+result.id+'/rows',undefined,{status:404})
  for (const [row,action] of [[rejected,'reject'],[withdrawn,'withdraw'],[sheet,'revoke']]) {
    const log = await admin('GET',ledger+'?key='+row.id+'&action='+action)
    assert.equal(log.entries.length,1)
    assert.equal(log.entries[0].result,'success')
  }
  console.log('7. Excel XML 只含获批列，单独回收文件不影响查询，回收模型后旧快照失效')
}

async function check(browser) {
  const {page:review,api:admin} = await login(browser, manager, 'admin')
  assert.equal((await admin('GET','pdq/queries/options')).mode,'starrocks')
  await prepare(admin)
  const {page,api} = await login(browser, analyst, 'analyst')
  const {api:ops} = await login(browser,'pdq_it_ops','ops')
  const previous = new Set((await mine(api)).map(r=>r.id))
  const options = () => api('GET','pdq/queries/options')
  assert.deepEqual((await options()).models.ticket.fields, scope.fields.ticket, '请先核对该测试账号的临时授权')
  const editor = page.locator('#editor .cm-content')
  const file = page.getByRole('navigation',{name:'查询文件夹'}).getByText(run,{exact:true})
  const modal = page.getByRole('dialog', {name:'申请数据权限', exact:true})
  const execute = () => reply(page,'/pdq/queries',()=>editor.press('Control+Enter'),202)
  await page.goto(baseURL+'/#/query')
  await btn(page,'模型查询').waitFor()
  assert.equal(await file.count(),0)
  await btn(page.getByRole('group',{name:'即席目录'}),'新建查询').click()
  const title = field(page,'新查询名称')
  await title.fill(run)
  await title.press('Enter')
  try {
    await file.waitFor()
    assert.ok((await editor.innerText()).includes(run))
    await editor.press('Control+End')
    await editor.press('Shift+Home')
    await page.keyboard.insertText(statement)
    const original = await editor.innerText()
    const denied = await execute()
    await modal.waitFor()
    assert.ok(await field(modal,'buyer').isChecked())
    assert.equal(await modal.getByRole('checkbox').count(),1)
    await field(modal,'使用用途').fill(run+' 补列')
    await capture(page,'01-手写SQL申请')
    const grant = await reply(page,'/session/requests',()=>btn(modal,'提交申请').click())
    await modal.waitFor({state:'hidden'})
    assert.ok(grant.fieldOnly && grant.state==='pending' && grant.owner===analyst)
    assert.deepEqual(grant.fields,['buyer'])
    assert.ok(!JSON.stringify(grant).includes(statement))
    assert.equal(await editor.innerText(), original)
    await api('POST', permissions(grant.id)+'/approve', {}, {status:403})
    await ops('POST', permissions(grant.id)+'/approve', {}, {status:403})
    await api('GET',requests+'?box=review',undefined,{status:403})
    await api('POST', requests, {kind:'model',asset:'ticket',fields:['buyer'],reason:run,days:7},{status:409})
    await execute()
    await page.getByText('该模型已有申请审批中，通过后请重新运行。',{exact:true}).waitFor()
    assert.ok(!await modal.isVisible())
    console.log('1. 分析师缺列时原地申请，禁止重复提交、自批和运维代批')
    await review.goto(baseURL+'/#/review')
    await btn(review,'数据与导出审批').waitFor()
    const approved = await handle(review,grant,'approve','通过','仅追加买家字段')
    assert.equal(approved.state,'approved')
    await admin('POST',permissions(grant.id)+'/approve',{}, {status:409})
    await api('GET','pdq/queries/'+denied.id,undefined,{status:404})
    assert.deepEqual((await options()).models.ticket.fields.slice().sort(), ['buyer','cents','poi'])
    // 模拟申请人一直停留在编辑器。不能依赖切换窗口才发现审批通过。
    const submits = []
    page.on('request', req => { if (req.method()==='POST' && req.url().endsWith('/pdq/queries')) submits.push(req.url()) })
    assert.equal(await editor.innerText(),original)
    const result = await execute()
    await page.locator('#query-result tbody tr').first().waitFor()
    const values = await page.locator('#query-result tbody tr').evaluateAll(rows=>rows.map(row=>[...row.querySelectorAll('.field-copy span')].map(v=>v.textContent)))
    const expected = sql("SELECT poi,buyer,cents FROM ticket WHERE poi IN ('001','002') ORDER BY poi;").split('\n').map(row=>row.split('\t'))
    assert.deepEqual(values,expected)
    assert.equal(values.length,2)
    assert.equal(submits.length,1)
    assert.equal(await editor.innerText(),original)
    await capture(page,'02-获批重查')
    console.log('2. 原文件重跑同一条 SQL，核对列与 2 行范围')
    const url = 'pdq/queries/'+result.id
    const payload = {columns:[0,0],format:'CSV',reason:run}
    await api('POST', url+'/exports', payload,{status:422})
    await btn(page,'申请导出').click()
    await field(page,'buyer').uncheck()
    await field(page,'导出用途').fill(run+' 导出')
    const exp = await reply(page, '/'+result.id+'/exports', ()=>btn(page,'提交审批').click())
    assert.deepEqual(exp.fields,['poi','cents'])
    assert.equal(exp.total,2)
    const getFile = permissions(exp.id)+'/download'
    await api('GET',getFile,undefined,{status:403})
    await api('POST',permissions(exp.id)+'/approve',{}, {status:403})
    await ops('POST',permissions(exp.id)+'/approve',{}, {status:403})
    await admin('GET',url+'/rows',undefined,{status:404})
    await review.getByRole('button',{name:/刷新/}).click()
    await handle(review,exp,'approve','通过','核对售票点金额')
    await admin('GET',getFile,undefined,{status:403})
    await ops('GET',getFile,undefined,{status:403})
    await page.getByRole('button',{name:/刷新/}).click()
    const csv = await handle(page,exp,'download','下载')
    assert.equal(csv,'\ufeff"poi","cents"\r\n"001","10000"\r\n"002","5000"')
    console.log('3. 导出单独审批，通过前不能下载，通过后仅本人可取两列 CSV')
    await review.goto(baseURL+'/#/revoke')
    await handle(review,grant,'revoke','回收','核对结束')
    await api('GET',url+'/rows',undefined,{status:404})
    await api('POST',url+'/exports',payload,{status:409})
    await api('GET',getFile,undefined,{status:403})
    const records = await mine(api)
    assert.equal(records.find(r=>r.id===exp.id).state,'invalid')
    assert.equal(records.find(r=>r.id===grant.id).state,'revoked')
    assert.deepEqual((await options()).models.ticket.fields,scope.fields.ticket)
    await page.goto(baseURL+'/#/query')
    await btn(page,'模型查询').waitFor()
    assert.equal(await editor.innerText(),original)
    const again = await execute()
    await modal.waitFor()
    await btn(modal,'取消').click()
    console.log('4. 回收后旧查询、再导出和下载均失效，执行同一条 SQL 再次提示补列')
    await verifyAudit({review,admin,api,ops,denied,grant,result,exp,again})
    await verifyModelFlow({page,editor,modal,review,admin,api,execute,options,oldFile:getFile})
  } catch (e) {
    console.warn('当前路由',page.url().split('#')[1],review.url().split('#')[1],errors)
    await Promise.allSettled([capture(page,'异常-申请人'),capture(review,'异常-审批人')])
    throw e
  } finally {
    // 始终按账号、批次、既有单号和状态限定清理范围。
    for (const r of await mine(api)) {
      if (previous.has(r.id) || r.owner!==analyst || !r.reason.startsWith(run+' ')) continue
      if (r.state==='pending') await api('POST',permissions(r.id)+'/withdraw',{})
      if (r.state==='approved') await admin('POST',permissions(r.id)+'/revoke',{comment:'本轮联调结束'})
    }
    if (page.url()!==baseURL+'/#/query' || !await file.isVisible()) await page.goto(baseURL+'/#/query')
    if (await modal.isVisible()) await btn(modal,'取消').click()
    await file.click({button:'right'})
    const [removed] = await Promise.all([
      page.waitForResponse(r=>r.request().method()==='PUT' && r.url().endsWith('/session/records') &&
        r.request().postDataJSON().changes.some(c=>c.name==='queryTasks' && !c.rows.some(t=>t.values[0]===run))),
      page.getByRole('menuitem',{name:'删除',exact:true}).click()
    ])
    assert.ok(removed.ok())
  }
  assert.deepEqual(errors,[])
}

const browser = await chromium.launch({channel:process.env.PDA_TEST_BROWSER||'chrome',headless:true})
try { await check(browser) }
finally {
  try { await Promise.allSettled(signers.map(api=>api('DELETE','pdg/session'))) }
  finally { await browser.close() }
}
