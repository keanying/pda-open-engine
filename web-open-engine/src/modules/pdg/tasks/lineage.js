/**
 * [INPUT]: 案例元数据的表、任务节点和规则，项目当前的工作流。
 * [OUTPUT]: 定位节点所属的数据表与规则，逐层列出任务及所在子工作流的直接依赖。
 * [POS]: 静态血缘描述表结构。任务依赖随画布的修改实时更新。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { nodeId } from '../workflow/references.js'

export function lookup(meta, task) {
  if (!meta) return { rules: [], nodes: [] }
  const nodes = Object.values(meta.nodes).filter((n) => n.task_key === task.id)
  const name = nodes.find((n) => n.table_name)?.table_name || task.table
  const table = meta.tables[name]
  const rules = meta.rules.filter((r) => r.table_name === name || nodes.some((n) => n.id === r.node_id))
  return { table, nodes, rules }
}
export function dependencies(flows, id) {
  const parents = new Map()
  for (const f of flows) {
    for (const node of f.nodes) {
      const key = nodeId(node)
      if (!parents.has(key)) parents.set(key, [])
      parents.get(key).push(f)
    }
  }
  const queue = new Set([id])
  const result = []
  for (const member of queue) {
    for (const flow of parents.get(member) || []) {
      if (queue.has(flow.id)) continue
      queue.add(flow.id)
      const upstream = [], downstream = []
      for (const [a, b] of flow.edges) {
        if (a === member) downstream.push(b)
        if (b === member) upstream.push(a)
      }
      result.push({ flow, upstream, downstream, via: member === id ? null : member })
    }
  }
  return result
}
export function columnTone(kind) {
  if (/主键|粒度/.test(kind)) return 'key'
  if (/外键/.test(kind)) return 'link'
  if (/指标|度量/.test(kind)) return 'good'
  if (/维度|属性/.test(kind)) return 'dim'
  if (/状态|类型/.test(kind)) return 'warn'
  return /时间/.test(kind) ? '' : 'gray'
}
