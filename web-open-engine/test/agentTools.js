/**
 * [INPUT]: 本机八角色会话、PDQ 实际模型目录和账号可见的 PDD 线上版本。
 * [OUTPUT]: 对账五种目录工具。核对拒绝、空结果、检索无执行、查询文件恢复和检索依据。
 * [POS]: 只接入 roleScenarios 的本机 AI 联调。临时文件沿用 withFile 清理。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import {withFile} from './aiQuery.js'
import {baseURL} from './starrocksClient.js'

const route='pdq/metrics/assist'
const modelQ='列出可访问的数据模型'
const fieldQ='门票售票明细有哪些字段'
const tagQ='有哪些可用标签'
const apiQ='有哪些已发布的 API'
const lineageQ='ticket 的下游有哪些'

export async function checkTools(page,request,role,ai,models,endpoints){
  const ask=(question,options={})=>request('POST',route,{chat:true,question},options)
  if(role==='ordinary'){
    for(const q of [modelQ,fieldQ,tagQ,lineageQ,apiQ])await ask(q,{status:403})
    return
  }
  assert.ok(ai.local&&ai.toolCalling,'目录工具联调只使用本机模型')
  const full=role==='superadmin'
  const book=await request('GET','pdq/metrics')
  const visibleTags=new Set(book.metrics.map(m=>m.code))
  const allowedModels=Object.keys(models).sort()
  const result=async(question,name)=>{
    const reply=await ask(question)
    assert.ok(!reply.query&&!reply.draft&&!reply.measures&&reply.tools?.length,role+' '+question+' 应只检索')
    const {tools}=reply
    assert.deepEqual(tools.map(f=>f.tool),[name])
    assert.doesNotMatch(JSON.stringify(tools),/"(?:rows|args|apiKey|owner|query|sql|parameters|values|filters|draft|where|rules|session|credential)"/i)
    return {reply,hits:tools[0].items}
  }
  const tables=await result(modelQ,'search_models')
  assert.deepEqual(tables.hits.map(h=>h.code).sort(),allowedModels)
  const fields=await result(fieldQ,'list_fields')
  assert.deepEqual(fields.hits.map(h=>h.fields),[models.ticket.fields])
  const tags=await result(tagQ,'search_metrics')
  assert.equal(tags.hits.length,Math.min(visibleTags.size,8))
  assert.ok(tags.hits.every(h=>visibleTags.has(h.code)))
  const tree=await result(lineageQ,'get_lineage')
  const {lineage}=tree.reply
  assert.deepEqual(lineage.focus.fields,models.ticket.fields)
  assert.ok(lineage.downstream.every(n=>visibleTags.has(n.code)))
  if(!full){
    assert.deepEqual(lineage.downstream,[])
    assert.deepEqual(tags.hits,[])
    const blocked=await ask('查看退款金额的血缘')
    assert.ok(blocked.ask&&!blocked.tools&&!blocked.query&&!blocked.lineage)
  }
  if(endpoints){
    const expected=new Set(endpoints.items.filter(a=>a.online).map(a=>a.apiId))
    for(const s of book.services||[])if(s.query&&!s.disabled&&!s.stale)expected.add(s.code)
    const {hits}=await result(apiQ,'search_apis')
    assert.ok(hits.every(h=>expected.has(h.code)&&h.method&&h.revision))
    if(!full)assert.ok(hits.every(h=>h.kind!=='service'),'目录管理权不能代替指标数据授权')
    if(full){
      assert.ok(hits.length,'超管应看到已发布的服务')
      const {hits:empty}=await result('查找 nope_1a9de8c2 的 API','search_apis')
      assert.deepEqual(empty,[])
      const service=book.services?.find(a=>a.query&&!a.disabled&&!a.stale)
      assert.ok(service,'联调目录应有已发布的指标 API')
      const {hits:found}=await result('查找 '+service.code+' 接口','search_apis')
      assert.deepEqual(found.map(h=>[h.kind,h.code,h.revision]),[['service',service.code,service.revision]])
      const ordinary=endpoints.items.find(a=>a.online)
      if(ordinary){
        const {hits:live}=await result('查找 '+ordinary.apiId+' 接口','search_apis')
        assert.deepEqual(live.map(h=>h.code),[ordinary.apiId])
      }
    }
  }else{
    const blocked=await ask(apiQ)
    assert.ok(blocked.ask&&!blocked.tools&&!blocked.draft,'未开放 PDD 的角色不能检索接口')
  }
  if(full){
    const combined=await ask('帮我检索退款相关的指标和模型')
    assert.equal(combined.catalog,true)
    assert.ok(!combined.draft&&!combined.query)
    assert.deepEqual(new Set(combined.tools.map(f=>f.tool)),new Set(['search_models','search_metrics']))
    const assets=combined.tools.flatMap(f=>f.items)
    assert.ok(assets.some(t=>t.kind==='model'&&t.code==='returned'))
    assert.ok(assets.some(t=>t.kind==='metric'&&t.code==='refund'))
    const {hits:unknown}=await result('列出 unknown_ticket 的字段','list_fields')
    assert.deepEqual(unknown,[])
    const {hits:short}=await result('每日成交的字段','list_fields')
    assert.deepEqual(short.map(h=>h.fields),[models.day_trade.fields])
  }
  if(full||role==='developer')await verifyFile(page,request,models.ticket.fields)
  console.log(role,'目录工具通过，授权模型',allowedModels.length,'授权标签',visibleTags.size)
}

// 用同一个查询文件确认目录检索不触发 SQL、指标执行或接口调用，历史记录不缓存字段。
async function verifyFile(page,request,fields){
  const chat=page.locator('#ai-panel').getByRole('log')
  const unintended=[]
  const observe=req=>{
    const url=new URL(req.url())
    if(req.method()==='POST'&&/^\/api\/(pdq\/(queries|metrics\/query)|pdd\/(invoke|endpoints\/debug|metrics\/preview))/.test(url.pathname))unintended.push(url.pathname)
  }
  await withFile(page,async(name,file)=>{
    page.on('request',observe)
    try{
      const editor=page.locator('#editor .cm-content')
      const original=await editor.innerText()
      const input=page.getByLabel('描述查询需求',{exact:true})
      await input.fill(fieldQ)
      const saved=page.waitForResponse(r=>r.request().method()==='PUT'&&r.url().endsWith('/session/records')&&
        r.request().postDataJSON().changes.some(c=>c.name==='queryTasks'&&c.rows.some(t=>t.values[0]===name&&t.chat?.turns?.at(-1)?.catalog)),{timeout:30000})
      const [reply]=await Promise.all([page.waitForResponse(r=>r.request().method()==='POST'&&r.url()===baseURL+'/api/'+route,{timeout:45000}),input.press('Enter')])
      assert.ok(reply.ok())
      await chat.getByText(fields.join('、'),{exact:true}).waitFor()
      assert.equal(await editor.innerText(),original)
      assert.equal(await chat.getByRole('button',{name:'运行查询'}).count(),0)
      assert.ok((await saved).ok())
      const rows=(await request('GET','pdq/session/records')).queryTasks.rows
      assert.deepEqual(rows.find(f=>f.values[0]===name).chat.turns,[{question:fieldQ,catalog:true}])
      await page.reload()
      await file.click()
      await chat.getByRole('button',{name:'按当前权限重新提问'}).click()
      assert.equal(await input.inputValue(),fieldQ)
      assert.equal(await chat.getByText(fields.join('、'),{exact:true}).count(),0)
      assert.deepEqual(unintended,[])
    }finally{page.off('request',observe)}
  })
}
