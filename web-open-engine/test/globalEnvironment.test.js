/**
 * [INPUT]: 真实会话恢复和集合保存模块，模拟同源路由、用户和浏览器会话存储。
 * [OUTPUT]: 验证链接和登录环境、禁用环境拒绝、同账号跨环境、本窗口草稿、冲突与异步回执。
 * [POS]: 全站环境契约回归。PDG 特有的跨库操作另见 pdgEnvironment.test.js。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import test from 'node:test'
import { serviceJSON, serviceRequest } from '../src/api/http.js'
import { identity, scoped, environmentKey, accountKey } from '../src/store/identity.js'
import { linkedStage, restoreEnvironment, site, switchStage } from '../src/store/environment.js'

const header = 'X-PDA-Environment'
const session = (environment = 'dev', id = 'alice') => ({
  environment, mode: 'platform', stages: ['dev', 'pre', 'prod'], editor: 'dev', runtime: 'prod',
  accessContacts: [environment + '-admin'], records: true,
  user: { id, modules: ['PDQ'], roles: ['analyst'], revision: environment === 'pre' ? 7 : 4 }
})

function setup(t, handle) {
  const old = globalThis.fetch
  const original = { ...identity }
  const prefs = new Map()
  globalThis.window = new EventTarget()
  globalThis.location = new URL('https://local.test/pda/')
  globalThis.history = { replaceState(_state, _title, url) { location.href = new URL(url, location) } }
  globalThis.sessionStorage = {
    getItem: key => prefs.get(key), setItem: (key, value) => prefs.set(key, value), removeItem: key => prefs.delete(key)
  }
  identity.service = 'pdq'
  globalThis.fetch = async (url, opts) => {
    if (url === '/runtime-config.json') return Response.json({ api: '/api' })
    return handle(url, opts)
  }
  t.after(() => {
    Object.assign(identity, original)
    globalThis.fetch = old
    delete globalThis.window
    delete globalThis.location
    delete globalThis.history
    delete globalThis.sessionStorage
  })
  return prefs
}

test('PDQ 独立登录后恢复预发授权，五个服务共用环境。账号和环境分别隔离缓存', async t => {
  const requests = []
  const prefs = setup(t, (url, opts) => {
    const stage = opts.headers[header]
    requests.push([url, stage, opts.headers['X-PDA-Account']])
    const body = session(stage)
    return Response.json(body, { headers: { [header]: stage, 'X-PDA-Revision': String(body.user.revision) } })
  })
  prefs.set('pda.user.platform:alice:pda.pdg.environment', 'pre')
  const current = await restoreEnvironment(session())
  assert.equal(location.search + location.hash, '?env=pre#/home')
  assert.equal(current.user.revision, 7)
  assert.deepEqual(identity.accessContacts, ['pre-admin'])
  assert.equal(site.stage, 'pre')
  const pre = scoped('data')
  const preference = accountKey('pda.pdg.environment')
  for (const module of ['pdg', 'pdq', 'pdd', 'pdt', 'pdk']) await serviceRequest(module, '/session')
  assert.equal(requests.length, 6)
  assert.deepEqual(requests[0], ['/api/pdq/session', 'pre', 'alice'])
  assert.ok(requests.every(([, env, id]) => env === 'pre' && id === 'alice'))
  assert.notEqual(environmentKey('data'), 'data')
  prefs.set(preference, 'pre')
  location.search = ''
  await restoreEnvironment({ ...session(), stages: ['dev', 'prod'] })
  assert.equal(identity.environment, 'dev')
  assert.equal(environmentKey('data'), 'data')
  assert.equal(accountKey('pda.pdg.environment'), preference)
  assert.notEqual(pre, scoped('data'))
  await restoreEnvironment(session('dev', 'bob'))
  assert.equal(identity.environment, 'dev')
  assert.notEqual(accountKey('pda.pdg.environment'), preference)
  assert.equal(requests.length, 6)
})

test('响应环境不匹配、目标账号变化或环境停用时，不刷新、不释放、不误写偏好', async t => {
  let mismatch = true, calls = 0, leaves = 0
  const prefs = setup(t, () => {
    calls++
    return Response.json(session('prod', 'other'), { headers: { [header]: mismatch ? 'pre' : 'prod' } })
  })
  window.addEventListener('pda-leave', () => leaves++)
  await restoreEnvironment(session())
  await assert.rejects(serviceRequest('pdt', '/session'), /响应环境不一致/)
  await switchStage('dev')
  await switchStage('test')
  mismatch = false
  await assert.rejects(switchStage('prod'), /账号或环境已变更/)
  assert.deepEqual([calls, leaves, prefs.size, site.stage], [2, 0, 0, 'dev'])
  prefs.set(accountKey('pda.pdg.environment'), 'prod')
  location.search = ''
  await assert.rejects(restoreEnvironment(session()), /账号或环境已变更/)
  assert.equal(identity.user, null)
  assert.equal(identity.environment, '')
})

test('复制链接、刷新和登录以地址为准，切换环境丢弃原运维定位', async t => {
  const seen = []
  const prefs = setup(t, (url, opts) => {
    const stage = opts.headers[header]
    seen.push([opts.method || 'GET', stage])
    return Response.json(session(stage), { headers: { [header]: stage } })
  })
  const hash = '#/operations?run=day%2F1&baseline=warning&target=task'
  const key = 'pda.user.platform:alice:pda.pdg.environment'
  for (const stage of ['dev', 'pre', 'prod']) {
    identity.user = null
    identity.environment = ''
    prefs.set(key, stage === 'prod' ? 'pre' : 'prod')
    location.href = 'https://local.test/pda/?env=' + stage + hash
    const login = await serviceJSON('pdg', '/session', { id: 'alice' }, { [header]: linkedStage() })
    await restoreEnvironment(login)
    assert.equal(location.href, 'https://local.test/pda/?env=' + stage + hash)
    assert.equal(identity.environment, stage)
    await restoreEnvironment(await serviceRequest('pdq', '/session'))
    assert.equal(site.stage, stage)
    assert.deepEqual(seen.slice(-2), [['POST', stage], ['GET', stage]])
  }
  let destination
  location.replace = url => { destination = url }
  await switchStage('dev')
  assert.equal(destination, '?env=dev#/operations')
  assert.equal(prefs.get(key), 'dev')
  assert.equal(identity.environment, 'prod')
})

test('明确指定的环境无效、重复或未启用时拒绝进入，不切回偏好环境', async t => {
  setup(t, () => assert.fail('不应发送业务请求'))
  for (const search of ['?env=', '?env=qa', '?env=dev&env=prod', '?env=pre']) {
    location.search = search
    await assert.rejects(restoreEnvironment({ ...session(), stages: ['dev', 'prod'] }), /链接中的环境/)
    assert.equal(identity.user, null)
    assert.equal(identity.environment, '')
    assert.equal(location.search, search)
  }
})

const row = v => [{ id: 1, values: [v] }]
const collection = (revision, rows) => ({ queryTasks: { name: 'queryTasks', revision, rows } })

test('服务端新库、未授权集合均不读旧示例，已入库记录照常返回', async t => {
  const existing = row('旧库真实查询')
  const data = { ...collection(0, []), history: { name:'history', revision:1, rows:existing } }
  setup(t, async () => Response.json(data))
  const records = await import('../src/store/records.js?initial')
  await records.openRecords(await restoreEnvironment(session()))
  assert.deepEqual(records.readRecords('queryTasks', () => row('旧样例')), [])
  assert.deepEqual(records.readRecords('endpoints', () => row('未授权')), [])
  assert.deepEqual(records.readRecords('history', () => []), existing)
})

test('明确清空后不还原样例。上一版写入途中再次修改，按返回的下一版本继续提交', async t => {
  const requests = []
  let finish
  const reply = new Promise(resolve => { finish = resolve })
  const prefs = setup(t, async (url, opts) => {
    assert.equal(url, '/api/pdq/session/records')
    assert.equal(opts.headers[header], 'dev')
    if (!opts.body) return Response.json(collection(3, []))
    requests.push(JSON.parse(opts.body))
    if (requests.length === 1) await reply
    return Response.json({ queryTasks: 3 + requests.length })
  })
  const records = await import('../src/store/records.js?continuous')
  await records.openRecords(await restoreEnvironment(session()))
  assert.deepEqual(records.readRecords('queryTasks', () => row('不应出现')), [])
  assert.equal(records.writeRecords('endpoints', row('未授权集合')), false)
  const data = row('草稿1')
  records.writeRecords('queryTasks', data)
  const first = records.flushRecords()
  data[0].values[0] = '草稿2'
  records.writeRecords('queryTasks', data)
  assert.equal(records.flushRecords(), first)
  finish()
  await first
  assert.deepEqual(requests, [1, 2].map(i => ({ environment: 'dev', changes: [collection(i + 2, row('草稿' + i)).queryTasks] })))
  assert.deepEqual(records.readRecords('queryTasks'), row('草稿2'))
  assert.equal(prefs.size, 0)
})

test('写入成功但回执超时，重试只认可相同版本与相同内容。临时无权限的草稿不被误删', async t => {
  const values = row('上一次已写入')
  let saved = false, writes = 0
  const prefs = setup(t, (_, opts) => {
    if (!opts.body) return Response.json(saved ? collection(6, values) : collection(5, []))
    writes++
    if (saved) return new Response('版本冲突', { status: 409 })
    saved = true
    throw new TypeError('连接中断')
  })
  const records = await import('../src/store/records.js?timeout')
  const current = await restoreEnvironment(session())
  const key = scoped('pda.records.pending.v1')
  const inactive = [{ name: 'endpoints', revision: 2, rows: row('待恢复') }]
  prefs.set(key, JSON.stringify(inactive))
  await records.openRecords(current)
  assert.equal(records.writeRecords('endpoints', row('未授权')), false)
  records.writeRecords('queryTasks', values)
  await assert.rejects(records.flushRecords(), /无法连接/)
  await records.flushRecords()
  assert.equal(writes, 2)
  assert.equal(records.recordIssue.value, '')
  assert.deepEqual(JSON.parse(prefs.get(key)), inactive)
})

test('冲突时原环境保留本窗口草稿，切换环境不重放。回执丢失后识别已保存内容', async t => {
  let writes = 0
  const prefs = setup(t, (url, opts) => {
    const stage = opts.headers[header]
    if (url.endsWith('/session')) return Response.json(session(stage))
    if (!opts.body) return Response.json(stage === 'dev'
      ? collection(3, [{ values: ['开发内容'], id: 1 }]) : collection(1, row('生产内容')))
    writes++
    return new Response('记录版本冲突', { status: 409 })
  })
  const first = await import('../src/store/records.js?conflict')
  await first.openRecords(await restoreEnvironment(session()))
  first.writeRecords('queryTasks', row('开发内容'))
  await assert.rejects(first.flushRecords(), /记录版本冲突/)
  assert.match(first.recordIssue.value, /冲突/)
  const pending = scoped('pda.records.pending.v1')
  assert.ok(prefs.has(pending))
  location.search = '?env=prod'
  const second = await import('../src/store/records.js?next')
  await second.openRecords(await restoreEnvironment(session()))
  assert.deepEqual(second.readRecords('queryTasks'), row('生产内容'))
  assert.ok(prefs.has(pending))
  location.search = '?env=dev'
  const recovered = await import('../src/store/records.js?recovered')
  await recovered.openRecords(await restoreEnvironment(session()))
  await recovered.flushRecords()
  assert.equal(writes, 1)
  assert.equal(prefs.has(pending), false)
})
