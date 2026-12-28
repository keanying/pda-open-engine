/**
 * [INPUT]: 任务快照、文件头边界、工作流直接依赖、运行范围和 timeParams 的时间参数解析。
 * [OUTPUT]: 排出并发批次，传播失败与停止状态。按节点事件记录运行日志和进度。
 * [POS]: 可独立测试的演示运行器。不会连接执行引擎。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { isJar, validateJar } from './tasks.js'
import { sqlBody } from '../../../store/sqlFile.js'
import { paramError } from './parameters.js'
import { isTemporal, resolveParameter } from './timeParams.js'
export const labels = {
  waiting: '等待',
  running: '运行中',
  success: '成功',
  failed: '失败',
  skipped: '跳过',
  stopped: '已停止'
}
// 所有节点共享本次启动时间。日志只回显按格式解析的相对时间，不写入自由文本。
function scheduleValues(rows = [], now) {
  return rows
    .filter((p) => isTemporal(p.type) && p.relative)
    .map((p) => p.name + '=' + resolveParameter(p, now))
    .join(' · ')
}
export function plan(flow, tasks, selection, now = new Date()) {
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
    const code = sqlBody(t.code || '')
    node.error =
      paramError(t.parameters) || (isJar(t) ? validateJar(t.jar || {}) : !code?.trim() ? '任务代码为空' : '')
    if (!node.error) node.times = scheduleValues(t.parameters, now)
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
  return {
    order: order.map((n) => n.id),
    nodes: Object.fromEntries(nodes),
    times: scheduleValues(flow.parameters, now)
  }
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
  const lines = []
  const log = (text, level = 'INFO') => lines.push({ time: new Date(now).toTimeString().slice(0, 8), level, text })
  if (!run.log) {
    log(`开始模拟运行 · ${run.name || '工作流'} · ${run.order.length} 个任务`)
    if (run.times) log('工作流时间参数 · ' + run.times)
  }
  let slots = 8
  for (const id of run.order) {
    const n = run.nodes[id]
    if (!['waiting', 'running'].includes(n.status)) continue
    if (stop) {
      log(n.name + ' · 已停止', 'WARN')
      n.status = 'stopped'
      n.end = now
      continue
    }
    if (n.status === 'running' && now >= n.until) {
      n.status = n.error ? 'failed' : 'success'
      log(
        n.name + (n.error ? ' · 失败 · ' + n.error : ' · 成功 · ' + (now - n.start) + ' ms'),
        n.error ? 'ERROR' : 'INFO'
      )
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
      log(n.name + ' · 已跳过 · ' + n.error, 'WARN')
      n.end = now
      continue
    }
    if (slots > 0 && parents.every((s) => s === 'success')) {
      slots--
      n.status = 'running'
      n.start = now
      log(n.name + ' · 开始执行' + (n.times ? ' · ' + n.times : ''))
      n.until = now + run.duration
    }
  }
  const c = counts(run)
  if (c.finished === c.total) {
    run.end = now
    run.status = stop ? 'stopped' : c.failed ? 'failed' : 'success'
    log(
      `模拟${labels[run.status]} · 成功 ${c.success} · 失败 ${c.failed} · 跳过 ${c.skipped} · 停止 ${c.stopped}`,
      c.failed ? 'ERROR' : stop ? 'WARN' : 'INFO'
    )
  }
  if (lines.length) run.log = [...(run.log || []), ...lines]
  return c
}

// 单个任务也持续显示进度。提前停止只计算实际推进的部分。
export function runPercent(run, now) {
  if (!run?.order.length) return 0
  let done = 0
  for (const id of run.order) {
    const node = run.nodes[id]
    if (node.status === 'waiting') continue
    if (node.status === 'running' || node.status === 'stopped') {
      if (node.start != null) done += Math.max(0, Math.min(0.99, ((node.end ?? now) - node.start) / run.duration))
    } else done++
  }
  return Math.floor((100 * done) / run.order.length)
}
