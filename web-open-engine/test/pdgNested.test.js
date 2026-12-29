/**
 * [INPUT]: PDG 的目录、画布、任务依赖、调度与发布纯函数。
 * [OUTPUT]: 验证多层引用、选区、连线、跳过与成功标识、画布刷新、重复检查和打包边界。
 * [POS]: 以离线分层工作流验证同一引用在各页面的含义。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { appendNodes, arrange, direction, manualRunScope, nest } from '../src/modules/pdg/development/design.js'
import {
  checkReferences,
  containedIds,
  leafIds,
  memberSummary,
  referencingFlows
} from '../src/modules/pdg/workflow/references.js'
import { connectionPairs, removeNodes } from '../src/modules/pdg/workflow/graph.js'
import { projection, routes, preview, statusMap } from '../src/modules/pdg/workflow/viewGraph.js'
import { dependencies } from '../src/modules/pdg/tasks/lineage.js'
import { targets, streaming } from '../src/modules/pdg/operations/schedule.js'
import { includesFlow, matchesCanvas } from '../src/modules/pdg/operations/plan.js'
import { collect } from '../src/modules/pdg/release/packaging.js'

function warehouse() {
  const tasks = ['ready', 'orders', 'pay', 'stores', 'detail', 'check'].map((id) => ({ id, name: id }))
  const make = (id, ids) => {
    const flow = { id, name: id.toUpperCase(), nodes: [], edges: [], groups: [] }
    appendNodes(flow, ids)
    return flow
  }
  const ods = make('ods', ['orders', 'pay'])
  const dim = make('dim', ['stores'])
  const dwd = make('dwd', ['detail'])
  appendNodes(dwd, ['dim'], undefined, true)
  dwd.edges.push(['dim', 'detail'])
  const main = make('main', ['ready', 'check'])
  appendNodes(main, ['ods', 'dwd'], undefined, true)
  main.edges.push(['ready', 'ods'], ['ods', 'dwd'], ['dwd', 'check'])
  const flows = [main, ods, dwd, dim]
  const index = (rows) => new Map(rows.map((row) => [row.id, row]))
  return { tasks, flows, ods, dim, dwd, main, graph: () => projection(main, index(tasks), index(flows)) }
}

test('任务和工作流混排、连线、分组和移除都保留目录原件', () => {
  const { main, ods, dwd, graph } = warehouse()
  const original = structuredClone(ods)
  const card = graph().items.find((n) => n.key === 'flow:ods')
  assert.equal(card.flow, ods)
  assert.equal(card.name, 'ODS')
  assert.equal(card.task, null)
  assert.equal(memberSummary(main), '2 个工作流 · 2 个任务')
  assert.equal(memberSummary(ods), '2 个任务')
  assert.throws(() => appendNodes(main, ['ods'], undefined, true), /已在/)
  main.edges.length = 0
  for (const [from, to] of [['task:ready', 'flow:ods'], ['flow:ods', 'flow:dwd'], ['flow:dwd', 'task:check']])
    main.edges.push(...connectionPairs(main, from, to))
  assert.throws(() => connectionPairs(main, 'flow:dwd', 'flow:ods'), /循环/)
  assert.throws(() => connectionPairs(main, 'flow:ods', 'flow:dwd'), /已连接/)
  assert.deepEqual(main.edges, [['ready', 'ods'], ['ods', 'dwd'], ['dwd', 'check']])
  arrange(main)
  const moved = preview(main, new Set(['ods']), { x: 10, y: 20 })
  assert.equal(moved.nodes[2].x, main.nodes[2].x + 10)
  assert.equal(moved.nodes[3].y, main.nodes[3].y)
  direction(main)
  assert.equal(routes(main, graph()).length, 3)
  nest(main, { id: 'layers', name: '分层', ids: ['ods', 'dwd'], collapsed: true })
  assert.equal(graph().hidden.size, 2)
  assert.equal(routes(main, graph()).length, 2)
  removeNodes(main, new Set(['ods']))
  assert.deepEqual(main.edges, [['dwd', 'check']])
  assert(main.nodes.some((n) => n.flowId === dwd.id))
  assert.deepEqual(ods, original)
})

test('允许不同总流程复用同一子流程，拒绝自嵌套、上游成环和重复执行', () => {
  const doc = warehouse()
  const { main, ods, dim, dwd } = doc
  doc.flows.push({ id: 'weekly', nodes: [{ flowId: 'ods' }], name: '周报' })
  checkReferences(doc, main)
  checkReferences(doc, ods)
  assert.deepEqual(containedIds(doc.flows, 'dwd'), new Set(['dwd', 'detail', 'dim', 'stores']))
  assert(!containedIds(doc.flows, 'ods').has('main'))
  assert.deepEqual(referencingFlows(doc.flows, 'dim'), new Set(['dim', 'dwd', 'main']))
  for (const id of ['main', 'dwd', 'dim']) {
    assert.throws(() => checkReferences(doc, { ...dim, nodes: [{ flowId: id }] }), /循环/)
    assert.throws(() => checkReferences(doc, { ...dim, dependsOn: [id] }), /循环/)
  }
  assert.throws(() => checkReferences(doc, { ...dim, nodes: [{ flowId: 'missing' }] }), /不存在/)
  assert.throws(() => checkReferences(doc, { ...dim, nodes: [{ taskId: 'orders' }] }), /重复运行/)
  assert.throws(() => checkReferences(doc, { ...dwd, nodes: [{ flowId: 'ods' }] }), /重复运行/)
  assert.throws(() => checkReferences(doc, { ...dwd, dependsOn: ['dim'] }), /上游和子工作流/)
})

test('只向服务端提交选中的直接节点，按实例快照还原任务进度', () => {
  const { main, graph, dwd } = warehouse()
  const ids = ['dwd']
  const scope = manualRunScope(main, ids, 'preview')
  assert.deepEqual(scope.selection, ids)
  assert.match(scope.hint, /内部任务/)
  const subflows = { dwd: ['dim', 'detail'], dim: ['stores'] }
  const instance = { subflows, nodes: { stores: { status: 'success' }, detail: { status: 'running' } } }
  dwd.nodes.length = 0
  const states = statusMap(graph().items, instance)
  assert.equal(states.size, 1)
  assert.equal(states.get('flow:dwd').total, 2)
  assert.equal(states.get('flow:dwd').finished, 1)
  assert.equal(states.get('flow:dwd').status, 'running')
  instance.nodes.detail.status = 'failed'
  assert.equal(statusMap(graph().items, instance).get('flow:dwd').status, 'failed')
  assert.deepEqual(leafIds(['dwd', 'dim', 'stores'], subflows).sort(), ['detail', 'stores'])
  assert.deepEqual(leafIds(['orders'], undefined), ['orders'])
})

test('父画布区分子工作流全部跳过、部分执行、成功、失败和未选中', () => {
  const { graph } = warehouse()
  const run = {
    subflows: { ods: ['orders', 'pay'], dwd: ['detail', 'dim'], dim: ['stores'] },
    ignored: { pay: '任务「支付」没有 SQL 正文', stores: '没有脚本正文', detail: '没有 SQL 正文' },
    nodes: { orders: { status: 'success' } }
  }
  const result = () => statusMap(graph().items, run)
  const mixed = result().get('flow:ods')
  assert.equal(mixed.status, 'success')
  assert.equal(mixed.finished, 1)
  assert.equal(mixed.total, 1)
  assert.equal(mixed.ignored, 1)
  const skipped = result().get('flow:dwd')
  assert.equal(skipped.status, 'skipped')
  assert.equal(skipped.ignored, 2)
  assert.equal(skipped.empty, false)
  assert.equal(skipped.total, 0)
  delete run.ignored.detail
  run.nodes.detail = { status: 'failed', error: 'SQL 未闭合' }
  assert.equal(result().get('flow:dwd').status, 'failed')
  assert.equal(result().get('flow:dwd').error, 'SQL 未闭合')
  run.nodes.detail = { status: 'success' }
  assert.equal(result().get('flow:dwd').status, 'success')
  delete run.subflows.ods
  assert.equal(result().has('flow:ods'), false)
})

test('刷新仅匹配同一工作区版本、当前工作流范围和本窗口未变化的草稿', () => {
  const project = { id: 'dev', revision: 4 }
  const run = { id: 'r1', project: 'dev', revision: 4, target: 'main', subflows: { ods: ['orders'] } }
  assert.equal(includesFlow(run, 'main'), true)
  assert.equal(includesFlow(run, 'ods'), true)
  assert.equal(includesFlow(run, 'orders'), false)
  assert.equal(includesFlow(run, 'dim'), false)
  assert.equal(includesFlow(undefined, 'main'), false)
  assert.equal(matchesCanvas(run, project, false), true)
  assert.equal(matchesCanvas(run, project, true), false)
  assert.equal(matchesCanvas({ ...run, revision: 3 }, project, false), false)
  assert.equal(matchesCanvas({ ...run, project: 'prod' }, project, false), false)
  const draft = { ...run, draft: true }
  assert.equal(matchesCanvas(draft, project, true, 'r1'), true)
  assert.equal(matchesCanvas(draft, project, true, 'r2'), false)
  assert.equal(matchesCanvas(draft, project, true), false)
  assert.equal(matchesCanvas(draft, project, false), false)
})

test('调度和打包递归识别子工作流及外部上游', () => {
  const doc = warehouse()
  const { flows, tasks, main, dim } = doc
  assert.equal(targets(doc).length, 10)
  const info = dependencies(flows, 'stores')
  assert.deepEqual(info.map((d) => d.flow.id), ['dim', 'dwd', 'main'])
  assert.deepEqual(info[2].upstream, ['ods'])
  assert.deepEqual(info[2].downstream, ['check'])
  assert.equal(info[2].via, 'dwd')
  tasks.push({ id: 'live', engine: 'flink' })
  const upstream = { id: 'up', nodes: [{ taskId: 'live' }] }
  flows.push(upstream)
  dim.dependsOn = ['up']
  assert(streaming(main, tasks, flows))
  assert.deepEqual(targets(doc).filter((t) => t.nodes).map((f) => f.id), ['ods'])
  const pack = collect(doc, ['main'], [], [])
  assert.deepEqual(pack.flows, new Set(flows.map((f) => f.id)))
  assert.deepEqual(pack.linked, new Set(tasks.map((t) => t.id)))
  assert(!pack.tasks.has(undefined))
})
