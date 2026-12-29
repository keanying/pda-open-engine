/**
 * [INPUT]: 共享门店日报样例、工作流自检、草稿历史、任务模板、调度与运行快照。
 * [OUTPUT]: 验证定位、修复、撤销、子工作流成员变动和全部跳过、跨层与局部自检和空节点对画布与统计的影响。
 * [POS]: PDG 纯函数回归。实例实际运行和上下游关系由 Go 测试覆盖。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { inspectWorkspace } from '../src/modules/pdg/workflow/inspection.js'
import { projection, statusMap } from '../src/modules/pdg/workflow/viewGraph.js'
import { checkReferences } from '../src/modules/pdg/workflow/references.js'
import { remember, replay } from '../src/modules/pdg/workspace/history.js'
import { taskTemplate, emptyTask, normalizeTask } from '../src/modules/pdg/tasks/tasks.js'
import { streaming } from '../src/modules/pdg/operations/schedule.js'
import { counts, runPercent, baselineRecords } from '../src/modules/pdg/operations/plan.js'

const sample = JSON.parse(readFileSync(new URL('../../shared/samples/pdg.json', import.meta.url), 'utf8'))
const workspace = () => structuredClone(sample.project.workspace)
const index = (items) => new Map(items.map((t) => [t.id, t]))
const flow = (id) => ({ id, name: id, nodes: [], edges: [], groups: [] })

test('门店日报自检定位重复引用，保留原坐标和依赖，确认前不写，确认后可整批撤销', () => {
  const doc = workspace()
  const day = doc.flows[0]
  const original = structuredClone(day)
  assert.equal(day.name, '门店日报')
  assert.deepEqual(inspectWorkspace(doc, day.id).issues, [])
  day.nodes.push({ ...day.nodes[1], x: 999 })
  day.edges.push([...day.edges[0]])
  day.groups[0].ids.push(day.groups[0].ids[0])
  const corrupt = structuredClone(doc)
  const { items } = projection(day, index(doc.tasks))
  assert.equal(items.filter((item) => item.ids.includes(day.nodes[1].taskId)).length, 1)
  const { issues } = inspectWorkspace(doc, day.id)
  assert.equal(issues.length, 1)
  const { notes, fixed } = issues[0]
  assert.match(notes.join(' '), /第 6 个节点重复引用「订单采集」，保留第 2 个节点/)
  assert.match(notes.join(' '), /移除重复连线/)
  assert.match(notes.join(' '), /清理分组/)
  assert.deepEqual(doc, corrupt)
  assert.deepEqual(fixed, original)
  const history = { past: [], future: [] }
  const next = remember(history, doc, [{ list: 'flows', id: day.id, value: fixed }])
  assert.equal(inspectWorkspace(next).issues.length, 0)
  const undo = replay(history, next, true)
  assert.deepEqual(undo, corrupt)
  assert.deepEqual(replay(history, undo, false), next)
})

test('失效任务和子工作流提示具体标识，移除失效连线和空分组，其他节点保持不变', () => {
  const doc = workspace()
  const day = doc.flows[0]
  const original = structuredClone(day)
  day.nodes.push({ taskId: 'gone' }, { flowId: 'missing' }, {})
  day.edges.push(['gone', 'missing'], ['ready', 'gone'])
  day.groups.push({ id: 'broken', name: '无效分组', ids: ['gone', 'missing'] })
  day.groups[0].parent = 'broken'
  const graph = projection(day, index(doc.tasks))
  assert.equal(graph.items.filter((i) => i.missing).length, 2)
  const [{ notes, fixed }] = inspectWorkspace(doc, day.id).issues
  assert.match(notes.join(' '), /任务「gone」不存在/)
  assert.match(notes.join(' '), /工作流「missing」不存在/)
  assert.match(notes.join(' '), /缺少标识/)
  assert.equal(notes.filter((v) => v.includes('移除失效连线')).length, 2)
  assert.deepEqual(fixed, original)
})

test('运行仅检查当前目标和依赖，全局检查仍能发现其他草稿中的坏引用', () => {
  const doc = workspace()
  const bad = flow('bad')
  bad.nodes.push({ taskId: 'missing' })
  const root = flow('root')
  doc.flows.push(bad, root)
  assert.equal(inspectWorkspace(doc, doc.flows[0].id).issues.length, 0)
  assert.equal(inspectWorkspace(doc, doc.tasks[0].id).issues.length, 0)
  assert.equal(inspectWorkspace(doc).issues[0].flow.id, bad.id)
  root.dependsOn = [bad.id]
  assert.equal(inspectWorkspace(doc, root.id).issues[0].flow.id, bad.id)
  root.dependsOn = []
  root.nodes = [{ flowId: bad.id }]
  assert.equal(inspectWorkspace(doc, root.id).issues[0].flow.id, bad.id)
})

test('根据目录纠正旧任务引用，保留位置和连线。歧义节点不猜测，循环引用不放行', () => {
  const doc = workspace()
  const root = flow('all')
  const sub = flow('dwd')
  doc.flows.push(root, sub)
  root.nodes = [{ taskId: 'dwd', x: 20, y: 30 }, { flowId: 'ready' }]
  root.edges = [['dwd', 'ready']]
  const [{ fixed }] = inspectWorkspace(doc).issues
  assert.deepEqual(fixed.nodes, [{ flowId: 'dwd', x: 20, y: 30 }, { taskId: 'ready' }])
  assert.deepEqual(fixed.edges, root.edges)
  sub.nodes.push({ flowId: root.id })
  assert.throws(() => checkReferences(doc, fixed), /循环/)
  root.nodes[0].flowId = root.id
  assert.equal(inspectWorkspace(doc).issues[0].fixed, undefined)
})

test('同一次运行跨层重复任务时指出两张画布，独立工作流可复用。环和缺失上游仅提示', () => {
  const tasks = [{ id: 'orders', name: '订单采集', type: 'sql', code: 'SELECT 1' }]
  const root = flow('总调度')
  const a = flow('门店日报')
  const b = flow('ODS')
  a.nodes.push({ taskId: 'orders' })
  b.nodes.push({ taskId: 'orders' })
  const doc = { tasks, flows: [root, a, b] }
  assert.equal(inspectWorkspace(doc).issues.length, 0)
  root.nodes = [{ flowId: a.id }, { flowId: b.id }]
  const result = inspectWorkspace(doc)
  assert.equal(result.issues.length, 1)
  assert.equal(result.issues[0].fixed, undefined)
  for (const name of ['门店日报', 'ODS', '订单采集']) assert(result.issues[0].notes[0].includes(name))
  assert.equal(inspectWorkspace(doc, a.id).issues.length, 0)
  root.nodes.pop()
  a.dependsOn = [root.id]
  assert.match(inspectWorkspace(doc).issues[0].notes[0], /循环/)
  a.dependsOn = ['gone']
  assert.match(inspectWorkspace(doc, a.id).issues[0].notes[0], /gone/)
})

test('仅有文件头、注释、未配置的 JAR 或空工作流会跳过，保留真正的错误和非空脚本', () => {
  for (const type of ['python', 'shell', 'sql', 'spark_jar', 'flink_jar']) {
    const task = normalizeTask({ id: type, name: '未编写', type })
    task.code = taskTemplate(task, '林晓')
    assert(emptyTask(task), type)
  }
  const sql = normalizeTask({ id: 'flink', name: '空实时', type: 'sql', engine: 'flink' })
  sql.code = taskTemplate(sql, '林晓')
  assert(emptyTask(sql))
  for (const code of ["SELECT '--'", '/* incomplete', '/*! select 1 */', "SELECT '", '#{param}', '# 备注\nSELECT 1'])
    assert(!emptyTask({ type: 'sql', code }), code)
  assert(emptyTask({ type: 'sql', code: ' # 文件头\r\n -- 行注释\n/* 块注释 */ ' }))
  assert(emptyTask({ type: 'sql', code: '-- 说明\n; /* 备注 */ ;' }))
  assert(!emptyTask({ type: 'sql', code: '; SELECT 1' }))
  assert(!emptyTask({ type: 'shell', code: '#!/bin/bash\necho hi' }))
  assert(!emptyTask({ type: 'spark_jar', jar: { mainClass: 'a.B' } }))
  const root = flow('main')
  root.nodes.push({ flowId: 'empty' }, { taskId: sql.id })
  const doc = { tasks: [sql], flows: [root, flow('empty')] }
  assert.deepEqual(inspectWorkspace(doc, root.id).empty.map((item) => item.id), ['empty', sql.id])
  assert(!streaming(root, doc.tasks, doc.flows))
  sql.code += '\nSELECT 1'
  assert(streaming(root, doc.tasks, doc.flows))
})

test('画布区分空节点、正常任务、未选节点。全空实例不计成功和基线', () => {
  const run = {
    order: ['ready'], nodes: { ready: { status: 'success' } }, ignored: { blank: '空工作流' },
    subflows: { child: ['blank'], main: ['ready', 'child'] }
  }
  const items = ['ready', 'blank', 'child', 'main', 'outside'].map((id) => ({ key: id, ids: [id] }))
  const states = statusMap(items, run)
  assert.equal(states.get('child').empty, true)
  const changed = { key: 'child', ids: ['child'], flow: { nodes: [{ taskId: 'new' }] } }
  assert.equal(statusMap([changed], run).has('child'), false)
  const template = { ...run, subflows: { child: ['new'] }, ignored: { new: '没有 SQL 正文' } }
  const skipped = statusMap([changed], template).get('child')
  assert.equal(skipped.status, 'skipped')
  assert.equal(skipped.empty, false)
  assert.equal(skipped.total, 0)
  assert.equal(skipped.ignored, 1)
  assert.equal(skipped.error, '没有 SQL 正文')
  changed.flow.nodes.push({ taskId: 'another' })
  assert.equal(statusMap([changed], template).has('child'), false)
  assert.equal(states.get('blank').status, 'skipped')
  assert.equal(states.get('main').total, 1)
  assert.equal(states.get('main').status, 'success')
  assert.equal(states.get('ready').status, 'success')
  assert.equal(states.has('outside'), false)
  assert.equal(runPercent(run), 100)
  const empty = { ...run, order: [], nodes: {}, status: 'skipped', end: 1, mode: 'preview' }
  assert.equal(counts(empty).total, 0)
  assert.equal(runPercent(empty), 0)
  assert.deepEqual(baselineRecords([empty], [], 'preview'), [])
})
