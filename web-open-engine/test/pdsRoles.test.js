/**
 * [INPUT]: 测试专用字段目录、实际路由、PDS 功能和授权、消息事件与内存存储。
 * [OUTPUT]: 核对超级管理员全量权限和降级清理。校验八种角色的权限清单、查询转 API、建号预览、预期页面、合并后的本人申请菜单、运维、本人发布与全量发布隔离、回收和安全告警。
 * [POS]: 前端权限回归。服务端操作边界和审计由后端用例另行验证。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import './fixtures.js'
import test from 'node:test'
import assert from 'node:assert/strict'
import { menus, routes } from '../src/router/routes.js'
import { identity, profiles, featureLabels, can, canPage, canCreateApi, mayListMyReleases, canExport, securityMenu, reviewLabel } from '../src/store/identity.js'
import { editPolicy, toPolicy, fieldCatalog } from '../src/modules/pds/access.js'
import { applyRole, assignable, mayManage, permissions, securityAlerts } from '../src/modules/pds/governance.js'
import { available } from '../src/modules/pds/tickets.js'
import { exportFile, filterRequests, requestInput } from '../src/modules/pds/requests.js'

const store = new Map()
globalThis.localStorage = {
  getItem:k => store.get(k) ?? null,
  setItem:(k,v) => store.set(k,v),
  removeItem:k => store.delete(k)
}
const full = ['PDA','PDT','PDQ','PDD','PDG']
const basic = ['PDT','PDQ']
const approvals = ['review','apply']
const daily = ['auth','users','roles','moduleAccess','levels','modelAccess','fieldAccess','rowAccess',
  'tagAccess','apply','review','releases','revoke','masking','audit']
const roles = {
  ordinary:[[],['review']],
  developer:[full,approvals],
  business:[basic,approvals],
  product:[basic,approvals],
  analyst:[basic,approvals],
  admin:[full,daily],
  superadmin:[full,[...daily,'credentials','alerts','taskPolicy']],
  ops:[full,['review']]
}
const actor = role => ({
  id:role,roles:[role],modules:[...profiles[role].modules],features:[...profiles[role].features],
  data:{models:[],tags:[],fields:{},rows:{},allTags:role==='superadmin',allModels:role==='superadmin',export:role==='superadmin',dlc:role==='superadmin'},revision:1
})

test('角色表逐项显示模块和功能，八种角色与建号预览一致', () => {
  for (const [role, [modules]] of Object.entries(roles)) {
    const row = permissions[role]
    assert.deepEqual(row.modules, ['工作台', ...modules])
    const labels = profiles[role].features.map(id => featureLabels[id])
    assert.deepEqual(row.features, role === 'ordinary' ? ['查看本人申请'] : labels)
    assert.ok(row.features.every(Boolean))
    assert.equal(row.scope, row.modules.join(' · '))
    assert.equal(row.rights, row.features.join('、'))
  }
})

test('关闭运维审批后不开放数据申请和其他安全菜单', () => {
  const user = { ...actor('ops'), features:['query','operate'] }
  assert.deepEqual(securityMenu(menus.PDS,user),[])
  for (const route of routes.filter(x=>x.group==='PDS')) assert.equal(canPage(route,user),false)
})

for (const [role,[business,security]] of Object.entries(roles)) {
  test('八类角色 · ' + profiles[role].name + ' 的路由和 PDS 菜单一致', () => {
    const user = actor(role)
    assert.deepEqual([...user.modules].sort(), [...business].sort())
    assert.equal(canExport(user),role==='superadmin')
    for (const route of routes) {
      const expected = route.group === 'PDS' ? security.includes(route.page) :
        route.page === 'home' || business.includes(route.group)
      assert.equal(canPage(route,user),expected,route.page)
    }
    assert.equal(canPage({page:'unknown',group:'PDS'},user),false)
    const menu = securityMenu(menus.PDS,user)
    assert.deepEqual(menu.filter(i=>i.page).map(i=>i.page).sort(), [...security].sort())
    assert.equal(menu.find(i=>i.page==='review').label,reviewLabel(user))
    assert.equal(menu.at(-1)?.section,undefined)
    assert.equal(mayListMyReleases(user), ['developer','admin','superadmin'].includes(role))
    if (role === 'developer') assert.deepEqual(menu.filter(r=>r.page).map(r=>r.label), ['权限申请','我的申请'])
  })
}

test('管理员只分配常规角色，超级管理员能设置高权限角色', () => {
  const admin=actor('admin'), root=actor('superadmin')
  assert.deepEqual(assignable(admin),['ordinary','developer','business','product','analyst'])
  assert.deepEqual(assignable(root).sort(),Object.keys(roles).sort())
  for (const role of ['admin','ops','superadmin']) {
    assert.equal(mayManage(actor(role),admin),false)
    assert.equal(mayManage(actor(role),root),true)
  }
  assert.equal(mayManage(actor('product'),admin),true)
  assert.equal(mayManage(actor('analyst'),actor('ops')),false)
  assert.deepEqual(assignable(actor('business')),[])
})

test('撤掉操作能力覆盖角色默认值，临时运维不允许处理上线单', () => {
  const user=actor('developer')
  const ticket={applicant:'someone',target:'prod',source:'pre',status:'pending',events:[{action:'submit',stage:'pre',user:'someone'}]}
  user.operationStages=['prod']
  user.modules=['PDG']
  assert.equal(canPage({group:'PDS',page:'apply'},user),true)
  assert.equal(available(ticket,user,'prod').review,false)
  assert.equal(available(ticket,actor('ops'),'prod').review,false)
  assert.equal(available(ticket,actor('admin'),'prod').review,true)
  ticket.status='approved'
  ticket.events.push({action:'approve',stage:'prod',user:'admin'})
  ticket.handlers=[{id:'admin'},{id:'superadmin'},{id:'someone'}]
  assert.equal(available(ticket,user,'prod').publish,false)
  assert.equal(available(ticket,actor('ops'),'prod').publish,false)
  assert.equal(available(ticket,actor('admin'),'prod').publish,true)
  const limited=actor('admin')
  limited.features=[]
  assert.equal(can('grant',limited),false)
  assert.equal(canPage({group:'PDS',page:'releases'},limited),false)
  assert.equal(available(ticket,limited,'prod').publish,false)
  user.features=[]
  assert.equal(canPage({group:'PDS',page:'apply'},user),false)
})

test('超级管理员全量访问。切到日常管理员保留审批功能，清除全量数据', () => {
  const draft=editPolicy(actor('analyst'))
  draft.data.fields.dim_store=['city']
  draft.data.rows.dim_store={field:'city',values:'上海'}
  applyRole(draft,'superadmin')
  assert.deepEqual(toPolicy(draft).data,actor('superadmin').data)
  assert.deepEqual(profiles.superadmin.features,Object.keys(featureLabels))
  applyRole(draft,'admin')
  assert.deepEqual(toPolicy(draft).data,actor('admin').data)
  for(const key of ['grant','review','audit','publish','approveRelease'])assert.ok(can(key,draft))
  for(const key of ['elevate','system','approveOps'])assert.ok(!can(key,draft))
})

test('降为普通时撤销所有业务数据。恢复开发默认功能不恢复数据', () => {
  const draft=editPolicy(actor('developer'))
  Object.assign(draft.data,{allTags:true,allModels:true,rows:{dim_store:{field:'city',values:'上海'}},export:true,dlc:true})
  applyRole(draft,'ordinary')
  assert.deepEqual(toPolicy(draft).data,actor('ordinary').data)
  applyRole(draft,'developer')
  assert.deepEqual(toPolicy(draft).data,actor('developer').data)
  assert.deepEqual(draft.modules,full)
  draft.modules.pop()
  assert.deepEqual(profiles.developer.modules,full)
  assert.deepEqual(fieldCatalog.filter(f=>f.masked).map(f=>[f.field,f.level]),[['buyer_mobile','F3'],['mobile','F3']])
})

test('申请保留字段和单行内逗号，拒绝空字段、过多行值和空用途', () => {
  const model={kind:'model',asset:'dim_store',fields:['city'],field:'store_id',limit:true,values:'X,Y\nX,Y\n A \n',reason:'  核对  ',days:30}
  const payload=requestInput(model)
  assert.deepEqual(payload.row,{field:'store_id',values:['X,Y','A']})
  assert.equal(payload.reason,'核对')
  assert.equal(requestInput({...model,kind:'tag'}).fields,undefined)
  assert.throws(()=>requestInput({...model,fields:[]}),/字段/)
  assert.throws(()=>requestInput({...model,values:Array.from({length:101},(_,i)=>String(i)).join('\n')}),/100/)
  assert.throws(()=>requestInput({...model,reason:'  '}),/用途/)
  const list=[{...payload,id:'abc',state:'pending',handlers:['王三']},{kind:'ops',asset:'pre',state:'approved'}]
  assert.equal(filterRequests(list,' 王三 ','pending','model').length,1)
  assert.equal(filterRequests(list,'预发','','ops').length,1)
  assert.equal(filterRequests(list,'王三','approved','').length,0)
})

test('安全告警区分无人受理、待审超时、临期和常驻宽范围授权', () => {
  const now=86400000*10
  const owner=actor('developer')
  owner.data.allTags=true
  const base={state:'pending',owner:'member',handlers:['主管'],created:now}
  const items=[{...base,id:'1',handlers:[]},{...base,id:'2',created:now-86400000},
    {...base,id:'3',state:'approved',until:now+86400000},{...base,id:'4',state:'approved',until:now-1},base]
  assert.deepEqual(securityAlerts([owner],items,now).map(r=>r.category),['无审批人','待审超时','即将到期','宽范围授权'])
  assert.deepEqual(securityAlerts([actor('ordinary')],[base],now),[])
})

test('审批导出对文本转义，负数保留数值内容，Excel 文件仅写字符串', () => {
  const table={columns:['=标题','值'],rows:[['"引号"',-1],[' @abc',null],['\t=2+3','<b>&\x00']]}
  const row={id:'abcdef1234ffff',format:'CSV'}
  const [name,csv]=exportFile(row,table)
  assert.equal(name,'查询结果-abcdef1234.csv')
  assert.ok(csv.includes("'=标题") && csv.includes("' @abc") && csv.includes("'\t=2+3"))
  assert.ok(csv.includes('"""引号""","-1"'))
  const [,xml]=exportFile({...row,format:'Excel'},table)
  assert.ok(xml.includes('&lt;b&gt;&amp;') && !xml.includes('\x00') && !xml.includes('ss:Formula'))
})

test('同一单据再次变化成为新消息，读标识不保存用途或结果', async () => {
  Object.assign(identity,{mode:'demo',user:actor('developer')})
  const {syncInbox,unread,notices,markRead,pending}=await import('../src/store/inbox.js')
  const initial={id:'abcd',state:'pending',reason:'保密内容',trail:[{time:10}]}
  const approved={...initial,state:'approved',trail:[...initial.trail,{time:20}]}
  syncInbox([initial])
  assert.equal(pending.value.length,1)
  assert.equal(unread.value,0)
  syncInbox([approved])
  assert.equal(unread.value,1)
  markRead(notices.value)
  assert.equal(unread.value,0)
  syncInbox([{...approved,state:'revoked',trail:[...approved.trail,{time:30}]}])
  assert.equal(unread.value,1)
  assert.ok(!JSON.stringify([...store]).includes(initial.reason))
})

test('PDD 本机调试密钥按账号和登录来源隔离，旧共享密钥不会沿用', async () => {
  Object.assign(identity,{mode:'demo',user:{...actor('developer'),id:'lin'}})
  store.set('pda.apiKey','legacy')
  const {apiKey,createApiKey,revokeApiKey}=await import('../src/mock/apiService.js')
  assert.equal(apiKey(),'')
  const value=createApiKey()
  assert.match(value,/^pk_[0-9a-f]{32}$/)
  identity.mode='platform'
  assert.equal(apiKey(),'')
  identity.mode='demo'
  identity.user={...actor('developer'),id:'another'}
  assert.equal(apiKey(),'')
  const second=createApiKey()
  assert.notEqual(value,second)
  revokeApiKey()
  assert.equal(apiKey(),'')
  identity.user={...actor('developer'),id:'lin'}
  assert.equal(apiKey(),value)
})

test('只有同时获得 PDD、开发和查询权限的角色能转成 API',()=>{
 for(const role of Object.keys(roles)){
   const u=actor(role)
   assert.equal(canCreateApi(u),['developer','admin','superadmin'].includes(role),role)
   assert.equal(canCreateApi({...u,modules:u.modules.filter(m=>m!=='PDD')}),false)
   for(const missing of ['query','develop']){
     assert.equal(canCreateApi({...u,features:u.features.filter(k=>k!==missing)}),false)
   }
 }
})
