/**
 * [INPUT]: Node 测试框架、隔离的浏览器存储、PDS 角色和本地审批规则。
 * [OUTPUT]: 验证账号隔离、回收筛选、到期边界、字段分级、查询、API 调用和明文导出资格。
 * [POS]: 独立进程模拟登录账号。样例与平台授权分开验证。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { identity, roleLabels, scoped } from '../src/store/identity.js'
import { permissions, filterAccounts } from '../src/modules/pds/governance.js'
import {
  approvalBlocker, approvalNodes, assetAccess, grant, hasPlain, hasQuery, inApprovalScope, recordStatus
} from '../src/mock/catalog.js'

const store = new Map()
Object.defineProperty(globalThis, 'localStorage', { value: {
  getItem: key => store.get(key) ?? null,
  setItem: (key, value) => store.set(key, value)
} })
const user = { id: 'u01', name: '一号', roles: ['viewer', 'reviewer'] }
Object.assign(identity, { mode: 'platform', user })
const { mock } = await import('../src/mock/mock.js')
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
  assert.deepEqual(filterAccounts(accounts, ' U01 ', 'reviewer'), [user])
  assert.deepEqual(filterAccounts(accounts, '审批人', ''), [user])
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
