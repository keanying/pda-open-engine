/**
 * [INPUT]: 本次编辑的基线、本地草稿和最新提交版本。
 * [OUTPUT]: 对比目录、工作流和任务。仅将云端未改动的对象从草稿带入新版本。
 * [POS]: 恢复、同步和提交共用。以文件为单位接受云端更新或删除，不拼接代码和画布。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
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

export function rebase(base, local, remote) {
  const maps = Object.fromEntries(lists.map((list) => [list, entries(remote[list])]))
  for (const { list, id, before, after } of edits(base, local)) {
    if (!same(before, maps[list].get(id))) continue
    if (after) maps[list].set(id, after)
    else maps[list].delete(id)
  }
  return Object.fromEntries(lists.map((list) => [list, [...maps[list].values()]]))
}
