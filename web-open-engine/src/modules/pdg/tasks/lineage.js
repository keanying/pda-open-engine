/**
 * [INPUT]: 案例元数据的表、任务节点和规则，项目当前的工作流。
 * [OUTPUT]: 定位节点所属的数据表与规则，按工作流提取直接依赖。
 * [POS]: 静态血缘描述表结构。任务依赖随画布的修改实时更新。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export function lookup(meta, task) {
  if (!meta) return { rules: [], nodes: [] }
  const nodes = Object.values(meta.nodes).filter((n) => n.task_key === task.id)
  const name = nodes.find((n) => n.table_name)?.table_name || task.table
  const table = meta.tables[name]
  const rules = meta.rules.filter((r) => r.table_name === name || nodes.some((n) => n.id === r.node_id))
  return { table, nodes, rules }
}
export function dependencies(flows, id) {
  return flows
    .filter((f) => f.nodes.some((n) => n.taskId === id))
    .map((f) => {
      const upstream = [],
        downstream = []
      for (const [a, b] of f.edges) {
        if (a === id) downstream.push(b)
        if (b === id) upstream.push(a)
      }
      return { flow: f, upstream, downstream }
    })
}
export function columnTone(kind) {
  if (/主键|粒度/.test(kind)) return 'key'
  if (/外键/.test(kind)) return 'link'
  if (/指标|度量/.test(kind)) return 'good'
  if (/维度|属性/.test(kind)) return 'dim'
  if (/状态|类型/.test(kind)) return 'warn'
  return /时间/.test(kind) ? '' : 'gray'
}
