/**
 * [INPUT]: 本次编辑的基线、本地草稿和最新提交版本。
 * [OUTPUT]: 按对象标识合并互不重叠的修改。冲突时保留草稿并指出对象。
 * [POS]: 仅合并不同对象的修改。同一文件不自动拼接代码。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
const lists = ['tasks', 'flows', 'folders']
const entries = (items) => new Map(items.map((item) => [item.id, item]))
const same = (a, b) => a === b || JSON.stringify(a) === JSON.stringify(b)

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
    const current = maps[list].get(id)
    if (!same(before, current) && !same(current, after))
      throw Object.assign(Error('「' + (before || after).name + '」在其他窗口已更新，已保留本地草稿'), {
        status: 409
      })
    if (after) maps[list].set(id, after)
    else maps[list].delete(id)
  }
  return Object.fromEntries(lists.map((list) => [list, [...maps[list].values()]]))
}
