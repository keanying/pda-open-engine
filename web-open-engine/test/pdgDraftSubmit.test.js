/**
 * [INPUT]: 工作区提交入口、编辑锁状态、开发权限。通过 HTTP 快照模拟多窗口提交。
 * [OUTPUT]: 核对版本通知、共享工作流提交、并发新增、草稿隔离、多页签任务补锁、抢锁冲突、写入失败恢复和云端优先同步。
 * [POS]: 断言请求范围和原窗口编辑权。服务端事务互斥由 Go 协作用例验证。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import test from 'node:test'
import { identity } from '../src/store/identity.js'
import { site } from '../src/store/pdgEnvironment.js'

const base = {
  tasks: [
    { id: 'store', name: '门店档案', code: 'select 1' },
    { id: 'order', name: '订单采集', code: 'select 2' },
    { id: 'paid', name: '支付明细', code: 'select 3' },
    { id: 'daily', name: '门店日报', code: 'select 4' }
  ],
  flows: [{ id: 'flow', name: '日报流程', nodes: [], edges: [], groups: [] }],
  folders: [{ id: 'folder', name: '门店经营' }]
}
const busy = { id: 'daily', owner: 'lin', name: '林晓', since: new Date(2026, 11, 30, 1, 2, 3).getTime() }

async function setup(t, observeVersion) {
  const fetch = globalThis.fetch, storage = globalThis.sessionStorage
  globalThis.sessionStorage = { getItem: () => null, setItem: () => {} }
  identity.user = { id: 'wang', roles: ['developer'] }
  Object.assign(site, { stage: 'dev', editor: 'dev' })
  const locks = await import('../src/modules/pdg/workspace/leases.js')
  const { submitDraft, submitAddition } = await import('../src/modules/pdg/workspace/submit.js')
  const project = { id: 'shop', revision: 1 }
  const server = { ...project, workspace: structuredClone(base), rows: {}, writes: [], actions: [] }
  const draft = structuredClone(base)
  draft.tasks[0].code = 'select 10'
  draft.tasks[3].code = 'changed'
  globalThis.fetch = async (url, options) => {
    if (url === '/runtime-config.json') return Response.json({ api: '/api' })
    const body = options.body && JSON.parse(options.body)
    if (url === '/api/pdg/workspace') return Response.json({ ...project, revision: server.revision, workspace: server.workspace })
    if (url === '/api/pdg/workspace/shop/workspace') {
      assert.equal(options.method, 'PUT')
      server.writes.push(body)
      const status = server.onWrite?.()
      if (status) return new Response('写入失败', { status })
      return Response.json({ revision: ++server.revision })
    }
    assert.equal(url, '/api/pdg/workspace/shop/locks')
    const rows = structuredClone(server.rows)
    if (body) {
      const { action, ids } = body
      server.actions.push([action, ...ids])
      if (action === 'acquire' && ids.some((id) => rows[id])) return new Response('只读', { status: 423 })
      for (const id of ids) {
        if (action === 'release') {
          if (rows[id]?.owner === 'wang') {
            delete rows[id]
            delete server.rows[id]
          }
        } else {
          assert.equal(action, 'acquire')
          server.rows[id] = { id, owner: 'wang', name: '王振宇', since: Date.now(), expires: Date.now() + 90000 }
          rows[id] = { ...server.rows[id], token: 'proof-' + id }
        }
      }
    }
    return Response.json({ locks: rows, revision: server.revision, now: Date.now() })
  }
  t.after(async () => {
    await locks.release([], { all: true })
    locks.disconnectLocks()
    globalThis.fetch = fetch
    if (storage) globalThis.sessionStorage = storage
    else delete globalThis.sessionStorage
  })
  await locks.connectLocks('shop', observeVersion)
  const enter = (id) => locks.startEditing(id, () => {})
  const submit = (showRemoved = assert.fail) => submitDraft(project, base, draft, showRemoved)
  const add = (entry, attachment) => submitAddition(project, base, draft, entry, attachment)
  return { draft, enter, locks, server, submit, add }
}

test('轮询持续通知最新版本以便同步失败后重试，离开工作区后停止通知', async (t) => {
  const versions = []
  const { locks, server } = await setup(t, (version) => versions.push(version))
  assert.deepEqual(versions, [1])
  server.revision++
  await locks.pollLocks()
  await locks.pollLocks()
  assert.deepEqual(versions, [1, 2, 2])
  locks.disconnectLocks()
  await locks.pollLocks()
  assert.deepEqual(versions, [1, 2, 2])
  assert.deepEqual(server.actions, [])
  assert.deepEqual(server.writes, [])
})

test('撤销后没有实际变更时不申请编辑锁，也不增加服务端版本', async (t) => {
  const { draft, server, submit } = await setup(t)
  Object.assign(draft, structuredClone(base))
  const saved = await submit()
  assert.equal(saved.written, false)
  assert.equal(saved.result.revision, 1)
  assert.deepEqual(server.actions, [])
  assert.deepEqual(server.writes, [])
})

test('刷新后只持有门店档案的锁，提交时只为已修改的门店日报补锁', async (t) => {
  const { draft, enter, locks, server, submit } = await setup(t)
  await enter('store')
  draft.folders[0].name = '经营'
  const saved = await submit()
  assert.equal(saved.result.revision, 2)
  assert.equal(saved.written, true)
  assert.equal(saved.cloud, undefined)
  assert.deepEqual(server.actions, [['acquire', 'store'], ['acquire', 'daily']])
  assert.deepEqual(server.writes, [{ revision: 1, data: draft, locks: { store: 'proof-store', daily: 'proof-daily' } }])
  for (const id of ['store', 'daily']) {
    assert.equal(locks.owns(id), true)
    assert.equal(locks.showLock(id), false)
  }
})

test('关闭页签或恢复新建草稿后只发送一次批量申请，目录和未改动文件不领锁', async (t) => {
  const { draft, enter, locks, server, submit } = await setup(t)
  draft.tasks.push({ id: 'new', name: '新任务' })
  await enter('store')
  await locks.release(['store'])
  assert.equal(locks.canSaveDraft('store'), true)
  await submit()
  assert.deepEqual(server.actions.slice(2), [['acquire', 'store', 'daily', 'new']])
  assert.deepEqual(Object.keys(server.writes[0].locks), ['store', 'daily', 'new'])
})

test('主动释放文件后批量提交不取回该锁，重新进入空闲文件即可提交', async (t) => {
  const { enter, locks, server, submit } = await setup(t)
  await enter('daily')
  await locks.release(['daily'], { manual: true })
  assert.equal(locks.canSaveDraft('daily'), false)
  await assert.rejects(submit(), /门店日报.*已主动释放.*打开/)
  assert.deepEqual(server.actions, [['acquire', 'daily'], ['release', 'daily']])
  assert.equal(server.writes.length, 0)
  await enter('daily')
  await submit()
  assert.equal(server.writes.length, 1)
})

test('恢复的删除草稿先显示占锁提示，其他文件不提前补锁', async (t) => {
  const { draft, enter, server, submit } = await setup(t)
  draft.tasks.splice(1, 1)
  const removed = []
  await assert.rejects(submit((file) => removed.push(file)), /订单采集.*尚未持锁/)
  assert.deepEqual(removed, [base.tasks[1]])
  assert.deepEqual(server.actions, [])
  assert.equal(server.writes.length, 0)
  await enter('order')
  await submit()
  assert.deepEqual(server.actions.at(-1), ['acquire', 'store', 'daily'])
  assert.deepEqual(server.writes[0].data.tasks, draft.tasks)
})

test('后台任务被占用时显示持有人和时间，不抢锁，对方释放后可直接重试', async (t) => {
  const { locks, server, submit } = await setup(t)
  server.rows.daily = busy
  await locks.pollLocks()
  await assert.rejects(submit(), /门店日报.*林晓 锁定于 2026-12-30 01:02:03.*抢锁/)
  assert.deepEqual(server.actions, [])
  assert.equal(server.writes.length, 0)
  delete server.rows.daily
  await submit()
  assert.deepEqual(server.actions, [['acquire', 'store', 'daily']])
  assert.equal(server.writes.length, 1)
})

test('批量领锁时另一窗口抢先进入，整批只读，无残留令牌和写入', async (t) => {
  const { locks, server, submit } = await setup(t)
  server.rows.daily = busy
  await assert.rejects(submit(), /门店日报.*林晓.*抢锁/)
  assert.deepEqual(server.actions, [['acquire', 'store', 'daily']])
  assert.deepEqual(locks.leaseTokens(), {})
  assert.equal(locks.showLock('daily'), true)
  assert.equal(locks.claiming('store'), false)
  assert.equal(server.writes.length, 0)
})

const newTask = (id = 'next', folderId = 'folder') => ({
  list: 'tasks', id, value: { id, name: '汇总' + id, table: 't_' + id, folderId, code: 'select 1' }
})
const attach = (ids) => ({ flowId: 'flow', ids, point: { x: 200, y: 100 } })

test('只改工作流，含新建、改名和删除，均不申请编辑锁', async (t) => {
  const { draft, locks, server, submit } = await setup(t)
  draft.tasks = structuredClone(base.tasks)
  draft.flows[0].name = '共享工作流'
  draft.flows.push({ id: 'new', name: '子工作流', nodes: [], edges: [], groups: [] })
  assert(locks.canEditFlow('flow'))
  await submit()
  draft.flows = []
  await submit()
  assert.deepEqual(server.actions, [])
  assert.deepEqual(server.writes.map((row) => row.locks), [{}, {}])
})

test('工作流仅受上线锁限制，锁定后禁止改图和加节点，也不提前给新任务上锁', async (t) => {
  const { draft, locks, server, submit, add } = await setup(t)
  server.rows.flow = { ...busy, id: 'flow', releaseId: 'ticket', releaseStatus: 'approved' }
  await locks.pollLocks()
  assert.equal(locks.canEditFlow('flow'), false)
  draft.flows[0].name = '禁止修改'
  await assert.rejects(submit(), /上线锁定中/)
  await assert.rejects(add(newTask(), attach(['next'])), /上线锁定中/)
  assert.deepEqual(server.actions, [])
  assert.deepEqual(server.writes, [])
  delete server.rows.flow
  await locks.pollLocks()
  assert(locks.canEditFlow('flow'))
})

test('新建并加入工作流只保存新任务、必要的上级目录和节点，保留其他个人草稿', async (t) => {
  const { draft, server, add } = await setup(t)
  draft.folders.push({ id: 'new', name: '新增', parentId: 'folder' }, { id: 'other', name: '个人', parentId: 'folder' })
  draft.flows[0].name = '本地未提交'
  const saved = await add(newTask('next', 'new'), attach(['next']))
  assert.deepEqual(server.actions, [['acquire', 'next']])
  assert.deepEqual(saved.workspace.tasks, [...base.tasks, newTask('next', 'new').value])
  assert.equal(saved.workspace.flows[0].name, base.flows[0].name)
  assert.deepEqual(saved.workspace.flows[0].nodes, [{ taskId: 'next', x: 200, y: 100 }])
  assert.deepEqual(saved.workspace.folders, draft.folders.slice(0, 2))
  assert.equal(draft.flows[0].nodes.length, 0)
  assert.equal(draft.tasks[0].code, 'select 10')
})

test('并发新增冲突后只重放本次添加，保留同事任务和布局，同坐标自动避让', async (t) => {
  const { server, add } = await setup(t)
  server.onWrite = () => {
    if (server.revision !== 1) return
    server.workspace.tasks.push(newTask('peer').value)
    server.workspace.flows[0].nodes.push({ taskId: 'peer', x: 200, y: 100 })
    server.revision++
    return 409
  }
  const saved = await add(newTask(), attach(['next']))
  assert.deepEqual(server.writes.map((w) => w.revision), [1, 2])
  assert.deepEqual(saved.workspace.tasks.slice(-2).map((t) => t.id), ['peer', 'next'])
  const nodes = saved.workspace.flows[0].nodes
  assert.deepEqual(nodes.map((n) => n.taskId), ['peer', 'next'])
  assert.notEqual(nodes[0].x, nodes[1].x)
  assert(!server.actions.some((action) => action.includes('flow')))
})

test('从目录拖入已有任务与添加子工作流不申请任何普通锁，重复成员被拒绝', async (t) => {
  const { server, draft, add } = await setup(t)
  const saved = await add(null, attach(['order', 'paid']))
  assert.deepEqual(saved.workspace.flows[0].nodes.map((n) => n.taskId), ['order', 'paid'])
  const child = { id: 'child', name: '子工作流', nodes: [], edges: [], groups: [], folderId: 'folder' }
  const nested = await add({ list: 'flows', id: 'child', value: child }, { ...attach(['child']), asFlow: true })
  assert.equal(nested.workspace.flows[0].nodes[0].flowId, 'child')
  draft.flows[0].nodes.push({ taskId: 'order' })
  await assert.rejects(add(null, attach(['order'])), /已在当前工作流/)
  assert.deepEqual(server.actions, [])
  assert.equal(server.writes.length, 2)
})

test('对方刚提交同名标识或删除目标工作流时，不把旧画布写回云端', async (t) => {
  const { server, add, locks } = await setup(t)
  server.revision++
  server.workspace.tasks.push({ ...newTask('peer').value, table: 't_next' })
  await locks.pollLocks()
  await assert.rejects(add(newTask(), attach(['next'])), /标识已存在/)
  server.workspace.flows = []
  await assert.rejects(add(null, attach(['order'])), /已移除/)
  assert.deepEqual(server.writes, [])
  assert.deepEqual(server.actions, [])
})

test('提交写入时被抢锁，原窗口同步闭合锁，临时令牌被交还', async (t) => {
  const { enter, locks, server, submit } = await setup(t)
  await enter('daily')
  server.onWrite = () => {
    server.rows.daily = busy
    return 423
  }
  await assert.rejects(submit(), /门店日报.*林晓.*抢锁/)
  assert.equal(locks.owns('daily'), false)
  assert.equal(locks.showLock('daily'), true)
  assert.deepEqual(locks.leaseTokens(), {})
  assert.deepEqual(server.rows, { daily: busy })
  await assert.rejects(submit(), /门店日报.*林晓.*抢锁/)
  assert.equal(server.writes.length, 1)
  assert.deepEqual(server.actions, [['acquire', 'daily'], ['acquire', 'store'], ['release', 'store']])
})

test('提交失败只交还补领的锁，保留原文件的编辑权并允许重试', async (t) => {
  const { enter, locks, server, submit } = await setup(t)
  await enter('store')
  server.onWrite = () => 503
  await assert.rejects(submit(), { status: 503 })
  assert.deepEqual(locks.leaseTokens(), { store: 'proof-store' })
  assert.deepEqual(server.actions.at(-1), ['release', 'daily'])
  delete server.onWrite
  await submit()
  assert.deepEqual(server.actions.at(-1), ['acquire', 'daily'])
  assert.deepEqual(server.writes[0], server.writes[1])
})

test('补锁时发现门店日报已变更，交还任务锁，只提交门店档案', async (t) => {
  const { draft, enter, locks, server, submit } = await setup(t)
  await enter('store')
  server.revision++
  server.workspace.tasks.find((task) => task.id === 'daily').code = 'remote'
  const saved = await submit()
  assert.equal(saved.written, true)
  assert.equal(saved.result.revision, 3)
  assert.deepEqual(saved.current.tasks[3], server.workspace.tasks[3])
  assert.deepEqual(saved.current.tasks.slice(0, 3), draft.tasks.slice(0, 3))
  assert.equal(draft.tasks[3].code, 'changed')
  assert.deepEqual(locks.leaseTokens(), { store: 'proof-store' })
  assert.deepEqual(server.actions, [['acquire', 'store'], ['acquire', 'daily'], ['release', 'daily']])
  assert.deepEqual(server.writes, [{ revision: 2, data: saved.current, locks: { store: 'proof-store' } }])
})

test('新版覆盖全部草稿时只同步，持锁人不变，不发送空提交', async (t) => {
  const { locks, server, submit } = await setup(t)
  server.rows.daily = busy
  server.revision++
  server.workspace.tasks.find((task) => task.id === 'daily').code = 'remote'
  server.workspace.tasks[0].code = 'select 101'
  await locks.pollLocks()
  const saved = await submit()
  assert.equal(saved.written, false)
  assert.equal(saved.result.revision, 2)
  assert.deepEqual(saved.current, server.workspace)
  assert.deepEqual(saved.cloud, server.workspace)
  assert.deepEqual(server.actions, [])
  assert.deepEqual(server.writes, [])
  assert.equal(locks.showLock('daily'), true)
})

test('远端抢锁且已保存，首次批量领锁返回 423 后排除过期任务', async (t) => {
  const { locks, server, submit } = await setup(t)
  server.rows.daily = busy
  server.revision++
  server.workspace.tasks.find((task) => task.id === 'daily').code = 'remote'
  const saved = await submit()
  assert.equal(saved.written, true)
  assert.deepEqual(server.actions, [['acquire', 'store', 'daily'], ['acquire', 'store']])
  assert.deepEqual(server.writes[0].data.tasks[3], server.workspace.tasks[3])
  assert.deepEqual(server.writes[0].locks, { store: 'proof-store' })
  assert.equal(locks.showLock('daily'), true)
})

test('提交在途时对方删除任务并改任务，收到 409 后丢弃旧稿，不复建或重写', async (t) => {
  const { locks, server, submit } = await setup(t)
  server.onWrite = () => {
    server.workspace.tasks.shift()
    server.workspace.tasks.find((task) => task.id === 'daily').code = 'remote'
    server.revision++
    return 409
  }
  const saved = await submit()
  assert.equal(saved.written, false)
  assert.equal(saved.result.revision, 2)
  assert.deepEqual(saved.current, server.workspace)
  assert.equal(server.writes.length, 1)
  assert.deepEqual(locks.leaseTokens(), {})
})

test('远端版本再次变化时终止重试并交还本次补领的锁', async (t) => {
  const { locks, server, submit } = await setup(t)
  server.onWrite = () => {
    server.revision++
    return 409
  }
  await assert.rejects(submit(), { status: 409 })
  assert.deepEqual(server.writes.map((w) => w.revision), [1, 2])
  assert.deepEqual(locks.leaseTokens(), {})
})

test('收到版本冲突后仅重试一次，保留对方修改的独立任务，不为其领锁', async (t) => {
  const { server, submit } = await setup(t)
  server.onWrite = () => {
    if (server.writes.length > 1) return
    server.workspace.tasks[1].code = 'select 99'
    server.revision++
    return 409
  }
  const saved = await submit()
  assert.equal(saved.written, true)
  assert.deepEqual(saved.cloud, server.workspace)
  assert.deepEqual(server.writes.map((w) => w.revision), [1, 2])
  assert.deepEqual(saved.current.tasks.map((v) => v.code), ['select 10', 'select 99', 'select 3', 'changed'])
  assert.deepEqual(server.actions, [['acquire', 'store', 'daily'], ['release', 'store', 'daily'], ['acquire', 'store', 'daily']])
})

test('切换到只读环境后不能补领锁或提交本地草稿', async (t) => {
  const { server, submit } = await setup(t)
  site.stage = 'prod'
  await assert.rejects(submit(), /仅允许查看/)
  assert.deepEqual(server.actions, [])
  assert.equal(server.writes.length, 0)
})
