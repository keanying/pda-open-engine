/**
 * [INPUT]: 打包选择、逐行差异、草稿合并与平台账号。
 * [OUTPUT]: 验证关联上游、沿用、差异标识、冲突阻断和个人草稿隔离。
 * [POS]: 通过工作台使用的纯函数回归协作和上线边界。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import test from 'node:test'
import { edits, rebase } from '../src/modules/pdg/workspace/rebase.js'
import { collect } from '../src/modules/pdg/release/packaging.js'
import { lineDiff, textOf, matches, changes } from '../src/components/release/difference.js'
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

test('独立编辑合并不同对象，新增与删除都保留，冲突不覆盖任一草稿', () => {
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
  assert.throws(() => rebase(base, local, remote), { status: 409 })
  assert.equal(local.tasks[0].code, 'SELECT 2')
  assert.equal(remote.tasks[0].code, 'SELECT 3')
  remote.tasks.shift()
  assert.throws(() => rebase(base, local, remote), /订单/)
})

test('本地演示保留历史草稿，正式账号与其他账号分开', () => {
  const saved = { ...identity }
  try {
    identity.user = { id: 'lin', roles: ['developer'] }
    identity.mode = 'demo'
    assert.equal(scoped('doc'), 'doc')
    assert.equal(rolesOf(identity.user), '开发')
    assert(can('developer') && !can('reviewer'))
    identity.mode = 'platform'
    const platform = scoped('doc')
    assert.notEqual(platform, 'doc')
    identity.user = { id: 'wang', roles: ['reviewer', 'publisher'] }
    assert.notEqual(scoped('doc'), platform)
    assert(!can('developer') && can('reviewer'))
    assert.equal(rolesOf(identity.user), '审批人 / 发布人')
  } finally {
    Object.assign(identity, saved)
  }
})
