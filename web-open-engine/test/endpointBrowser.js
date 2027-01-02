/**
 * [INPUT]: 本机联调服务、已有开发者测试账号和独立 StarRocks 样本。
 * [OUTPUT]: 从页面保存草稿、试运行、发布、订阅和发送正式请求。核对精度、权限、线上文档和原标签进入调用监控后的追踪号。
 * [POS]: 只在回环地址运行。密钥只进入遮蔽输入框。退出时清理本次生成的接口。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import {randomBytes} from 'node:crypto'
import {mkdirSync,readFileSync} from 'node:fs'
import {join} from 'node:path'
import {chromium} from 'playwright-core'
import {baseURL,devURL,work,session,definitions} from './starrocksClient.js'

const browser=await chromium.launch({channel:process.env.PDA_TEST_BROWSER||'chrome',headless:true})
const ctx=await browser.newContext({viewport:{width:1440,height:900},locale:'zh-CN'})
const page=await ctx.newPage()
page.setDefaultTimeout(10000)
const folder=join(work,'screens','endpoints')
mkdirSync(folder,{recursive:true})
const id=randomBytes(5).toString('hex')
const prefix='/v1/ui/'+id+'/'
const issues=[]
page.on('pageerror',e=>issues.push(e.message))
const dialog=page.locator('dialog[open]').last()
const button=(name,root=dialog)=>root.getByRole('button',{name,exact:true})
const click=(name,root)=>button(name,root).click()
const input=name=>dialog.getByLabel(name,{exact:true})
const option=(name,value)=>dialog.locator('select[aria-label="'+name+'"]').selectOption(value)
const check=name=>dialog.getByRole('checkbox',{name,exact:true}).check()
async function capture(name){
 const dims=await page.evaluate(()=>{
  const nodes=[document.documentElement,...document.querySelectorAll('dialog[open],.debug-grid,.request-form,.debug-output,.semi-modal-h,.semi-modal-f')]
  return nodes.filter(n=>n.clientWidth>0&&n.scrollWidth>n.clientWidth+2).map(n=>[n.className,n.clientWidth,n.scrollWidth])
 })
 assert.deepEqual(dims,[])
 await page.screenshot({path:join(folder,name+'.png'),animations:'disabled'})
 console.log(name)
}
async function close(){
 await click('关闭',dialog.locator('.semi-modal-h'))
 await dialog.waitFor({state:'hidden'})
}
async function create(name,suffix){
 await page.goto(devURL('endpoints'))
 await click('新建 API',page)
 await input('API 名称').fill(name)
 await input('路径').fill('/api'+prefix+suffix)
}
const detail=name=>page.getByRole('dialog',{name:name+' 详情'})
const result=async()=>{
 await dialog.locator('.outcome').waitFor()
 assert.match(await dialog.locator('.outcome').innerText(),/^0 · 成功/)
 return dialog.locator('.metrics-grid')
}
async function publish(name){
 await click('发布',detail(name))
 await click('确认发布')
 await click('订阅',detail(name))
 await button('取消订阅',detail(name)).waitFor()
 await click('调试',detail(name))
 await input('API Key').fill(await api.key())
}
async function invoke(suffix){
 const wait=page.waitForResponse(r=>r.url().split('?')[0]===baseURL+'/api'+prefix+suffix)
 await click('发送请求')
 const response=await wait
 const headers=await response.request().allHeaders()
 assert.equal(headers.cookie,undefined)
 assert.equal(headers['x-pda-account'],undefined)
 assert.equal(headers['x-pda-environment'],'dev')
 assert.equal(headers.xpftkey?.length,64)
 assert.equal(response.status(),200)
 const body=await response.text()
 assert.equal(JSON.parse(body).code,0)
 await result()
 return body
}
async function sqlTest(){
 const title='每日成交 · 精度核对 '+id
 await create(title,'orders')
 await dialog.getByRole('radio',{name:'自定义 SQL'}).click()
 await input('API 查询 SQL').fill(`SELECT city, SUM(amount) AS turnover
FROM day_trade
WHERE city IN (:items[].city)
  AND sold_on >= :range.start
GROUP BY city
ORDER BY turnover DESC`)
 await capture('01-SQL与参数')
 await click('下一步')
 await click('查看 JSON 示例')
 const example=JSON.parse(await input('请求体示例').innerText())
 assert.ok(example.apiId&&example.items[0].city&&example.range.start)
 const body=JSON.stringify({...example,items:[{city:'昆明'},{city:'贵阳'}],range:{start:'2026-12-01'}},null,2)
 await capture('02-嵌套请求')
 await click('下一步')
 await dialog.getByRole('checkbox',{name:/turnover/}).waitFor()
 await click('保存草稿')
 await click('调试',detail(title))
 await input('请求体 JSON').fill(body)
 await click('试运行')
 const grid=await result()
 assert.ok((await grid.innerText()).replaceAll(',','').includes('9007199254740993.17'))
 await capture('03-草稿试运行')
 await close()
 await publish(title)
 await input('请求体 JSON').fill(body)
 const raw=await invoke('orders')
 assert.match(raw,/9007199254740993\.17/)
 assert.equal(JSON.parse(raw).data[1].turnover,150)
 await capture('04-正式POST')
 await click('响应 JSON')
 const output=await input('响应 JSON').innerText()
 assert.match(output,/9007199254740993\.17/)
 assert.deepEqual(JSON.parse(output),JSON.parse(raw))
 await capture('05-精确原文')
 await click('cURL')
 const curl=await input('cURL 请求示例').innerText()
 assert.ok(curl.includes('X-PDA-Environment: dev')&&curl.includes('$PDA_API_KEY'))
 await click('数据预览')
 await input('API Key').fill('invalid')
 await click('发送请求')
 await dialog.getByText(/4011 · 调用凭据无效/).waitFor()
 await close()
 await click('接口文档',detail(title))
 const doc=page.locator('#doc')
 await doc.getByRole('heading',{name:title,exact:true}).waitFor()
 const pending=page.waitForEvent('download')
 await click('OpenAPI',doc)
 const downloaded=await pending
 const spec=JSON.parse(readFileSync(await downloaded.path(),'utf8'))
 const op=spec.paths['/api'+prefix+'orders'].post
 assert.equal(op.operationId,example.apiId)
 assert.equal(spec.components.securitySchemes.apiKey.name,'xpftkey')
 assert.equal(op.parameters[0].name,'X-PDA-Environment')
 const fields=op.requestBody.content['application/json'].schema.properties
 assert.equal(fields.items.items.properties.city.type,'string')
 assert.equal(fields.range.properties.start.type,'string')
 assert.equal(op.responses[200].content['application/json'].example.version,1)
 await page.getByRole('link',{name:'调用监控',exact:true}).click()
 await page.waitForURL(devURL('monitoring'))
 assert.equal(ctx.pages().length,1,'PDD 模块内切换应保留当前标签')
 await page.getByText(JSON.parse(raw).traceId,{exact:true}).waitFor()
 console.log('已核对线上文档的请求参数、鉴权、版本和正式调用追踪号。')
}
async function modelTest(){
 const title='票务模型 · 多表 '+id
 await create(title,'tickets')
 await dialog.getByRole('radio',{name:'GET'}).click()
 await dialog.getByRole('radio',{name:'数据模型'}).click()
 await option('主模型','ticket')
 await click('添加关联')
 await option('关联模型 1','codes')
 await capture('06-模型关联')
 await click('下一步')
 await click('下一步')
 await dialog.getByRole('checkbox',{name:/buyer/}).uncheck()
 await click('保存草稿')
 await publish(title)
 await input('参数值 page').fill('')
 await input('参数值 pageSize').fill('')
 await click('试运行')
 await dialog.locator('.request .primary').click()
 await result()
 await click('正式调用')
 const payload=JSON.parse(await invoke('tickets'))
 assert.equal(payload.page,1)
 assert.equal(payload.pageSize,50)
 assert.equal(payload.total,6)
 assert.deepEqual(payload.data[0],{cents:10000,poi:'001',scenic:'A'})
 await capture('07-正式GET')
 await close()
 await click('关闭',detail(title))
}
async function tagTest(){
 const title='景区经营 · 组合 '+id
 await create(title,'net')
 await dialog.getByRole('radio',{name:'数据标签'}).click()
 await check('净支付')
 await check('买家数')
 await check('景区 · scenic')
 assert.equal(await dialog.getByText('总计一行',{exact:true}).count(),0)
 await capture('08-指标与本体分组')
 await click('下一步')
 await click('下一步')
 await dialog.getByRole('checkbox',{name:/scenic/}).waitFor()
 await click('保存草稿')
 await publish(title)
 const payload=JSON.parse(await invoke('net'))
 assert.deepEqual(payload.data[0],{scenic:'A',buyers:2,net:13000})
 assert.equal(payload.total,4)
 await page.setViewportSize({width:390,height:790})
 await capture('09-组合标签窄屏')
 await close()
 await click('关闭',detail(title))
}
let api
try{
 api=await session(ctx)
 assert.equal((await api.endpoints()).engine,'StarRocks')
 await definitions(api)
 await sqlTest()
 await modelTest()
 await tagTest()
 assert.deepEqual(issues,[])
 console.log('真实页面联调通过，三种来源均经订阅和独立 HTTP 请求核对。')
}catch(error){
 console.error('页面异常',issues,await page.getByRole('alert').allTextContents())
 await page.screenshot({path:join(folder,'failure.png')})
 throw error
}finally{
 try{
  const actions=(name,data)=>api.post('pdd/endpoints/'+name,data)
  for(const item of (await api?.endpoints())?.items||[]){
   if(item.owner!=='alice'||!(item.draft||item.published).path.startsWith(prefix))continue
   const {apiId,version,revision,online,subscribed}=item
   if(subscribed)await actions('subscription',{apiId,version,remove:true})
   const removed=online?await actions('disable',{apiId,revision}):item
   await actions('delete',{apiId,revision:removed.revision})
  }
 }finally{
  await api?.close()
  await browser.close()
 }
}
