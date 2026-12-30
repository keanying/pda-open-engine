/**
 * [INPUT]: 本次编辑的基线、本地草稿、云端快照、节点标识和画布删除规则。
 * [OUTPUT]: 对比目录、工作流和任务。工作流合并独立的节点、连线和分组变更。
 * [POS]: 恢复、同步和提交共用。同一对象冲突时以云端为准。任务代码按整份文件更新。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { nodeId } from '../workflow/references.js'
import { removeNodes } from '../workflow/graph.js'

const lists = ['tasks', 'flows', 'folders']
const entries = (items) => new Map(items.map((item) => [item.id, item]))
// JSON 传输时会省略值为 undefined 的可选字段。它和属性顺序都不应导致草稿被丢弃。
const fields = (item) => Object.keys(item).filter((key) => item[key] !== undefined)
function same(a, b) {
  if (a === b) return true
  if (!a || !b || typeof a !== 'object' || typeof b !== 'object' || Array.isArray(a) !== Array.isArray(b))
    return false
  if (Array.isArray(a)) return a.length === b.length && a.every((value, i) => same(value, b[i]))
  const keys = fields(a)
  return keys.length === fields(b).length && keys.every((k) => Object.hasOwn(b, k) && same(a[k], b[k]))
}

export function edits(base, next) {
  const changes = []
  for (const list of lists) {
    const original = entries(base[list])
    for (const item of next[list]) {
      const before = original.get(item.id)
      if (!same(before, item)) changes.push({ list, id: item.id, before, after: item })
      original.delete(item.id)
    }
    for (const [id, before] of original) changes.push({ list, id, before })
  }
  return changes
}

// 保持云端顺序。只重放未被他人修改的行，避免已移除的节点在拖动后复活。
function mergeRows(base, local, remote, key) {
  const index = (rows) => new Map(rows.map((row) => [key(row), row]))
  const before = index(base), after = index(local), merged = index(remote)
  if (before.size !== base.length || after.size !== local.length || merged.size !== remote.length) return remote
  // 云端重排时保留已有成员，不能用重排前的草稿删掉新顺序中的行。
  const retained = [...before.keys()].filter((id) => merged.has(id))
  const reordered = !same(retained, [...merged.keys()].filter((id) => before.has(id)))
  for (const id of new Set([...before.keys(), ...after.keys()])) {
    if (!id || !same(before.get(id), merged.get(id))) continue
    if (after.has(id)) merged.set(id, after.get(id))
    else if (!reordered) merged.delete(id)
  }
  return [...merged.values()]
}
const rowKeys = { nodes: nodeId, edges: (edge) => JSON.stringify(edge), groups: (group) => group?.id }
function mergeFlow(base, local, remote) {
  const result = { ...remote }
  for (const field of new Set([...fields(base), ...fields(local)])) {
    if (same(local[field], base[field])) continue
    if (same(remote[field], base[field])) {
      if (local[field] === undefined) delete result[field]
      else result[field] = local[field]
    } else if (Object.hasOwn(rowKeys, field) && [base, local, remote].every((f) => Array.isArray(f[field]))) {
      result[field] = mergeRows(base[field], local[field], remote[field], rowKeys[field])
    }
  }
  if (!result.nodes || !base.nodes) return result
  const kept = new Set(result.nodes.map(nodeId))
  const removed = new Set(base.nodes.map(nodeId).filter((id) => !kept.has(id)))
  if (removed.size && result.edges && result.groups) {
    result.groups = structuredClone(result.groups)
    removeNodes(result, removed)
  }
  return result
}

export function rebase(base, local, remote) {
  const maps = Object.fromEntries(lists.map((list) => [list, entries(remote[list])]))
  for (const { list, id, before, after } of edits(base, local)) {
    const current = maps[list].get(id)
    if (!same(before, current)) {
      if (list === 'flows' && before && after && current) maps[list].set(id, mergeFlow(before, after, current))
      continue
    }
    if (after) maps[list].set(id, after)
    else maps[list].delete(id)
  }
  return Object.fromEntries(lists.map((list) => [list, [...maps[list].values()]]))
}
