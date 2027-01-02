/**
 * [INPUT]: 本机 pda-coder、StarRocks 景区样本和独立浏览器会话。
 * [OUTPUT]: 提供查询文件隔离和问数断言。验证混查、保存重试、文件恢复和下钻转接口。用独立 SQL 和受限调用方核对返回范围。
 * [POS]: PDT、PDQ 和八角色浏览器用例共用。仅清理本次创建的查询文件。发布和调用沿用 analysisBrowser。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import {randomBytes} from 'node:crypto'
import {setTimeout as pause} from 'node:timers/promises'
import {baseURL,devURL,openModule,session,sql} from './starrocksClient.js'

const button=(name,root)=>root.getByRole('button',{name,exact:true})
const panel=page=>page.locator('#ai-panel')
const files=page=>page.getByRole('navigation',{name:'查询文件夹'})
const editor=page=>page.locator('#editor .cm-content')

export async function askQuery(question,action,target){
  const panel=target.locator('#ai-panel')
  const chat=panel.getByRole('log')
  const input=panel.getByLabel('描述查询需求',{exact:true})
  await input.fill(question)
  const [reply]=await Promise.all([
    target.waitForResponse(r=>r.url()===baseURL+'/api/pdq/metrics/assist'&&r.request().method()==='POST',{timeout:70000}),
    button('发送',panel).click()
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

// 刷新页面会读到未同步的本地草稿。必须在服务端看到问题、完整 SQL 和方案才能通过。
export async function savedChat(api,name,questions){
  for(let n=0;n<50;n++){
    const records=await api.get('pdq/session/records')
    const file=records.queryTasks?.rows.find(row=>row.values[0]===name)
    const turns=file?.chat?.turns
    if(turns?.length===questions.length&&turns.at(-1).written&&file.values[2].trimEnd().endsWith(turns.at(-1).draft)){
      assert.deepEqual(turns.map(t=>t.question),questions)
      return turns
    }
    await pause(100)
  }
  throw Error(name+' 的对话或 SQL 未保存到服务端')
}

export async function withFile(page,check){
  const name='AI 回归 · '+randomBytes(6).toString('hex')
  await button('新建查询',page.getByRole('group',{name:'即席目录'})).click()
  const input=page.getByLabel('新查询名称',{exact:true})
  await input.fill(name)
  await input.press('Enter')
  const file=files(page).getByText(name,{exact:true})
  await file.waitFor()
  try{
    if(!await panel(page).isVisible())await button('AI小数',page).click()
    await check(name,file)
  }finally{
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

async function reopen(page,name,questions){
  const ctx=await page.context().browser().newContext({locale:'zh-CN'})
  ctx.setDefaultTimeout(8000)
  const fresh=await session(ctx)
  try{
    const tab=await ctx.newPage()
    await tab.goto(devURL('query'))
    await files(tab).getByText(name,{exact:true}).click()
    if(!await panel(tab).isVisible())await button('AI小数',tab).click()
    for(const text of questions)await panel(tab).getByText(text,{exact:true}).waitFor()
    await button('运行查询',panel(tab)).waitFor()
    assert.equal(await tab.locator('#query-result tbody tr').count(),0,'重开文件不应自动执行')
  }finally{await fresh.close();await ctx.close()}
}

// 直接按原始门票去重，避免复用指标计划或将多个景区的买家数相加。
function oracle(detail){
  const group='g.province,g.city'+(detail?',g.scenic':'')
  const refunds="SELECT scenic,SUM(cents) refund FROM returned GROUP BY scenic"
  const sales="SELECT c.scenic,t.buyer FROM ticket t JOIN codes c ON c.poi=t.poi"
  const tickets="SELECT "+group+",COUNT(DISTINCT buyer) buyers,COUNT(*) sales FROM ("+sales+") s JOIN region g ON s.scenic=g.scenic WHERE g.city='贵阳' GROUP BY "+group
  const amount="SELECT "+group+",SUM(r.refund) refund FROM region g LEFT JOIN ("+refunds+") r ON g.scenic=r.scenic WHERE g.city='贵阳' GROUP BY "+group
  const keys=detail?'province,city,scenic':'province,city'
  const raw=sql('SELECT '+keys+',refund,buyers,sales FROM ('+tickets+') t JOIN ('+amount+') r USING ('+keys+') ORDER BY '+keys+';')
  return raw.split('\n').map(line=>line.split('\t').map(v=>v==='NULL'?null:v))
}

export async function mixedAPI(page,api,publish,capture){
  const model=await api.get('pdq/metrics/assist')
  assert.ok(model.local&&model.model==='pda-coder','请启用本机 pda-coder')
  const questions=[],chat=panel(page).getByRole('log')
  const transfer=button('转为 API',page)
  const grid=page.locator('#query-result .metric-rows tbody tr')
  const route=baseURL+'/api/pdq/metrics/query'
  const calls=[]
  page.on('request',r=>{if(r.method()==='POST'&&[route,baseURL+'/api/pdq/queries'].includes(r.url()))calls.push(r.url())})
  await withFile(page,async(name,file)=>{
    async function ask(text){
      const {sent,answer}=await askQuery(text,'运行查询',page)
      assert.deepEqual(sent.history,questions.slice(-2))
      questions.push(text)
      assert.deepEqual(answer.measures,[{model:'ticket',field:'*',aggregate:'COUNT'}])
      assert.ok(await transfer.isDisabled(),'尚未执行的草稿不得转接口')
      assert.deepEqual(calls,[],'问数、追问、切换文件不能自动执行')
      return {sent,answer}
    }
    const first=await ask('按景区查看退款金额和售票记录数')
    assert.deepEqual(first.answer.query.group,['scenic'])
    const second=await ask('改成按城市')
    assert.equal(second.answer.query.hierarchy.level,'city')
    // 只拦截测试文件的第三轮写入。保留原页面，从提示重试真实接口。
    const sync='**/api/*/session/records'
    const reject=route=>{
      const req=route.request()
      if(req.method()==='PUT'&&req.postDataJSON().changes.some(c=>c.name==='queryTasks'&&
        c.rows.some(t=>t.values[0]===name&&t.chat?.turns.length===3))){
        return route.fulfill({status:503,json:{error:'联调模拟暂时无法写入'}})
      }
      return route.continue()
    }
    await page.route(sync,reject)
    let third
    const issue=page.getByRole('alert').filter({hasText:'业务记录未同步'})
    try{
      third=await ask('只看贵阳')
      await issue.waitFor()
      await page.locator('#editor').getByText('待同步',{exact:true}).waitFor()
    }finally{await page.unroute(sync,reject)}
    await button('重试',issue).click()
    await issue.waitFor({state:'hidden'})
    assert.deepEqual(third.answer.query.where.city,['贵阳'])
    const stored=await savedChat(api,name,questions)
    assert.deepEqual(stored.at(-1).query,third.answer.query)
    await withFile(page,async()=>{
      assert.equal(await chat.locator('.turn').count(),0,'新文件不应带入上一文件对话')
      assert.doesNotMatch(await editor(page).innerText(),/贵阳/)
    })
    await file.click()
    await chat.getByText(questions[2],{exact:true}).waitFor()
    await reopen(page,name,questions)
    await page.reload()
    await chat.getByText(questions[2],{exact:true}).waitFor()
    const {sent,answer}=await ask('加上买家数')
    assert.deepEqual(sent.previous,{query:third.answer.query,measures:third.answer.measures})
    assert.deepEqual(answer.query.metrics,['refund','buyers'])
    assert.deepEqual(answer.query.where.city,['贵阳'])
    const saved=await savedChat(api,name,questions)
    assert.equal(saved.at(-1).draft,answer.draft)
    assert.match(answer.draft,/COUNT\(DISTINCT/)
    assert.match(answer.draft,/贵阳/)
    async function run(label,detail){
      const [response]=await Promise.all([
        page.waitForResponse(r=>r.url()===route&&r.request().method()==='POST'),
        button(label,page).click()
      ])
      assert.equal(response.status(),200)
      const body=response.request().postDataJSON()
      const {apiSQL,data,total,traceId}=await response.json()
      assert.equal(body.prepareAPI,true)
      assert.ok(traceId&&apiSQL?.includes('贵阳'))
      const columns=['province','city',...(detail?['scenic']:[]),...answer.columns]
      const rows=oracle(detail)
      assert.equal(rows.length,total)
      assert.deepEqual(data.map(item=>columns.map(k=>item[k]===null?null:String(item[k]))),rows)
      await grid.first().waitFor()
      assert.deepEqual(await grid.evaluateAll(trs=>trs.map(tr=>Array.from(tr.cells,td=>td.textContent.trim()))),
        rows.map(values=>values.map(v=>v??'NULL')))
      assert.ok(await transfer.isEnabled())
      return {query:{columns,rows,total},apiSQL,traceId,body}
    }
    const city=await run('运行查询',false)
    assert.equal(city.apiSQL,answer.draft)
    await capture('AI-贵阳去重')
    const scoped=await api.scoped()
    await scoped.post('pdq/metrics/query',city.body,{status:403})
    const restricted=await scoped.post('pdq/metrics/query',{...city.body,prepareAPI:false})
    assert.ok(!restricted.apiSQL)
    assert.deepEqual(restricted.data.map(r=>[r.city,r.refund,r.buyers,r[answer.columns.at(-1)]]),[['贵阳',2000,2,2]])
    await api.post('pdq/metrics/query',{...city.body,columns:[]},{status:409})
    const detail=await run('下钻 贵阳 的景区',true)
    assert.notEqual(detail.apiSQL,answer.draft)
    assert.notEqual(detail.traceId,city.traceId)
    assert.ok(detail.apiSQL.includes('贵州'))
    await capture('AI-景区下钻')
    const service=await publish('ai',detail.query,detail.apiSQL)
    await scopedCall(api,scoped,service,detail.query)
    // 回到原查询手改后，不能再转出上一次下钻的 API。
    await editor(page).press('Control+End')
    await page.keyboard.insertText('\nLIMIT 1')
    assert.ok(await transfer.isDisabled())
    await page.getByText('条件已更改，请重新运行',{exact:true}).waitFor()
    assert.deepEqual(calls,[route,route])
    console.log('中文问数、标签与模型混查、服务端重开、四轮追问、限权复算和当前下钻视图转 API 通过')
  })
}

// 同一条已发布的 SQL 由不同账号订阅。受限调用方只能读取景区 A。
async function scopedCall(api,scoped,{apiId,version,published},{columns,rows}){
  assert.ok(!(await scoped.get('pdd/endpoints')).hasKey,'受限样本账号已有密钥，保留原样')
  const {key}=await scoped.post('pdd/metrics/key',{action:'create'})
  const call=()=>api.call('POST',published.path,{apiId},{headers:{xpftkey:key}})
  const subscribe=remove=>scoped.post('pdd/endpoints/subscription',{apiId,version,remove})
  try{
    assert.equal((await call()).code,4031)
    await subscribe(false)
    try{
      const reply=await call()
      assert.equal(reply.code,0)
      assert.equal(reply.total,1)
      assert.deepEqual(reply.data.map(row=>columns.map(k=>String(row[k]))),rows.filter(row=>row[2]==='A'))
    }finally{await subscribe(true)}
    assert.equal((await call()).code,4031)
    console.log('受限订阅者只读取景区 A，取消订阅后立即拒绝')
  }finally{await scoped.post('pdd/metrics/key',{action:'revoke'})}
}

// 在已经按角色登录的窗口执行自然语言转 SQL。普通账号连问数接口也不能访问。
export async function roleChat(page,request,role,ai,editable){
  const question='按售票点统计门票售票明细的金额合计'
  if(role==='ordinary'){
    await request('POST','pdq/metrics/assist',{chat:true,question},{status:403})
    return
  }
  assert.ok(ai.local&&ai.model==='pda-coder','只在本机模型验证角色问数')
  const full=role==='superadmin'
  if(full){
    const reply=await request('POST','pdq/metrics/assist',{chat:true,question:'按景区查看退款金额和售票记录数'})
    assert.deepEqual(reply.query?.metrics,['refund'])
    const {query,measures,columns}=reply
    const result=await request('POST','pdq/metrics/query',{query,measures,columns,page:1,pageSize:50,prepareAPI:true})
    assert.equal(result.apiSQL,reply.draft)
    assert.deepEqual(result.data.map(r=>r.scenic),['A','B','C','D'])
  }
  await withFile(page,async name=>{
    const {answer}=await askQuery(question,'撤销本次修改',page)
    assert.equal(answer.model,'ticket')
    assert.match(answer.draft,/SUM\s*\(.*cents/i)
    assert.doesNotMatch(answer.draft,/buyer|returned|001|002/i)
    const reader={get:path=>request('GET',path)}
    async function run(){
      const [response]=await Promise.all([
        page.waitForResponse(r=>r.url()===baseURL+'/api/pdq/queries'&&r.request().method()==='POST'),
        page.locator('.query-tools .primary').click()
      ])
      assert.equal(response.status(),202)
      const job=await response.json()
      await page.locator('#query-result tbody tr').first().waitFor()
      return (await reader.get('pdq/queries/'+job.id+'/rows')).rows
    }
    await savedChat(reader,name,[question])
    const amounts=full?sql('SELECT poi,SUM(cents) AS total FROM ticket GROUP BY poi ORDER BY total DESC;')
      .split('\n').map(line=>line.split('\t')):[['001','10000'],['002','5000']]
    assert.equal(amounts.length,full?5:2)
    assert.deepEqual((await run()).sort(),[...amounts].sort())
    let draft=answer.draft
    if(role==='analyst'||full){
      const questions=[question],ascending=[...amounts].reverse()
      async function modify(text,pattern,rows){
        const {sent,answer:next}=await askQuery(text,'撤销本次修改',page)
        assert.deepEqual(sent.history,questions.slice(-2))
        assert.ok(!sent.model&&!sent.current)
        assert.equal(sent.priorSQL,draft)
        assert.equal(next.model,'ticket')
        draft=next.draft
        assert.match(draft,/GROUP BY[\s\S]+ORDER BY/i)
        assert.match(draft,pattern)
        questions.push(text)
        await savedChat(reader,name,questions)
        assert.deepEqual(await run(),rows)
      }
      await modify('按金额从高到低排序',/DESC$/i,amounts)
      await modify('只看金额最高的一个售票点',/DESC\s+LIMIT\s+1$/i,amounts.slice(0,1))
      await page.reload()
      await panel(page).getByText(questions.at(-1),{exact:true}).waitFor()
      await modify('改成从低到高排序',/ASC\s+LIMIT\s+1$/i,ascending.slice(0,1))
      await modify('只看前 2 名',/ASC\s+LIMIT\s+2$/i,ascending.slice(0,2))
      await modify('取消行数限制',/ASC$/i,ascending)
      await modify('只看金额超过 6000 的售票点',/HAVING\s+SUM\s*\(.*cents.*\)\s*>\s*6000[\s\S]+ASC$/i,ascending.filter(([,v])=>Number(v)>6000))
      console.log(role,'七轮问数，重载后延续分组、排序和取前几名，取消限制后按金额筛选')
    }
    const transfer=button('转为 API',page)
    if(editable||full){
      const target=await openModule(page,'endpoints',()=>transfer.click())
      await target.getByRole('dialog',{name:'新建 API'}).waitFor()
      assert.equal((await target.getByLabel('API 查询 SQL').inputValue()).trim(),draft)
      await target.close()
    }else{
      assert.equal(await transfer.count(),0)
      await request('POST','pdq/metrics/query',{prepareAPI:true,query:{metrics:['refund']}},{status:403})
    }
    if(full)return
    const missing=await request('POST','pdq/metrics/assist',{chat:true,question:'按售票点查看买家数',history:[question]})
    assert.deepEqual(Object.keys(missing),['ask'])
    assert.doesNotMatch(missing.ask,/buyer|buyers/)
  })
}
