/**
 * [INPUT]: 打包选择、逐行差异、按文件与画布成员同步、撤销记录与平台账号。
 * [OUTPUT]: 验证跳过上线锁、逐项勾选、全选和按搜索结果全选、关联上游、调度与基线差异、沿用、差异标识、云端更新和个人草稿隔离。
 * [POS]: 通过工作台使用的纯函数回归协作和上线边界。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import test from 'node:test'
import { edits, rebase } from '../src/modules/pdg/workspace/rebase.js'
import { discardChangedHistory, remember, replay } from '../src/modules/pdg/workspace/history.js'
import { collect, configChanges, taskChoices, selectVisible, selectionScope } from '../src/modules/pdg/release/packaging.js'
import { lineDiff, textOf, matches, changes, kinds, settingsSummary } from '../src/components/release/difference.js'
import { identity, scoped, rolesOf, can } from '../src/store/identity.js'

const base = {
  folders: [{ id: 'root', name: '根目录' }],
  flows: [
    { id: 'up', nodes: [{ taskId: 'one' }] },
    { id: 'rootFlow', dependsOn: ['up'], nodes: [{ taskId: 'two' }] }
  ],
  tasks: [
    { id: 'one', name: '订单', table: 'star_orders', code: 'SELECT 1' },
    { id: 'two', name: '销量', dependsOn: ['sales'] },
    { id: 'sales', dependsOn: ['cost'] },
    { id: 'cost' },
    { id: 'extra' }
  ]
}

test('打包按图展开上游工作流、成员和任务依赖，并保留可选的独立任务', () => {
  const all = collect(base, ['rootFlow'], ['extra'], [])
  assert.deepEqual(all.flows, new Set(['rootFlow', 'up']))
  assert.deepEqual(all.tasks, new Set(['one', 'two', 'sales', 'cost', 'extra']))
  assert(!all.linked.has('extra'))
  assert(matches(base.tasks[0], ' STAR_'))
  assert(matches(base.tasks[0], '订单'))
  assert(!matches(base.tasks[0], '会员'))
  const keep = collect(base, ['rootFlow'], [], ['sales'])
  assert(keep.linked.has('sales'))
  assert(!keep.tasks.has('cost'))
  const circular = structuredClone(base)
  circular.flows[0].dependsOn = ['rootFlow']
  circular.tasks[3].dependsOn = ['sales']
  assert.equal(collect(circular, ['up'], [], []).tasks.size, 4)
})

test('上线单按行对比代码，保留尾部换行和配置字段', () => {
  assert.equal(changes.added, '新增')
  assert.equal(changes.modified, '内容变更')
  assert.equal(changes.same, '未变更')
  assert.equal(textOf({ b: 1, a: { x: 2, y: 3 } }, false), textOf({ a: { y: 3, x: 2 }, b: 1 }, false))
  assert.notEqual(textOf({ a: [1, 2] }, false), textOf({ a: [2, 1] }, false))
  const entry = base.tasks[0]
  assert.equal(textOf(entry, true), 'SELECT 1')
  assert(!textOf(entry, false).includes('SELECT'))
  assert.equal(textOf(undefined, true), '')
  const diff = lineDiff('a\nb\nc\nd', 'a\nx\ny\nc\nd')
  assert.deepEqual(
    diff.map((v) => [v.a, v.b, v.mark]),
    [
      [1, 1, false],
      [2, 2, true],
      [null, 3, true],
      [3, 4, false],
      [4, 5, false]
    ]
  )
  for (const [a, b] of [
    ['a\n', 'a'],
    ['', 'a\nb'],
    ['c', ''],
    ['a\nb\nc', 'x\ny\nb\nz'],
    ['a\n'.repeat(800), 'b\n'.repeat(800)]
  ]) {
    const rows = lineDiff(a, b)
    assert.equal(
      rows
        .filter((r) => r.a !== null)
        .map((r) => r.left)
        .join('\n'),
      a
    )
    assert.equal(
      rows
        .filter((r) => r.b !== null)
        .map((r) => r.right)
        .join('\n'),
      b
    )
  }
})

test('独立编辑保留本地新增和删除，同一文件用云端更新或删除', () => {
  const local = structuredClone(base)
  local.tasks[0].code = 'SELECT 2'
  local.tasks.pop()
  local.flows.push({ id: 'new' })
  const remote = structuredClone(base)
  remote.tasks[1].name = '支付统计'
  const result = rebase(base, local, remote)
  assert.equal(result.tasks[0].code, 'SELECT 2')
  assert.equal(result.tasks[1].name, '支付统计')
  assert.equal(result.tasks.length, 4)
  assert.equal(result.flows.at(-1).id, 'new')
  assert.equal(edits(base, local).length, 3)
  assert.deepEqual(rebase(base, local, result), result)
  remote.tasks[0].code = 'SELECT 3'
  assert.equal(rebase(base, local, remote).tasks[0].code, 'SELECT 3')
  assert.equal(local.tasks[0].code, 'SELECT 2')
  assert.equal(remote.tasks[0].code, 'SELECT 3')
  remote.tasks.shift()
  assert(!rebase(base, local, remote).tasks.some((task) => task.id === 'one'))
})

test('云端改名优先于本地删除，新建同一标识采用云端内容，其他新增保留', () => {
  const local = structuredClone(base), remote = structuredClone(base)
  local.tasks.shift()
  remote.tasks[0].name = '订单明细'
  local.flows.push({ id: 'new', name: '未提交' })
  remote.flows.push({ id: 'new', name: '已保存' })
  local.folders.push({ id: 'shop', name: '门店' })
  const next = rebase(base, local, remote)
  assert.deepEqual(next.tasks, remote.tasks)
  assert.deepEqual(next.flows, remote.flows)
  assert.deepEqual(next.folders, local.folders)
})

test('同一画布里本地移动和连线保留，远端新增成员、改名与修改同一节点按最新提交显示', () => {
  const original = { ...base, flows: [{
    id: 'flow', name: '日报', nodes: [{ taskId: 'one', x: 0 }, { taskId: 'two', x: 64 }], groups: [], edges: []
  }] }
  const local = structuredClone(original), cloud = structuredClone(original)
  local.flows[0].nodes[0].x = 12
  local.flows[0].nodes[1].x = 86
  local.flows[0].edges.push(['one', 'two'])
  local.flows[0].groups.push({ id: 'a', ids: ['one', 'two'] })
  local.tasks[0].code = '未提交'
  cloud.flows[0].name = '日报总表'
  cloud.flows[0].nodes[1].x = 96
  cloud.flows[0].nodes.push({ taskId: 'sales', x: 256 })
  cloud.flows[0].edges.push(['two', 'sales'])
  const result = rebase(original, local, cloud)
  assert.deepEqual(result.flows[0], {
    id: 'flow', name: '日报总表', nodes: [{ taskId: 'one', x: 12 }, { taskId: 'two', x: 96 }, { taskId: 'sales', x: 256 }],
    groups: [{ id: 'a', ids: ['one', 'two'] }], edges: [['two', 'sales'], ['one', 'two']]
  })
  assert.equal(result.tasks[0].code, '未提交')
  assert.equal(cloud.flows[0].nodes[0].x, 0)
  assert.equal(local.flows[0].nodes.length, 2)
  assert.deepEqual(rebase(original, result, cloud), result)
})

test('已被同事移出的成员不因本地拖动复活，旧连线和分组引用一起清理', () => {
  const original = { ...base, flows: [{
    id: 'flow', nodes: [{ taskId: 'one' }, { flowId: 'two' }], groups: [], edges: []
  }] }
  const local = structuredClone(original), cloud = structuredClone(original)
  local.flows[0].nodes[1].x = 100
  local.flows[0].edges.push(['one', 'two'])
  local.flows[0].groups.push({ id: 'a', ids: ['one', 'two'] })
  cloud.flows[0].nodes.pop()
  const { flows } = rebase(original, local, cloud)
  assert.deepEqual(flows[0], { id: 'flow', nodes: [{ taskId: 'one' }], groups: [{ id: 'a', ids: ['one'] }], edges: [] })
  assert.deepEqual(local.flows[0].groups[0].ids, ['one', 'two'])
})

test('属性重排或省略可选字段不丢弃本地代码，数组顺序改变视为云端变更', () => {
  const local = structuredClone(base), remote = structuredClone(base)
  remote.tasks[0] = { code: 'SELECT 1', id: 'one', table: 'star_orders', name: '订单' }
  local.tasks[0].code = 'SELECT 42'
  assert.deepEqual(edits(base, remote), [])
  assert.deepEqual(rebase(base, local, remote), local)
  const serialized = structuredClone(base)
  serialized.tasks[0].description = undefined
  assert.deepEqual(edits(serialized, remote), [])
  assert.deepEqual(rebase(serialized, local, remote), local)
  const snapshot = structuredClone(base)
  snapshot.flows[0].nodes.push({ taskId: 'extra' })
  remote.flows[0].nodes = [...snapshot.flows[0].nodes].reverse()
  assert.deepEqual(rebase(snapshot, local, remote).flows, remote.flows)
})

test('清除涉及新版文件的整条撤销和重做，其他任务的记录仍可用', () => {
  const history = { past: [], future: [] }
  const item = { list: 'tasks', id: 'one', value: { ...base.tasks[0], code: 'SELECT 8' } }
  const local = remember(history, base, [item])
  const group = remember(history, local, [
    { list: 'tasks', id: 'two' },
    { list: 'flows', id: 'rootFlow', value: { ...base.flows[1], nodes: [] } }
  ])
  const changed = remember(history, group, [{ list: 'flows', id: 'rootFlow', value: { id: 'rootFlow', name: '改名' } }])
  replay(history, changed, true)
  assert.equal(history.future.length, 1)
  discardChangedHistory(history, [{ list: 'flows', id: 'rootFlow' }])
  assert.equal(history.future.length, 0)
  assert.equal(history.past.length, 1)
  const undone = replay(history, group, true)
  assert.equal(undone.tasks[0].code, 'SELECT 1')
  assert(!undone.tasks.some((task) => task.id === 'two'))
  assert.deepEqual(replay(history, undone, false), group)
})

test('本地演示保留历史草稿，正式账号与其他账号分开', () => {
  const saved = { ...identity }
  try {
    identity.user = { id: 'lin', roles: ['developer'] }
    identity.mode = 'demo'
    assert.equal(scoped('doc'), 'doc')
    assert.equal(rolesOf(identity.user), '开发')
    assert(can('develop') && !can('approveRelease'))
    identity.mode = 'platform'
    const platform = scoped('doc')
    assert.notEqual(platform, 'doc')
    identity.user = { id: 'zhou', roles: ['ops'] }
    assert.notEqual(scoped('doc'), platform)
    assert(!can('develop') && can('approveOps') && !can('publish'))
    assert.equal(rolesOf(identity.user), '运维')
  } finally {
    Object.assign(identity, saved)
  }
})

test('新建上线单预选新增与变更任务，搜索全选保留其他选择', () => {
  const summary = {
    items: [
      { kind: 'task', id: 'one', status: 'added' },
      { kind: 'task', id: 'two', status: 'modified' },
      { kind: 'task', id: 'extra', status: 'same' },
      { kind: 'task', id: 'sales', status: 'same' },
      { kind: 'task', id: 'cost', status: 'retained' },
      { kind: 'flow', id: 'rootFlow', status: 'modified' },
      { kind: 'folder', id: 'root', status: 'added' }
    ]
  }
  const tasks = taskChoices(summary)
  assert.deepEqual(tasks, ['one', 'two'])
  assert.deepEqual(taskChoices(), [])
  assert.deepEqual(taskChoices(summary, (id) => id === 'one'), ['two'])
  assert.deepEqual(taskChoices(summary, () => true), [])
  const shown = [base.tasks[1], base.tasks[2]]
  assert.deepEqual(selectVisible(tasks, shown, true), ['one', 'two', 'sales'])
  assert.deepEqual(selectVisible(tasks, shown, false), ['one'])
  assert.deepEqual(selectVisible(tasks, [], true), tasks)
  let scope = selectionScope(base, { flows: ['rootFlow'], tasks }, summary)
  assert.deepEqual(scope.keeping, ['sales'])
  assert.deepEqual(scope.missing, [])
  scope = selectionScope(base, { flows: ['rootFlow'], tasks: ['two'] }, summary)
  assert.deepEqual(scope.missing, ['one'])
  assert.deepEqual(scope.keeping, ['one', 'sales'])
  scope = selectionScope(base, { flows: [], tasks: ['two'] }, summary)
  assert.deepEqual(scope.missing, [])
  assert.deepEqual(scope.keeping, ['sales'])
  assert.deepEqual(tasks, ['one', 'two'])
})

test('逐个勾选、按表标识全选、取消当前结果和全量切换互不丢失选择', () => {
  const rows = [
    { id: 'a', name: '订单采集', table: 'ods_order' },
    { id: 'b', name: '订单汇总', table: 'dws_order' },
    { id: 'c', name: '维度表', table: 'dim_store' },
    { id: 'd', name: '门店采集', table: 'ods_store' }
  ]
  const found = (term) => rows.filter((row) => matches(row, term))
  let ids = selectVisible([], [rows[2]], true)
  assert.deepEqual(ids, ['c'])
  ids = selectVisible(ids, found('ods_'), true)
  assert.deepEqual(ids, ['c', 'a', 'd'])
  ids = selectVisible(ids, found('订单'), true)
  assert.deepEqual(ids, ['c', 'a', 'd', 'b'])
  ids = selectVisible(ids, found('ods_'), false)
  assert.deepEqual(ids, ['c', 'b'])
  assert.deepEqual(selectVisible(ids, found('不存在'), false), ids)
  assert.deepEqual(selectVisible(ids, [rows[2]], false), ['b'])
  const all = selectVisible(ids, found(''), true)
  assert.deepEqual(new Set(all), new Set(['a', 'b', 'c', 'd']))
  assert.deepEqual(selectVisible(all, found(''), false), [])
})

test('只改任务调度或基线也能预选，目标独有项和锁定项不预选', () => {
  const summary = { items: [
    { kind: 'task', id: 't', status: 'same' },
    { kind: 'task', id: 'x', status: 'same' },
    { kind: 'task', id: 'y', status: 'same' },
    { kind: 'flow', id: 'f', status: 'same' },
    { kind: 'schedule', id: 's', binding: 't', status: 'modified' },
    { kind: 'baseline', id: 'b', binding: 'x', status: 'added' },
    { kind: 'baseline', id: 'z', binding: 'y', status: 'retained' },
    { kind: 'baseline', id: 'bl', binding: 'f', status: 'modified' }
  ] }
  assert.deepEqual(taskChoices(summary), ['t', 'x'])
  assert.deepEqual(taskChoices(summary, (id) => id === 'x'), ['t'])
  assert.equal(configChanges(summary).get('f'), 'baseline:bl')
  assert.equal(configChanges(summary).get('t'), 'schedule:s')
  assert.equal(settingsSummary(summary), '调度 1 项 · 数据基线 2 项')
  assert.equal(settingsSummary({ items: [] }), '')
  assert.equal(kinds.baseline, '数据基线')
  assert.ok(matches({ binding: 'flow_day' }, 'flow_day'))
})
