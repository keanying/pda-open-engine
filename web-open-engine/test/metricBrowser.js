/**
 * [INPUT]: Vite 构建产物、Go 主入口、shared/samples/geography.sql 和本机 Chromium 浏览器。
 * [OUTPUT]: 创建临时 SQLite 实例，使用真实登录、授权、指标与概念登记接口准备环境。允许权限管理员授予或撤销样例订阅。
 * [POS]: metricScenarios.js 独占的回环测试。退出后关闭进程并清除该次测试目录。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import {execFileSync,spawn} from 'node:child_process'
import {once} from 'node:events'
import {mkdtempSync,readFileSync,realpathSync,rmSync,writeFileSync} from 'node:fs'
import {createServer} from 'node:net'
import {tmpdir} from 'node:os'
import {basename,dirname,join,resolve} from 'node:path'
import {DatabaseSync} from 'node:sqlite'
import {setTimeout as wait} from 'node:timers/promises'
import {chromium} from 'playwright-core'
import {stringify} from 'yaml'

const root=resolve(import.meta.dirname,'../..')

async function localURL(){
  const listener=createServer()
  listener.listen(0,'127.0.0.1')
  await once(listener,'listening')
  const {port}=listener.address()
  await new Promise((resolve,reject)=>listener.close(err=>err?reject(err):resolve()))
  return 'http://127.0.0.1:'+port
}

// 显式填写校验所需的地址。离线测试不复用项目配置和开发库。
function isolatedConfig(url){
  const address='127.0.0.1:1'
  const sql={address,username:'test',database:'test_db',max_open:2,lifetime:'1m'}
  const config={
    app:{},api:'/api',environments:{enabled:['dev'],runtime:'dev',databases:{dev:'it_dev'}},
    identity:{storage:'users'},services:{pdg:{storage:'work'}},
    data:{business:'sqlite',timeout:'1s',mysql:{...sql},starrocks:{...sql},redis:{address,pool_size:1},kafka:{brokers:[address],client_id:'it'}}
  }
  config.app.domain=url
  config.identity.mode='demo'
  config.identity.users=[{id:'admin',name:'权限管理员',roles:['superadmin']},{id:'alice',name:'开发者',roles:['developer']}]
  config.identity.catalogs={dev:{models:{
    ticket:{name:'门票售票明细',level:'F2',fields:['poi','buyer','cents']},
    returned:{name:'景区退款明细',level:'F2',fields:['scenic','cents']},
    codes:{name:'售票点对照',level:'F2',fields:['poi','scenic']},
    region:{name:'景区行政归属',level:'F2',fields:['scenic','city','province']},
    target:{name:'分市目标',level:'F2',fields:['city','amount']}
  },tags:{paid:'支付金额',refund:'退款金额',buyers:'买家数',net:'净支付',per:'人均净支付',goal:'城市目标'}}}
  config.metrics={dev:{file:'rows.db'}}
  return config
}

async function launch(deferred,dir,url){
  const exe=join(dir,process.platform==='win32'?'app.exe':'app')
  execFileSync('go',['build','-o',exe,'./backend/pda-open-engine-app'],{cwd:root,windowsHide:true})
  writeFileSync(join(dir,'config.yaml'),stringify(isolatedConfig(url)))
  const server=spawn(exe,['-config','config.yaml'],{cwd:dir,windowsHide:true,stdio:['ignore','ignore','pipe']})
  let log=''
  server.stderr.on('data',b=>{log=(log+b).slice(-1100)})
  const done=once(server,'close')
  deferred.push(async()=>{
    if(server.exitCode===null)server.kill()
    await done
  })
  await once(server,'spawn')
  for(let i=0;i<150&&server.exitCode===null;i++){
    try{
      const config=await fetch(url+'/runtime-config.json',{signal:AbortSignal.timeout(500)})
      if(config.ok)return
    }catch{ /* 等待监听完成。 */ }
    await wait(100)
  }
  throw Error('临时服务未能启动 '+log)
}

async function seed(post){
  const define=definition=>post('pdt/metrics',{revision:0,definition})
  await define({code:'paid',unit:'分',model:'ticket',field:'cents',aggregate:'SUM',dimensions:{site:'poi'}})
  await define({code:'buyers',unit:'人',model:'ticket',field:'buyer',aggregate:'COUNT_DISTINCT',dimensions:{site:'poi'}})
  await define({code:'refund',unit:'分',model:'returned',field:'cents',aggregate:'SUM',dimensions:{site:'scenic'}})
  await define({code:'net',formula:{left:'paid',right:'refund',op:'-',zeroMissing:true}})
  await define({code:'per',formula:{left:'net',right:'buyers',op:'/'}})
  await define({code:'goal',model:'target',field:'amount',unit:'分',aggregate:'SUM',dimensions:{city:'city'}})
  const concept=(code,name,bindings)=>post('pdt/metrics/concepts',{confirmed:true,revision:0,definition:{code,name,kind:'entity',space:name+'编码',meaning:'按'+name+'的标准编码归集门票和退款',bindings:bindings.map(b=>({space:name+'编码',...b}))}})
  await concept('scenic','景区',[{model:'ticket',field:'poi',space:'售票点',via:{model:'codes',from:'poi',to:'scenic'}},{model:'returned',field:'scenic'}])
  await concept('city','城市',[{model:'region',field:'city'},{model:'target',field:'city'}])
  await concept('province','省份',[{model:'region',field:'province'}])

}

export async function metricBrowser(t){
  const base=realpathSync(tmpdir()),dir=mkdtempSync(join(base,'pda-metrics-'))
  // 先关闭浏览器和服务，再清除本次生成的文件。
  const deferred=[]
  t.after(async()=>{
    try{await Promise.all(deferred.map(close=>close()))}
    finally{
      const target=realpathSync(dir)
      assert.equal(dirname(target),base)
      assert.match(basename(target),/^pda-metrics-[A-Za-z0-9]+$/)
      rmSync(target,{recursive:true,maxRetries:5,retryDelay:150})
    }
  })
  function changeRows(sql){
    const db=new DatabaseSync(join(dir,'rows.db'))
    try{db.exec(sql)}finally{db.close()}
  }
  changeRows(readFileSync(join(root,'shared/samples/geography.sql'),'utf8'))
  const url=await localURL()
  await launch(deferred,dir,url)
  const browser=await chromium.launch({channel:process.env.PDA_TEST_BROWSER||'chrome',headless:true})
  deferred.push(()=>browser.close())
  const context=await browser.newContext({viewport:{width:1366,height:840},locale:'zh-CN'})
  const ctxAdmin=await browser.newContext()
  const req=async(ctx,method,route,data,headers={})=>{
    const r=await ctx.request.fetch(url+'/api/'+route,{method,data,headers:{'X-PDA-Environment':'dev',...headers}})
    assert.ok(r.ok(),method+' '+route.split('?')[0]+' HTTP '+r.status())
    return r.json()
  }
  await req(ctxAdmin,'POST','pdg/session',{id:'admin'})
  await req(ctxAdmin,'PUT','pdg/session/accounts/alice',{revision:0,roles:['developer'],modules:['PDD','PDT','PDQ','PDG'],data:{allModels:true,allTags:true}})
  await req(context,'POST','pdg/session',{id:'alice'})
  const post=(path,data,headers)=>req(context,'POST',path,data,headers)
  await seed(post)
  const subscribe=(apiId,remove=false)=>req(ctxAdmin,'POST','pdd/metrics/subscription',{apiId,revision:1,account:'alice',remove})
  const get=(search,key)=>req(context,'GET','pdd/invoke'+search,undefined,{xpftkey:key})
  const page=await context.newPage()
  page.setDefaultTimeout(8000)
  return {page,url,changeRows,post,subscribe,get}
}
