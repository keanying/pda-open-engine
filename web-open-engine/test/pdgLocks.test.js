/**
 * [INPUT]: 真实的编辑锁状态和环境权限，用模拟 HTTP 快照控制两个窗口的锁变化。
 * [OUTPUT]: 验证目录与页签的锁可见性、自动领锁、持锁复用、精确时间、并发只读、接管确认、上线锁短提示、操作受阻原因和异常回退。
 * [POS]: 只替换网络和会话存储。后端事务互斥由 collaboration_test.go 验证。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import test from 'node:test'
import { identity } from '../src/store/identity.js'
import { site } from '../src/store/pdgEnvironment.js'

const other = (id) => ({
  id, owner: 'lin', name: '林晓', since: new Date(2026, 11, 29, 14, 5, 6).getTime(), expires: Date.now() + 90000
})
const noop = () => {}

async function connect(t, initial) {
  const user = identity.user, { stage, editor } = site
  identity.user = { id: 'wang', roles: ['developer'] }
  Object.assign(site, { stage: 'dev', editor: 'dev' })
  const storage = globalThis.sessionStorage, fetch = globalThis.fetch
  globalThis.sessionStorage = { getItem: () => null, setItem: noop }
  const api = await import('../src/modules/pdg/workspace/leases.js')
  const server = { row: initial, actions: [] }
  globalThis.fetch = async (url, options) => {
    if (url === '/runtime-config.json') return Response.json({ api: '/api' })
    assert.equal(url, '/api/pdg/workspace/shop/locks')
    const body = options.body && JSON.parse(options.body)
    if (body) {
      server.actions.push(body)
      const { action, ids: [id], expected } = body
      if (action === 'take' && (expected.owner !== server.row?.owner || expected.since !== server.row?.since))
        return new Response('占锁人已变化', { status: 409 })
      if (action === 'acquire' && server.row) return new Response('当前只读', { status: 423 })
      if (action === 'release') {
        if (server.failRelease) return new Response('释放失败', { status: 503 })
        server.row = null
      } else {
        server.row = { ...other(id), owner: 'wang', name: '王振宇', since: Date.now() }
      }
    }
    const locks = server.row ? { [server.row.id]: { ...server.row, token: body ? 'proof' : undefined } } : {}
    return Response.json({ locks, revision: 2, now: Date.now() })
  }
  t.after(async () => {
    await api.release([], { all: true })
    api.disconnectLocks()
    identity.user = user
    Object.assign(site, { stage, editor })
    globalThis.fetch = fetch
    if (storage) globalThis.sessionStorage = storage
    else delete globalThis.sessionStorage
  })
  await api.connectLocks('shop')
  return { api, server }
}

test('进入空闲任务和工作流自动领锁，完成同步前禁止编辑与重复领取', async (t) => {
  const { api, server } = await connect(t, null)
  const files = ['daily', 'ready']
  assert.throws(() => api.requireLocks(files, () => '门店日报'), /门店日报.*锁/)
  assert.deepEqual(server.actions, [])
  for (const id of files) {
    const result = await api.startEditing(id, async () => {
      assert(api.claiming(id))
      assert(!api.owns(id))
      assert.equal(await api.startEditing(id, noop), false)
    })
    assert(result && api.owns(id))
    assert.equal(server.actions.at(-1).action, 'acquire')
    assert.deepEqual(server.actions.at(-1).ids, [id])
    await api.release([id])
  }
  assert.deepEqual(server.actions.map((a) => a.action), ['acquire', 'release', 'acquire', 'release'])
})

test('本窗口在空闲、同步、持锁和释放后不显示锁，被接管后显示对方的锁', async (t) => {
  const { api, server } = await connect(t, null)
  const id = 'daily'
  assert.equal(api.showLock(id), false)
  await api.startEditing(id, () => {
    assert.equal(api.owns(id), false)
    assert.equal(api.showLock(id), false)
  })
  await api.pollLocks()
  assert(api.owns(id))
  assert.equal(api.showLock(id), false)
  await api.release([id])
  assert.equal(api.showLock(id), false)
  assert.throws(() => api.requireLocks([id]), /请先打开文件/)
  await api.startEditing(id, noop)
  server.row = other(id)
  await api.pollLocks()
  assert.equal(api.showLock(id), true)
  assert.match(api.lockTip(id), /^林晓 锁定于 /)
  assert.throws(() => api.requireLocks([id]), /点击锁图标确认抢锁/)
})

test('同账号另一窗口仍显示锁，确认接管后隐藏', async (t) => {
  const id = 'ready'
  const { api } = await connect(t, { ...other(id), owner: 'wang', name: '王振宇' })
  assert.equal(api.owns(id), false)
  assert.equal(api.showLock(id), true)
  const previous = api.leases.get(id)
  assert(await api.startEditing(id, noop, { explicit: true, previous }))
  assert(api.owns(id))
  assert.equal(api.showLock(id), false)
})

test('切回本人页签复用锁，释放后仅在重新进入时领取，批量修改不补领其他锁', async (t) => {
  const { api, server } = await connect(t, null)
  const id = 'daily'
  let refreshed = 0
  const claim = () => api.startEditing(id, () => refreshed++)
  assert(await claim())
  const heldSince = api.leases.get(id).since
  await api.pollLocks()
  assert.equal(api.leases.get(id).since, heldSince)
  assert.deepEqual(api.leaseTokens(), { daily: 'proof' })
  assert.equal(await api.startEditing(id, noop), false)
  assert.equal(await claim(), false)
  assert.equal(refreshed, 1)
  assert(api.owns(id))
  api.requireLocks([id])
  assert.throws(() => api.requireLocks([id, 'ready']), /尚未持锁/)
  assert.deepEqual(server.actions.map((a) => a.action), ['acquire'])
  await api.release([id])
  assert(!api.owns(id))
  await api.pollLocks()
  assert.throws(() => api.requireLocks([id]), /尚未持锁/)
  assert.deepEqual(server.actions.map((a) => a.action), ['acquire', 'release'])
  assert(await claim())
  assert.equal(refreshed, 2)
})

test('持锁人和本地时间精确到秒，年月日补零，午夜使用 00 时', async (t) => {
  const { api } = await connect(t, { ...other('daily'), since: new Date(2026, 1, 3, 0, 5, 6).getTime() })
  assert.equal(api.lockTip('daily'), '林晓 锁定于 2026-02-03 00:05:06')
  assert.equal(api.since(new Date(2026, 10, 22, 23, 59, 59).getTime()), '2026-11-22 23:59:59')
})

test('他人持锁时只能查看，轮询不抢锁，释放后重新进入自动领取', async (t) => {
  const id = 'daily'
  const { api, server } = await connect(t, other(id))
  assert.equal(api.lockTip(id), '林晓 锁定于 2026-12-29 14:05:06')
  assert.equal(await api.startEditing(id, noop), false)
  assert.equal(await api.startEditing(id, noop, { previous: api.leases.get(id) }), false)
  assert(!api.canReference(id))
  await assert.rejects(api.startEditing(id, noop, { explicit: true }), /确认/)
  server.row = null
  await api.pollLocks()
  assert(!api.owns(id))
  assert.throws(() => api.requireLocks([id]), /尚未持锁/)
  assert.deepEqual(server.actions, [])
  assert(await api.startEditing(id, noop))
  assert.equal(server.actions[0].action, 'acquire')
  assert(api.owns(id))
})

test('确认占锁只提交看到的持锁人与时间，版本同步前不能编辑或重复占锁', async (t) => {
  const id = 'ready'
  const { api, server } = await connect(t, other(id))
  const previous = api.leases.get(id)
  const options = { explicit: true, previous }
  const result = await api.startEditing(id, async () => {
    assert(api.claiming(id))
    assert(!api.owns(id))
    assert(!api.canReference(id))
    assert.equal(await api.startEditing(id, noop, options), false)
    assert.throws(() => api.requireLocks([id]), /正在占锁/)
  }, options)
  assert(result && api.owns(id) && api.canReference(id))
  assert.equal(server.actions.length, 1)
  assert.equal(server.actions[0].action, 'take')
  assert.deepEqual(server.actions[0].expected, { owner: 'lin', since: previous.since })
  assert.deepEqual(api.leaseTokens(), { ready: 'proof' })
  assert.match(api.lockTip(id), /王振宇/)
})

test('确认时即使是同一人重新加锁，旧确认也不能接管', async (t) => {
  const id = 'fresh'
  const { api, server } = await connect(t, other(id))
  const previous = api.leases.get(id)
  server.row.since++
  await assert.rejects(api.startEditing(id, noop, { previous, explicit: true }), { status: 409 })
  assert.equal(api.leases.get(id).since, server.row.since)
  assert(!api.owns(id))
  assert.deepEqual(api.leaseTokens(), {})
})

test('并发打开时另一人抢先成功，静默保持只读并展示新持有人', async (t) => {
  const id = 'race'
  const { api, server } = await connect(t, null)
  server.row = other(id)
  assert.equal(await api.startEditing(id, () => assert.fail('未取锁不应开始同步')), false)
  assert.match(api.lockTip(id), /林晓/)
  assert.deepEqual(server.actions.map((a) => a.action), ['acquire'])
  assert(!api.owns(id))
})

test('接管后旧窗口失去令牌，不能靠切页或批量保存抢回编辑锁', async (t) => {
  const id = 'taken'
  const { api, server } = await connect(t, null)
  assert(await api.startEditing(id, noop, { explicit: true }))
  assert(api.owns(id))
  server.row = other(id)
  await api.pollLocks()
  assert(!api.owns(id))
  assert.deepEqual(api.leaseTokens(), {})
  assert.match(api.lockTip(id), /林晓/)
  assert.equal(await api.startEditing(id, noop), false)
  server.row = null
  await api.pollLocks()
  assert.throws(() => api.requireLocks([id]), /尚未持锁/)
  assert.equal(server.actions.length, 1)
})

test('自动领锁后版本同步失败，交还新令牌并保留只读', async (t) => {
  const { api, server } = await connect(t, null)
  const id = 'sync'
  await assert.rejects(api.startEditing(id, () => { throw Error('同步失败') }), /同步失败/)
  assert(!api.claiming(id) && !api.owns(id))
  assert.deepEqual(api.leaseTokens(), {})
  assert.deepEqual(server.actions.map((a) => a.action), ['acquire', 'release'])
})

test('同步与交还同时失败也不放开编辑，不保留新令牌', async (t) => {
  const id = 'offline'
  const { api, server } = await connect(t, other(id))
  server.failRelease = true
  const fail = () => { throw Error('同步失败') }
  await assert.rejects(api.startEditing(id, fail, { previous: api.leases.get(id), explicit: true }), /同步失败/)
  assert(!api.claiming(id) && !api.owns(id) && !api.canReference(id))
  assert.deepEqual(api.leaseTokens(), {})
  assert.deepEqual(server.actions.map((a) => a.action), ['take', 'release'])
})

test('只读环境与无开发权限账号均不申请编辑锁', async (t) => {
  const id = 'protected'
  const { api, server } = await connect(t, null)
  site.stage = 'prod'
  assert.equal(api.showLock(id), true)
  assert.equal(await api.startEditing(id, noop), false)
  assert.equal(await api.startEditing(id, noop, { explicit: true }), false)
  assert(!api.canReference(id) && !api.owns(id))
  assert.throws(() => api.requireLocks([id]), /仅允许查看/)
  site.stage = 'dev'
  identity.user = { id: 'reader', roles: ['ops'] }
  assert.equal(api.showLock(id), true)
  assert.equal(await api.startEditing(id, noop), false)
  assert.equal(await api.startEditing(id, noop, { explicit: true }), false)
  assert.deepEqual(server.actions, [])
})

test('本窗口提单后，立即废止自己的编辑令牌，整条流程只读且不发送占锁、抢锁或解锁请求', async (t) => {
  const { api, server } = await connect(t, null)
  await api.startEditing('daily', noop)
  const receipt = {
    id: '1234567890abcdef', source: 'dev', status: 'pending', applicant: 'wang', name: '王振宇',
    created: server.row.since, editScope: { workspace: 'shop', ids: ['daily', 'ready'] }
  }
  await api.applyReleaseLock({ ...receipt, source: 'pre' })
  await api.applyReleaseLock({ ...receipt, editScope: { workspace: 'other', ids: ['daily'] } })
  assert(api.owns('daily'))
  await api.applyReleaseLock(receipt)
  assert.deepEqual(api.leaseTokens(), {})
  for (const id of receipt.editScope.ids) {
    assert(api.showLock(id) && api.releaseLocked(id))
    assert(!api.owns(id) && !api.canReference(id) && !api.canSaveDraft(id))
    assert.equal(api.lockTip(id), '王振宇 上线锁定中')
    assert.throws(() => api.requireLocks([id]), /上线锁定中.*待审批.*1234567890.*王振宇/)
    assert.equal(await api.startEditing(id, noop), false)
    await assert.rejects(api.startEditing(id, noop, { explicit: true, previous: api.leases.get(id) }), { status: 423 })
  }
  await api.release(receipt.editScope.ids, { manual: true })
  assert(api.canSaveDraft('standalone'))
  assert.deepEqual(server.actions.map((a) => a.action), ['acquire'])
})

test('轮询识别同一提交人和时间的上线锁，待发布不能编辑，解锁后重新取得编辑锁', async (t) => {
  const { api, server } = await connect(t, null)
  await api.startEditing('daily', noop)
  server.row = { ...server.row, releaseId: 'abc', releaseStatus: 'approved', expires: 0 }
  await api.pollLocks()
  assert.deepEqual(api.leaseTokens(), {})
  assert.equal(api.lockTip('daily'), '王振宇 上线锁定中')
  assert.match(api.lockReason('daily'), /待发布.*上线成功、审批驳回或提交人撤回后解锁/)
  await assert.rejects(api.withDraftLocks(['daily', 'standalone'], () => '日报', assert.fail), /上线锁定中/)
  assert.equal(server.actions.length, 1)
  server.row = null
  await api.pollLocks()
  assert(!api.owns('daily') && !api.showLock('daily'))
  assert(await api.startEditing('daily', noop))
  assert(api.owns('daily'))
  assert.deepEqual(server.actions.map((a) => a.action), ['acquire', 'acquire'])
})

test('其他人提交的上线锁仅提示姓名和锁定状态，缺少姓名时改用账号', async (t) => {
  const { api, server } = await connect(t, { ...other('ready'), releaseId: 'release-123', releaseStatus: 'pending' })
  assert.equal(api.lockTip('ready'), '林晓 上线锁定中')
  server.row.name = ''
  await api.pollLocks()
  assert.equal(api.lockTip('ready'), 'lin 上线锁定中')
  assert.deepEqual(server.actions, [])
})
