/**
 * [INPUT]: 工作流投影、任务和工作流字典、实例的子工作流成员和空节点记录。
 * [OUTPUT]: 构造外框、卡片、连线、直接邻居计数和聚合运行状态。有成员的子流程始终展示成员或进度。
 * [POS]: 手势过程只生成预览。松开鼠标后由画布写入历史。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { groupBounds, projectFlow } from './graph.js'
import { groupOrder } from '../development/design.js'
import { edgeView } from './links.js'
import { nodeId, leafIds } from './references.js'
import { counts } from '../operations/plan.js'

export function projection(flow, tasks, flows = new Map()) {
  const graph = projectFlow(flow)
  const groups = new Map(flow.groups.map((g) => [g.id, g]))
  for (const i of graph.items) {
    i.flow = i.flowId ? flows.get(i.flowId) : null
    i.task = i.groupId || i.flowId ? null : tasks.get(i.ids[0])
    i.missing = !i.flow && !i.task && !i.groupId
    i.name = i.flow?.name || i.task?.name || groups.get(i.groupId)?.name || i.ids[0] || '未知节点'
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
    const ids = leafIds(i.ids, run.subflows)
    const stat = counts(run, ids)
    if (!stat.total) {
      const empty = ids.find((id) => run.ignored && Object.hasOwn(run.ignored, id))
      if (empty && !i.flow?.nodes?.length) result.set(i.key, { ...stat, status: 'skipped', empty: true, error: run.ignored[empty] })
      continue
    }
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
// 按直接节点去重计数。分组内的连线不计入外部依赖。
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
  const draft = { ...flow, nodes: flow.nodes.map((n) => (ids.has(nodeId(n)) ? { ...n } : n)) }
  moveNodes(draft, ids, delta)
  return draft
}
export function moveNodes(flow, ids, delta) {
  for (const n of flow.nodes) {
    if (!ids.has(nodeId(n))) continue
    n.x = Math.round(n.x + delta.x)
    n.y = Math.round(n.y + delta.y)
  }
}
