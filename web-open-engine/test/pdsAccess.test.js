/**
 * [INPUT]: fixtures 显式提供测试目录。Node 测试框架、隔离的浏览器存储、PDS 角色和本地审批规则。
 * [OUTPUT]: 验证检索与收藏隔离、模块准入、数据范围、授权草稿、账号隔离、回收筛选、到期边界、字段分级、SQL 补列申请与增量授权、查询、API 调用和明文导出资格。
 * [POS]: 独立进程模拟登录账号。样例与平台授权分开验证。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { installRecords } from './fixtures.js'
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { routes } from '../src/router/routes.js'
import { editPolicy, toPolicy, accessSummary } from '../src/modules/pds/access.js'
import { queryGrant, queryGrantNotice, requestInput, requestScope } from '../src/modules/pds/requests.js'
import { createAccount, saveAccess } from '../src/api/pds.js'
import { identity, extendsQueryAccess, roleLabels, scoped, canPage, canModule, canField, canExport } from '../src/store/identity.js'
import { permissions, filterAccounts } from '../src/modules/pds/governance.js'
import {
  approvalBlocker, approvalNodes, assetAccess, grant, hasPlain, hasQuery, inApprovalScope, recordStatus, modelSpec, models, tags
} from '../src/mock/catalog.js'

const store = new Map()
Object.defineProperty(globalThis, 'localStorage', { value: {
  getItem: key => store.get(key) ?? null,
  setItem: (key, value) => store.set(key, value)
} })
installRecords()
const user = { id: 'u01', name: '一号', roles: ['analyst'] }
Object.assign(identity, { mode: 'platform', user })
const { mock } = await import('../src/mock/mock.js')
const { projectAssets } = await import('../src/modules/pda/assetIndex.js')
const { favorite, matchesTab } = await import('../src/modules/pda/ownership.js')
const now = new Date('2026-12-15T00:00:00Z')
const item = { name: '订单明细模型', level: 'F2', owner: user.name }
const source = {
  ...item, kind: '权限申请', status: '已通过', operations: ['查询','明文'], plain: ['店长手机号'],
  startsAt: now.toISOString(), expiresAt: '2026-12-16T00:00:00Z'
}
const exp = { ...item, kind: '导出申请', plain: source.plain, status: '已通过' }

test('PDS 角色覆盖登录目录，按账号、角色和姓名组合筛选', () => {
  assert.deepEqual(Object.keys(permissions).sort(), Object.keys(roleLabels).sort())
  const accounts = [user,{ id: 'u02',name: '二号',roles: ['admin'] }]
  assert.deepEqual(filterAccounts(accounts, ' U01 ', 'analyst'), [user])
  assert.deepEqual(filterAccounts(accounts, '分析师', ''), [user])
  assert.deepEqual(filterAccounts(accounts, '一号', 'admin'), [])
})

test('首次正式登录没有模拟申请，删除、申请人和收藏均以当前账号为准', () => {
  store.set('pda.mock.v3','[{"id":8}]')
  store.set('pda.favorites','["另一个账号"]')
  assert.deepEqual(mock.list(), [])
  const [r] = mock.save(source)
  assert.equal(approvalNodes(r)[0].who, user.name)
  assert.deepEqual(mock.remove(r.id), [])
  assert.equal(store.get('pda.mock.v3'),'[{"id":8}]')
  assert.ok(matchesTab(item, '我负责的', user.name))
  assert.ok(!matchesTab(item, '我负责的', '林晓'))
  assert.ok(!matchesTab({name:'另一个账号'}, '已收藏'))
  favorite(item)
  assert.ok(matchesTab(item, '已收藏'))
  assert.deepEqual(JSON.parse(store.get(scoped('pda.favorites'))), [item.name])
  assert.equal(store.get('pda.favorites'),'["另一个账号"]')
})

test('PDS 生效时刻包含、到期时刻排除，未生效、撤销、到期和应用授权不能用于个人查询及导出', () => {
  assert.ok(hasPlain([source], source.plain[0], now))
  assert.ok(hasQuery([source], item.name, now))
  assert.equal(approvalBlocker(exp,[source],now), '')
  assert.equal(recordStatus(source, new Date(now-1)), '待生效')
  assert.equal(recordStatus(source, new Date(source.expiresAt)), '已过期')
  const denied = [
    {startsAt: source.expiresAt}, {expiresAt: source.startsAt}, {expiresAt:'bad'},
    {applicant:'应用'}, {status:'已撤销'}, {status:'已驳回'}, {kind:'导出申请'}
  ]
  for (const delta of denied) {
    const records = [{ ...source, ...delta }]
    assert.equal(assetAccess(item, records, now), '需申请')
    assert.ok(!hasQuery(records, item.name, now))
    assert.ok(!hasPlain(records, source.plain[0], now))
    assert.match(approvalBlocker(exp, records, now), /授权无效/)
  }
  assert.equal(assetAccess(item, [{ ...source,status:'审批中' }],now), '审批中')
  assert.equal(assetAccess(item,[source],now), '可直接使用')
  assert.equal(assetAccess({...item,level:'F1'},[],now), '可直接使用')
})

test('已获批的导出不授予资产权限，权限回收只展示授权记录，文件有效期七天', () => {
  assert.equal(inApprovalScope(exp,'revoke'), false)
  assert.equal(inApprovalScope(exp,'export'), true)
  assert.equal(inApprovalScope(source,'revoke'), true)
  assert.equal(inApprovalScope({...source,status:'审批中'},'revoke'), false)
  assert.equal(inApprovalScope({...source,status:'已撤销'},'revoke'), true)
  assert.equal(inApprovalScope({kind:'申请',status:'草稿'},'review'), false)
  const approved = {...exp, ...grant(exp,[],now)}
  assert.equal(approved.expiresAt,'2026-12-22T00:00:00.000Z')
  assert.equal(recordStatus(approved,new Date(approved.expiresAt)),'已过期')
  assert.match(approvalBlocker({...source,plain:['身份证号']},[],now), /等级/)
  assert.equal(hasQuery([{...source,operations:['导出'],detail:'查询'}],item.name,now),false)
  assert.equal(hasQuery([source],'其他资产',now),false)
})

test('资产授权匹配申请的操作，查询、导出、明文和 API 调用不能互相替代', () => {
  const api = { ...item, type: 'API' }
  const call = { ...source, operations: ['API 调用'] }
  for (const operation of ['导出', 'API 发布', '明文']) {
    const other = { ...source, operations: [operation] }
    assert.equal(assetAccess(item, [other], now), '需申请')
    assert.equal(assetAccess(api, [other], now), '需申请')
    assert.equal(assetAccess(item, [{...other, status:'审批中'}], now), '需申请')
  }
  assert.equal(assetAccess(api, [source], now), '需申请')
  assert.equal(assetAccess(item, [call], now), '需申请')
  assert.equal(assetAccess(api, [call], now), '可直接使用')
  assert.equal(assetAccess(api, [{...call,status:'审批中'}], now), '审批中')
  assert.equal(hasPlain([call], source.plain[0], now), false)
  const old = { ...source, operations: undefined }
  assert.equal(assetAccess(item, [{ ...old, detail: '续期 · 用户 · 脱敏查询 · 7 日' }], now), '可直接使用')
  assert.equal(assetAccess(item, [{ ...old, detail: '应用 · 查询 · 7 日' }], now), '需申请')
  assert.equal(assetAccess(item, [{ ...old, detail: '用户 · 导出 · 查询 · 7 日' }], now), '需申请')
  assert.equal(assetAccess(api, [{ ...old, detail: '用户 · 导出、API 调用 · 7 日' }], now), '可直接使用')
})
test('新账号只有工作台与本人申请，业务模块和导出能力需单独开通', () => {
  const account = { roles:['ordinary'], modules: [], features:[], data: { export: false } }
  assert.deepEqual(routes.filter(r => canPage(r, account)).map(r => r.page).sort(), ['home','review'])
  Object.assign(account, {roles:['analyst'],modules:['PDQ'],features:['query']})
  assert.deepEqual(routes.filter(r => canPage(r, account)).map(r => r.page).sort(), ['apply','export','history','home','query','review'])
  assert.equal(canModule('PDT', account), false)
  account.modules.push('PDT')
  assert.ok(routes.filter(r => r.group === 'PDT').every(r => canPage(r, account)))
  assert.equal(canPage({ page: 'development', group: 'PDG' }, account), false)
  assert.equal(canExport(account), false)
  account.data.export = true
  assert.equal(canExport(account), true)
  account.modules = ['PDT']
  assert.equal(canExport(account), false)
  assert.equal(canPage({ page: 'export', group: 'PDQ' }, account), false)
  assert.equal(canPage({ page: 'home', group: 'PDA' }, { modules: [] }), true)
})

test('PDQ 仅同一模型的待审或有效临时授权阻止再次申请', () => {
  const asset = 'ticket'
  const record = {kind:'model', asset, state:'pending'}
  assert.match(queryGrantNotice([record],asset), /审批中/)
  assert.match(queryGrantNotice([{...record,state:'approved'}],asset), /联系管理员/)
  assert.equal(queryGrantNotice([{...record,kind:'tag'}, {...record,asset:'other'}], asset), '')
  for (const state of ['withdrawn','rejected','revoked','expired','invalid']) {
    assert.equal(queryGrantNotice([{...record,state}],asset), '')
  }
})

test('PDQ 同一账号可原页补列或增加模型，回收和行限制变化必须重建工作区', () => {
  const before = {...user, revision:3, scope:'old', modules:['PDQ'], features:['query'],
    data:{models:['ticket'], fields:{ticket:['poi']}, rows:{ticket:{field:'poi',values:['001']}}, tags:['trade']}}
  const after = {...before, scope:'new', accessExpires:Date.now()+86400000,
    data:{...before.data, fields:{ticket:['poi','buyer']}}}
  assert.equal(extendsQueryAccess(before,after),true)
  assert.equal(extendsQueryAccess(before,{...after,data:{...before.data,models:['ticket','region']}}),true)
  for (const override of [{id:'other'}, {roles:['admin']}, {features:[]}, {modules:[]}, {revision:4},
    {operationStages:['prod']}, {scope:'old'}, {accessExpires:0}]) {
    assert.equal(extendsQueryAccess(before,{...after,...override}),false)
  }
  for (const override of [{models:[]}, {rows:{}}, {rows:{ticket:{field:'poi',values:['002']}}},
    {tags:[]}, {fields:{ticket:['buyer']}}, {allModels:true}, {export:true}, {dlc:true}]) {
    assert.equal(extendsQueryAccess(before,{...after,data:{...after.data,...override}}),false)
  }
  const all = {...before,data:{allModels:true}}
  assert.equal(extendsQueryAccess(all,{...after,data:{allModels:true,fields:{ticket:['poi']}}}),false)
  assert.equal(extendsQueryAccess(null,after),false)
  assert.equal(extendsQueryAccess(before,null),false)
})

test('PDQ 仅提示已登记的未授权字段，PDS 补列审批沿用原行范围', t => {
  const prior = identity.user
  t.after(() => { identity.user = prior })
  identity.user = { ...user, modules:['PDQ'], data:{ models:['dim_store'], fields:{ dim_store:['store_id'] } } }
  const hint = {kind:'field', asset:'dim_store', fields:['city','city','store_id','unknown']}
  const target = queryGrant(hint)
  assert.deepEqual(target.selected, ['city'])
  assert.equal(target.fieldOnly, true)
  assert.equal(target.columns.some(([code]) => code==='store_id'), false)
  assert.equal(queryGrant({...hint, fields:['store_id']}), null)
  assert.equal(queryGrant({...hint, asset:'unknown'}), null)
  assert.equal(queryGrant({...hint, kind:'row'}), null)
  assert.equal(queryGrant(null), null)
  const model = queryGrant({kind:'model', asset:'dwd_order_detail'})
  assert.deepEqual(model.selected, [])
  assert.equal(model.fieldOnly, false)
  const form = {kind:'model',asset:target.asset,days:7,reason:'  门店复盘  ',fields:target.selected}
  assert.throws(() => requestInput({...form,reason:'   '}), /^Error: 请填写用途$/)
  assert.throws(() => requestInput({...form,fields:[]}), /至少选择一个字段/)
  const input = requestInput(form)
  assert.deepEqual(input,{kind:'model',asset:'dim_store',fields:['city'],days:7,reason:'门店复盘'})
  assert.equal(requestScope({...input,fieldOnly:true}),'追加字段 city · 保持原行范围')
  assert.equal(requestScope(input),'city · 全部行')
  identity.user.roles=['ops']
  assert.equal(queryGrant(hint), null)
})

test('逐个授权时隔离草稿。取消模型会移除字段、行限制，空字段和空行条件不扩大权限', () => {
  const account = {
    revision: 3, roles: ['analyst'], modules: ['PDQ'], data: {
      models: ['dim_store'], fields: { dim_store: ['store_id'] },
      rows: { dim_store: { field: 'store_id', values: ['SH001'] } }, tags: null
    }
  }
  const form = editPolicy(account)
  form.modules.push('PDT')
  assert.deepEqual(account.modules, ['PDQ'])
  form.data.fields.dim_store = []
  assert.throws(() => toPolicy(form), /可读字段/)
  form.data.fields.dim_store = ['city']
  form.data.rows.dim_store.values = '  '
  assert.throws(() => toPolicy(form), /允许值/)
  form.data.rows.dim_store.values = ' SH001\nSH001\nSZ004\n1,280.00'
  const next = toPolicy(form)
  assert.equal(next.revision, 3)
  assert.deepEqual(next.data.rows.dim_store.values, ['SH001','SZ004','1,280.00'])
  assert.deepEqual(account.data.rows.dim_store.values, ['SH001'])
  assert.match(accessSummary(next,'modules'), /工作台 · PDQ · PDT/)
  form.data.models = []
  assert.deepEqual(toPolicy(form).data.rows, {})
  assert.deepEqual(toPolicy(form).data.fields, {})
})

test('资产检索按模块、模型与标签授权过滤，预览先按隐藏字段筛行再投影', () => {
  const scopedUser = {
    ...user, managed: true, modules: ['PDQ','PDA'], revision: 1,
    data: {
      models: ['dwd_order_detail'], fields: { dwd_order_detail: ['pay_amt'] },
      rows: { dwd_order_detail: { field: 'store_id', values: ['SH001'] } }, tags: ['TAG_PAY_AMT_SUM']
    }
  }
  identity.user = scopedUser
  try {
    assert.equal(canField('dwd_order_detail','store_id'), false)
    assert.equal(models().length, 1)
    assert.equal(tags().length, 1)
    assert.deepEqual(modelSpec('会员档案').rows, [])
    const result = modelSpec('订单明细模型')
    assert.deepEqual(result.fields.map(f => f.field), ['pay_amt'])
    assert.deepEqual(result.rows, [['268.00'],['1,280.00']])
    assert.equal(mock.search('','API').length, 0)
    assert.deepEqual(mock.search('','标签').map(v => v.code), ['TAG_PAY_AMT_SUM'])
    assert.equal(mock.search('buyer_mobile','字段').length, 0)
    assert.equal(mock.search('','模型')[0].access, '可直接使用')
  } finally {
    identity.user = user
  }
})

test('PDS 建号和授权复用登录入口，携带当前环境和账号版本', async t => {
  const prev = globalThis.fetch
  const stage = identity.environment
  identity.environment = 'pre'
  t.after(() => { identity.environment = stage })
  const calls = []
  globalThis.fetch = async (url, options) => {
    if (url==='/runtime-config.json') return Response.json({api:'/api'})
    calls.push([url, options.method, options.headers['X-PDA-Account'], options.headers['X-PDA-Environment'], JSON.parse(options.body)])
    return Response.json({})
  }
  t.after(() => { globalThis.fetch = prev })
  const account = {id:'a@local',name:'新成员'}
  const access = {revision:1, modules:['PDQ'], roles:['viewer'], data:{}}
  await createAccount(account)
  await saveAccess(account.id,access)
  assert.deepEqual(calls, [
    ['/api/pdg/session/accounts','POST',user.id,'pre',account],
    ['/api/pdg/session/accounts/a%40local','PUT',user.id,'pre',access]
  ])
})

test('PDA 联机检索按授权模型归域，组合标签只列一次，复核项不进入结果', () => {
  const physical = [
    {code:'m1', name:'明细', owner:user.id, revision:1, business:'票务',domain:'交易',level:'F2'},
    {code:'m2', name:'明细', owner:'u02', revision:2, business:'酒店',domain:'交易'},
    {code:'m3', name:'待采集', status:'available'}
  ]
  const tag = (code,model) => ({code, owner:'u02', body:{model,aggregate:'SUM',field:'amount'}})
  const {rows,groups} = projectAssets({
    metrics:[tag('in','m1'),tag('out','m2'),{code:'net',body:{formula:{left:'in',op:'-',right:'out'}}}],
    reviewMetrics:[tag('review','m2')],
    names:{net:'净额'}
  },physical)
  assert.equal(groups.length,2)
  assert.equal(new Set(groups.map(g=>g.id)).size,2)
  assert.deepEqual(rows.map(x=>x.code),['m1','m2','m3','in','out','net'])
  for(const group of groups){
    const found=rows.filter(r=>r.sources.some(k=>group.codes.includes(k)))
    assert.deepEqual(found.map(r=>r.code),group.business==='票务'?['m1','in','net']:['m2','out','net'])
  }
  assert.equal(rows[0].level,'F2')
  assert.equal(rows[5].name,'净额')
  assert.ok(matchesTab(rows[0],'我创建的',user.name))
  assert.ok(!matchesTab(rows[1],'我负责的','u02'))
  assert.deepEqual(rows.slice(0,3).map(m=>m.shared),[false,true,false])
  assert.deepEqual(projectAssets({metrics:[]},[]).rows,[])
})

test('PDA 同名资产按类型和编码收藏，改名保留，取消仅影响该条目', () => {
  const model={name:'订单',type:'模型',code:'order',live:{}}
  const others=[{...model,code:'orders'},{...model,type:'标签'},{...model,type:'API',apiId:'order'}]
  const saved=item=>matchesTab(item,'已收藏')
  favorite(model)
  assert.ok(saved({...model,name:'更名'}))
  assert.ok(!others.some(saved))
  favorite(others[0])
  favorite(model)
  assert.ok(!saved(model))
  assert.ok(saved(others[0]))
  favorite(others[0])
})
