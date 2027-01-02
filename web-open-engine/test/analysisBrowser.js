/**
 * [INPUT]: 本机 8089 的开发者会话、StarRocks 联调样本、独立应用调用凭据。
 * [OUTPUT]: 核对 PDQ 查询转 API。--ai 复用相同的 PDD 页面流程验证混合问数。正式调用按列核对数值原文和空值。
 * [POS]: PDD 密钥仅写入遮蔽输入框。回收本次临时普通 API，保留可复验的固定指标示例。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import {randomBytes} from 'node:crypto'
import {mkdirSync} from 'node:fs'
import {join} from 'node:path'
import {chromium} from 'playwright-core'
import {session,baseURL,devURL,openModule,work,prepare} from './starrocksClient.js'
import {mixedAPI} from './aiQuery.js'

const browser=await chromium.launch({channel:process.env.PDA_TEST_BROWSER||'chrome',headless:true})
const ctx=await browser.newContext({locale:'zh-CN',viewport:{width:1440,height:900}})
const errors=[]
ctx.on('page',tab=>tab.on('pageerror',e=>errors.push(e.message)))
ctx.setDefaultTimeout(7000)
const page=await ctx.newPage()
const folder=join(work,'screens','analysis')
mkdirSync(folder,{recursive:true})
let api
const prefix='/v1/pdq/ui'+randomBytes(5).toString('hex')+'/'
const dialog=page.locator('dialog[open]').last()
const button=(name,root=page)=>root.getByRole('button',{name,exact:true})
const click=(name,root=page)=>button(name,root).click()
const modal=name=>click(name,dialog)
const label=(name,root=page)=>root.getByLabel(name,{exact:true})
const check=(name,root=page)=>root.getByRole('checkbox',{name,exact:true})
const grid=page.locator('#query-result')
const editor=page.locator('#editor .cm-content')
async function capture(name,target=page){
 await target.evaluate(()=>document.fonts.ready)
 const overflow=await target.evaluate(()=>[document.documentElement,...document.querySelectorAll(
  '#editor,.query-tools,.model-builder,.filter-row,#result,dialog[open],.plan-actions,.semi-modal-h,.semi-modal-f'
 )].filter(n=>n.clientWidth>0&&n.scrollWidth>n.clientWidth+3).map(n=>[n.id||n.className,n.clientWidth,n.scrollWidth]))
 assert.deepEqual(overflow,[],name)
 await target.screenshot({path:join(folder,name+'.png'),animations:'disabled'})
 console.log('布局与截图',name)
}
async function enter(){
 if(page.url()===devURL('query'))await page.reload()
 else await page.goto(devURL('query'))
 await button('模型查询').waitFor()
 assert.equal(await page.locator('#main').getByText('StarRocks',{exact:true}).count(),0)
}
async function run(){
 const requested=page.waitForResponse(r=>r.url()===baseURL+'/api/pdq/queries'&&r.request().method()==='POST')
 await page.locator('.query-tools .primary').click()
 const call=await requested
 assert.equal(call.status(),202)
 const job=await call.json()
 assert.equal(job.mode,'starrocks')
 await grid.locator('tbody tr').first().waitFor()
 const cells=await grid.locator('tbody tr').evaluateAll(trs=>trs.map(tr=>[...tr.querySelectorAll('.field-copy span')].map(s=>s.textContent)))
 const data=await api.get('pdq/queries/'+job.id+'/rows')
 assert.deepEqual(cells,data.rows)
 assert.equal(await button('转为 API').isEnabled(),true)
 return data
}
async function publish(suffix,query,statement){
 const path=prefix+suffix
 const name='即席分析测试 · '+suffix
 const target=await openModule(page,'endpoints',()=>click('转为 API'))
 const dialog=target.locator('dialog[open]').last()
 const modal=name=>click(name,dialog)
 await target.getByRole('dialog',{name:'新建 API',exact:true}).waitFor()
 if(statement){
  assert.equal((await label('API 查询 SQL',dialog).inputValue()).trim(),statement)
 }else{
  assert.equal(await dialog.locator('select[aria-label="主模型"]').inputValue(),'ticket')
  await dialog.getByRole('radio',{name:'GET'}).click()
 }
 await label('API 名称',dialog).fill(name)
 await label('路径',dialog).fill('/api'+path)
 await modal('下一步')
 await dialog.locator('#api-params').waitFor()
 await modal('下一步')
 await dialog.getByRole('checkbox',{name:new RegExp(query.columns[0])}).waitFor()
 if(!statement)assert.equal(await dialog.getByRole('checkbox',{name:/buyer/}).isChecked(),false)
 await modal('保存草稿')
 const detail=target.getByRole('dialog',{name:name+' 详情'})
 await click('调试',detail)
 await modal('试运行')
 await dialog.locator('.outcome').filter({hasText:'0 · 成功'}).waitFor()
 await click('关闭',dialog.locator('.semi-modal-h'))
 await click('发布',detail)
 await modal('确认发布')
 await button('订阅',detail).waitFor()
 const item=(await api.endpoints()).items.find(e=>e.published?.path===path)
 assert.ok(item?.online&&!item.subscribed)
 assert.equal((await api.call(item.published.method,path,{apiId:item.apiId})).code,4031)
 await click('订阅',detail)
 await button('取消订阅',detail).waitFor()
 await click('调试',detail)
 await label('API Key',dialog).fill(await api.key())
 const reply=target.waitForResponse(r=>r.url().split('?')[0]===baseURL+'/api'+path)
 await modal('发送请求')
 const response=await reply
 assert.equal(response.status(),200)
 const headers=await response.request().allHeaders()
 assert.ok(!headers.cookie&&headers.xpftkey&&headers['x-pda-environment']==='dev')
 const body=JSON.parse(await response.text(),(k,v,context)=>typeof v==='number'?context.source:v)
 assert.equal(body.code,'0')
 assert.equal(body.total,String(query.total))
 assert.deepEqual(body.data.map(row=>query.columns.map(k=>row[k])),query.rows)
 assert.deepEqual(Object.keys(body.data[0]).sort(),[...query.columns].sort())
 await dialog.locator('.outcome').filter({hasText:'0 · 成功'}).waitFor()
 await capture('接口-'+suffix,target)
 console.log(suffix,response.request().method(),body.traceId,body.total,'行与 PDQ 相同')
 await click('关闭',dialog.locator('.semi-modal-h'))
 await click('关闭',detail)
 await target.close()
 assert.equal(await grid.locator('tbody tr').count(),query.rows.length,'转为 API 后原标签保留查询结果')
 return item
}
async function model(filtered){
 await enter()
 await click('模型查询')
 await page.getByRole('combobox',{name:'数据模型',exact:true}).selectOption('ticket')
 await check('buyer').uncheck()
 if(!filtered){
  const snapshot=await run()
  assert.equal(snapshot.total,6)
  await capture('模型选列')
  await publish('model',snapshot)
  return
 }
 await click('添加条件')
 assert.equal(await page.locator('.query-tools .primary').isDisabled(),true)
 await label('筛选字段 1').selectOption('cents')
 await label('运算符 1').selectOption('>=')
 await label('值类型 1').selectOption('number')
 await label('筛选值 1').fill('5000')
 await label('排序').selectOption('cents')
 await label('排序方向').selectOption({label:'降序'})
 const result=await run()
 assert.equal(result.total,4)
 await label('筛选值 1').fill('7000')
 assert.equal(await button('转为 API').isDisabled(),true)
 await label('筛选值 1').fill('5000')
 for(const [width,height] of [[1440,900],[1060,720],[768,960],[390,844]]){
  await page.setViewportSize({width,height})
  await capture('模型筛选-'+width)
 }
 await page.setViewportSize({width:1440,height:900})
 await publish('filtered',result,'SELECT `poi`, `cents`\nFROM `ticket`\nWHERE `cents` >= 5000\nORDER BY `cents` DESC')
}
async function sql(){
 await enter()
 const name='PDQ 验算 · 景区售票汇总'
 const files=page.getByRole('navigation',{name:'查询文件夹'})
 const doc=files.getByText(name,{exact:true})
 const selected=`SELECT c.scenic, SUM(t.cents) AS ticket_sales
FROM ticket t JOIN codes c ON t.poi = c.poi
GROUP BY c.scenic
ORDER BY ticket_sales DESC`
 if(await doc.count()){
  await doc.click()
  await editor.press('Control+End')
  assert.ok((await editor.innerText()).includes('ticket_sales'),'已有同名文件，停止覆盖')
 }else{
  await click('新建查询',page.getByRole('group',{name:'即席目录'}))
  const field=label('新查询名称')
  await field.fill(name)
  await field.press('Enter')
  await editor.press('Control+End')
  await page.keyboard.insertText('SELECT 1 AS other;\n\n'+selected)
  await editor.press('Control+s')
 }
 await editor.press('Control+End')
 const data=await run()
 assert.deepEqual(data.rows,[['A','15000'],['C','8000'],['B','7000'],['D','4000']])
 await capture('SQL关联聚合')
 await editor.press('Control+Home')
 await publish('sql',data,selected)
}
async function metrics(){
 await enter()
 await click('指标查询')
 const ready=()=>dialog.locator('fieldset:not([disabled])').waitFor()
 const select=name=>dialog.locator('select[aria-label="'+name+'"]')
 const visible=text=>dialog.getByText(text,{exact:true}).first().waitFor()
 await ready()
 for(const name of ['实际成交额','月度计划','计划差额'])await check(name,dialog).check()
 await select('关系层级').selectOption('geo')
 await check('经营日期 · biz_date',dialog).check()
 await select('biz_date 时间粒度').selectOption('month')
 await modal('添加筛选')
 await select('筛选维度').selectOption('biz_date')
 await label('筛选值',dialog).fill('2026-11')
 await modal('查询指标')
 await visible('242.20')
 await ready()
 await modal('下钻 贵州 的城市')
 await visible('200.01')
 await visible('42.19')
 await ready()
 await capture('组合指标-贵州城市')
 await modal('转为指标 API')
 await ready()
 assert.equal(await select('计算方式').inputValue(),'realtime')
 assert.equal(await select('biz_date 时间粒度').inputValue(),'month')
 assert.equal(await button('城市',dialog).getAttribute('aria-pressed'),'true')
 const fixed=await label('筛选值',dialog).evaluateAll(inputs=>inputs.map(input=>input.value))
 assert.deepEqual(fixed.sort(),['2026-11','贵州'])
 const apiId='pdq_nov_city'
 const lookup=async()=>(await api.catalog()).services.find(item=>item.code===apiId)
 let service=await lookup()
 await dialog.getByPlaceholder('输入接口名称').fill('贵州 11 月成交与计划 · 城市')
 await dialog.getByPlaceholder('字母、数字、下划线').fill(apiId)
 await capture('组合指标-转API')
 if(!service){
  await modal('发布 API')
  await dialog.getByText(/接口已发布/).waitFor()
  service=await lookup()
 }else{
  await modal('取消')
  await visible('200.01')
 }
 assert.equal(service.owner,'alice')
 assert.ok(!service.disabled&&!service.stale)
 assert.equal(service.mode,'realtime')
 assert.equal(service.method,'POST')
 const {query}=service
 assert.deepEqual(query.metrics,['trade','budget','balance'])
 assert.equal(query.hierarchy.level,'city')
 assert.equal(query.periods.biz_date,'month')
 assert.deepEqual(query.where,{biz_date:['2026-11'],province:['贵州']})
 if(!service.subscribed)await api.admin('POST','pdd/metrics/subscription',{account:'alice',apiId,revision:service.revision})
 const result=await api.invoke('POST',{apiId})
 assert.equal(result.code,0)
 const expected=await api.post('pdq/metrics/query',{query})
 assert.deepEqual(result.data,expected.data)
 assert.deepEqual(result.data.map(r=>[r.city,r.biz_date,r.trade,r.budget,r.balance]),[
  ['安顺','2026-11',42.19,40,2.19],['贵阳','2026-11',200.01,220,-19.99]
 ])
 const up=await api.invoke('POST',{apiId,level:'province'})
 assert.equal(up.code,0)
 assert.deepEqual(up.data.map(r=>[r.province,r.biz_date,r.trade,r.budget,r.balance]),[['贵州','2026-11',242.2,260,-17.8]])
 for(const options of [{level:'scenic'},{level:'city',path:{province:'云南'}},{params:{biz_date:['2026-12']}}]){
  assert.equal((await api.invoke('POST',{apiId,...options})).code,4002)
 }
 console.log(apiId,service.revision,result.traceId,'日月指标对齐后下钻，发布范围与调用结果一致')
}
try{
 api=await session(ctx)
 assert.equal((await api.get('pdq/queries/options')).engine,'StarRocks')
 await prepare(api)
 if(process.argv.includes('--ai')){
  await enter()
  await mixedAPI(page,api,publish,capture)
 }else{
  await model(false)
  await model(true)
  await sql()
  await metrics()
 }
 assert.deepEqual(errors,[])
 console.log('PDQ 页面转 API 回归通过')
}catch(error){
 const failed=ctx.pages().at(-1)
 console.error('页面异常',errors,await failed.getByRole('alert').allTextContents())
 await failed.screenshot({path:join(folder,'failure.png')})
 throw error
}finally{
 try{
  const action=(name,body)=>api.post('pdd/endpoints/'+name,body)
  for(const item of (await api?.endpoints())?.items||[]){
   if(item.owner!=='alice'||!(item.draft||item.published).path.startsWith(prefix))continue
   const {apiId,version,revision,online,subscribed}=item
   if(subscribed)await action('subscription',{apiId,version,remove:true})
   const offline=online?await action('disable',{apiId,revision}):item
   await action('delete',{apiId,revision:offline.revision})
  }
 }finally{await api?.close();await browser.close()}
}
