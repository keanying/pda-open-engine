/**
 * [INPUT]: 服务端实例的任务顺序、实际前驱、子工作流名与日志。复用开发画布排版和投影。
 * [OUTPUT]: 只读运行图、子工作流归属、状态颜色和单任务日志。
 * [POS]: 运维详情只看当次实例。旧记录只在能唯一确认任务时拆分总日志。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { layered } from '../workflow/graph.js'
import { projection, routes } from '../workflow/viewGraph.js'

export const statusTone = (status) => ({
  成功: 'good', 失败: 'bad', 待核对: 'warn', 待确认: 'warn', 已启用: 'good',
  跳过: 'warn', 运行中: '', 等待: ''
})[status] ?? 'gray'

// 展开子工作流。只画派发计划里的前驱，不能借用当前版本或把部分运行补成全量。
export function instanceGraph(run) {
  const ids = run.order.filter((id) => Object.hasOwn(run.nodes, id))
  const tasks = new Map(ids.map((id) => [id, run.nodes[id]]))
  const edges = ids.flatMap((id) =>
    (tasks.get(id).parents || []).filter((p) => tasks.has(p)).map((p) => [p, id])
  )
  const points = layered(ids.map((id) => ({ id, la: 192, lc: 96 })), edges, 68, 24)
  const bottom = new Map()
  for (const { a, c } of points.values()) bottom.set(a, Math.max(bottom.get(a) || 0, c))
  const flow = {
    view: { dir: 'LR', edge: 'curve' },
    nodes: ids.map((taskId) => {
      const { a, c } = points.get(taskId)
      return { taskId, x: a, y: c - bottom.get(a) / 2 }
    }),
    edges,
    groups: []
  }
  const graph = projection(flow, tasks)
  return { items: graph.items, paths: routes(flow, graph) }
}

export function flowOwners(run) {
  const owner = new Map()
  for (const [id, members] of Object.entries(run?.subflows || {})) {
    for (const child of members || []) owner.set(child, run.flowNames?.[id] || id)
  }
  return owner
}

export function taskLines(record, node) {
  const log = Array.isArray(record.log) ? record.log : []
  if (!node) return log
  if (Array.isArray(node.log)) return node.log
  if (record.snapshot?.kind || !node.name) return []
  const prefix = node.name + ' · '
  const prefixes = record.details.map((item) => item.name + ' · ')
  return log.filter((line) =>
    line.text?.startsWith(prefix) && prefixes.filter((p) => line.text.startsWith(p)).length === 1
  )
}
