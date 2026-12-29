/**
 * [INPUT]: 工作流投影、待拖动的任务集合和运行快照。
 * [OUTPUT]: 构造外框、卡片、连线、直接邻居计数和聚合运行状态。无法确认的节点单独标记。
 * [POS]: 手势过程只生成预览。松开鼠标后由画布写入历史。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { groupBounds, projectFlow } from './graph.js'
import { groupOrder } from '../development/design.js'
import { edgeView } from './links.js'
import { counts } from '../operations/plan.js'

export function projection(flow, tasks) {
  const graph = projectFlow(flow)
  const groups = new Map(flow.groups.map((g) => [g.id, g]))
  for (const i of graph.items) {
    i.task = i.groupId ? null : tasks.get(i.ids[0])
    i.name = i.task?.name || groups.get(i.groupId)?.name || '未知任务'
  }
  const frames = []
  for (const g of groupOrder(flow)) {
    const b = groupBounds(flow, g)
    if (b) frames.push({ ...b, name: g.name, key: 'group:' + g.id, groupId: g.id, ids: g.ids })
  }
  return { ...graph, frames }
}
export function routes(flow, graph) {
  return edgeView(flow, graph.edges).map((r, i) => ({
    ...r,
    ...graph.edges[i],
    key: graph.edges[i].from.key + '>' + graph.edges[i].to.key
  }))
}
export function statusMap(items, run) {
  const result = new Map()
  if (!run) return result
  for (const i of items) {
    const stat = counts(run, i.ids)
    if (!stat.total) continue
    let status = 'waiting'
    if (stat.running) status = 'running'
    else if (stat.unknown) status = 'unknown'
      else if (stat.failed) status = 'failed'
    else if (stat.stopped) status = 'stopped'
    else if (stat.skipped) status = 'skipped'
    else if (stat.success === stat.total) status = 'success'
    result.set(i.key, { ...stat, status, error: i.task ? run.nodes[i.task.id]?.error : '' })
  }
  return result
}
// 按直接任务去重计数。分组内的连线不计入外部依赖。
export function neighbors(edges, ids) {
  const before = new Set(),
    after = new Set()
  for (const [a, b] of edges) {
    if (ids.has(a) && !ids.has(b)) after.add(b)
    if (ids.has(b) && !ids.has(a)) before.add(a)
  }
  return { up: before.size, down: after.size }
}
export function highlight(graph, selection) {
  const active = new Set(),
    up = new Set(),
    down = new Set()
  if (selection.size) {
    for (const i of graph.items) if (i.ids.some((id) => selection.has(id))) active.add(i.key)
    for (const { from, to } of graph.edges) {
      if (active.has(from.key)) down.add(to.key)
      if (active.has(to.key)) up.add(from.key)
    }
  }
  return { active, up, down }
}
export function preview(flow, ids, delta) {
  if (!delta) return flow
  const draft = { ...flow, nodes: flow.nodes.map((n) => (ids.has(n.taskId) ? { ...n } : n)) }
  moveNodes(draft, ids, delta)
  return draft
}
export function moveNodes(flow, ids, delta) {
  for (const n of flow.nodes) {
    if (!ids.has(n.taskId)) continue
    n.x = Math.round(n.x + delta.x)
    n.y = Math.round(n.y + delta.y)
  }
}
