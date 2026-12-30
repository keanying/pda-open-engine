/**
 * [INPUT]: 开发工作区、相邻环境差异、上线锁判断、工作流和任务勾选范围。
 * [OUTPUT]: 按内容、调度和基线差异预选任务，支持筛选后批量勾选。展开依赖并核对目标版本。
 * [POS]: PDG 打包弹窗展示选择范围。最终清单由服务端重新生成。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { flowReferences } from '../workflow/references.js'

export function collect(doc, flows, tasks, exclude) {
  const byFlow = new Map(doc.flows.map((f) => [f.id, f]))
  const byTask = new Map(doc.tasks.map((t) => [t.id, t]))
  const skipped = new Set(exclude)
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
    if (skipped.has(k)) continue
    for (const id of byTask.get(k)?.dependsOn || []) {
      linked.add(id)
      all.add(id)
    }
  }
  return { flows: included, linked, tasks: all }
}

// 任务和工作流本身未改动时，允许直接跳到对应的调度或基线差异。
export function configChanges(summary) {
  const byTarget = new Map()
  for (const row of summary?.items || []) {
    if (row.binding && ['added', 'modified'].includes(row.status) && !byTarget.has(row.binding))
      byTarget.set(row.binding, row.kind + ':' + row.id)
  }
  return byTarget
}

// 界面勾选的任务就是要发布的集合。未勾选的关联项沿用目标版本。
export function taskChoices(summary, locked = () => false) {
  const settings = configChanges(summary)
  return (summary?.items || [])
    .filter((row) => row.kind === 'task' && !locked(row.id) &&
      (['added', 'modified'].includes(row.status) || (row.status === 'same' && settings.has(row.id))))
    .map((row) => row.id)
}

export function selectVisible(selected, visible, on) {
  const ids = new Set(selected)
  for (const { id } of visible) {
    if (on) ids.add(id)
    else ids.delete(id)
  }
  return [...ids]
}

export function selectionScope(doc, form, summary) {
  const selected = new Set(form.tasks)
  const unselected = doc.tasks.filter((t) => !selected.has(t.id)).map((t) => t.id)
  const included = collect(doc, form.flows, form.tasks, unselected)
  const keeping = unselected.filter((id) => included.linked.has(id))
  const added = new Set(summary?.items?.filter((i) => i.kind === 'task' && i.status === 'added').map((i) => i.id))
  return { ...included, selected, keeping, missing: keeping.filter((id) => added.has(id)) }
}
