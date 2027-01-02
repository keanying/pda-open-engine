/**
 * [INPUT]: 本地 Docker 镜像、Go 联调程序与 Vue 构建产物。
 * [OUTPUT]: 启动隔离的开发库、预发库、仅本机校验的生产样本库、Redis 和按角色分离的回环网关。返回测试地址、预发上游单次失败开关与清理函数。
 * [POS]: pdgScenarios.js 的测试环境。网关覆盖身份头和执行密钥。浏览器不持有密钥。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import {execFileSync,spawn} from 'node:child_process'
import {randomBytes} from 'node:crypto'
import {once} from 'node:events'
import {mkdtempSync,realpathSync,rmSync,writeFileSync} from 'node:fs'
import {createServer,request} from 'node:http'
import {tmpdir} from 'node:os'
import {basename,dirname,join,resolve} from 'node:path'
import {setTimeout as wait} from 'node:timers/promises'
import {stringify} from 'yaml'

const root=resolve(import.meta.dirname,'../..')
const secret=()=>randomBytes(24).toString('hex')
const users=[
  ['developer','联调开发','developer'], ['other','另一开发','developer'],
  ['manager','联调管理员','admin'], ['admin','联调超管','superadmin'],
  ['ops','联调运维','ops'], ['analyst','联调分析师','analyst'],
  ['ordinary','联调普通','ordinary'], ['product','联调产品','product'], ['business','联调运营','business']
].map(([id,name,role])=>({id,name,roles:[role]}))

function docker(args,env={},input){
  return execFileSync('docker',args,{env:{...process.env,...env},input,encoding:'utf8',windowsHide:true,
    timeout:90000,stdio:['pipe','pipe','pipe']}).trim()
}

async function containers(defer,env){
  const label=secret()
  function start(port,args,variables){
    const id=docker(['run','--rm','-d','--pull=never','--label','pda.pdg='+label,'-p','127.0.0.1::'+port,...args],variables)
    assert.match(id,/^[a-f0-9]{64}$/)
    defer.push(()=>{
      assert.equal(docker(['inspect','-f','{{index .Config.Labels "pda.pdg"}}',id]),label)
      docker(['stop','-t','8',id])
    })
    const address=docker(['port',id,port+'/tcp'])
    assert.match(address,/^127\.0\.0\.1:\d+$/)
    return {id,address}
  }
  const password=secret()
  const mysql=start(3306,['--tmpfs','/var/lib/mysql:rw,nosuid,size=512m','-e','MYSQL_ROOT_PASSWORD',
    'mysql:8.4.8','--skip-log-bin','--performance-schema=OFF','--innodb-buffer-pool-size=64M','--mysqlx=0'],{MYSQL_ROOT_PASSWORD:password})
  const redis=start(6379,['-e','PDG_IT_REDIS','redis:7.4.7-alpine','sh','-c',
    'exec redis-server --requirepass "$PDG_IT_REDIS" --appendonly no --save ""'],{PDG_IT_REDIS:env.PDG_IT_REDIS})
  const sql=input=>docker(['exec','-i','-e','MYSQL_PWD',mysql.id,'mysql','-h127.0.0.1','-uroot','-Ns'],{MYSQL_PWD:password},input)
  for(let attempt=0;;attempt++){
    try{if(sql('SELECT 1;')==='1')break}catch{ /* 等待临时实例完成初始化。 */ }
    if(attempt===55)throw Error('PDG 联调 MySQL 未就绪')
    await wait(1000)
  }
  sql(["CREATE USER 'tester'@'%' IDENTIFIED BY '"+env.PDG_IT_MYSQL+"';",
    ...['pdg_it','pdg_it_dev','pdg_it_pre','pdg_it_prod'].map(db=>"CREATE DATABASE "+db+";GRANT ALL ON "+db+".* TO 'tester'@'%';")].join('\n'))
  return {mysql:mysql.address,redis:redis.address}
}

function configuration(url,stores){
  const dlc=(stage,region)=>({pdg:{mode:'dlc',dlc:{region,database:'test_'+stage,engine:'local_'+stage,
    catalog:'DataLakeCatalog',task_type:'SparkSQLTask',secret_id_env:'PDG_IT_ID',secret_key_env:'PDG_IT_KEY',
    gateway_key_env:'PDG_IT_'+stage.toUpperCase()}}})
  const address='127.0.0.1:1'
  return {
    app:{domain:url},api:'/api',logging:{directory:'logs',level:'info'},
    environments:{enabled:['dev','pre','prod'],runtime:'dev',databases:{dev:'pdg_it_dev',pre:'pdg_it_pre',prod:'pdg_it_prod'}},
    identity:{mode:'gateway',gateway_key_env:'PDG_IT_SSO',storage:'users',users},
    services:{pdg:{storage:'work'}},
    execution:{pdg:{timezone:'Asia/Shanghai',scheduler:true},pdq:{mode:'local'},
      stages:{dev:dlc('dev','ap-guangzhou'),pre:dlc('pre','ap-shanghai'),prod:{pdg:{mode:'preview'}}}},
    data:{business:'mysql',timeout:'5s',
      mysql:{address:stores.mysql,username:'tester',password_env:'PDG_IT_MYSQL',database:'pdg_it',max_open:20,max_idle:5,lifetime:'5m'},
      redis:{address:stores.redis,password_env:'PDG_IT_REDIS',databases:{dev:'1',pre:'2',prod:'3'},pool_size:4},
      starrocks:{address,username:'offline',database:'empty',max_open:1,lifetime:'1m'},
      kafka:{brokers:[address],client_id:'pdg-test'}}
  }
}

async function listen(server){
  server.listen(0,'127.0.0.1')
  await once(server,'listening')
  return 'http://127.0.0.1:'+server.address().port
}

async function gateway(defer,origin,env,account){
  let url
  const server=createServer((req,res)=>{
    if(!url || 'http://'+req.headers.host!==url || (req.headers.origin && req.headers.origin!==url)){
      res.writeHead(403).end()
      return
    }
    const headers={...req.headers,'x-pda-user':account,'x-pda-sso-key':env.PDG_IT_SSO}
    delete headers.cookie
    delete headers['x-pda-gateway-key']
    if(account)headers['x-pda-gateway-key']=headers['x-pda-environment']==='pre'?env.PDG_IT_PRE:env.PDG_IT_DEV
    const proxy=request(origin,{path:req.url,method:req.method,headers},up=>{
      res.writeHead(up.statusCode,up.headers)
      up.pipe(res)
    })
    proxy.on('error',()=>res.headersSent?res.destroy():res.writeHead(502).end())
    res.on('close',()=>proxy.destroy())
    req.pipe(proxy)
  })
  url=await listen(server)
  defer.push(()=>{server.close();server.closeAllConnections()})
  return url
}

export async function pdgFixture(){
  const defer=[]
  async function close(){
    const errors=[]
    for(const release of defer.splice(0).reverse()){
      try{await release()}catch(e){errors.push(e)}
    }
    if(errors.length)throw new AggregateError(errors,'未完全回收本次 PDG 测试资源')
  }
  try{
    const base=realpathSync(tmpdir()), dir=mkdtempSync(join(base,'pda-pdg-'))
    defer.push(()=>{
      const actual=realpathSync(dir)
      assert.equal(dirname(actual),base)
      assert.match(basename(actual),/^pda-pdg-[a-zA-Z0-9]+$/)
      rmSync(actual,{recursive:true,maxRetries:5,retryDelay:150})
    })
    const exe=join(dir,process.platform==='win32'?'pdg-test.exe':'pdg-test')
    execFileSync('go',['build','-o',exe,'./backend/test/pdg'],{cwd:root,windowsHide:true})
    const env=Object.fromEntries(['SSO','KEY','ID','MYSQL','REDIS','DEV','PRE'].map(k=>['PDG_IT_'+k,secret()]))
    const stores=await containers(defer,env)
    const port=createServer(), origin=await listen(port)
    await new Promise(resolve=>port.close(resolve))
    writeFileSync(join(dir,'config.yaml'),stringify(configuration(origin,stores)))
    const app=spawn(exe,[],{cwd:dir,env:{...process.env,...env},windowsHide:true,stdio:['ignore','pipe','pipe']})
    let log=''
    for(const stream of [app.stdout,app.stderr])stream.on('data',data=>{log=(log+data).slice(-1600)})
    const done=once(app,'close')
    defer.push(async()=>{if(app.exitCode===null)app.kill();await done})
    for(let i=0;;i++){
      if(i>=250 || app.exitCode!==null)throw Error('联调服务启动失败 '+log)
      try{if((await fetch(origin+'/runtime-config.json',{signal:AbortSignal.timeout(700)})).ok)break}catch{}
      await wait(100)
    }
    const urls={}
    for(const {id} of users)urls[id]=await gateway(defer,origin,env,id)
    const failNextSource=()=>writeFileSync(join(dir,'fail-pre-source'),'',{flag:'wx'})
    return {urls,origin,failNextSource,close}
  }catch(e){
    await close()
    throw e
  }
}
