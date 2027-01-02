/**
 * [INPUT]: 工作流、画布选区、执行模式与环境限制、references.js 的嵌套成员、tasks.js 的任务类型与图标、graph.js 分组几何与 sqlFile 文件头更新。
 * [OUTPUT]: 生成手动运行范围和按钮文案。区分工作流和任务的图标。分别生成改名或移动后的条目。按层级筛选目录。计算分组、布局及任务和工作流引用。
 * [POS]: 不依赖界面。调用者只向这些函数传入可修改的草稿副本。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { renameSQLFile } from '../../../store/sqlFile.js'
import { taskIcon, taskLabel } from '../tasks/tasks.js'
import {
  autoLayered,
  fixParents,
  groupDepth,
  groupParent,
  hiddenGroup,
  layoutGroupInner,
  projectFlow,
  relayout
} from '../workflow/graph.js'
import { containedIds, nodeId } from '../workflow/references.js'
import { viewDir, transposeFlow } from '../workflow/links.js'

export const layers = ['ODS', 'DIM', 'DWD', 'DWS', 'ADS']
export const isFlow = (doc) => Array.isArray(doc?.nodes)
export const listOf = (doc) => (isFlow(doc) ? 'flows' : 'tasks')
export const MAX_FOLDER_DEPTH = 5
export const WORKFLOW_ICON = { id: 'icon-gongzuoliu', label: '工作流' }

// 画布连线在选区内保留。成员自己声明的上游依赖必须交给服务端整体展开。
function selectionLimit(entry, mode, { controlled, workspace } = {}) {
  if (mode === 'dlc') return 'DLC'
  if (controlled) return '受控环境'
  if (entry.dependsOn?.length) return '跨对象依赖'
  if (!workspace) return ''
  const members = containedIds(workspace.flows, entry.id)
  const linked = (item) => item.dependsOn?.length && members.has(item.id)
  return workspace.flows.some(linked) || workspace.tasks.some(linked) ? '跨对象依赖' : ''
}

export function manualRunScope(entry, selection, mode, context) {
  const label = mode === 'dlc' ? '运行 DLC' : '运行'
  if (isFlow(entry) && selection?.length) {
    const limit = selectionLimit(entry, mode, context)
    if (limit) {
      const reason = limit + ' 仅支持完整运行'
      return { blocked: true, selection, label, reason, hint: reason + '，请先取消选择' }
    }
    return {
      selection,
      label: `运行选中 (${selection.length})`,
      hint: entry.nodes.some((n) => n.flowId && selection.includes(n.flowId))
        ? '仅运行选中节点及其内部任务，保留选区内的依赖'
        : `只运行选中的 ${selection.length} 个任务，保留它们之间的依赖`
    }
  }
  // 完整运行省略 selection。空数组会被服务端判定为无效选区。
  return {
    label,
    hint: isFlow(entry) ? '从头按依赖运行整个工作流' : '按依赖运行当前任务'
  }
}

export function entryIcon(entry) {
  return isFlow(entry) ? WORKFLOW_ICON : { id: taskIcon(entry), label: taskLabel(entry) }
}

// 开发目录的存储根只表示最外层，不占用可创建的五层。查询目录仍显示原有根节点。
export function folderOptions(folders) {
  const out = []
  function walk(parentId, path, depth) {
    for (const f of folders) {
      if ((f.parentId || '') !== parentId) continue
      const label = depth ? [...path, f.name].join(' / ') : f.id === 'root' ? '最外层' : '根目录'
      out.push({ ...f, label, depth })
      walk(f.id, depth === 0 && f.id === 'root' ? [] : [...path, depth ? f.name : label], depth + 1)
    }
  }
  walk('', [], 0)
  return out
}

// 移动时整棵子树必须放得下。任务和工作流本身不增加目录深度。
export function folderTargets(folders, movingId) {
  const options = folderOptions(folders)
  const blocked = new Set()
  let height = 1
  if (movingId) {
    const origin = options.find((f) => f.id === movingId)
    if (!origin) return []
    for (const f of options) {
      if (f.id !== movingId && !blocked.has(f.parentId)) continue
      blocked.add(f.id)
      height = Math.max(height, f.depth - origin.depth + 1)
    }
  }
  const limit = options[0]?.id === 'root' ? MAX_FOLDER_DEPTH : Infinity
  return options.filter((f) => !blocked.has(f.id) && f.depth + height <= limit)
}

// 改名只同步文件头。移动只写父目录，任务引用仍使用原标识。
export function moveTargets(folders, list, item) {
  const choices = list === 'folders' ? folderTargets(folders, item.id) : folderOptions(folders)
  return choices.filter((f) => f.id !== (item.parentId || item.folderId))
}
export function changeEntry(files, { kind, list, item }, value) {
  const entries = files[list]
  const current = entries.find((entry) => entry.id === item.id)
  if (!current) throw Error('条目已移除，请刷新目录')
  const parent = list === 'folders' ? 'parentId' : 'folderId'
  const next = { ...current }
  if (kind === 'rename') {
    const name = value.trim()
    if (!name) throw Error('请输入名称')
    if (name === current.name) throw Error('请输入新名称')
    next.name = name
    if (list === 'tasks' && current.code) next.code = renameSQLFile(current.code, name)
  } else if (kind === 'move') {
    if (!moveTargets(files.folders, list, current).some((f) => f.id === value)) throw Error('请选择有效的目标目录')
    next[parent] = value
  } else throw Error('未知的目录操作')
  if (
    entries.some((entry) => entry.id !== current.id && entry[parent] === next[parent] && entry.name === next.name)
  )
    throw Error('同一目录中已有同名内容')
  return next
}

export function catalogRows(doc, expanded, term = '') {
  const needle = term.trim().toLowerCase()
  const rows = [],
    index = new Map(),
    folders = new Map(doc.folders.map((f) => [f.id, f]))
  const add = (id, type, item) => {
    if (!index.has(id)) index.set(id, [])
    index.get(id).push({ type, item })
  }
  for (const d of doc.folders) add(d.parentId || '', 'folders', d)
  for (const key of ['flows', 'tasks']) for (const d of doc[key]) add(d.folderId, key, d)
  const matches = (d) => [d.name, d.table, d.id].join(' ').toLowerCase().includes(needle)
  function walk(id, level, all) {
    for (const { item, type } of index.get(id) || []) {
      const match = all || matches(item),
        dir = type === 'folders'
      if (!dir && !match) continue
      const at = rows.length
      const open = dir && (!!needle || expanded.has(item.id))
      rows.push({ type, item, level, open, count: index.get(item.id)?.length || 0, parent: folders.get(id) })
      if (open) walk(item.id, level + 1, match)
      if (dir && !match && rows.length === at + 1) rows.pop()
    }
  }
  walk(folders.has('root') ? 'root' : '', 0, !needle)
  return rows
}
export function nest(flow, newGroup) {
  const chosen = new Set(newGroup.ids)
  if (chosen.size < 2) throw Error('请选择至少两个节点')
  const groups = flow.groups
  const covered = (g) => g.ids.length && g.ids.every((k) => chosen.has(k))
  const parent = groups
    .filter((g) => !covered(g) && newGroup.ids.every((id) => g.ids.includes(id)))
    .sort((a, b) => a.ids.length - b.ids.length)[0]
  for (const g of groups) {
    if (covered(g) || newGroup.ids.every((id) => g.ids.includes(id))) continue
    if (g.ids.some((id) => chosen.has(id))) throw Error('选区跨越部分分组，请完整选中分组或先解除分组')
  }
  if (parent) newGroup.parent = parent.id
  for (const g of groups) {
    const p = groupParent(flow, g)
    if (covered(g) && (!p || !covered(p))) g.parent = newGroup.id
  }
  groups.unshift(newGroup)
}
export function ungroup(flow, id) {
  const group = flow.groups.find((g) => g.id === id)
  if (!group) return
  for (const g of flow.groups) if (g.parent === id) g.parent = group.parent
  flow.groups = flow.groups.filter((g) => g.id !== id)
  fixParents(flow)
}
const wrapper = (flow, g) =>
  g && (Object.values(flow.layout?.laneGroups || {}).includes(g.id) || flow.layout?.branch?.group === g.id)
export function arrange(flow) {
  const tb = viewDir(flow) === 'TB'
  if (!flow.layout?.lanes) return autoLayered(flow, tb)
  for (const g of flow.groups) {
    if (g.collapsed || wrapper(flow, g) || hiddenGroup(flow, g)) continue
    if (!g.parent || wrapper(flow, groupParent(flow, g))) layoutGroupInner(flow, g, tb)
  }
  relayout(flow)
}
export function arrangeGroup(flow, id) {
  const group = flow.groups.find((g) => g.id === id)
  if (!group) return
  group.collapsed = false
  if (wrapper(flow, group)) return arrange(flow)
  layoutGroupInner(flow, group, viewDir(flow) === 'TB')
  relayout(flow)
}
export function toggleGroup(flow, id) {
  const g = flow.groups.find((g) => g.id === id)
  if (!g) return
  g.collapsed = !g.collapsed
  if (!g.collapsed && !wrapper(flow, g)) layoutGroupInner(flow, g, viewDir(flow) === 'TB')
  if (!relayout(flow)) autoLayered(flow, viewDir(flow) === 'TB')
}
export function direction(flow) {
  const dir = viewDir(flow) === 'TB' ? 'LR' : 'TB'
  if (flow.layout?.lanes) {
    flow.layout.dir = dir
    arrange(flow)
  } else {
    flow.view = { ...flow.view, dir }
    transposeFlow(flow)
  }
}
export function removeLinks(flow, from, to) {
  const a = new Set(from),
    b = new Set(to)
  flow.edges = flow.edges.filter(([x, y]) => !a.has(x) || !b.has(y))
}
export function appendNodes(flow, ids, point, asFlow = false) {
  const used = new Set(flow.nodes.map(nodeId))
  const fresh = [...new Set(ids)].filter((id) => !used.has(id))
  if (!fresh.length) throw Error(asFlow ? '该工作流已在画布中' : '任务已在当前工作流中')
  const visible = projectFlow(flow).items
  const start = point || { x: Math.max(-172, ...visible.map((n) => n.x)) + 252, y: 120 }
  const occupied = ({ x, y }) =>
    visible.some((n) => x < n.x + n.w + 14 && x + 206 > n.x && y < n.y + n.h + 14 && y + 110 > n.y)
  for (const id of fresh) {
    let x = Math.round(start.x),
      y = Math.round(start.y)
    while (occupied({ x, y })) {
      x += 250
      if (x - start.x > 750) {
        x = Math.round(start.x)
        y += 142
      }
    }
    visible.push({ x, y, w: 192, h: 96 })
    flow.nodes.push(asFlow ? { flowId: id, x, y } : { taskId: id, x, y })
  }
}
export function groupOrder(flow) {
  return flow.groups
    .filter((g) => !g.collapsed && !hiddenGroup(flow, g))
    .sort((a, b) => groupDepth(flow, a) - groupDepth(flow, b))
}
