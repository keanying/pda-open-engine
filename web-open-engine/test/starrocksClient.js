/**
 * [INPUT]: bin/starrocks-local 中的本地账号、固定回环服务和 metricSeed 的景区定义。
 * [OUTPUT]: 分开登录管理员、开发者与限定景区的账号，登记口径和版本。client 固定回环地址与开发环境。devURL 和 openModule 核对跨模块新标签地址、窗口隔离与原页保留。等待 PDG 整分钟批次，读取 PDQ 状态和分页，执行独立对账 SQL。首次创建专用密钥。普通与指标 API 的应用调用都不带会话。
 * [POS]: StarRocks 真实场景与可见浏览器共用。校验既有口径。只为专用测试账号分配初始授权。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import {randomBytes} from 'node:crypto'
import {existsSync,readFileSync,writeFileSync} from 'node:fs'
import {join,resolve} from 'node:path'
import {execFileSync} from 'node:child_process'
import {request} from 'playwright-core'
import {setTimeout as wait} from 'node:timers/promises'
import {seedMetrics} from './metricSeed.js'

export const work=resolve(import.meta.dirname,'../../bin/starrocks-local')
export const kit=resolve(import.meta.dirname,'../../backend/test/starrocks')
export function sql(text){
  const cmd=['compose','--project-name','pda-starrocks-local','--env-file',join(work,'docker.env'),'-f',join(kit,'compose.yaml'),
    'exec','-T','starrocks','mysql','-h127.0.0.1','-P9030','-uroot','-N','-B','--default-character-set=utf8mb4','pda_sr_analytics']
  return execFileSync('docker',cmd,{input:text+'\n',encoding:'utf8',windowsHide:true,timeout:30000}).trim()
}
export const baseURL='http://127.0.0.1:8089'
export const devURL=route=>baseURL+'/?env=dev#/'+route
export async function openModule(source,route,click){
  const context=source.context(),url=source.url(),count=context.pages().length
  const [tab]=await Promise.all([context.waitForEvent('page'),click()])
  await tab.waitForURL(devURL(route))
  assert.ok(await tab.evaluate(()=>window.opener===null),'跨模块新标签不能持有原窗口引用')
  assert.equal(source.url(),url,'跨模块时原页地址应保持不变')
  assert.equal(context.pages().length,count+1,'跨模块应只新增一个标签页')
  return tab
}
const env={'X-PDA-Environment':'dev'}
const levels=[
  {code:'scenic',revision:1,via:{model:'region',from:'scenic',to:'city'}},
  {code:'city',revision:1,via:{model:'region',from:'city',to:'province'}},
  {code:'province',revision:1}
]
export const geo={code:'geo',name:'景区行政归属',levels}
export const geography={metrics:['net','buyers','per'],group:[],hierarchy:{code:'geo',revision:1,level:'province',finest:'scenic'}}
export const targets={...geography,metrics:['paid','goal'],hierarchy:{...geography.hierarchy,finest:'city'}}
export const monthlyQuery=revision=>({
  ...targets,metrics:['trade','budget','balance'],group:['biz_date'],periods:{biz_date:'month'},concepts:{biz_date:revision}
})
export const job={code:'regional',revision:1}
export const monthlyJob={code:'calendar',revision:1}
export const closingJob={code:'november',revision:1}
export const closingQuery=months=>({...months,where:{biz_date:['2026-11']}})

export function client(ctx){
  return async (method,route,data,{headers,status=200,raw=false}={})=>{
    const response=await ctx.fetch(baseURL+'/api/'+route,{
      method,data,headers:{...env,...headers},maxRedirects:0,timeout:70000
    })
    const text=await response.text()
    if(response.status()!==status){
      const detail=response.ok()?'':text.slice(0,200)
      throw Error(method+' '+route.split('?')[0]+' HTTP '+response.status()+' '+detail)
    }
    return raw||!response.ok()?text:JSON.parse(text)
  }
}

// 只为新建的专用账号授权。既有账号必须匹配本机凭据和已登记的行范围。
async function scopedUser(admin,user){
  const id='scope_a',name='联调 · 仅景区 A'
  const path=resolve(work,'scope.local')
  const accounts='pdg/session/accounts'
  let account=(await admin('GET',accounts)).find(a=>a.id===id)
  if(!existsSync(path)){
    assert.ok(!account,'已存在同名账号，请核对本地联调实例')
    writeFileSync(path,randomBytes(18).toString('hex'),{flag:'wx',mode:0o600})
  }
  const password=readFileSync(path,'utf8').trim()
  if(!account)account=await admin('POST',accounts,{id,name,password,role:'developer'})
  assert.ok(account.managed&&account.name===name&&account.roles.join()==='developer')
  const rows={
    ticket:{field:'poi',values:['001','002']},returned:{field:'scenic',values:['A']}
  }
  if(account.revision===1){
    account=await admin('PUT',accounts+'/'+id,{
      revision:1,roles:['developer'],features:['query'],modules:['PDQ','PDD'],
      data:{models:['ticket','returned','codes','region'],tags:['paid','buyers','refund','net','per'],rows}
    })
  }
  assert.equal(account.revision,2,'限定景区账号的测试授权已变更')
  assert.deepEqual(account.data.rows,rows)
  await user('POST','pdg/session',{id,password})
  return {id,get:(path,options)=>user('GET',path,undefined,options),post:(path,data,options)=>user('POST',path,data,options)}
}

export async function session(browserContext){
  const access=JSON.parse(readFileSync(resolve(work,'access.json'),'utf8'))
  const contexts=[]
  async function create(){
    const ctx=await request.newContext()
    contexts.push(ctx)
    return ctx
  }
  const admin=client(await create()),user=client(browserContext?.request||await create()),app=client(await create())
  const close=async()=>{await Promise.all(contexts.map(c=>c.dispose()))}
  try{
    const who=await admin('POST','pdg/session',{id:'admin',password:access.admin})
    assert.ok(who)
    const account=(await admin('GET','pdg/session/accounts')).find(u=>u.id==='alice')
    assert.equal(account?.name,'景区经营分析','请在专用联调实例执行')
    if(account.revision===0){
      await admin('PUT','pdg/session/accounts/alice',{
        revision:0,roles:['developer'],modules:['PDD','PDT','PDQ','PDG'],data:{allModels:true,allTags:true}
      })
    }
    await user('POST','pdg/session',{id:'alice',password:access.alice})
    const get=(path,options)=>user('GET',path,undefined,options)
    const post=(path,data,options)=>user('POST',path,data,options)
    const catalog=()=>user('GET','pdt/metrics')
    const keyPath=resolve(work,'xpftkey.local')
    async function key(){
      if(existsSync(keyPath))return readFileSync(keyPath,'utf8').trim()
      const {key}=await post('pdd/metrics/key',{action:'create'})
      writeFileSync(keyPath,key,{flag:'wx',mode:0o600})
      return key
    }
    async function invoke(method,input,options={}){
      const query=new URLSearchParams()
      if(method==='GET'){
        for(const [k,value] of Object.entries(input)){
          if(k==='path')for(const [name,v] of Object.entries(value))query.set('path.'+name,v)
          else query.set(k,value)
        }
      }
      return app(method,'pdd/invoke'+(method==='GET'?'?'+query:''),method==='GET'?undefined:input,{
        headers:{xpftkey:await key()},...options
      })
    }
    const scoped=async()=>scopedUser(admin,client(await create()))
    const endpoints=()=>user('GET','pdd/endpoints')
    const call=async(method,path,input,options={})=>app(method,path.slice(1)+(method==='GET'?'?'+new URLSearchParams(input):''),method==='GET'?undefined:input,{
      headers:{xpftkey:await key()},...options
    })
    return {get,post,catalog,app,admin,invoke,scoped,close,endpoints,call,key}
  }catch(error){await close();throw error}
}

export async function definitions({post,catalog}){
  const current=await catalog()
  assert.equal(current.ready,true)
  const create=async (route,input)=>{
    const collection=route==='pdt/metrics'?'metrics':route.split('/').at(-1)
    const old=current[collection].find(m=>m.code===input.definition.code)
    if(!old)return post(route,input)
    if(old.code!=='biz_date')assert.equal(old.revision,1,'请保留联调初始版本 '+old.code)
    // 先采集再登记时，服务端附上实际使用的列类型和模型版本。业务口径仍须逐项一致。
    const {modelRevision,schema,...body}=old.body
    if(modelRevision!==undefined||schema!==undefined){
      assert.ok(body.model&&modelRevision>0&&schema?.[body.field])
      assert.deepEqual(Object.keys(schema).sort(),[...new Set([body.field,...Object.values(body.dimensions||{}),...(body.filters||[]).map(x=>x.field)])].sort())
    }
    assert.deepEqual(body,input.definition,'已有联调口径不符 '+old.code)
  }
  await seedMetrics(create,[{model:'day_trade',field:'city'},{model:'month_plan',field:'city'}])
  for(const [code,model,date] of [['trade','day_trade','sold_on'],['budget','month_plan','month_key']]){
    await create('pdt/metrics',{revision:0,definition:{
      code,unit:'元',model,field:'amount',aggregate:'SUM',dimensions:{city:'city',period:date}
    }})
  }
  await create('pdt/metrics',{revision:0,definition:{code:'balance',formula:{left:'trade',right:'budget',op:'-'}}})
  await create('pdt/metrics/concepts',{confirmed:true,revision:0,definition:{
    code:'biz_date',name:'经营日期',kind:'time',meaning:'按自然月对齐每日成交与每月计划',space:'公历',
    bindings:[{model:'day_trade',field:'sold_on',space:'公历',grain:'day'},{model:'month_plan',field:'month_key',space:'公历',grain:'month'}]
  }})
  const {edges}=await post('pdt/metrics/hierarchies/check',{definition:geo})
  assert.deepEqual(edges.map(e=>[e.children,e.parents,e.emptyRows,e.invalidParents,e.missingNext]),[[4,3,0,0,0],[3,2,0,0,0]])
  await create('pdt/metrics/hierarchies',{confirmed:true,revision:0,definition:geo})
}

export async function prepare(api){
  await definitions(api)
  const {jobs,services,concepts}=await api.catalog()
  const months=monthlyQuery(concepts.find(item=>item.code==='biz_date').revision)
  for(const plan of [
    {code:job.code,name:'景区净支付 · 每分钟',mode:'scheduled',interval:1,query:geography},
    {code:closingJob.code,name:'11 月成交对账 · 每分钟',mode:'scheduled',interval:1,query:closingQuery(months)},
    {code:monthlyJob.code,name:'月度计划差额 · 预计算',mode:'precomputed',query:months}
  ]){
    const old=jobs.find(x=>x.code===plan.code)
    if(!old)await api.post('pdt/metrics/jobs',{...plan,revision:0})
    else assert.ok(old.owner==='alice'&&!old.disabled&&!old.stale&&old.revision===1&&old.mode===plan.mode,'请核对联调任务 '+plan.code)
  }
  for(const input of [
    {apiId:'region_net',name:'景区净支付 · 实时',method:'POST',mode:'realtime',query:geography},
    {apiId:'region_batch',name:'景区净支付 · 定时',method:'GET',mode:'materialized',job},
    {apiId:'region_target',name:'门票与分市目标',method:'GET',mode:'realtime',query:targets},
    {apiId:'november_report',name:'11 月成交对账 · 定时',method:'GET',mode:'materialized',job:closingJob},
    {apiId:'monthly_batch',name:'成交与月度计划 · 预计算',method:'GET',mode:'materialized',job:monthlyJob},
    {apiId:'monthly_sales',name:'成交与月度计划',method:'POST',mode:'realtime',query:months,parameters:['biz_date']}
  ]){
    const old=services.find(x=>x.code===input.apiId)
    if(!old)await api.post('pdd/metrics/publish',{revision:0,...input})
    else assert.ok(!old.disabled&&!old.stale&&old.method===input.method&&old.mode===input.mode,'请核对联调服务 '+input.apiId)
    if(!old?.subscribed)await api.admin('POST','pdd/metrics/subscription',{apiId:input.apiId,revision:old?.revision||1,account:'alice'})
  }
  return months
}

export async function scheduled(api,previous=0,expected='ready',target=job){
  const deadline=Date.now()+110000
  let state
  while(Date.now()<deadline){
    const entry=(await api.catalog()).jobs.find(x=>x.code===target.code)
    assert.ok(entry?.mode==='scheduled'&&entry.interval===1&&entry.revision===target.revision&&!entry.disabled&&!entry.stale)
    state=entry.refresh
    if(state?.claim>previous&&state.state!=='running'){
      // 重启后先等新的整分钟结果，跳过上次手动刷新或已失败的批次。
      if(!previous&&(state.state!=='ready'||state.claim%60000!==0)){
        previous=state.claim
        continue
      }
      assert.equal(state.state,expected,'请核对调度状态 '+JSON.stringify(state))
      assert.equal(state.claim%60000,0,'不是整分钟调度的计算')
      assert.ok(state.batch)
      console.log(target.code,new Date(state.claim).toISOString(),state.state,state.batch.slice(0,12))
      return state
    }
    await wait(2000)
  }
  throw Error('未等到 PDG 自动计算 '+JSON.stringify(state))
}
