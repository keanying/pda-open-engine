/**
 * [INPUT]: 零售样例、任务图标 SVG 和 PDG 的纯函数。
 * [OUTPUT]: 验证自动排布、模块顺序、目录操作、工作流选区与整体验证限制、运行中卡片与进度、任务图标、日期参数解析、实例图、运行人、任务日志隔离、重跑、补数、调度与基线。覆盖文件头、多选、查询及草稿历史。
 * [POS]: 在 Node 中运行。测试只改内存副本，不依赖本机导入的数据。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { test } from 'node:test'
import { EditorState, EditorSelection } from '@codemirror/state'
import { splitLines } from '../src/components/editor/editorSelection.js'
import { evaluateBaseline, checkBaseline } from '../src/modules/pdg/operations/baseline.js'
import { routes as pages, menus, aliases } from '../src/router/routes.js'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { createSQLFile, sqlHeader, sqlBody, renameSQLFile, withSQLBody } from '../src/store/sqlFile.js'
import {
  groupDepth,
  removeNodes,
  connectionPairs,
  levelsOf,
  projectFlow,
  worldPoint,
  zoomAt
} from '../src/modules/pdg/workflow/graph.js'
import { portPoint, viewDir } from '../src/modules/pdg/workflow/links.js'
import {
  appendNodes,
  catalogRows,
  entryIcon,
  manualRunScope,
  folderTargets,
  changeEntry,
  moveTargets,
  folderOptions,
  direction,
  nest,
  removeLinks,
  toggleGroup,
  ungroup,
  arrange,
  arrangeGroup
} from '../src/modules/pdg/development/design.js'
import {
  projection,
  routes,
  highlight,
  statusMap,
  moveNodes,
  preview
} from '../src/modules/pdg/workflow/viewGraph.js'
import { lookup, dependencies } from '../src/modules/pdg/tasks/lineage.js'
import { remember, replay } from '../src/modules/pdg/workspace/history.js'
import { cron, validCron, targets, scheduleError } from '../src/modules/pdg/operations/schedule.js'
import { instanceGraph, flowOwners, taskLines } from '../src/modules/pdg/operations/instance.js'
import { instanceRecord, runBy, counts, runPercent, baselineRecords, triggerLabel, runLabel, canRerun } from '../src/modules/pdg/operations/plan.js'
import {
  normalizeTask,
  validateJar,
  taskTemplate,
  SQL_ENGINES,
  taskIcon,
  taskLabel
} from '../src/modules/pdg/tasks/tasks.js'
import { paramError, invalidParameters, envOf } from '../src/modules/pdg/tasks/parameters.js'
import { resolveParameter } from '../src/modules/pdg/tasks/timeParams.js'

const { project, metadata } = JSON.parse(
  readFileSync(new URL('../../shared/samples/pdg.json', import.meta.url), 'utf8')
)
const doc = project.workspace
const tasks = new Map(doc.tasks.map((t) => [t.id, t]))
const day = () => structuredClone(doc.flows[0])
const edges = (f) => f.edges.map((e) => e.join('>')).sort()

test('目录搜索打开匹配任务的父级，按目录搜索包含其子任务', () => {
  assert.deepEqual(
    catalogRows(doc, new Set()).map((r) => r.item.name),
    ['门店经营', '实时作业']
  )
  assert.deepEqual(
    catalogRows(doc, new Set(), 'DWD_PAID_ORDER').map((r) => r.item.id),
    ['daily', 'dwd_paid_order']
  )
  assert.equal(catalogRows(doc, new Set(), '报表交付').length, 0)
  assert.equal(catalogRows(doc, new Set(), '实时作业').filter((r) => r.type === 'tasks').length, 1)
})

test('目录从一级开始，移动包含子目录的文件夹不能超过五层', () => {
  const folders = [{ id: 'root', name: '挂载点' }]
  for (let i = 1; i <= 5; i++)
    folders.push({ id: 'd' + i, name: '目录' + i, parentId: i === 1 ? 'root' : 'd' + (i - 1) })
  folders.push({ id: 'f', name: '一级', parentId: 'root' }, { id: 'child', name: '子目录', parentId: 'f' })
  const ids = (choices) => choices.map((f) => f.id)
  assert.deepEqual(ids(folderTargets(folders, 'f')), ['root', 'd1', 'd2', 'd3'])
  assert.deepEqual(ids(folderTargets(folders, 'd1')), ['root'])
  assert(ids(folderTargets(folders)).includes('d4'))
  assert(!ids(folderTargets(folders)).includes('d5'))
  assert.equal(folderOptions(folders).at(-1).label, '一级 / 子目录')
  assert.equal(
    catalogRows({ folders, tasks: [], flows: [] }, new Set(ids(folders))).find((r) => r.item.id === 'd5').level,
    4
  )
  const queryFolders = [{ id: 'qroot', name: '查询目录' }]
  assert.equal(catalogRows({ folders: queryFolders, tasks: [], flows: [] }, new Set())[0].item.id, 'qroot')
})

test('改名只同步代码文件名，移动只替换目录并保留工作流引用', () => {
  const code = createSQLFile('订单', '林晓', new Date(2026, 11, 28), "SELECT '订单';").replace(
    '# 用途   : ',
    '# 用途   : 核对订单'
  )
  const task = {
    id: 't1',
    name: '订单',
    folderId: 'a',
    code,
    table: 'order_daily',
    parameters: [{ name: 'date' }]
  }
  const flow = { id: 'f1', name: '日报', folderId: 'a', nodes: [{ taskId: task.id }] }
  const folders = [
    { id: 'root' },
    { id: 'a', parentId: 'root', name: '甲' },
    { id: 'b', parentId: 'root', name: '乙' }
  ]
  const files = { folders, tasks: [task], flows: [flow] }
  const spec = { kind: 'rename', list: 'tasks', item: { ...task, code: '旧快照' } }
  const renamed = changeEntry(files, spec, ' 订单统计 ')
  assert.deepEqual(renamed, {
    ...task,
    name: '订单统计',
    code: code.replace('# 文件   : 订单', '# 文件   : 订单统计')
  })
  assert.equal(files.tasks[0].name, '订单')
  assert.deepEqual(changeEntry(files, { ...spec, kind: 'move' }, 'b'), { ...task, folderId: 'b' })
  assert.deepEqual(changeEntry(files, { kind: 'rename', list: 'flows', item: flow }, '月报'), {
    ...flow,
    name: '月报'
  })
  assert.deepEqual(changeEntry(files, { kind: 'move', list: 'flows', item: flow }, 'root'), {
    ...flow,
    folderId: 'root'
  })
  assert.throws(() => changeEntry(files, spec, ' '), /请输入名称/)
  assert.throws(() => changeEntry(files, spec, task.name), /新名称/)
  files.tasks.push({ id: 't2', name: '已有任务', folderId: 'a' }, { id: 't3', name: task.name, folderId: 'b' })
  assert.throws(() => changeEntry(files, spec, '已有任务'), /同名/)
  assert.throws(() => changeEntry(files, { ...spec, kind: 'move' }, 'b'), /同名/)
  assert.throws(() => changeEntry(files, { ...spec, kind: 'move' }, 'a'), /有效的目标目录/)
  assert.throws(() => changeEntry(files, { ...spec, item: { id: 'removed' } }, '标题'), /已移除/)
})

test('移动文件夹排除自身、子树和当前上级，查询目录保留原有深度', () => {
  const folders = [
    { id: 'qroot', name: '查询目录' },
    { id: 'a', name: '分析', parentId: 'qroot' },
    { id: 'b', name: '子目录', parentId: 'a' }
  ]
  for (let i = 1; i <= 5; i++)
    folders.push({ id: 'q' + i, name: '查询' + i, parentId: i === 1 ? 'qroot' : 'q' + (i - 1) })
  const spec = { kind: 'move', list: 'folders', item: folders[1] }
  assert.deepEqual(
    moveTargets(folders, spec.list, spec.item).map((f) => f.id),
    ['q1', 'q2', 'q3', 'q4', 'q5']
  )
  assert.deepEqual(changeEntry({ folders }, spec, 'q5'), { ...spec.item, parentId: 'q5' })
  for (const id of ['a', 'b', 'qroot', '不存在'])
    assert.throws(() => changeEntry({ folders }, spec, id), /有效的目标目录/)
})

test('开发目录区分工作流和各引擎任务图标，空工作流仍显示专属标识', () => {
  const sprite = readFileSync(new URL('../src/modules/pdg/tasks/task-icons.svg', import.meta.url), 'utf8')
  const icons = new Set([...sprite.matchAll(/<symbol\b[^>]*\bid="([^"]+)"/g)].map((m) => m[1]))
  const engines = {
    spark: 'icon-sparkSQL',
    hive: 'icon-Hive',
    flink: 'icon-Flink',
    presto: 'icon-Presto',
    mysql: 'icon-SQL',
    starrocks: 'icon-StarRocks',
    sql: 'icon-SQL'
  }
  const types = {
    python: 'icon-python',
    shell: 'icon-shell',
    spark_jar: 'icon-jar-ract',
    flink_jar: 'icon-jar-ract'
  }
  const workflow = { id: 'icon-gongzuoliu', label: '工作流' }
  assert.deepEqual(icons, new Set([workflow.id, ...Object.values(engines), ...Object.values(types)]))
  assert.deepEqual(entryIcon({ nodes: [] }), workflow)
  assert.deepEqual(entryIcon(doc.flows[0]), workflow)
  for (const task of doc.tasks) {
    assert.deepEqual(entryIcon(task), { id: taskIcon(task), label: taskLabel(task) })
  }
  for (const { id: engine } of SQL_ENGINES) assert.equal(taskIcon({ type: 'sql', engine }), engines[engine])
  for (const [type, id] of Object.entries(types)) assert.equal(taskIcon({ type }), id)
  assert.notEqual(taskLabel({ type: 'flink_jar' }), taskLabel({ type: 'spark_jar' }))
})

test('精简样例任务图标可区分，引用的元数据和调度没有悬空', () => {
  assert.equal(tasks.size, 6)
  assert.equal(new Set(doc.tasks.map(taskIcon)).size, 6)
  assert.equal(taskLabel({ type: 'sql', engine: 'mysql' }), 'MySQL')
  assert.equal(taskLabel({ type: 'sql', engine: 'hive' }), 'Hive SQL')
  assert.equal(taskLabel({ type: 'sql', engine: 'sql' }), '通用 SQL')
  assert.equal(normalizeTask({ type: 'sql', engine: 'hive' }).engine, 'hive')
  for (const n of Object.values(metadata.nodes)) assert(tasks.has(n.task_key))
  for (const r of metadata.rules) assert(metadata.nodes[r.node_id])
  for (const table of Object.values(metadata.tables)) {
    for (const id of [...table.up, ...table.down]) assert(metadata.tables[id])
    for (const col of table.columns)
      for (const [name, field] of [...col.refs, ...col.downs])
        assert(metadata.tables[name]?.columns.some((c) => c.name === field))
  }
})

test('手动运行只传当前工作流的选中任务，清空选区和切到单任务时省略选区', () => {
  const flow = day()
  const ids = ['ods_store_orders', 'dim_retail_store', 'dwd_paid_order']
  const scope = manualRunScope(flow, ids, 'preview')
  assert.equal(scope.label, '运行选中 (3)')
  assert.deepEqual(scope.selection, ids)
  assert.equal(manualRunScope(tasks.get('ready'), ids, 'preview').selection, undefined)
  assert.equal(manualRunScope(flow, [], 'preview').selection, undefined)
  assert.equal(manualRunScope(flow, undefined, 'preview').label, '运行')
  assert.equal(manualRunScope(flow, [], 'dlc').label, '运行 DLC')
  for (const restricted of [manualRunScope(flow, ids, 'dlc'), manualRunScope(flow, ids, 'preview', { controlled: true })]) {
    assert.deepEqual(restricted.selection, ids)
    assert.equal(restricted.blocked, true)
    assert.match(restricted.hint, /仅支持完整运行/)
    assert.doesNotMatch(restricted.label, /运行选中/)
  }
  assert.ok(!scope.blocked)
  assert.ok(!manualRunScope(flow, [], 'dlc', { controlled: true }).blocked)
})

test('本地运行区分画布连线与跨对象依赖，检查所有下级但不阻断无关工作流', () => {
  const parent = { id: 'parent', nodes: [{ flowId: 'child' }, { taskId: 'b' }], edges: [['child', 'b']] }
  const child = { id: 'child', nodes: [{ taskId: 'a' }] }
  const a = { id: 'a' }
  const workspace = { flows: [parent, child], tasks: [a, { id: 'b' }, { id: 'another', dependsOn: ['b'] }] }
  const run = (ids) => manualRunScope(parent, ids, 'preview', { workspace })
  assert.equal(run(['child', 'b']).label, '运行选中 (2)')
  for (const item of [parent, child, a]) {
    item.dependsOn = ['source']
    assert.match(run(['b']).hint, /跨对象依赖/)
    assert.ok(run(['b']).blocked)
    assert.ok(!run([]).blocked)
    delete item.dependsOn
  }
})

test('局部运行只标记执行过的节点，进度和分组都只统计本次实例', () => {
  const graph = projection(day(), tasks)
  const order = ['ods_store_orders', 'dim_retail_store', 'dwd_paid_order']
  const nodes = Object.fromEntries(order.map((id) => [id, { status: 'success' }]))
  const run = { order, nodes }
  const status = statusMap([...graph.frames, ...graph.items], run)
  assert.equal(counts(run).total, 3)
  assert.equal(runPercent(run), 100)
  for (const id of order) assert.equal(status.get('task:' + id).status, 'success')
  assert.equal(status.has('task:ready'), false)
  assert.equal(status.has('task:check_amount'), false)
  assert.equal(status.get('group:collect').total, 2)
  assert.equal(status.get('group:clean').total, 1)
})

test('选中运行和运行整个工作流仅标记正在执行的卡片，折叠后跟随分组成员状态', () => {
  const flow = day()
  const running = (nodes) => {
    const states = statusMap(projection(flow, tasks).items, { nodes })
    return [...states].filter(([, state]) => state.status === 'running').map(([key]) => key)
  }
  const selected = { ods_store_orders: { status: 'running' }, dwd_paid_order: { status: 'waiting' } }
  assert.deepEqual(running(selected), ['task:ods_store_orders'])
  const all = {
    ...selected,
    ready: { status: 'success' },
    dim_retail_store: { status: 'running' },
    check_amount: { status: 'waiting' }
  }
  assert.deepEqual(running(all).sort(), ['task:dim_retail_store', 'task:ods_store_orders'])
  toggleGroup(flow, 'collect')
  assert.deepEqual(running(all), ['group:collect'])
  all.ods_store_orders.status = 'success'
  assert.deepEqual(running(all), ['group:collect'])
  all.dim_retail_store.status = 'stopped'
  assert.deepEqual(running(all), [])
})

test('进度只按服务端终态计数，已停止和待核对不计作完成', () => {
  assert.equal(runPercent(null), 0)
  const run = { order: ['a', 'b'], nodes: { a: { status: 'success' }, b: { status: 'running' } } }
  assert.equal(runPercent(run), 50)
  run.nodes.b.status = 'stopped'
  assert.equal(runPercent(run), 50)
  run.nodes.b.status = 'unknown'
  assert.equal(counts(run).unknown, 1)
  assert.equal(runPercent(run), 50)
  run.nodes.b.status = 'failed'
  assert.equal(runPercent(run), 100)
})

test('分组折叠聚合连线并保留原始依赖，选中后定位上下游', () => {
  const flow = day(),
    original = edges(flow)
  toggleGroup(flow, 'collect')
  const graph = projection(flow, tasks)
  const group = graph.items.find((i) => i.groupId === 'collect')
  assert.equal(group.ids.length, 2)
  assert.equal(graph.edges.filter((e) => e.from === group).length, 1)
  const { active, up, down } = highlight(graph, new Set(group.ids))
  assert(active.has('group:collect') && up.has('task:ready') && down.has('task:dwd_paid_order'))
  arrangeGroup(flow, 'collect')
  assert.deepEqual(edges(flow), original)
  assert.equal(projectFlow(flow).items.length, flow.nodes.length)
})

test('只有叶子和根节点能作为分组的连线端点，拒绝重复和循环依赖', () => {
  const f = day()
  toggleGroup(f, 'collect')
  toggleGroup(f, 'clean')
  assert.throws(() => connectionPairs(f, 'group:clean', 'group:collect'), /循环/)
  assert.throws(() => connectionPairs(f, 'group:collect', 'group:clean'), /已连接/)
  const before = edges(f)
  const from = f.groups[0].ids,
    to = f.groups[1].ids
  removeLinks(f, from, to)
  const pairs = connectionPairs(f, 'group:collect', 'group:clean')
  assert.deepEqual(
    pairs,
    from.map((id) => [id, 'dwd_paid_order'])
  )
  f.edges.push(...pairs)
  assert.deepEqual(edges(f), before)
})

test('嵌套分组不能部分相交，解除父分组保留子组，删除任务清理引用', () => {
  const f = day(),
    a = f.groups[0],
    b = f.groups[1]
  assert.throws(() => nest(f, { id: 'bad', ids: [a.ids[0], b.ids[0]] }), /跨越/)
  nest(f, { id: 'parent', ids: [...a.ids, ...b.ids], collapsed: true })
  assert.equal(groupDepth(f, b), 1)
  assert.equal(projectFlow(f).items.length, 2)
  ungroup(f, 'parent')
  assert.equal(groupDepth(f, b), 0)
  removeNodes(f, new Set(b.ids))
  assert(!f.groups.includes(b))
  assert(!f.edges.some((e) => e.includes('check_amount') || e.includes('dwd_paid_order')))
})

test('添加任务避让已有卡片，拖动只影响选中节点，缩放保持指针锚点', () => {
  const f = day()
  const [start] = f.nodes
  appendNodes(f, ['a', 'b', 'a'], start)
  assert.throws(() => appendNodes(f, ['a']), /已在/)
  const [a, b] = f.nodes.slice(-2)
  assert(Math.abs(a.x - start.x) >= 192 || Math.abs(a.y - start.y) >= 96)
  assert.notDeepEqual([a.x, a.y], [b.x, b.y])
  const before = b.x,
    prev = a.x
  moveNodes(f, new Set(['a']), { x: 16.4, y: 12 })
  assert.equal(a.x, prev + 16)
  assert.equal(b.x, before)
  const point = { x: 230, y: 180 },
    camera = { x: 20, y: 10, scale: 0.5 }
  assert.deepEqual(worldPoint(zoomAt(camera, 1.5, point), point), worldPoint(camera, point))
  const wide = { ...camera, aspect: 1.5 }
  assert.deepEqual(worldPoint(zoomAt(wide, 1, point), point), worldPoint(wide, point))
  const draft = preview(f, new Set(['ready']), { x: 45, y: 33 })
  assert.equal(start.x, 80)
  assert.equal(draft.nodes[0].x, 125)
  const paths = (value) => routes(value, projection(value, tasks))
  assert.notEqual(paths(draft)[0].d, paths(f)[0].d)
})

test('纵横布局、折线和曲线不改变依赖，自动排布使用最长路径', () => {
  const f = day()
  const before = edges(f)
  assert.equal(
    levelsOf(
      f.nodes.map((n) => n.taskId),
      f.edges
    ).level.get('check_amount'),
    3
  )
  for (const dir of ['TB', 'LR']) {
    direction(f)
    assert.equal(viewDir(f), dir)
    arrange(f)
    for (const style of ['curve', 'ortho']) {
      f.view.edge = style
      const graph = projection(f, tasks)
      assert.equal(routes(f, graph).length, 5)
      for (const route of routes(f, graph)) {
        assert.match(route.d, /^M/)
        assert.doesNotMatch(route.d, /NaN|undefined|Infinity/)
        const port = portPoint(f, route.from, 'out')
        if (dir === 'TB') assert.equal(port.y, route.from.y + route.from.h)
        else assert.equal(port.x, route.from.x + route.from.w)
      }
      assert.deepEqual(edges(f), before)
    }
  }
})

test('开发快照合并短时间输入，撤销恢复原值，重新编辑清空重做栈', () => {
  const history = { past: [], future: [] }
  const task = doc.tasks[0]
  const change = (code) => [{ list: 'tasks', id: task.id, value: { ...task, code } }]
  let current = remember(history, doc, change('a'), 'code', 1000)
  current = remember(history, current, change('ab'), 'code', 1200)
  assert.equal(history.past.length, 1)
  assert.equal(current.tasks[1], doc.tasks[1])
  const old = replay(history, current, true)
  assert.equal(old.tasks[0], task)
  assert.equal(replay(history, old, false).tasks[0].code, 'ab')
  const next = remember(history, replay(history, current, true), change('x'))
  assert.equal(replay(history, next, false), next)
  for (let i = 0; i < 50; i++) current = remember(history, current, change(String(i)))
  assert.equal(history.past.length, 40)
})

test('离线任务支持周期，实时任务排除，校验 Cron 和时间范围', () => {
  const available = targets(doc)
  assert(!available.some((t) => t.mode === 'streaming'))
  for (const s of project.ops.schedules) {
    assert(available.some((f) => f.id === s.target))
    assert.equal(cron(s), s.cron)
    assert.equal(scheduleError(s), '')
  }
  assert(validCron('*/5 0-7,21 * * 1-5'))
  for (const text of ['', '* * * *', '60 1 1 12 *', '0-3/0 12 * * *', '0 12 * * 7', '0 12 9-2 * *'])
    assert(!validCron(text))
  assert.match(scheduleError({ ...project.ops.schedules[0], start: '2026-01-02', end: '2026-01-01' }), /失效时间/)
})

test('运行人按触发方式和实例快照显示，旧记录不借用查看者或负责人', () => {
  const run = { order: [], nodes: {}, trigger: 'manual', schedule: 'sch_day', initiator: { id: 'lin', name: '林晓' } }
  const manual = instanceRecord(run)
  assert.equal(runBy(manual), '林晓')
  assert.equal(runBy(manual, true), '林晓（lin）')
  assert.equal(runBy(instanceRecord({ ...run, trigger: 'schedule' })), '系统')
  assert.equal(runBy({ trigger: 'schedule' }), '系统')
  assert.equal(runBy(instanceRecord({ ...run, initiator: { id: 'wang' } })), 'wang')
  assert.equal(runBy(instanceRecord({ ...run, initiator: undefined })), '未记录')
  assert.equal(runBy({ owner: '林晓' }), '未记录')
})

test('局部实例保留实际节点次序和服务端日志，运维明细映射状态', () => {
  const log = [{ time: '13:15:00', text: '运行失败' }]
  const row = instanceRecord({
    id: 'run',
    partial: true,
    status: 'failed',
    order: ['b', 'a'],
    log,
    nodes: { a: { status: 'skipped' }, b: { status: 'failed', error: '上游未就绪' } }
  })
  assert.equal(row.partial, true)
  assert.equal(row.counts.total, 2)
  assert.deepEqual(
    row.details.map((n) => n.status),
    ['失败', '跳过']
  )
  assert.equal(row.details[0].error, '上游未就绪')
  assert.deepEqual(row.log, log)
})

test('代码模板统一填写文件名、作者和创建日，脚本更名与格式化保留手填项', () => {
  const created = new Date(2026, 11, 28, 23, 58)
  const blank = createSQLFile('嘿嘿', '林晓', created, '')
  const cases = [
    ...SQL_ENGINES.map(({ id }) => ({ type: 'sql', engine: id })),
    { type: 'python' },
    { type: 'shell' }
  ]
  for (const task of cases) {
    const prefix = task.type === 'shell' ? '#!/usr/bin/env bash\n' : ''
    const code = taskTemplate({ ...task, name: '嘿嘿' }, '林晓', created)
    assert.equal(sqlHeader(code), prefix + blank)
    assert.equal(code.match(/# 文件   : /g).length, 1)
    assert.ok(sqlBody(code).trim())
    const edited = code.replace('# 用途   : ', '# 用途   : 核对订单')
    const renamed = renameSQLFile(edited, '订单核对')
    assert.equal(renamed, edited.replace('嘿嘿', '订单核对'))
    assert.equal(withSQLBody(sqlHeader(renamed), 'new body'), sqlHeader(renamed) + 'new body')
    assert.equal(sqlBody(sqlHeader(edited)).trim(), '')
  }
  for (const type of ['spark_jar', 'flink_jar']) assert.equal(taskTemplate({ type }, '林晓', created), '')
  const legacy = '#!/bin/sh\n# 日报\necho 1'
  assert.equal(renameSQLFile(legacy, '历史'), legacy)
  assert.equal(sqlBody(legacy), legacy)
})

test('画布保留独立分支，显示服务端失败、跳过和待核对节点', () => {
  const f = day()
  const order = f.nodes.map((n) => n.taskId)
  const nodes = Object.fromEntries(order.map((id) => [id, { status: 'success' }]))
  nodes.dim_retail_store.status = 'failed'
  nodes.dwd_paid_order.status = nodes.check_amount.status = 'skipped'
  const run = { nodes, order }
  const stat = counts(run)
  assert.equal(stat.failed, 1)
  assert.equal(stat.skipped, 2)
  assert.equal(stat.success, 2)
  const items = projection(f, tasks).items
  assert.equal(statusMap(items, run).get('task:dim_retail_store').status, 'failed')
  nodes.dim_retail_store.status = 'unknown'
  assert.equal(statusMap(items, run).get('task:dim_retail_store').status, 'unknown')
})

test('参数名校验与日期表达式跨年解析', () => {
  const p = [{ type: 'expression', name: 'bizdate', value: '$[yyyyMMdd-1]' }]
  assert.equal(envOf(p), 'bizdate=$[yyyyMMdd-1]')
  assert.equal(resolveParameter(p[0], new Date(2026, 0, 1)), '20251231')
  assert.match(paramError([...p, ...p]), /重复/)
  assert.match(
    invalidParameters({ flows: [], tasks: [{ name: '任务', parameters: [{ name: '2a' }] }] }).message,
    /任务/
  )
  assert.equal(invalidParameters(doc), undefined)
})

test('日期和时间支持固定格式、跨年偏移和月末取值，相对值不写回草稿', () => {
  const now = new Date(2028, 0, 31, 23, 49, 58)
  const p = { name: 'date', type: 'date', relative: true, value: 'T+1', unit: 'month', format: 'yyyyMMdd' }
  assert.equal(resolveParameter(p, now), '20280229')
  assert.equal(resolveParameter({ ...p, value: 'T-1', format: 'yyyy/MM/dd' }, now), '2027/12/31')
  assert.equal(resolveParameter({ ...p, value: 'T', format: 'yyyyMM' }, now), '202801')
  const point = { ...p, type: 'datetime-local', unit: 'minute', value: 'T+11', format: 'yyyy-MM-dd HH:mm:ss' }
  assert.equal(resolveParameter(point, now), '2028-02-01 00:00:58')
  assert.equal(
    resolveParameter({ ...p, type: 'time', unit: 'second', value: 'T+3', format: 'HHmmss' }, now),
    '235001'
  )
  assert.equal(resolveParameter({ type: 'date', format: 'yyyyMMdd', value: '2026-12-28' }, now), '20261228')
  assert.equal(resolveParameter({ type: 'datetime-local', value: '2026-12-28T13:25' }, now), '2026-12-28T13:25')
  assert.equal(resolveParameter({ type: 'expression', value: 'T-1' }, now), '2028-01-30')
  assert.equal(p.value, 'T+1')
  assert.equal(paramError([p]), '')
  assert.match(paramError([{ ...p, value: 'T+N' }]), /偏移/)
  assert.match(paramError([{ name: 'd', type: 'expression', value: 'T-1.5' }]), /偏移/)
  assert.match(paramError([{ ...p, format: 'HH:mm' }]), /格式/)
  assert.match(paramError([{ ...p, unit: 'minute' }]), /单位/)
  assert.match(paramError([{ ...p, value: 'T+99999999999' }]), /有效/)
})

test('包含实时节点的工作流不会出现在离线调度候选中', () => {
  const f = day()
  f.nodes.push({ taskId: 'dws_pos_realtime' })
  assert(!targets({ ...doc, flows: [f] }).some((t) => t.id === f.id))
})

test('模板区分流批模式，JAR 地址和入口类分别校验', () => {
  const t = normalizeTask({ name: '实时', type: 'sql', engine: 'flink' })
  assert.equal(t.mode, 'streaming')
  assert.match(taskTemplate(t, '林晓'), /STREAMING/)
  assert.equal(normalizeTask({ type: 'python', mode: 'streaming' }).mode, 'batch')
  assert.match(validateJar({ uri: 'a.txt' }), /jar/)
  assert.match(validateJar({ uri: 'a.jar', mainClass: '3main' }), /入口类/)
  assert.equal(validateJar({ uri: 'a.jar', mainClass: 'app.Main' }), null)
})

test('字段血缘、质检和动态依赖来自同一张表，不合成业务行', () => {
  const t = tasks.get('dwd_paid_order')
  const { table, rules } = lookup(metadata, t)
  assert.deepEqual(table.columns[2].refs, [['ods_store_orders', 'pay_amt']])
  assert.deepEqual(table.columns[2].downs, [['dws_store_daily', 'revenue']])
  assert.equal(rules[0].node_id, 'check_amount')
  const f = day()
  assert.equal(dependencies([f], t.id)[0].upstream.length, 2)
  f.edges = f.edges.filter((e) => e[1] !== t.id)
  assert.equal(dependencies([f], t.id)[0].upstream.length, 0)
  assert.equal(table.columns.length, 4)
  assert.equal(table.rows, undefined)
})

test('顶部模块菜单和导航抽屉始终以 PDS 结尾', () => {
  const modules = menus.PDA.filter((m) => m.badge && !m.icon)
  assert.equal(modules.at(-1).badge, 'PDS')
  assert.equal(modules.filter((m) => m.page).at(-1).badge, 'PDS')
})

test('PDG 直达数据开发，查询保留独立地址，旧项目入口重定向', () => {
  assert.equal(menus.PDA.find((m) => m.badge === 'PDG').page, 'development')
  assert.deepEqual(
    menus.PDG.map((m) => m.label),
    ['数据开发', '数据基线', '数据运维']
  )
  assert.equal(aliases.projects, 'development')
  assert.ok(pages.some((r) => r.page === 'projectQuery'))
  assert.ok(!pages.some((r) => r.page === 'projects'))
})

test('基线按本地日期计算，临近、超时和失败各自确认，局部成功不能解除告警', () => {
  const at = (day, h, m) => new Date(2026, 11, day, h, m).getTime()
  const b = {
    id: 'b',
    name: '日报',
    target: 'flow',
    time: '08:00',
    enabled: true,
    events: ['warning', 'late', 'failed'],
    lead: 15
  }
  const record = { id: 'i', target: 'flow', finished: at(28, 7, 55), status: '成功' }
  const now = at(28, 7, 55)
  assert.equal(evaluateBaseline(b, [], at(28, 7, 44)).alert, '')
  const warn = evaluateBaseline(b, [{ ...record, partial: true }], now)
  assert.equal(warn.alert, '临近保障时间')
  b.ack = warn.key
  assert.ok(evaluateBaseline(b, [], now).acknowledged)
  const late = evaluateBaseline(b, [], at(28, 8, 0))
  assert.equal(late.alert, '超时未就绪')
  assert.equal(late.acknowledged, false)
  assert.equal(evaluateBaseline(b, [record], now).status, '已就绪')
  assert.equal(evaluateBaseline(b, [record], at(29, 7, 55)).acknowledged, false)
  assert.equal(evaluateBaseline(b, [{ ...record, finished: at(28, 8, 2) }], at(28, 8, 3)).status, '延迟就绪')
  const failed = { ...record, status: '失败' }
  const alarm = evaluateBaseline(b, [failed], now)
  assert.match(alarm.alert, /运行失败/)
  assert.ok(!evaluateBaseline({ ...b, ack: alarm.key }, [{ ...failed, id: 'retry' }], now).acknowledged)
  assert.ok(!evaluateBaseline({ ...b, enabled: false }, [failed], now).alert)
  assert.ok(!evaluateBaseline({ ...b, events: [] }, [failed], now).alert)
  assert.equal(evaluateBaseline({ enabled: true, time: '09:00' }, [], now).status, '待配置')
})

test('基线名称、时间、保障对象和预警分钟数校验', () => {
  const b = { name: '交易明细', target: 'task', time: '23:59', events: ['warning'], lead: 1 }
  assert.equal(checkBaseline(b, []), '')
  assert.match(checkBaseline(b, [{ ...b, id: 'existing' }]), /重复/)
  for (const change of [
    { name: '   ' },
    { target: '' },
    { time: '25:00' },
    { lead: 0 },
    { lead: 1.5 },
    { lead: 1441 }
  ])
    assert.ok(checkBaseline({ ...b, ...change }, []))
})

test('拆分多行选区保留首尾边界与空行，不误选行尾的下一行', () => {
  const doc = '前缀foo\n\nbar\nbaz'
  const select = (from, to) => {
    const state = EditorState.create({
      doc,
      selection: EditorSelection.single(from, to),
      extensions: EditorState.allowMultipleSelections.of(true)
    })
    let result
    splitLines({
      state,
      dispatch: (spec) => {
        result = state.update(spec).state
      }
    })
    return result.selection.ranges.map((r) => result.sliceDoc(r.from, r.to))
  }
  assert.deepEqual(select(2, 11), ['foo', '', 'bar'])
  assert.deepEqual(select(9, 2), ['foo', '', 'ba'])
  assert.deepEqual(select(0, 0), [''])
})

test('跨区浏览统一按服务时区判断日界，旧批次和草稿不能代替当前实例', () => {
  const b = { name: '门店', target: 'day', enabled: true, time: '08:00', lead: 15, events: ['warning', 'late'] }
  const now = Date.parse('2026-12-29T00:10:00Z')
  const stamp = Date.parse('2026-12-28T23:58:00Z')
  const rec = { target: 'day', finished: stamp, status: '成功' }
  assert.equal(evaluateBaseline(b, [rec], now, 'Asia/Shanghai').status, '已就绪')
  assert.equal(evaluateBaseline(b, [rec], now, 'UTC').status, '等待就绪')
  const alert = evaluateBaseline(b, [{ ...rec, draft: true }], now, 'Asia/Shanghai')
  assert.equal(alert.status, '已超时')
  assert.notEqual(alert.key, evaluateBaseline(b, [], now, 'Asia/Shanghai', 'dlc').key)
})

test('PDG 当天的基线在运维列表裁剪后仍有结果，新完整实例按结束时间覆盖', () => {
  const rule = { time: '08:00', target: 'day', enabled: true, events: ['failed', 'late'] }
  const now = Date.UTC(2026, 11, 28, 2)
  const archived = { id: 'old', target: 'day', end: now - 3 * 3600000, status: 'success' }
  const failed = { id: 'recent', target: 'day', end: now - 60000, status: 'failed', mode: 'preview' }
  const status = (runs) =>
    evaluateBaseline(rule, baselineRecords(runs, [archived], 'preview'), now, 'Asia/Shanghai').status
  assert.equal(
    status([
      { ...failed, draft: true },
      { ...failed, partial: true },
      { ...failed, mode: 'dlc' },
      { ...failed, status: 'skipped' }
    ]),
    '已就绪'
  )
  assert.equal(status([failed]), '运行失败')
})

test('运维按实际前驱画图，不补选区外节点。子工作流保留运行时名称', () => {
  const snapshot = {
    id: 'before', order: ['a','b','c'], status: 'success',
    flowNames: { one: '运行时 ODS' }, subflows: { one: ['a','b'] },
    nodes: {
      a: { id:'a', name:'同名', parents:['missing'], status:'success', log:[{text:'甲'}] },
      b: { id:'b', name:'同名', parents:[], status:'success', log:[{text:'乙'}] },
      c: { id:'c', name:'终点', parents:['a','b'], status:'success' }
    }
  }
  const before = JSON.stringify(snapshot)
  const graph = instanceGraph(snapshot)
  assert.equal(graph.items.length,3)
  assert.equal(graph.paths.length,2)
  assert.equal(flowOwners(snapshot).get('a'),'运行时 ODS')
  assert(graph.paths.every((p) => p.from.x < p.to.x && p.to.task.id === 'c' && !p.d.includes('NaN')))
  const row = instanceRecord(snapshot)
  assert.deepEqual(taskLines(row,row.details[1]),[{text:'乙'}])
  assert.equal(JSON.stringify(snapshot),before)
})

test('旧实例的重名与嵌套前缀不串日志，无法归属时保留总日志', () => {
  const details = ['任务', '任务 · 同步', '订单', '订单', '汇总'].map((name)=>({name}))
  const log = [{text:'任务 · 同步 · 成功'},{text:'订单 · 开始'},{text:'汇总 · 成功'}]
  const row = {details, log}
  for (const d of details.slice(0,4)) assert.deepEqual(taskLines(row,d),[])
  assert.deepEqual(taskLines(row,details[4]),[log[2]])
  assert.deepEqual(taskLines(row),log)
  assert.deepEqual(taskLines({...row,snapshot:{kind:'workflow'}},details[4]),[])
})

test('排队与运行状态分开，重跑只接受同模式完整失败和停止的实例', () => {
  assert.deepEqual(['manual', 'schedule', 'rerun', 'backfill'].map(triggerLabel), ['手动', '定时', '重跑', '补数'])
  const snapshot = { id: 'old', status: 'failed', mode: 'dlc', end: 1 }
  assert.equal(runLabel({ status: 'running', queued: true }), '排队中')
  assert.equal(runLabel({ status: 'running' }), '运行中')
  assert.equal(runLabel({ ...snapshot, queued: true }), '失败')
  assert.ok(canRerun(snapshot, 'dlc', []))
  assert.ok(canRerun({ ...snapshot, status: 'stopped' }, 'dlc', []))
  for (const change of [
    { status: 'unknown' }, { status: 'success' }, { status: 'skipped' }, { status: 'running' },
    { end: 0 }, { partial: true }, { draft: true }, { mode: 'preview' }
  ]) assert.equal(canRerun({ ...snapshot, ...change }, 'dlc', []), false)
  assert.equal(canRerun(snapshot, 'dlc', [{ snapshot: { rerunOf: 'old' } }]), false)
})

test('子任务基线关联实际触发实例，补数和历史重跑不能解除当天阻塞', () => {
  const now = Date.parse('2026-12-29T12:00:00+08:00')
  const base = { enabled: true, target: 'child', time: '13:00', events: ['failed'] }
  const child = { id: 'flow-1', target: 'child', status: 'blocked', end: now - 1200 }
  const fill = { ...child, id: 'fill', mode: 'dlc', historical: true, status: 'success', end: now }
  const rows = baselineRecords([fill, { ...fill, id: 'retry', trigger: 'rerun' }], [child], 'dlc')
  const blocked = evaluateBaseline(base, rows, now, 'Asia/Shanghai', 'dlc')
  assert.equal(blocked.runId, 'flow-1')
  assert.equal(blocked.alert, '上游阻塞')
  assert.ok(evaluateBaseline({ ...base, ack: blocked.key }, rows, now, 'Asia/Shanghai', 'dlc').acknowledged)
  const recovered = baselineRecords([{ ...fill, id: 'flow-2', historical: false }], [child], 'dlc')
  assert.equal(evaluateBaseline(base, recovered, now, 'Asia/Shanghai', 'dlc').status, '已就绪')
  assert.equal(evaluateBaseline(base, rows, now + 86400000, 'Asia/Shanghai', 'dlc').runId, undefined)
})
