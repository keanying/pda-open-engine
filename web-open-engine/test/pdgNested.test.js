/**
 * [INPUT]: PDG 工作流、分组图标、手势、任务依赖、调度与发布函数。
 * [OUTPUT]: 验证多层引用、点选、拖动及平移时保留选区、分组标题避线和收起按钮留白、原始收展图标、运行标识、刷新、重复检查和打包边界。
 * [POS]: 以离线分层工作流验证同一引用在各页面的含义。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { effectScope } from 'vue'
import { useGestures } from '../src/modules/pdg/workflow/gestures.js'
import { headerSlot } from '../src/modules/pdg/workflow/links.js'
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

function canvasGestures(t) {
  const { main, graph } = warehouse()
  arrange(main)
  const props = { flow: main, readonly: false }
  const camera = { value: { scale: 0.5, x: 0, y: 0 } }
  const view = {
    camera,
    point: (e) => ({ x: e.clientX, y: e.clientY }),
    pan: (x, y) => { camera.value = { ...camera.value, x, y } }
  }
  const scope = effectScope()
  const previous = globalThis.window
  globalThis.window = new EventTarget()
  t.after(() => {
    scope.stop()
    if (previous === undefined) delete globalThis.window
    else globalThis.window = previous
  })
  const model = { value: graph() }
  const edits = []
  const gestures = scope.run(() =>
    useGestures(props, view, model, (change) => edits.push(change))
  )
  function press(key, modifiers = {}) {
    const item = model.value.items.find((i) => i.key === key)
    gestures.node({ button: 0, clientX: 0, clientY: 0, ...modifiers }, item)
  }
  const move = () => window.dispatchEvent(Object.assign(new Event('pointermove'), { clientX: 5, clientY: 10 }))
  const release = () => window.dispatchEvent(new Event('pointerup'))
  return { ...gestures, props, camera, edits, main, press, move, release }
}

test('任务与子工作流共用点选、多选和拖动规则。只读选择不写入坐标', (t) => {
  const { props, selection, delta, edits, press, move, release } = canvasGestures(t)
  press('flow:ods')
  release()
  assert.deepEqual([...selection.value], ['ods'])
  press('task:ready', { ctrlKey: true })
  release()
  assert.deepEqual([...selection.value], ['ods', 'ready'])
  press('task:ready')
  move()
  assert.deepEqual(delta.value, { x: 10, y: 20 })
  release()
  assert.deepEqual([...selection.value], ['ods', 'ready'])
  assert.equal(edits.length, 1)
  press('task:ready')
  release()
  assert.deepEqual([...selection.value], ['ready'])
  press('flow:ods')
  move()
  window.dispatchEvent(new Event('pointercancel'))
  release()
  assert.equal(delta.value, null)
  props.readonly = true
  press('task:ready')
  move()
  release()
  assert.deepEqual([...selection.value], ['ready'])
  press('flow:ods', { shiftKey: true })
  release()
  assert.deepEqual([...selection.value], ['ready', 'ods'])
  assert.equal(edits.length, 1)
})

test('拖动空白处平移画布时保留选区，单击空白处才取消', (t) => {
  const { blank, camera, selection, select, edits, move, release } = canvasGestures(t)
  const startPan = () => blank({ button: 0, clientX: 0, clientY: 0 })
  for (const ids of [['ods'], ['ods', 'ready']]) {
    select(ids)
    startPan()
    assert.deepEqual([...selection.value], ids)
    move()
    assert.deepEqual([...selection.value], ids)
    release()
    assert.deepEqual([...selection.value], ids)
    startPan()
    window.dispatchEvent(new Event('pointercancel'))
    assert.deepEqual([...selection.value], ids)
    startPan()
    release()
    assert.equal(selection.value.size, 0)
  }
  assert.deepEqual(camera.value, { x: 10, y: 20, scale: 0.5 })
  assert.equal(edits.length, 0)
})

test('按住多选键拖动已选节点时整体移动，只在单击时移出选区', (t) => {
  const { main, selection, select, edits, press, move, release, props } = canvasGestures(t)
  const ids = ['ods', 'ready']
  for (const key of ['ctrlKey', 'metaKey', 'shiftKey']) {
    select(ids)
    const before = structuredClone(main.nodes)
    press('flow:ods', { [key]: true })
    assert.deepEqual([...selection.value], ids)
    move()
    assert.deepEqual([...selection.value], ids)
    release()
    assert.deepEqual([...selection.value], ids)
    assert.equal(edits.length, 1)
    edits.pop()(main)
    for (const [i, n] of before.entries()) {
      const moved = ids.includes(n.flowId || n.taskId)
      assert.equal(main.nodes[i].x, n.x + (moved ? 10 : 0))
      assert.equal(main.nodes[i].y, n.y + (moved ? 20 : 0))
    }
    press('flow:ods', { [key]: true })
    release()
    assert.deepEqual([...selection.value], ['ready'])
  }
  props.readonly = true
  select(ids)
  press('flow:ods', { ctrlKey: true })
  move()
  release()
  assert.deepEqual([...selection.value], ids)
  assert.equal(edits.length, 0)
})

test('分组标题避开曲线和折线。单列分组按两侧空位避开相邻卡片', () => {
  const frame = { x: 0, y: 0, w: 228, h: 200, name: '清洗与汇总' }
  for (const wire of [
    { points: [[114, -20], [114, 80]], radius: 8 },
    { cubic: true, points: [[114, -20], [114, 0], [114, 60], [114, 80]] }
  ]) {
    const open = headerSlot(frame, [wire])
    assert(open.left > 114 && open.width >= 130)
    const neighbor = { x: 232, y: 0, w: 180, h: 96 }
    const tight = headerSlot(frame, [wire], [frame, neighbor])
    assert(tight.left < 0 && tight.width === open.width && tight.left + tight.width < 114)
    const both = headerSlot(frame, [wire], [neighbor, { ...neighbor, x: -184 }])
    assert(both.left >= 0 && both.left + both.width <= frame.w && both.width >= 64)
    assert(both.left + both.width < 114 || both.left > 114)
  }
  const between = headerSlot(frame, [50, 180].map((x) => ({ points: [[x, -4], [x, 45]] })))
  assert(between.left > 50 && between.left + between.width < 180)
  const blocked = headerSlot(frame, [{ points: [[0, 17], [228, 17]] }])
  assert(blocked.left > frame.w && Number.isFinite(blocked.width))
})

test('展开分组的标题避开右上角收起按钮，窄框和密集连线不占用按钮留白', () => {
  for (const w of [192, 228, 320, 480]) {
    const frame = { x: 70, y: 50, w, h: 200, name: '清洗与汇总长分组名称' }
    const rightInset = 42
    const button = { left: frame.w - rightInset, right: frame.w }
    const wires = [
      [],
      [{ points: [[frame.x + w / 2, 20], [frame.x + w / 2, 100]], radius: 8 }],
      [{ cubic: true, points: [[frame.x + w / 2, 20], [frame.x + w / 2, 50], [frame.x + w / 2, 80], [frame.x + w / 2, 100]] }],
      [{ points: [[frame.x, 65], [frame.x + w, 65]] }]
    ]
    for (const paths of wires) {
      const slot = headerSlot(frame, paths, [], rightInset)
      assert(Number.isFinite(slot.left) && slot.width >= 64)
      assert(slot.left + slot.width <= button.left || slot.left >= button.right,
        `标题占用收起按钮区域：${JSON.stringify({ w, paths, slot })}`)
    }
  }
})

test('分组收展使用附件的两枚 SVG 图标，不依赖字体或执行附件脚本', () => {
  const sprite = readFileSync(new URL('../src/modules/pdg/workflow/group-icons.svg', import.meta.url), 'utf8')
  const symbols = [...sprite.matchAll(/<symbol\b[^>]*id="([^"]+)"[^>]*>([\s\S]*?)<\/symbol>/g)]
  assert.deepEqual(symbols.map((s) => s[1]), ['icon-zhankai', 'icon-a-jianqudingceng36'])
  assert.deepEqual(symbols.map((s) => [...s[2].matchAll(/<path\b/g)].length), [2, 1])
  assert.equal([...sprite.matchAll(/viewBox="0 0 1024 1024"/g)].length, 2)
  assert.doesNotMatch(sprite, /<script|onload=|<foreignObject|https?:\/\/(?!www\.w3\.org)/i)
  const canvas = readFileSync(new URL('../src/modules/pdg/workflow/FlowCanvas.vue', import.meta.url), 'utf8')
  assert.match(canvas, /group-icons\.svg\?no-inline/)
  for (const [, id] of symbols) assert(canvas.includes("'#" + id + "'"))
  assert.doesNotMatch(canvas, /fa-chevron-(?:down|right)/)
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
