/**
 * [INPUT]: 真实路由、授权规则和模拟标签页的独立会话存储。
 * [OUTPUT]: 验证模块边界、环境链接、运维参数和一次性交接。检查账号、权限与环境变化时拒绝恢复。
 * [POS]: 页面加载前的导航单测。浏览器场景另行验证按钮、弹窗和实际目录。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import test from 'node:test'
import { identity } from '../src/store/identity.js'
import { moduleLink, navigate, restoreNavigation, routeFor } from '../src/router/navigation.js'
import { pageName, pageUrl } from '../src/router/routes.js'

function setup(t) {
  const before = { ...identity }
  Object.assign(identity, {
    mode: 'platform', environment: 'pre',
    user: { id: 'alice', revision: 3, scope: 'a', roles: ['developer'],
      features: ['develop', 'query'], modules: ['PDA', 'PDQ', 'PDD', 'PDT', 'PDG'] }
  })
  const tabs = []
  globalThis.location = new URL('https://local.test/platform/?env=pre#/home')
  globalThis.window = {
    open(url, target) {
      assert.deepEqual([url, target], ['', '_blank'])
      const store = new Map([['pda.records.pending.v1', '原窗口草稿']])
      const tab = {
        opener: window, store,
        sessionStorage: {
          clear: () => store.clear(), getItem: key => store.get(key),
          setItem: (key, value) => store.set(key, value), removeItem: key => store.delete(key)
        },
        location: { replace: url => { tab.url = new URL(url) } }
      }
      tabs.push(tab)
      return tab
    }
  }
  t.after(() => {
    Object.assign(identity, before)
    delete globalThis.location
    delete globalThis.window
    delete globalThis.sessionStorage
  })
  return tabs
}

function enter(tab) {
  assert.equal(tab.opener, null)
  assert.equal(tab.store.has('pda.records.pending.v1'), false)
  globalThis.location = tab.url
  globalThis.sessionStorage = tab.sessionStorage
  const ui = {}
  restoreNavigation(ui)
  assert.equal(tab.store.size, 0)
  return ui
}

test('仅运维地址带实例定位。旧查询链接按 PDQ 判权', () => {
  const params = { run: 'run/1', baseline: 'a&b', target: 'x?y', sql: 'SELECT 1' }
  assert.equal(pageUrl('operations', 'pre', params), '?env=pre#/operations?run=run%2F1&baseline=a%26b&target=x%3Fy')
  assert.equal(pageUrl('query', 'prod', params), '?env=prod#/query')
  assert.equal(pageName('#/operations?run=1&baseline=a'), 'operations')
  assert.equal(routeFor('#/projectQuery').group, 'PDQ')
  assert.equal(routeFor('#/projectQuery').page, 'query')
})

test('顶栏、抽屉和内容链接按模块选择标签页，同模块业务跳转留在原页', t => {
  const tabs = setup(t)
  const link = { hash: '#/catalog' }
  const event = { target: { closest: () => link } }
  for (const hash of ['#/tags', '#/query', '#/endpoints', '#/review', '#/development']) {
    link.hash = hash
    moduleLink(event)
    assert.equal(link.target, '_blank')
    assert.equal(link.rel, 'noopener')
    location.hash = hash
    moduleLink(event)
    assert.equal(link.target, '_self')
    location.hash = '#/home'
  }
  navigate('catalog', { keyword: '当前页' })
  assert.equal(location.hash, '#/catalog')
  assert.equal(tabs.length, 0)
})

test('搜索、模型、指标、文件、API 和申请只向目标页传递一次，链接不含业务值', t => {
  const tabs = setup(t)
  for (const [source, target, data] of [
    ['query','catalog',{ keyword: '关键词' }],
    ['catalog','query',{ queryModel: 'ticket' }],
    ['tags','query',{ metricQuestion: { code: 'paid', revision: 2 } }],
    ['home','query',{ queryTask: 7 }],
    ['query','endpoints',{ apiIntent: { mode:'new', sql:'SELECT id FROM orders', queryId:'q1', fields:['id'] } }],
    ['operations','apply',{ accessIntent: { kind:'ops', asset:'pre' } }],
    ['home','review',{ requestFocus: 'mine-1', requestBox:'mine' }],
    ['catalog','documentation',{ endpointId: 'api-7' }],
    ['home','subscriptions',{ subscriptionTarget: 'api-3' }]
  ]) {
    location.hash = '#/' + source
    navigate(target, { ...data, records: [['不交接的记录']] })
    assert.equal(location.hash, '#/' + source)
    const tab = tabs.at(-1)
    assert.equal(tab.url.href, 'https://local.test/platform/?env=pre#/' + target)
    assert.deepEqual(enter(tab), data)
    assert.deepEqual(enter(tab), {})
  }
})

test('账号、环境、授权或页面变化时丢弃交接。拦截弹窗时保留原草稿', t => {
  const tabs = setup(t)
  const intent = () => ({ apiIntent: { sql: 'SELECT 2' } })
  let warning
  const open = window.open
  window.open = () => null
  window.alert = message => { warning = message }
  const draft = intent()
  navigate('endpoints', draft)
  assert.deepEqual(draft, intent())
  assert.match(warning, /拦截/)
  window.open = open
  const user = structuredClone(identity.user)
  for (const change of [
    () => { identity.user.id = 'bob' }, () => { identity.environment = 'dev' },
    () => { identity.user.revision++ }, () => { identity.user.scope = 'b' },
    () => { identity.user.features = ['query'] }, () => { tabs.at(-1).url.hash = '#/query' }
  ]) {
    location.hash = '#/query'
    identity.user = structuredClone(user)
    identity.environment = 'pre'
    navigate('endpoints', intent())
    change()
    assert.deepEqual(enter(tabs.at(-1)), {})
  }
  identity.user.modules = ['PDQ']
  navigate('endpoints', intent())
  assert.equal(tabs.at(-1).store.size, 0)
})
