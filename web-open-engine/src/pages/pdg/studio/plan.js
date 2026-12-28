/**
 * [INPUT]: 任务快照、工作流的直接依赖和可选的运行范围。
 * [OUTPUT]: 排出并发批次，传播失败与停止状态。只检查任务配置。
 * [POS]: 可独立测试的演示运行器。不会连接执行引擎。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { isJar, validateJar } from './tasks.js'
import { sqlBody } from '../../../store/sqlFile.js'
import { paramError } from './parameters.js'
export const labels = {
  waiting: '等待',
  running: '运行中',
  success: '成功',
  failed: '失败',
  skipped: '跳过',
  stopped: '已停止'
}
export function plan(flow, tasks, selection) {
  const error = paramError(flow.parameters)
  if (error) throw Error(error)
  const ids = flow.nodes.map((n) => n.taskId).filter((id) => !selection || selection.has(id))
  if (!ids.length) throw Error(selection ? '请选择要运行的节点' : '请先添加任务')
  const nodes = new Map(ids.map((id) => [id, { id, parents: [], children: [], pending: 0, status: 'waiting' }]))
  const byId = new Map(tasks.map((t) => [t.id, t]))
  for (const [a, b] of flow.edges)
    if (nodes.has(a) && nodes.has(b)) {
      nodes.get(b).parents.push(a)
      nodes.get(a).children.push(b)
    }
  const order = []
  for (const node of nodes.values()) {
    const t = byId.get(node.id)
    if (!t) throw Error('存在未找到的任务，请检查引用')
    node.name = t.name
    const code = t.type === 'sql' ? sqlBody(t.code || '') : t.code
    node.error =
      paramError(t.parameters) || (isJar(t) ? validateJar(t.jar || {}) : !code?.trim() ? '任务代码为空' : '')
    node.pending = node.parents.length
    if (!node.pending) order.push(node)
  }
  for (let i = 0; i < order.length; i++) {
    for (const kid of order[i].children) {
      const next = nodes.get(kid)
      if (--next.pending === 0) order.push(next)
    }
  }
  if (order.length !== nodes.size) throw Error('工作流存在循环依赖')
  return { order: order.map((n) => n.id), nodes: Object.fromEntries(nodes) }
}
export function counts(run, ids = run.order) {
  const values = { total: 0, waiting: 0, running: 0, success: 0, failed: 0, skipped: 0, stopped: 0 }
  for (const id of ids) {
    const n = run.nodes[id]
    if (n) {
      values.total++
      values[n.status]++
    }
  }
  values.finished = values.total - values.running - values.waiting
  return values
}
export function advance(run, now, stop = false) {
  let slots = 8
  for (const id of run.order) {
    const n = run.nodes[id]
    if (!['waiting', 'running'].includes(n.status)) continue
    if (stop) {
      n.status = 'stopped'
      n.end = now
      continue
    }
    if (n.status === 'running' && now >= n.until) {
      n.status = n.error ? 'failed' : 'success'
      n.end = now
      continue
    }
    if (n.status === 'running') slots--
  }
  for (const id of run.order) {
    const n = run.nodes[id]
    if (n.status !== 'waiting') continue
    const parents = n.parents.map((k) => run.nodes[k].status)
    if (parents.some((s) => s === 'failed' || s === 'skipped')) {
      n.status = 'skipped'
      n.error = '上游任务失败'
      n.end = now
      continue
    }
    if (slots > 0 && parents.every((s) => s === 'success')) {
      slots--
      n.status = 'running'
      n.start = now
      n.until = now + run.duration
    }
  }
  const c = counts(run)
  if (c.finished === c.total) {
    run.end = now
    run.status = stop ? 'stopped' : c.failed ? 'failed' : 'success'
  }
  return c
}
