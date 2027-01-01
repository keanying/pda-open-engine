/**
 * [INPUT]: 专用联调账号、可选本机模型与 PDS 授权的真实 StarRocks 表。
 * [OUTPUT]: 核对 PDT 和 PDQ 的分享标识、行操作与窗口适配。验证采集、标签试算、保存和批次。--ai 检验 PDQ 多语句、确认执行与撤销。
 * [POS]: 只写联调模型、首版标签和测试查询文件。不覆盖已有定义。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import {mkdirSync} from 'node:fs'
import {join} from 'node:path'
import {chromium} from 'playwright-core'
import {session,baseURL,work,definitions} from './starrocksClient.js'
import {model,daily,sample,checkModel,checkTag,getModel,job,apiId} from './pdtFixture.js'

const browser=await chromium.launch({channel:process.env.PDA_TEST_BROWSER||'chrome',headless:true})
const ctx=await browser.newContext({locale:'zh-CN',viewport:{width:1366,height:768}})
const page=await ctx.newPage()
const folder=join(work,'screens','pdt')
mkdirSync(folder,{recursive:true})
const errors=[]
page.on('pageerror',e=>errors.push(e.message))
page.setDefaultTimeout(9500)
let api
const dialog=page.locator('dialog[open]').last()
const button=(name,root=page)=>root.getByRole('button',{name,exact:true})
const label=(name,root=dialog)=>root.getByLabel(name,{exact:true})
const click=(name,root=dialog)=>button(name,root).click()
const row=code=>page.getByRole('row').filter({has:page.getByRole('cell',{name:code,exact:true})})
const other=item=>!!item.owner&&item.owner!=='alice'
const ready=()=>dialog.locator('fieldset:not([disabled])').waitFor()
const shown=text=>dialog.getByText(text,{exact:true}).first().waitFor()

async function capture(name,width,height){
  if(width)await page.setViewportSize({width,height})
  await page.evaluate(()=>document.fonts.ready)
  const overflow=await page.evaluate(()=>[document.documentElement,...document.querySelectorAll(
    'dialog[open],.definition,.model-inspect,.def-actions,.ai-draft,.semi-modal-h,.semi-modal-f,.model-link,.metric-picker .choices label'
  )].filter(el=>el.clientWidth&&el.scrollWidth>el.clientWidth+3).map(el=>[el.className,el.clientWidth,el.scrollWidth]))
  assert.deepEqual(overflow,[],name)
  await page.screenshot({path:join(folder,name+'.png'),animations:'disabled'})
}

async function directory(route,title){
  await page.goto(baseURL+'/#/'+route)
  await page.locator('#main h1').filter({hasText:title}).waitFor()
  await page.locator('#main .ledger').waitFor()
  assert.equal(await page.getByRole('button',{name:/^(个人目录|共享目录|共享指标|共享计算任务)$/}).count(),0,title)
}

async function checkRow(search,item,blocked){
  if(!item)return
  await label(search,page).fill(item.code)
  const entry=row(item.code)
  await entry.waitFor()
  const marks=entry.locator('td').first().getByText(/^已分享/)
  assert.equal(await marks.count(),Number(other(item)),item.code)
  if(other(item))assert.equal(await button(blocked,entry).count(),0,item.code+' 不应允许'+blocked)
}

async function collect(){
  await directory('models','模型管理')
  await label('查询物理模型',page).fill(model.code)
  const entry=row(model.code)
  await entry.waitFor()
  if(!(await getModel(api)).revision){
    await click('新建模型',page)
    await label('物理表').selectOption(model.code)
    assert.equal(await page.locator('dialog[open]').count(),1,'模型操作不能再次打开个人记录弹窗')
    await label('业务域').fill(model.business)
    await label('数据域').fill(model.domain)
    await capture('01-采集日成交')
    await click('创建模型')
    await entry.getByText(model.domain,{exact:true}).waitFor()
  }
  checkModel(await getModel(api))
  await click('每日成交',entry)
  await click('数据预览')
  await shown(sample)
  await capture('02-模型预览')
  await click('新建标签')
  await ready()
  assert.equal(await label('物理模型').inputValue(),model.code)
}

async function define(){
  const prior=(await api.catalog()).metrics.find(x=>x.code===daily.code)
  if(prior)checkTag(prior,daily)
  await label('标签名称').fill(daily.name)
  await label('标签编码').fill(prior?'pdt_daily_preview':daily.code)
  await label('单位').fill(daily.unit)
  await click('SQL 定义')
  const editor=label('标签 SQL')
  const initial=await editor.inputValue()
  await editor.fill('SELECT city, SUM(amount) FROM day_trade GROUP BY sold_on')
  await click('模型聚合')
  await click('继续编辑')
  assert.match(await editor.inputValue(),/GROUP BY sold_on/)
  await editor.fill('SELECT city, SUM(amount) FROM day_trade GROUP BY city')
  await click('模型聚合')
  await label('city 的维度名').fill('place')
  await label('聚合方式').selectOption('AVG')
  await click('SQL 定义')
  assert.match(await editor.inputValue(),/AVG\(amount\)/)
  await click('模型聚合')
  assert.equal(await label('city 的维度名').inputValue(),'place')
  await click('SQL 定义')
  await editor.fill(initial)
  const ai=await api.get('pdt/metrics/assist')
  const local=ai.local&&ai.model==='pda-coder'
  if(process.argv.includes('--ai'))assert.ok(local,'未启用本机 pda-coder，停止 AI 专项验证')
  async function ask(){
    await label('描述查询需求').fill('按城市和日期合计成交金额')
    await click('生成 SQL')
    await button('采用草稿',dialog).or(dialog.getByRole('alert')).first().waitFor({timeout:50000})
    assert.ok(await button('采用草稿',dialog).isVisible(),'AI 草稿未通过校验')
    assert.equal(await editor.inputValue(),initial)
    await capture('03-模型草稿')
    await click('采用草稿')
    assert.match(await editor.inputValue(),/SUM\(\s*amount\s*\)/i)
  }
  if(local){
    await click('AI小数')
    await ask()
  }else{
    await editor.fill('SELECT city, sold_on, SUM(amount) AS tag_value FROM day_trade GROUP BY city, sold_on')
  }
  await click('预览前 20 行')
  await ready()
  await shown(sample)
  await capture('04-标签预览',1040,740)
  await click('修改定义')
  if(local){
    await click('撤销本次修改')
    assert.equal(await editor.inputValue(),initial)
    assert.equal(await button('创建标签',dialog).isEnabled(),false)
    assert.equal(await label('附带当前语句').isChecked(),false)
    await ask()
    await click('预览前 20 行')
    await ready()
    await shown(sample)
  }
  if(!prior){
    await click('创建标签')
    await ready()
    await dialog.getByText(/指标版本已登记/).waitFor()
  }
  await click('关闭')
  checkTag((await api.catalog()).metrics.find(x=>x.code===daily.code),daily)
  console.log('日成交模型、六行预览、标签登记和版本通过',local?'实测本机 AI 与撤销':'使用手写 SQL')
}

async function catalogs(){
  const {models}=await api.get('pdt/metrics/models')
  await directory('domains','数据领域')
  await checkRow('查询物理模型',models.find(m=>!m.revision))
  await directory('sources','数据源管理')
  assert.equal(await page.getByRole('button',{name:/^(测试连接|同步数据源表)$/}).count(),0)
  await click('刷新表结构',page)
  await page.getByText('已核对授权表和字段结构',{exact:true}).waitFor()
  await checkRow('查询物理模型',models.find(m=>m.code===model.code))
  await checkRow('查询物理模型',models.find(other),'同步模型')
  await capture('04a-物理模型',1040,740)

  await page.goto(baseURL+'/#/query')
  const links=page.getByRole('navigation',{name:'可查询的模型'})
  await links.waitFor()
  assert.equal(await page.locator('#main').getByText(/^(个人目录|共享目录)$/).count(),0)
  const visible=await links.getByRole('button').evaluateAll(nodes=>nodes.map(n=>[
    n.querySelector('code').textContent,n.querySelector('small')?.textContent==='已分享'
  ]))
  const options=await api.get('pdq/queries/options')
  assert.deepEqual(visible.map(([code])=>code).sort(),Object.keys(options.models).sort())
  for(const [code,marked] of visible){
    assert.equal(marked,models.some(m=>m.code===code&&other(m)),code)
  }
  await capture('04b-即席目录')
}

async function follow(){
  const {metrics,jobs,services}=await api.catalog()
  await directory('tags','标签目录')
  await checkRow('查询标签',metrics.find(other),'编辑')
  await directory('definition','标签定义')
  await checkRow('查询标签',metrics.find(m=>m.code===daily.code))
  await capture('05-标签目录',900,720)
  const box=await button('组合查询',row(daily.code)).boundingBox()
  assert.ok(box&&box.x+box.width<=900,'窄桌面须直接显示组合查询')
  await capture('05-窄窗口',390,844)
  await page.setViewportSize({width:900,height:720})
  await click('组合查询',row(daily.code))
  await ready()
  assert.ok(await dialog.getByRole('checkbox',{name:daily.name,exact:true}).isChecked())
  const marked=await dialog.locator('.metric-picker label').filter({hasText:'已分享'}).locator('input[type=checkbox]')
    .evaluateAll(inputs=>inputs.map(input=>input.value).sort())
  assert.deepEqual(marked,metrics.filter(other).map(m=>m.code).sort())
  await capture('05a-选择指标')
  await click('查询指标')
  await ready()
  await dialog.getByText(/共 \d+ 行/).first().waitFor()
  await capture('06-即席查询',1440,900)
  await click('关闭')
  await directory('calculation','标签计算')
  await checkRow('查询计算任务',jobs.find(other),'立即计算')
  const task=jobs.find(x=>x.code===job.code)
  if(!task?.refresh?.batch)return
  await checkRow('查询计算任务',task,'立即计算')
  await click('查询结果',row(job.code))
  await ready()
  await click('查询指标')
  await ready()
  await shown(sample)
  await shown('0.07')
  await capture('07-批次查询')
  if(!services.some(s=>s.code===apiId&&s.subscribed))return
  await page.goto(baseURL+'/#/endpoints')
  await click('指标 API',page)
  await ready()
  await label('搜索接口').fill(apiId)
  await click('城市成交差额月报')
  await click('预览响应')
  await ready()
  await shown(sample)
  await shown('0.07')
  await capture('08-服务预览')
  console.log('PDQ 与 PDD 同批次金额预览通过')
}

async function assistQuery(){
  const name='PDT 联调 · AI 城市核对'
  const first='SELECT 1 AS pdt_before;'
  const original='SELECT city FROM day_trade'
  await page.goto(baseURL+'/#/query')
  await button('模型查询').waitFor()
  await page.getByText('StarRocks',{exact:true}).first().waitFor()
  const files=page.getByRole('navigation',{name:'查询文件夹'})
  const saved=files.getByText(name,{exact:true})
  const editor=page.locator('#editor .cm-content')
  if(await saved.count()){
    await saved.click()
    await editor.press('Control+End')
    const text=await editor.innerText()
    assert.ok(text.replace(/\s+/g,' ').trim().endsWith(first+' '+original),'已有测试文件被修改，停止编辑')
  }else{
    await click('新建查询',page.getByRole('group',{name:'即席目录'}))
    const input=label('新查询名称',page)
    await input.fill(name)
    await input.press('Enter')
    await editor.press('Control+End')
    await page.keyboard.insertText(first+'\n\n'+original)
    await editor.press('Control+s')
  }
  await editor.press('Control+End')
  const before=await editor.innerText()
  await click('AI小数',page)
  const panel=page.locator('#ai-panel')
  await label('AI 模型范围',panel).selectOption(model.code)
  await label('描述查询需求',panel).fill('按城市汇总成交金额，按成交总额降序排列')
  const sending=page.waitForRequest(r=>r.url()===baseURL+'/api/pdq/metrics/assist'&&r.method()==='POST')
  await click('生成 SQL',panel)
  const sent=(await sending).postDataJSON()
  assert.equal(sent.current,'')
  assert.equal(sent.model,model.code)
  await button('采用草稿',panel).waitFor({timeout:52000})
  assert.equal(await editor.innerText(),before)
  await editor.press('Control+Home')
  await click('采用草稿',panel)
  await panel.getByText(/光标已移到另一条语句/).waitFor()
  assert.equal(await editor.innerText(),before)
  await editor.press('Control+End')
  await click('采用草稿',panel)
  try{
    const edited=await editor.innerText()
    assert.ok(edited.includes(first))
    assert.match(edited,/SUM\(\s*amount\s*\)/i)
    await editor.press('Control+End')
    const result=page.waitForResponse(r=>r.url()===baseURL+'/api/pdq/queries'&&r.request().method()==='POST')
    await page.locator('.query-tools .primary').click()
    const call=await result
    assert.equal(call.status(),202)
    const job=await call.json()
    await page.locator('#query-result tbody tr').first().waitFor()
    const data=await api.get('pdq/queries/'+job.id+'/rows')
    assert.deepEqual(data.rows,[['昆明',sample],['贵阳','350.01'],['安顺','42.20']])
    await capture('09-AI城市核对')
  }finally{
    const synced=page.waitForResponse(r=>{
      const req=r.request()
      if(req.method()!=='PUT'||!r.url().endsWith('/session/records'))return false
      return req.postDataJSON().changes?.find(c=>c.name==='queryTasks')?.rows.some(
        t=>t.values[0]===name&&t.values[2].trimEnd().endsWith(first+'\n\n'+original)
      )
    })
    await click('撤销本次修改',panel)
    assert.equal(await editor.innerText(),before)
    await editor.press('Control+s')
    assert.ok((await synced).ok())
    await page.reload()
    await saved.click()
    await editor.press('Control+End')
    assert.equal(await editor.innerText(),before,'重新加载服务端保存的查询文件')
  }
  console.log('AI 小数在 PDQ 保留前一条 SQL，阻止光标错位，真实执行三行并撤销')
}

try{
  api=await session(ctx)
  await definitions(api)
  await collect()
  await define()
  await catalogs()
  await follow()
  if(process.argv.includes('--ai'))await assistQuery()
  assert.deepEqual(errors,[])
}catch(error){
  console.error('页面异常',errors,await page.getByRole('alert').allTextContents())
  await page.screenshot({path:join(folder,'failure.png')})
  throw error
}finally{await api?.close();await browser.close()}
