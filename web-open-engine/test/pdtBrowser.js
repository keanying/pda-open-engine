/**
 * [INPUT]: 专用联调账号、可选本机模型与 PDS 授权的真实 StarRocks 表。starrocksClient 提供独立 SQL 对账。
 * [OUTPUT]: 核对 PDT 资产分享、口径、血缘与预填问数。--ai 检验 PDQ 文件对话重开、写入与中止、撤销、混合查询四轮追问、买家去重与版本冲突。
 * [POS]: 只写联调模型、首版标签和测试查询文件。不覆盖已有定义。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import {mkdirSync} from 'node:fs'
import {join} from 'node:path'
import {chromium} from 'playwright-core'
import {session,baseURL,devURL,openModule,work,definitions,sql} from './starrocksClient.js'
import {model,daily,sample,checkModel,checkTag,getModel,job,apiId} from './pdtFixture.js'

const browser=await chromium.launch({channel:process.env.PDA_TEST_BROWSER||'chrome',headless:true})
const ctx=await browser.newContext({locale:'zh-CN',viewport:{width:1366,height:768}})
const errors=[]
ctx.on('page',tab=>tab.on('pageerror',e=>errors.push(e.message)))
ctx.setDefaultTimeout(9500)
const page=await ctx.newPage()
const folder=join(work,'screens','pdt')
mkdirSync(folder,{recursive:true})
let api
const dialog=page.locator('dialog[open]').last()
const button=(name,root=page)=>root.getByRole('button',{name,exact:true})
const label=(name,root=dialog)=>root.getByLabel(name,{exact:true})
const click=(name,root=dialog)=>button(name,root).click()
const row=code=>page.getByRole('row').filter({has:page.getByRole('cell',{name:code,exact:true})})
const other=item=>!!item.owner&&item.owner!=='alice'
const ready=()=>dialog.locator('fieldset:not([disabled])').waitFor()
const shown=(text,root=dialog)=>root.getByText(text,{exact:true}).first().waitFor()

async function capture(name,width,height,target=page){
  if(width)await target.setViewportSize({width,height})
  await target.evaluate(()=>document.fonts.ready)
  const overflow=await target.evaluate(()=>[document.documentElement,...document.querySelectorAll(
    'dialog[open],.definition,.lineage .graph,.lineage .semi-modal-b,.model-inspect,.def-actions,.ai-draft,.semi-modal-h,.semi-modal-f,.query-tools,.metric-picker .choices label'
  )].filter(el=>el.clientWidth&&el.scrollWidth>el.clientWidth+3).map(el=>[el.className,el.clientWidth,el.scrollWidth]))
  assert.deepEqual(overflow,[],name)
  await target.screenshot({path:join(folder,name+'.png'),animations:'disabled'})
}

async function directory(route,title){
  await page.goto(devURL(route))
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

  await page.goto(devURL('query'))
  const actions=page.getByRole('group',{name:'即席目录'})
  for(const name of ['新建查询','新建文件夹'])await button(name,actions).waitFor()
  await button('模型查询').waitFor()
  assert.equal(await page.locator('#main').getByText(/^(个人目录|共享目录|SQL 文件)$/).count(),0)
  assert.equal(await page.getByRole('navigation',{name:'可查询的模型'}).count(),0)
  assert.equal(await page.locator('#editor').getByText('申请数据权限',{exact:true}).count(),0)
  await capture('04b-即席目录')
  await click('模型查询',page)
  const select=page.getByRole('combobox',{name:'数据模型',exact:true})
  await select.waitFor()
  const visible=await select.locator('option').evaluateAll(nodes=>nodes.map(n=>[n.value,n.textContent.endsWith(' · 已分享')]))
  const options=await api.get('pdq/queries/options')
  assert.deepEqual(visible.map(([code])=>code).sort(),Object.keys(options.models).sort())
  for(const [code,marked] of visible){
    assert.equal(marked,models.some(m=>m.code===code&&other(m)),code)
  }
  await click('SQL 查询',page)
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
  await page.goto(devURL('endpoints'))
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

const panel=page.locator('#ai-panel')
const chat=panel.getByRole('log')
async function askQuery(question,action,target=page){
  const panel=target.locator('#ai-panel')
  const chat=panel.getByRole('log')
  const input=label('描述查询需求',panel)
  await input.fill(question)
  const [reply]=await Promise.all([
    target.waitForResponse(r=>r.url()===baseURL+'/api/pdq/metrics/assist'&&r.request().method()==='POST',{timeout:70000}),
    click('发送',panel)
  ])
  assert.equal(reply.status(),200)
  await chat.getByText(question,{exact:true}).waitFor()
  await button(action,chat).last().waitFor()
  const answer=await reply.json()
  if(answer.query){
    assert.match(answer.draft||'',/^(WITH|SELECT)\s/i,answer.sqlNotice)
    assert.doesNotMatch(answer.draft,/pda_sr_analytics/)
    assert.ok(answer.steps?.length,'展示已核验的指标计算步骤')
  }
  const [box,field]=await Promise.all([chat.boundingBox(),input.boundingBox()])
  assert.ok(box&&field&&box.y+box.height<=field.y+1,'输入区应在对话记录下方')
  return {sent:reply.request().postDataJSON(),answer}
}

async function verifyLineage(ai){
  await directory('tags','标签目录')
  await label('查询标签',page).fill('per')
  await click('人均净支付',row('per'))
  await shown('人均净支付 = 净支付 ÷ 买家数')
  await shown('ticket.cents')
  await shown('ticket.buyer')
  await shown('returned.cents')
  await capture('14-人均净支付口径',1440,900)
  await dialog.locator('.uses summary').click()
  await shown('景区净支付 · 实时')
  await shown('景区净支付 · 每分钟')
  await capture('15-服务与任务',390,844)
  assert.ok(await dialog.evaluate(el=>{
    const box=el.getBoundingClientRect(),footer=el.querySelector('footer').getBoundingClientRect()
    return footer.bottom<=box.bottom+1&&box.bottom<=window.innerHeight+1&&el.scrollHeight<=el.clientHeight+1
  }),'窄屏固定操作栏，引用列表在正文内滚动')
  await click('上游 净支付')
  await shown('净支付 = 支付金额 − 退款金额')
  await click('上游 支付金额')
  await dialog.getByText('查看聚合 SQL 示例').click()
  await dialog.locator('pre').filter({hasText:'SUM(cents)'}).waitFor()
  await capture('16-支付聚合',1440,900)
  await click('上游 门票售票明细')
  const filter=label('按来源字段筛选')
  assert.equal(await filter.inputValue(),'cents')
  assert.equal(await button('下游 买家数',dialog).count(),0)
  await filter.selectOption('buyer')
  await click('下游 买家数')
  await shown('买家数 = 去重计数（ticket.buyer）')
  await click('返回上一步')
  assert.equal(await filter.inputValue(),'buyer')
  await filter.selectOption('poi')
  await button('下游 支付金额',dialog).waitFor()
  await capture('17-字段反查')
  await click('下游 买家数')
  await click('下游 人均净支付')
  await shown('人均净支付 = 净支付 ÷ 买家数')
  console.log('PDT 组合公式、聚合 SQL、来源字段、分组字段、双向跳转和发布引用通过')
  if(!ai){await click('关闭');return}

  const calls=[]
  const observe=req=>{
    if(req.method()==='POST'&&req.url().startsWith(baseURL+'/api/pdq/metrics/'))calls.push(req.url().split('/').at(-1))
  }
  ctx.on('request',observe)
  try{
    const target=await openModule(page,'query',()=>click('问 AI 小数'))
    const panel=target.locator('#ai-panel')
    const chat=panel.getByRole('log')
    const details=target.locator('dialog[open]').last()
    const input=label('描述查询需求',panel)
    await input.waitFor()
    assert.equal(await input.inputValue(),'查看人均净支付')
    assert.deepEqual(calls,[],'从 PDT 只预填，不发送')
    const selected=await askQuery(await input.inputValue(),'运行查询',target)
    assert.equal(selected.sent.selected.code,'per')
    assert.deepEqual(selected.answer.query.metrics,['per'])
    assert.deepEqual(selected.answer.query.versions,selected.sent.selected.versions)
    assert.deepEqual(calls,['assist'],'原样发送只生成方案，等待点击运行')
    const first=await askQuery('它是怎么算的？','查看血缘',target)
    assert.deepEqual(first.answer.lineage.upstream.map(n=>n.code),['net','buyers'])
    assert.equal(await chat.getByText(/来源 · .*ticket\.cents.*returned\.cents/).count(),1)
    assert.deepEqual(calls,['assist','assist'],'问口径不查数据')
    await click('查看血缘',chat)
    await shown('人均净支付 = 净支付 ÷ 买家数',details)
    await click('关闭',details)
    const next=await askQuery('按城市看','运行查询',target)
    assert.deepEqual(next.sent.previous.query.versions,first.answer.lineage.versions)
    assert.deepEqual(next.answer.query.metrics,['per'])
    assert.equal(next.answer.query.hierarchy.level,'city')
    await button('查看人均净支付的口径与血缘',chat).last().click()
    await shown('人均净支付 = 净支付 ÷ 买家数',details)
    await click('关闭',details)
    assert.deepEqual(calls,['assist','assist','lineage','assist','lineage'])
    await click('运行查询',chat)
    const rows=target.locator('#query-result .metric-rows tbody tr')
    await rows.first().waitFor()
    const actual=await rows.evaluateAll(trs=>trs.map(tr=>Array.from(tr.cells,td=>td.textContent.trim())).sort())
    // 先按城市分别聚合，再关联退款，避免一笔退款抵扣多次。
    const expected=sql(`SELECT t.province,t.city,CAST((t.paid-COALESCE(r.refund,0))/t.buyers AS BIGINT)
      FROM (SELECT g.province,g.city,SUM(t.cents) paid,COUNT(DISTINCT t.buyer) buyers
            FROM ticket t JOIN codes c ON t.poi=c.poi JOIN region g ON c.scenic=g.scenic
            GROUP BY g.province,g.city) t
      LEFT JOIN (SELECT g.province,g.city,SUM(r.cents) refund FROM returned r JOIN region g ON r.scenic=g.scenic
                 GROUP BY g.province,g.city) r ON t.province=r.province AND t.city=r.city;`)
    assert.deepEqual(actual,expected.split('\n').map(line=>line.split('\t')).sort())
    assert.equal(calls.filter(path=>path==='query').length,1)
    await target.mouse.move(0,0)
    await capture('18-问口径后按城市查询',1620,960,target)
    await target.close()
    console.log('PDQ 追问沿用人均净支付版本。确认后与按城市独立去重、扣退款的 SQL 对账通过')
  }finally{ctx.off('request',observe)}
}

async function mixedQuery(){
  await click('新对话',panel)
  const history=[],runs=[]
  const observe=req=>{
    if(req.method()==='POST'&&req.url()===baseURL+'/api/pdq/metrics/query')runs.push(req.postDataJSON())
  }
  async function ask(question,metrics=['refund']){
    const before=runs.length
    const {sent,answer}=await askQuery(question,'运行查询')
    assert.equal(runs.length,before,'确认前不执行混合查询')
    assert.deepEqual(sent.history,history.slice(-2))
    history.push(question)
    assert.ok(!sent.model&&!sent.current,'新对话自动选择范围，不附带先前的模型和 SQL')
    assert.deepEqual(answer.query?.metrics,metrics)
    assert.deepEqual(answer.measures?.map(({model,field,aggregate})=>[model,field,aggregate]),[['ticket','poi','COUNT']])
    return answer
  }
  async function run(){
    const before=runs.length
    await click('运行查询',chat)
    const rows=page.locator('#query-result .metric-rows tbody tr')
    await rows.first().waitFor()
    assert.equal(runs.length,before+1)
    assert.match(await page.locator('#editor .cm-content').innerText(),/FULL OUTER JOIN/i)
    assert.equal(await page.locator('#query-result').getByText('在指标查询中打开').count(),0)
    return rows.evaluateAll(trs=>trs.map(tr=>Array.from(tr.cells,td=>td.textContent.trim())).sort())
  }
  page.on('request',observe)
  try{
    const first=await ask('按景区查看退款金额和售票记录数（refund 和 ticket 的 poi 计数）')
    assert.deepEqual(first.query.group,['scenic'])
    const scenic=`
      SELECT COALESCE(r.scenic,t.scenic) scenic,r.refund,t.sales
      FROM (SELECT scenic,SUM(cents) refund FROM returned GROUP BY scenic) r
      FULL OUTER JOIN (SELECT c.scenic,COUNT(t.poi) sales FROM ticket t JOIN codes c ON t.poi=c.poi GROUP BY c.scenic) t
      ON r.scenic=t.scenic`
    assert.deepEqual(await run(),sql(scenic+' ORDER BY 1;').split('\n').map(line=>line.split('\t')))
    await capture('10-AI景区退款与售票')

    // 仅改已执行请求的副本，不变更联调目录或实际标签版本。
    const [body]=runs
    const {columns,query}=body
    assert.equal(columns.length,2)
    assert.ok(query.versions.refund>0)
    const versions={...query.versions,refund:query.versions.refund+1}
    await api.post('pdq/metrics/query',{...body,columns:[columns[0],columns[1]+'_old']},{status:409})
    await api.post('pdq/metrics/query',{...body,query:{...query,versions}},{status:409})

    const city=await ask('改成按城市')
    assert.equal(city.query.hierarchy.level,'city')
    const filtered=await ask('只看贵阳')
    assert.deepEqual(filtered.query.where.city,['贵阳'])
    assert.equal(runs.length,1,'追问不应执行中间方案')
    await click('收起结果窗口',page)
    await button('展开结果窗口').waitFor()
    const actual=await run()
    await button('收起结果窗口').waitFor()
    const expected=sql(`SELECT g.province,g.city,SUM(q.refund),SUM(q.sales)
      FROM (${scenic}) q JOIN region g ON g.scenic=q.scenic
      WHERE g.city='贵阳' GROUP BY g.province,g.city;`)
    assert.deepEqual(actual,[expected.split('\t')])
    await page.mouse.move(0,0)
    await capture('11-AI追问贵阳')
    assert.ok(await chat.evaluate(n=>n.scrollTop+n.clientHeight>=n.scrollHeight-3),'展开结果后最新回复仍应可见')
    const result=page.locator('#query-result')
    await click('下钻 贵阳 的景区',result)
    const drilled=result.locator('.metric-rows tbody tr')
    await result.getByText('景区汇总',{exact:true}).waitFor()
    const detail=sql(`SELECT g.province,g.city,q.scenic,q.refund,q.sales
      FROM (${scenic}) q JOIN region g ON g.scenic=q.scenic
      WHERE g.city='贵阳' ORDER BY 3;`).split('\n').map(line=>line.split('\t'))
    assert.deepEqual(await drilled.evaluateAll(trs=>trs.map(tr=>Array.from(tr.cells,td=>td.textContent.trim())).sort()),detail)
    await capture('12-AI下钻景区')
    await click('上卷到城市',result)
    await result.getByText('城市汇总',{exact:true}).waitFor()
    assert.deepEqual((await drilled.first().locator('td').allTextContents()).map(v=>v.trim()),expected.split('\t'))

    // 第四轮已不含原问题。维度和临时计数沿用上一份方案，买家要在城市内重新去重。
    const extra=await ask('加上买家数',['refund','buyers'])
    assert.deepEqual(extra.query.where.city,['贵阳'])
    assert.equal(extra.query.hierarchy.level,'city')
    const buyers=sql(`SELECT COUNT(DISTINCT t.buyer) FROM ticket t
      JOIN codes c ON t.poi=c.poi JOIN region g ON c.scenic=g.scenic WHERE g.city='贵阳';`)
    const [province,cityName,refund,sales]=expected.split('\t')
    assert.deepEqual(await run(),[[province,cityName,refund,buyers,sales]])
    await page.mouse.move(0,0)
    await capture('13-AI城市买家去重')
  }finally{page.off('request',observe)}
}

async function assistQuery(){
  const name='PDT 联调 · AI 城市核对'
  const first='SELECT 1 AS pdt_before;'
  const original='SELECT city FROM day_trade'
  await page.goto(devURL('query'))
  await button('模型查询').waitFor()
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
  const area=page.locator('#editor')
  await area.getByRole('heading',{name,exact:true}).waitFor()
  assert.equal(await area.getByText(/更新于/).count(),1)
  if(!await panel.isVisible())await click('AI小数',page)
  await click('新对话',panel)
  const example=panel.locator('button.example').first()
  const prompt=await example.locator('span').innerText()
  const {models}=await api.get('pdq/queries/options')
  assert.ok(prompt.includes(models[model.code].name),'示例应优先使用光标所在语句的授权模型')
  await capture('08a-PDQ对话示例')
  await example.click()
  assert.equal(await label('描述查询需求',panel).inputValue(),prompt)
  assert.equal(await panel.locator('.turn').count(),0,'点示例只填入，不直接提问')
  await click('新对话',panel)
  assert.equal(await label('描述查询需求',panel).inputValue(),'')
  await click('查询范围',panel)
  await label('AI 模型范围',panel).selectOption(model.code)
  const {sent,answer}=await askQuery('按城市汇总成交金额，按成交总额降序排列','采用草稿')
  assert.ok(answer.steps?.some(step=>step.includes(model.code)),'模型查询步骤需包含已授权的来源')
  assert.equal(sent.current,'')
  assert.equal(sent.model,model.code)
  assert.equal(await editor.innerText(),before)
  await editor.press('Control+Home')
  await click('采用草稿',panel)
  await panel.getByText(/光标已移到另一条语句/).waitFor()
  assert.equal(await editor.innerText(),before)
  await editor.press('Control+End')
  await click('采用草稿',panel)
  await button('撤销本次修改',panel).waitFor()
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
  }
  await mixedQuery()
  assert.notEqual(await area.getByRole('heading').innerText(),name,'已有手写 SQL 时另开查询，不覆盖原文')
  const generated=await area.getByRole('heading').innerText()
  await chat.getByText('加上买家数',{exact:true}).waitFor()
  await saved.click()
  assert.equal(await editor.innerText(),before,'混合查询不修改手写文件')
  assert.equal(await chat.getByText('加上买家数',{exact:true}).count(),0,'另一份文件不得看到后续追问')
  await files.getByText(generated,{exact:true}).click()
  await chat.getByText('加上买家数',{exact:true}).waitFor()
  await page.reload()
  await chat.getByText('加上买家数',{exact:true}).waitFor()
  assert.equal(await chat.locator('.turn').count(),4)
  await saved.click()
  await editor.press('Control+End')
  assert.equal(await editor.innerText(),before,'重新加载服务端保存的查询文件')
  console.log('PDQ 的 AI 小数保留前一条 SQL，核对撤销和重载。混合查询确认后按景区对账通过')
}

async function checkFileChat(){
  const name='PDQ 联调 · 对话重开'
  const files=page.getByRole('navigation',{name:'查询文件夹'})
  const saved=files.getByText(name,{exact:true})
  const editor=page.locator('#editor .cm-content')
  if(await saved.count()){
    await saved.click()
    await editor.press('Control+End')
    const record=(await api.get('pdq/session/records')).queryTasks.rows.find(r=>r.values[0]===name)
    const sql=record.values[2].split('\n').filter(line=>!line.startsWith('#')).join('\n').trim()
    if(sql){
      assert.ok(record.chat?.turns.some(t=>t.draft===sql)&&sql.includes('balance'),'已有文件含手写 SQL，停止测试')
      await editor.press('Control+Home')
      for(let i=0;i<14;i++)await editor.press('ArrowDown')
      await editor.press('Home')
      await editor.press('Control+Shift+End')
      await editor.press('Backspace')
    }
  }else{
    await click('新建查询',page.getByRole('group',{name:'即席目录'}))
    const input=label('新查询名称',page)
    await input.fill(name)
    await input.press('Enter')
  }
  if(!await panel.isVisible())await click('AI小数',page)
  await click('新对话',panel)
  const before=await editor.innerText()
  await label('描述查询需求',panel).fill('查看计划差额')
  await click('发送',panel)
  await chat.getByText('正在写入 SQL…').waitFor()
  assert.notEqual(await editor.innerText(),before)
  assert.ok(await page.locator('.query-tools .primary').isDisabled(),'写入过程中禁止运行片段')
  await click('停止生成',panel)
  assert.equal(await editor.innerText(),before,'中止必须恢复原文件')
  await click('新对话',panel)
  const initial=await askQuery('查看计划差额','运行查询')
  assert.deepEqual(initial.sent.history,[])
  assert.ok((await editor.innerText()).includes(initial.answer.draft))
  await chat.getByText('计划差额 = 实际成交额 − 月度计划').waitFor()
  assert.equal(await page.locator('#query-result tbody tr').count(),0)
  await page.reload()
  await chat.getByText('查看计划差额',{exact:true}).waitFor()
  const next=await askQuery('改成按月','运行查询')
  assert.deepEqual(next.sent.history,['查看计划差额'])
  assert.deepEqual(next.sent.previous.query,initial.answer.query)
  assert.match(next.answer.draft,/GROUP BY SUBSTR/)
  assert.ok((await editor.innerText()).includes(next.answer.draft))
  await page.locator('.query-tools .primary').click()
  const results=page.locator('#query-result')
  await shown('-17.80',results)
  await shown('48.07',results)
  await capture('19-重开文件追问经营月份',1520,940)
  await click('撤销本次修改',chat)
  assert.ok((await editor.innerText()).includes(initial.answer.draft))
  await page.locator('.query-tools .primary').click()
  await shown('30.27',results)
  await click('新对话',panel)
  assert.equal(await chat.locator('.turn').count(),0)
  await chat.getByRole('button',{name:/查看之前的/}).click()
  await chat.getByText('改成按月',{exact:true}).last().waitFor()
  console.log('PDQ 停止写入不留片段，文件重开可追问。月差额 -17.80、48.07，撤销后汇总 30.27 元')
}

try{
  api=await session(ctx)
  await definitions(api)
  await collect()
  await define()
  await catalogs()
  await follow()
  if(process.argv.includes('--ai')){
    await assistQuery()
    await checkFileChat()
  }
  await verifyLineage(process.argv.includes('--ai'))
  assert.deepEqual(errors,[])
}catch(error){
  const failed=ctx.pages().at(-1)
  console.error('页面异常',errors,await failed.getByRole('alert').allTextContents())
  await failed.screenshot({path:join(folder,'failure.png')})
  throw error
}finally{await api?.close();await browser.close()}
