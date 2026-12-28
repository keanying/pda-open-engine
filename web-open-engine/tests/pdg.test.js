/**
 * [INPUT]: 内嵌零售项目和 PDG 的纯函数。
 * [OUTPUT]: 验证五层目录、任务类型、时间参数、运行日志、调度与基线。覆盖文件头、多选、查询及草稿历史。
 * [POS]: 在 Node 中运行。测试只改内存副本，不依赖本机导入的数据。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { test } from 'node:test'
import { EditorState, EditorSelection } from '@codemirror/state'
import { splitLines } from '../src/components/business/editorSelection.js'
import { evaluateBaseline, checkBaseline } from '../src/pages/pdg/studio/baseline.js'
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
} from '../src/pages/pdg/studio/graph.js'
import { portPoint, levelBadges, viewDir } from '../src/pages/pdg/studio/links.js'
import {
  appendNodes,
  catalogRows,
  folderTargets,
  folderOptions,
  direction,
  nest,
  removeLinks,
  toggleGroup,
  ungroup,
  arrange,
  arrangeGroup
} from '../src/pages/pdg/studio/design.js'
import {
  projection,
  routes,
  highlight,
  statusMap,
  moveNodes,
  preview,
  neighbors
} from '../src/pages/pdg/studio/viewGraph.js'
import { lookup, dependencies } from '../src/pages/pdg/studio/lineage.js'
import { remember, replay } from '../src/pages/pdg/studio/history.js'
import { cron, validCron, targets, scheduleError } from '../src/pages/pdg/studio/schedule.js'
import { plan, advance, counts, runPercent } from '../src/pages/pdg/studio/plan.js'
import {
  normalizeTask,
  validateJar,
  taskTemplate,
  SQL_ENGINES,
  taskIcon,
  taskLabel
} from '../src/pages/pdg/studio/tasks.js'
import { paramError, invalidParameters, envOf } from '../src/pages/pdg/studio/parameters.js'
import { resolveParameter } from '../src/pages/pdg/studio/timeParams.js'
import { injectParams, sampleModel } from '../src/pages/pdg/studio/queryData.js'

const { project, metadata } = JSON.parse(
  readFileSync(new URL('../../pdg-open-engine/sample/demo.json', import.meta.url), 'utf8')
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

test('空闲进度归零，单任务在执行期间推进，停止和失败均记录日志', () => {
  assert.equal(runPercent(null, 0), 0)
  const make = (code) => ({
    ...plan({ nodes: [{ taskId: 't' }], edges: [] }, [{ id: 't', name: '检查', type: 'sql', code }]),
    duration: 100
  })
  const r = make('SELECT 1')
  advance(r, 1000)
  assert.equal(runPercent(r, 1040), 40)
  advance(r, 1050, true)
  assert.equal(runPercent(r, 1100), 50)
  assert.equal(r.status, 'stopped')
  assert(r.log.some((l) => l.level === 'WARN' && l.text.includes('停止')))
  const bad = make('')
  advance(bad, 10)
  advance(bad, 110)
  assert.equal(bad.status, 'failed')
  assert(bad.log.some((l) => l.level === 'ERROR' && l.text.includes('代码为空')))
  assert.equal(runPercent(bad, 110), 100)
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
  assert.deepEqual(neighbors(flow.edges, new Set(group.ids)), { up: 1, down: 1 })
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

test('纵横布局、折线和曲线不改变依赖，层级按最长路径计算', () => {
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
      assert(levelBadges(f, graph.items).length > 0)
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

test('模拟运行限制八个节点并发，支持中止和局部运行', () => {
  const files = Array.from({ length: 12 }, (_, i) => ({ id: 'n' + i, type: 'sql', code: 'SELECT 1' }))
  const f = { nodes: files.map((t) => ({ taskId: t.id })), edges: [] }
  const run = { ...plan(f, files), duration: 100 }
  assert.equal(advance(run, 1000).running, 8)
  assert.equal(advance(run, 1100).success, 8)
  assert.equal(advance(run, 1150, true).stopped, 4)
  assert.equal(run.status, 'stopped')
  const partial = { ...plan(day(), doc.tasks, new Set(['dwd_paid_order', 'check_amount'])), duration: 10 }
  assert.equal(advance(partial, 100).running, 1)
  advance(partial, 110)
  advance(partial, 120)
  assert.equal(partial.status, 'success')
  assert.equal(counts(partial).total, 2)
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
    const file = { ...task, id: 'a', code: sqlHeader(edited) }
    const { nodes } = plan({ nodes: [{ taskId: 'a' }], edges: [] }, [file])
    assert.equal(nodes.a.error, '任务代码为空')
  }
  for (const type of ['spark_jar', 'flink_jar']) assert.equal(taskTemplate({ type }, '林晓', created), '')
  const legacy = '#!/bin/sh\n# 日报\necho 1'
  assert.equal(renameSQLFile(legacy, '历史'), legacy)
  assert.equal(sqlBody(legacy), legacy)
})

test('仅有 SQL 文件头的任务运行失败，跳过下游，保留独立分支', () => {
  const f = day()
  const blank = createSQLFile('空白', '张三', new Date(), '')
  const bad = doc.tasks.map((t) => (t.id === 'dim_retail_store' ? { ...t, code: blank } : t))
  const run = { ...plan(f, bad), duration: 1 }
  advance(run, 0)
  advance(run, 1)
  const stat = advance(run, 2)
  assert.equal(run.status, 'failed')
  assert.equal(stat.failed, 1)
  assert.equal(stat.skipped, 2)
  assert.equal(stat.success, 2)
  const result = statusMap(projection(f, tasks).items, run)
  assert.equal(result.get('task:dim_retail_store').status, 'failed')
  f.edges.push(['check_amount', 'ready'])
  assert.throws(() => plan(f, bad), /循环/)
})

test('参数名校验、日期表达式跨年替换，未知变量保持原文', () => {
  const p = [{ type: 'expression', name: 'bizdate', value: '$[yyyyMMdd-1]' }]
  assert.equal(envOf(p), 'bizdate=$[yyyyMMdd-1]')
  assert.equal(injectParams('${bizdate} / ${unknown}', p, new Date(2026, 0, 1)), '20251231 / ${unknown}')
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
  assert.equal(injectParams('${date}', [point], now), '2028-02-01 00:00:58')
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

test('模拟运行使用同一基准时刻，日志只列出解析的相对时间', () => {
  const now = new Date(2028, 0, 1, 23, 59, 59)
  const p = { name: 'day', type: 'date', relative: true, value: 'T-1', unit: 'day', format: 'yyyyMMdd' }
  const rows = [p, { name: 'secret', type: 'string', value: '仅输入' }]
  const f = { nodes: [{ taskId: 't' }], edges: [], parameters: rows }
  const t = { id: 't', name: '订单', code: 'SELECT 1', type: 'sql', parameters: rows }
  const run = { ...plan(f, [t], undefined, now), duration: 5 }
  advance(run, now.getTime() + 2400)
  assert.equal(run.log.filter((l) => l.text.includes('day=20271231')).length, 2)
  assert(!run.log.some((l) => l.text.includes('仅输入')))
  assert.throws(() => plan({ ...f, parameters: [{ ...p, value: 'T+N' }] }, [t]), /偏移/)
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

test('字段血缘、质检和动态依赖来自同一张表，预览数据独立生成', () => {
  const t = tasks.get('dwd_paid_order')
  const { table, rules } = lookup(metadata, t)
  assert.deepEqual(table.columns[2].refs, [['ods_store_orders', 'pay_amt']])
  assert.deepEqual(table.columns[2].downs, [['dws_store_daily', 'revenue']])
  assert.equal(rules[0].node_id, 'check_amount')
  const f = day()
  assert.equal(dependencies([f], t.id)[0].upstream.length, 2)
  f.edges = f.edges.filter((e) => e[1] !== t.id)
  assert.equal(dependencies([f], t.id)[0].upstream.length, 0)
  const sample = sampleModel(table)
  assert.equal(sample.fields.length, 4)
  assert.equal(sample.rows.length, 12)
  assert(sample.generated)
  assert.equal(sampleModel({ columns: [{ name: 'email', type: 'string' }] }).rows[0].email, '******')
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
