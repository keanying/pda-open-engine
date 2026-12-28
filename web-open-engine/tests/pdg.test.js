/**
 * [INPUT]: 内嵌零售项目和 PDG 的纯函数。
 * [OUTPUT]: 验证目录、工作流、运行、调度、参数、项目查询和草稿历史。
 * [POS]: 在 Node 中运行。测试只改内存副本，不依赖本机导入的数据。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { createSQLFile } from '../src/store/sqlFile.js'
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
import { plan, advance, counts } from '../src/pages/pdg/studio/plan.js'
import { normalizeTask, validateJar, taskTemplate } from '../src/pages/pdg/studio/tasks.js'
import { paramError, invalidParameters, envOf } from '../src/pages/pdg/studio/parameters.js'
import { injectParams, sampleModel } from '../src/pages/pdg/studio/queryData.js'

const { project, metadata } = JSON.parse(
  readFileSync(new URL('../../pdg-open-engine/sample/demo.json', import.meta.url), 'utf8')
)
const doc = project.workspace
const tasks = new Map(doc.tasks.map((t) => [t.id, t]))
const day = () => structuredClone(doc.flows[0])
const edges = (f) => f.edges.map((e) => e.join('>')).sort()

test('目录搜索打开匹配任务的父级，按目录搜索包含其子任务', () => {
  assert.equal(catalogRows(doc, new Set()).length, 1)
  assert.deepEqual(
    catalogRows(doc, new Set(), 'DWD_PAID_ORDER').map((r) => r.item.id),
    ['root', 'DWD', 'dwd_paid_order']
  )
  assert.equal(catalogRows(doc, new Set(), '报表交付').length, 0)
  assert.equal(catalogRows(doc, new Set(), '实时作业').filter((r) => r.type === 'tasks').length, 2)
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
  assert.equal(projectFlow(f).items.length, 4)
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
    ).level.get('ads_store_report'),
    5
  )
  for (const dir of ['TB', 'LR']) {
    direction(f)
    assert.equal(viewDir(f), dir)
    arrange(f)
    for (const style of ['curve', 'ortho']) {
      f.view.edge = style
      const graph = projection(f, tasks)
      assert.equal(routes(f, graph).length, 7)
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
  assert.equal(stat.skipped, 4)
  assert.equal(stat.success, 2)
  const result = statusMap(projection(f, tasks).items, run)
  assert.equal(result.get('task:dim_retail_store').status, 'failed')
  f.edges.push(['ads_store_report', 'ready'])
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

test('模板区分流批模式，JAR 地址和入口类分别校验', () => {
  const t = normalizeTask({ name: '实时', type: 'sql', engine: 'flink' })
  assert.equal(t.mode, 'streaming')
  assert.match(taskTemplate(t), /STREAMING/)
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
