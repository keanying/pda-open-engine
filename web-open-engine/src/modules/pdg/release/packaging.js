/**
 * [INPUT]: 开发工作区、手选工作流与任务和排除项。
 * [OUTPUT]: 展开子工作流与上游，追踪自动关联和沿用目标版本的任务。
 * [POS]: PDG 打包弹窗展示选择范围。最终清单由服务端重新生成。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { flowReferences } from '../workflow/references.js'

export function collect(doc, flows, tasks, exclude) {
  const byFlow = new Map(doc.flows.map((f) => [f.id, f]))
  const byTask = new Map(doc.tasks.map((t) => [t.id, t]))
  const included = new Set(flows)
  const linked = new Set()
  for (const k of included) {
    const row = byFlow.get(k)
    if (!row) continue
    for (const id of flowReferences(row)) included.add(id)
    for (const n of row.nodes || []) if (n.taskId) linked.add(n.taskId)
  }
  const all = new Set([...tasks, ...linked])
  for (const k of all) {
    if (exclude.includes(k)) continue
    for (const id of byTask.get(k)?.dependsOn || []) {
      linked.add(id)
      all.add(id)
    }
  }
  return { flows: included, linked, tasks: all }
}
