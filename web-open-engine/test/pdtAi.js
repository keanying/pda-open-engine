/**
 * [INPUT]: 8089 开发样本、真实 StarRocks、本机 pda-coder 与专用测试账号。
 * [OUTPUT]: 核对生成、修改、确认与试算。用同一标签对账 PDQ 追问、编辑器 SQL、定时批次和 PDD。
 * [POS]: 超级管理员仅创建缺失的联调资产。开发者独立调用，分析师按行读取。已有版本不一致时停止。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import {join} from 'node:path'
import {chromium} from 'playwright-core'
import {client,session,work,devURL,scheduled,sql} from './starrocksClient.js'
import {checkModel,getModel,precision,sample} from './pdtFixture.js'
import {verifyReader} from './pdtReader.js'
import {askQuery,savedChat,withFile} from './aiQuery.js'

const tag={
  code:'ai_large_trade',name:'大额成交金额',model:'day_trade',modelRevision:1,
  unit:'元',field:'amount',aggregate:'SUM',dimensions:{city:'city',sold_on:'sold_on'},
  filters:[{field:'amount',op:'>=',value:'100'}],
  description:'按城市和成交日期汇总金额达到 100 元的记录，含 100 元。'
}
const job={code:'ai_large_month',revision:1}
const apiId='ai_large_report'
const metrics=[tag.code,'trade','budget']
const group=['city','biz_date']
function combined(book){
  const concepts=Object.fromEntries(group.map(k=>[k,book.concepts.find(c=>c.code===k).revision]))
  return {metrics,group,periods:{biz_date:'month'},concepts,versions:{[tag.code]:1,trade:1,budget:1}}
}
const find=async(api,key,code)=>(await api.catalog())[key].find(item=>item.code===code)

function checkTag(item){
  assert.equal(item?.owner,'admin')
  assert.equal(item.revision,1)
  assert.deepEqual(item.body,{...tag,schema:{city:'VARCHAR(64)',amount:'DECIMAL(22,2)',sold_on:'DATE'}})
}

async function editorTrial(api,ctx){
  const prior=await find(api,'metrics',tag.code)
  if(prior)checkTag(prior)
  const access=JSON.parse(readFileSync(join(work,'access.json'),'utf8'))
  const call=client(ctx.request)
  const {user}=await call('POST','pdg/session',{id:'admin',password:access.admin})
  assert.deepEqual(user.roles,['superadmin'])
  const ai=await call('GET','pdt/metrics/assist')
  assert.ok(ai.enabled&&ai.local&&ai.model==='pda-coder','只测试本机 pda-coder')
  const page=await ctx.newPage()
  const errors=[]
  page.on('pageerror',e=>errors.push(e.message))
  const dialog=page.locator('dialog[open]').last()
  const button=name=>dialog.getByRole('button',{name,exact:true})
  const input=name=>dialog.getByLabel(name,{exact:true})
  const ready=()=>dialog.locator('fieldset:not([disabled])').waitFor()
  const labelSQL=input('标签 SQL')
  const attached=input('附带当前语句')
  const submit=dialog.getByRole('button',{name:/^(创建标签|保存新版本)$/})
  const preview=button('预览前 20 行')
  const response=path=>page.waitForResponse(r=>r.url().endsWith('/pdt/metrics/'+path)&&r.request().method()==='POST',{timeout:50000})
  async function ask(question,send){
    const previous=await labelSQL.inputValue()
    assert.equal(await attached.isChecked(),send)
    await input('描述查询需求').fill(question)
    const [res]=await Promise.all([response('assist'),button('生成 SQL').click()])
    assert.equal(res.request().postDataJSON().current,send?previous:'')
    assert.equal(res.status(),200,question)
    await button('采用草稿').waitFor()
    assert.equal(await labelSQL.inputValue(),previous)
    assert.ok(await preview.isDisabled()&&await submit.isDisabled(),'禁止带着待采用的草稿试算或提交旧 SQL')
    if(await button('返回预览').count())assert.ok(await button('返回预览').isDisabled())
    await button('采用草稿').click()
    const {draft}=await res.json()
    assert.equal(await labelSQL.inputValue(),draft)
    assert.ok(await attached.isChecked())
    assert.ok(await submit.isDisabled(),'新草稿必须重新试算')
  }
  async function trial(minimum='100'){
    const description=tag.description.replaceAll('100',minimum)
    await input('业务口径').fill(description)
    const [res]=await Promise.all([response('preview'),preview.click()])
    await ready()
    assert.equal(res.status(),200)
    const {definition,group}=res.request().postDataJSON()
    const {name,...expected}=tag
    assert.deepEqual(definition,{...expected,description,filters:[{...tag.filters[0],value:minimum}],...(prior?{}:{name})})
    assert.deepEqual(group,['city','sold_on'])
    const rule=dialog.getByRole('group',{name:'口径确认'})
    await rule.getByText(description,{exact:true}).waitFor()
    assert.match(await rule.innerText(),new RegExp('day_trade\\.amount.*city、sold_on.*amount >= "'+minimum+'"'))
    const rows=await dialog.locator('tbody tr').evaluateAll(list=>list.map(r=>[...r.cells].map(c=>c.innerText.trim())))
    const values=[['昆明','2026-12-03',sample],['贵阳','2026-12-01','150.00']]
    if(minimum==='100')values.splice(1,0,['贵阳','2026-11-29','123.45'])
    assert.deepEqual(rows,values)
    assert.ok(await submit.isEnabled())
  }
  await page.goto(devURL('definition'))
  await page.getByRole('button',{name:'新建标签',exact:true}).click()
  await ready()
  if(prior){
    await button('已有标签').click()
    await input('授权指标').selectOption(tag.code)
  }else{
    await input('标签名称').fill(tag.name)
    await input('标签编码').fill(tag.code)
    await input('物理模型').selectOption(tag.model)
    await input('单位').fill(tag.unit)
  }
  await button('SQL 定义').click()
  await button('AI小数').click()
  await input('描述查询需求').waitFor()
  await ask('按城市和日期合计成交金额',false)
  await ask('只保留成交金额大于等于 100 元的记录，其他条件不变',true)
  await trial()
  await button('修改定义').click()
  const previous=await labelSQL.inputValue()
  await ask('把金额门槛改为 150 元，含 150 元',true)
  assert.match(await labelSQL.inputValue(),/amount\s*>=\s*150\b/)
  await trial('150')
  await button('修改定义').click()
  await button('撤销本次修改').click()
  assert.equal(await labelSQL.inputValue(),previous)
  assert.equal(await attached.isChecked(),false)
  assert.ok(await submit.isDisabled())
  await trial()
  if(!prior){
    await submit.click()
    await ready()
    await dialog.getByText(/指标版本已登记/).waitFor()
  }else{
    await button('修改定义').click()
  }
  checkTag(await find(api,'metrics',tag.code))
  if(!prior){
    await button('SQL 定义').click()
    await button('AI小数').click()
  }
  await ask('按城市和日期统计平均成交金额',false)
  assert.match(await labelSQL.inputValue(),/AVG\(amount\)/i)
  await labelSQL.fill('SELECT SUM(amount) AS tag_value FROM day_trade')
  assert.equal(await attached.isChecked(),false,'手写 SQL 不应自动附带')
  assert.equal(await button('撤销本次修改').count(),0)
  await input('物理模型').selectOption('month_plan')
  assert.equal(await labelSQL.inputValue(),'')
  assert.equal(await input('描述查询需求').inputValue(),'')
  await button('关闭').click()
  assert.deepEqual(errors,[])
  console.log('PDT 生成、追问、待采用拦截、100 和 150 元边界试算、撤销、手改和换模型通过')
}

// 独立按月计划键对账。无达标记录时保留空值，不把计划额按每日行数重复求和。
function truth(){
  const result=sql(`SELECT p.city,p.month_key,SUM(CASE WHEN d.amount >= 100 THEN d.amount END),SUM(d.amount),p.amount
FROM month_plan p LEFT JOIN day_trade d ON d.city=p.city AND DATE_FORMAT(d.sold_on,'%Y-%m')=p.month_key
GROUP BY p.city,p.month_key,p.amount ORDER BY p.city,p.month_key;`)
  const rows=result.split('\n').map(line=>line.split('\t').map(v=>v==='NULL'?null:v))
  assert.equal(rows.length,5)
  assert.deepEqual(rows[0],['安顺','2026-11',null,'42.19','40.00'])
  assert.deepEqual(rows[3],['贵阳','2026-11','123.45','200.01','220.00'])
  return rows
}
function unpack(result){
  assert.equal(result.code,0)
  assert.deepEqual(result.units,Object.fromEntries(metrics.map(code=>[code,'元'])))
  return result.data.map(row=>[...group,...metrics].map(code=>row[code]))
}

async function queryTrial(api,page,query,expected){
  const questions=['查看'+tag.name,'按城市和月份分组，再加上实际成交额和月度计划']
  await page.goto(devURL('query'))
  await withFile(page,async name=>{
    const first=await askQuery(questions[0],'运行查询',page)
    assert.deepEqual(first.answer.query.metrics,[tag.code])
    const {sent,answer}=await askQuery(questions[1],'运行查询',page)
    assert.deepEqual(sent.previous.query,first.answer.query)
    assert.deepEqual(answer.query,query)
    assert.equal(answer.steps.filter(x=>x.includes('amount >= "100"')).length,1)
    assert.ok(answer.steps.some(x=>x.includes('amount >= "100"')&&x.includes(tag.name)))
    assert.equal((await savedChat(api,name,questions)).at(-1).draft,answer.draft)
    const [run]=await Promise.all([
      page.waitForResponse(r=>r.url().endsWith('/pdq/queries')&&r.request().method()==='POST'),
      page.locator('.query-tools .primary').click()
    ])
    assert.equal(run.status(),202)
    const job=await run.json()
    await page.locator('#query-result tbody tr').first().waitFor()
    const {rows}=await api.get('pdq/queries/'+job.id+'/rows')
    assert.deepEqual(rows,expected)
    const [read]=await Promise.all([
      page.waitForResponse(r=>r.url().endsWith('/pdq/metrics/query')&&r.request().method()==='POST'),
      page.getByRole('button',{name:'运行查询',exact:true}).click()
    ])
    assert.equal(read.status(),200)
    assert.deepEqual(unpack(await read.json()),expected)
  })
  console.log('PDQ 追问保留原口径。编辑器 SQL 与三指标组合各五行，逐分吻合')
}

async function scheduledResult(api,query,expected){
  const name='大额成交与月度计划'
  if(!await find(api,'jobs',job.code)){
    await api.admin('POST','pdt/metrics/jobs',{code:job.code,revision:0,name,interval:1,mode:'scheduled',query})
  }
  const saved=await find(api,'jobs',job.code)
  assert.equal(saved.owner,'admin')
  assert.equal(saved.name,name)
  assert.deepEqual(saved.query,query)
  const previous=saved.refresh
  const {batch}=await scheduled(api,previous?.claim||0,'ready',job)
  assert.notEqual(batch,previous?.batch)
  const read=await api.post('pdq/metrics/batch',{...job,batch},precision)
  assert.equal(read.batch,batch)
  assert.deepEqual(unpack(read),expected)
  return batch
}

async function verifyService(api,query,batch,expected){
  const name='大额成交与月计划月报'
  if(!await find(api,'services',apiId)){
    await api.admin('POST','pdd/metrics/publish',{apiId,name,method:'POST',mode:'materialized',job,revision:0})
  }
  const service=await find(api,'services',apiId)
  assert.equal(service.owner,'admin')
  assert.equal(service.name,name)
  assert.equal(service.revision,1)
  assert.ok(!service.stale&&!service.disabled)
  assert.deepEqual(service.job,job)
  assert.deepEqual(service.query,query)
  const grant=(account,revision,status=200)=>api.admin('POST','pdd/metrics/subscription',{apiId,account,revision},{status})
  await grant('alice',2,409)
  await grant((await api.scoped()).id,1,403)
  if(!service.subscribed){
    assert.equal((await api.invoke('POST',{apiId})).code,4031)
    await grant('alice',1)
  }
  const actual=[]
  for(const page of [1,2,3]){
    const raw=await api.invoke('POST',{apiId,batch,page,pageSize:2},{raw:true})
    const value=JSON.parse(raw,(key,v,ctx)=>metrics.includes(key)&&typeof v==='number'?ctx.source:v)
    assert.equal(value.batch,batch)
    assert.equal(value.total,5)
    actual.push(...unpack(value))
  }
  assert.deepEqual(actual,expected)
  console.log('同一 AI 标签的 PDQ 实时与定时结果、PDD 已订阅调用三页五行与独立 SQL 相符')
}

const browser=await chromium.launch({channel:process.env.PDA_TEST_BROWSER||'chrome',headless:true})
const context=()=>browser.newContext({locale:'zh-CN',viewport:{width:1100,height:760}})
let api
try{
  const developer=await context()
  api=await session(developer)
  checkModel(await getModel(api))
  const expected=truth()
  const admin=await context()
  admin.setDefaultTimeout(9000)
  await editorTrial(api,admin)
  await admin.close()
  await verifyReader(api,tag,{ask:true})
  const query=combined(await api.catalog())
  const page=await developer.newPage()
  await queryTrial(api,page,query,expected)
  await page.close()
  await api.post('pdq/metrics/query',{query:{...query,periods:{biz_date:'day'}}},{status:422})
  await api.post('pdq/metrics/query',{query:{...query,versions:{...query.versions,[tag.code]:2}}},{status:409})
  const batch=await scheduledResult(api,query,expected)
  await verifyService(api,query,batch,expected)
}finally{await api?.close();await browser.close()}
