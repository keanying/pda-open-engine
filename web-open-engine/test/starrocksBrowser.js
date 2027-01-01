/**
 * [INPUT]: 本机 StarRocks 样例、8089 主入口、联调开发者和 Chromium 浏览器。
 * [OUTPUT]: 从本体来源粒度到关系画布，逐级查询。按任务编码打开行详情。用同一批次核对定时 GET 的省市金额，复核实时 POST。核对目录返回、表格、JSON 和条件保留。
 * [POS]: 独立于离线测试。--show 使用可见窗口逐步操作，结束后保留已登录的开发者页面。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import {mkdirSync} from 'node:fs'
import {join} from 'node:path'
import {setTimeout as pause} from 'node:timers/promises'
import {chromium} from 'playwright-core'
import {baseURL,session,work,job} from './starrocksClient.js'

const show=process.argv.includes('--show')
const output=join(work,show?'visible':'screens')
mkdirSync(output,{recursive:true})
const browser=await chromium.launch({channel:process.env.PDA_TEST_BROWSER||'chrome',headless:!show,
  args:show?['--start-maximized']:[],slowMo:show?300:0})
const context=await browser.newContext({locale:'zh-CN',viewport:show?null:{width:1440,height:940}})
const page=await context.newPage()
const errors=[]
page.setDefaultTimeout(12000)
page.on('pageerror',error=>errors.push(error.message))
const modal=page.locator('dialog[open]').last()
const button=(name,root=modal)=>root.getByRole('button',{name,exact:true})
const select=(name,v)=>modal.locator('select[aria-label="'+name+'"]').selectOption(v)
const click=name=>button(name).click()
const choose=name=>modal.getByRole('checkbox',{name,exact:true}).check()
const text=name=>modal.getByText(name,{exact:true}).first().waitFor()
async function ready(){
  await modal.locator('fieldset:not([disabled])').waitFor()
  const alert=modal.getByRole('alert')
  if(await alert.count())throw Error(await alert.first().innerText())
}
async function visit(route){
  if(await modal.count()){
    await modal.locator('.semi-modal-h').getByRole('button',{name:'关闭'}).click()
    await page.locator('dialog[open]').waitFor({state:'hidden'})
  }
  await page.goto(baseURL+'/#/'+route)
}
async function open(route,entry){
  await visit(route)
  await button(entry,page).first().click()
  await ready()
}
async function capture(name,locator){
  if(locator)await locator.scrollIntoViewIfNeeded()
  await page.evaluate(()=>document.fonts.ready)
  const bounds=await modal.evaluate(node=>[document.documentElement.scrollWidth-innerWidth,node.scrollWidth-node.clientWidth])
  assert.ok(bounds.every(n=>n<=2),name+' 发生溢出 '+bounds)
  await page.screenshot({path:join(output,name+'.png'),animations:'disabled'})
  console.log(name)
  if(show)await pause(2200)
}
async function verify(){
  await open('models','业务本体')
  await modal.getByLabel('搜索业务本体').fill('biz_date')
  await click('编辑')
  const grain=i=>modal.locator('select[aria-label="来源粒度 '+i+'"]')
  assert.equal(await grain(1).inputValue(),'day')
  assert.equal(await grain(2).inputValue(),'month')
  await capture('00-经营日期与粒度',grain(2))
  await select('来源粒度 2','')
  assert.ok(await button('确认映射').isDisabled())
  await select('来源粒度 2','month')
  await click('取消')
  await click('关系画布')
  await text('编辑层级')
  await click('城市 归属 省份')
  await text('region.province')
  await capture('01-关系画布')
  await open('query','指标查询')
  for(const name of ['净支付','买家数','人均净支付'])await choose(name)
  await select('关系层级','geo')
  const table=modal.locator('table')
  for(const [action,value,label] of [
    ['查询指标','9166.6666666667','02-省级去重'],
    ['下钻 贵州 的城市','20000','03-贵州各市'],
    ['下钻 贵阳 的景区','13000','04-贵阳景区'],
    ['上卷到城市','7500','05-上卷城市'],
    ['上卷到省份','27500','06-上卷省份']
  ]){
    await click(action)
    await ready()
    await text(value)
    await capture(label,table)
  }
  await choose('城市目标')
  assert.ok(await button('景区').isDisabled())
  await click('查询指标')
  await ready()
  await text('50000')
  await capture('07-景区和城市目标',table)
  await visit('calculation')
  await page.getByLabel('查询计算任务',{exact:true}).fill(job.code)
  const task=page.getByRole('row').filter({has:page.getByRole('cell',{name:job.code,exact:true})})
  await button('详情',task).click()
  await ready()
  await text('任务信息')
  await modal.getByText(job.code,{exact:true}).filter({visible:true}).waitFor()
  await capture('08-定时任务')
  await open('query','指标查询')
  await select('计算方式','materialized')
  await select('计算任务',job.code)
  await click('查询指标')
  await ready()
  await text('27500')
  await capture('09-读取真实批次',table)
  const response=modal.getByLabel('响应 JSON',{exact:true})
  await open('endpoints','指标 API')
  await capture('09a-接口目录')
  const search=modal.getByLabel('搜索接口',{exact:true})
  await search.fill('11 月成交')
  await click('11 月成交对账 · 定时')
  await click('接口管理')
  await capture('09b-接口管理')
  await click('返回接口列表')
  assert.equal(await search.inputValue(),'11 月成交')
  await click('11 月成交对账 · 定时')
  await click('预览响应')
  await ready()
  await click('响应 JSON')
  await response.waitFor()
  // 可见演示会跨过整分钟。若批次刚刚切换，显式重读，再从省级开始核对。
  for(let attempt=0;attempt<2;attempt++){
    const start=JSON.parse(await response.innerText())
    assert.ok(start.batch&&start.batchState==='ready')
    assert.equal(start.hierarchy.level,'province')
    assert.deepEqual(start.data.map(r=>[r.biz_date,r.province,r.trade,r.balance]),[['2026-11','贵州',242.20,-17.80]])
    await capture('09c-定时对账省份',response)
    await click('下钻 贵州 的城市')
    await ready()
    const down=JSON.parse(await response.innerText())
    if(attempt===0&&down.code===4091){
      await click('按省份查询')
      await click('重读最新批次')
      await ready()
      continue
    }
    assert.equal(down.batch,start.batch)
    assert.equal(down.hierarchy.level,'city')
    assert.deepEqual(down.data.map(r=>[r.biz_date,r.city,r.trade]),[['2026-11','安顺',42.19],['2026-11','贵阳',200.01]])
    await capture('09d-同批次城市下钻',response)
    break
  }
  await open('endpoints','指标 API')
  await search.fill('景区净支付')
  await click('景区净支付 · 实时')
  await click('请求示例')
  await click('看 JSON')
  await click('预览响应')
  await ready()
  await click('响应 JSON')
  async function inspect(name,level,amounts){
    await response.waitFor()
    const parsed=JSON.parse(await response.innerText())
    assert.equal(parsed.hierarchy.level,level)
    assert.deepEqual(parsed.data.map(row=>row.net),amounts)
    await capture(name,response)
  }
  await inspect('10-省份接口','province',[3000,27500])
  await click('下钻 贵州 的城市')
  await ready()
  await inspect('11-城市接口','city',[7500,20000])
  await click('下钻 贵州 / 贵阳 的景区')
  await ready()
  await inspect('12-景区接口','scenic',[13000,7000])
  await click('上卷到城市')
  await ready()
  await inspect('13-返回城市','city',[7500,20000])
  await open('query','指标查询')
  for(const name of ['实际成交额','月度计划','计划差额'])await choose(name)
  await select('关系层级','geo')
  await choose('经营日期 · biz_date')
  const period=modal.locator('select[aria-label="biz_date 时间粒度"]')
  assert.deepEqual(await period.locator('option').evaluateAll(items=>items.map(o=>o.value)),['','month','year'])
  await select('biz_date 时间粒度','month')
  await click('查询指标')
  await ready()
  await text('9007199254740993.17')
  await capture('14-日月粒度与高精度',table)
  await click('修改条件')
  await click('添加筛选')
  await select('筛选维度','biz_date')
  await modal.getByLabel('筛选值',{exact:true}).fill('2026-11')
  await click('查询指标')
  await ready()
  await text('242.20')
  await text('经营日期（月）')
  assert.equal(await modal.getByText(/period 来自不同模型/).count(),0)
  await text('-17.80')
  assert.equal(await table.locator('tbody tr').count(),1)
  await capture('15-共同月份筛选',table)
  await click('下钻 贵州 的城市')
  await ready()
  await text('200.01')
  await text('42.19')
  await capture('16-按月下钻到城市',table)
  await open('endpoints','指标 API')
  await search.fill('成交与月度计划')
  await click('成交与月度计划')
  await click('预览响应')
  await ready()
  await text('9007199254740993.17')
  await capture('16a-接口金额精度',table)
  const periodFilter=modal.getByLabel('筛选参数 biz_date',{exact:true})
  await periodFilter.fill('2026-11')
  await click('接口管理')
  await click('返回调试')
  assert.equal(await periodFilter.inputValue(),'2026-11')
  assert.equal(await table.count(),0)
  await capture('16b-请求参数')
  await click('请求示例')
  await click('看 JSON')
  await capture('16c-请求示例',modal.getByLabel('请求体 JSON'))
  await click('预览响应')
  await ready()
  await text('242.20')
  await text('-17.80')
  await capture('17-月度接口筛选',table)
  await click('响应 JSON')
  await response.waitFor()
  const monthly=JSON.parse(await response.innerText())
  assert.equal(monthly.data.length,1)
  assert.equal(monthly.data[0].balance,-17.8)
  await click('数据预览')
  await click('下钻 贵州 的城市')
  await ready()
  await text('200.01')
  await text('-19.99')
  await text('42.19')
  await text('2.19')
  await click('响应 JSON')
  const cities=JSON.parse(await response.innerText()).data
  assert.deepEqual(cities.map(row=>[row.city,row.trade,row.balance]),[['安顺',42.19,2.19],['贵阳',200.01,-19.99]])
  await capture('17a-响应原文',response)
  await click('数据预览')
  await capture('18-月度接口下钻',table)
  assert.deepEqual(errors,[])
}

let api,done=false
try{
  api=await session(context)
  await verify()
  done=true
  console.log('页面联调通过')
}catch(err){
  if(!page.isClosed())await page.screenshot({path:join(output,'failure.png')})
  throw err
}finally{
  await api?.close()
  if(!show||!done)await browser.close()
  else page.once('close',()=>browser.close())
}
