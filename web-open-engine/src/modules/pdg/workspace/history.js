/**
 * [INPUT]: 目录、任务、工作流集合，编辑记录和云端变更清单。
 * [OUTPUT]: 生成前后快照。同步时清除过期操作。撤销、重做时恢复原始顺序。
 * [POS]: 共享未改动的任务对象，避免逐次复制整个数仓。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export function patch(doc, changes) {
  return changes.map(({ list, id, value }) => {
    const index = doc[list].findIndex((x) => x.id === id)
    return { list, id, index, before: doc[list][index], after: value }
  })
}
export function apply(doc, changes, undo = false) {
  const next = { ...doc }
  for (const change of changes) {
    const { list, id, index } = change
    if (doc[list] === next[list]) next[list] = [...doc[list]]
    const rows = next[list],
      at = rows.findIndex((r) => r.id === id)
    const target = undo ? change.before : change.after
    if (at >= 0) {
      if (target) rows[at] = target
      else rows.splice(at, 1)
    } else if (target) {
      rows.splice(index < 0 ? rows.length : index, 0, target)
    }
  }
  return next
}
export function remember(history, doc, changes, merge = '', now = Date.now()) {
  const record = patch(doc, changes),
    last = history.past.at(-1)
  if (
    last &&
    merge &&
    last.merge === merge &&
    now - last.at < 900 &&
    record.length === 1 &&
    last.record.length === 1 &&
    record[0].id === last.record[0].id &&
    record[0].list === last.record[0].list
  ) {
    last.record[0].after = record[0].after
    last.at = now
  } else {
    history.past.push({ record, merge, at: now })
    if (history.past.length > 40) history.past.shift()
  }
  history.future = []
  return apply(doc, record)
}
export function replay(history, doc, undo) {
  const source = undo ? history.past : history.future
  const target = undo ? history.future : history.past
  const item = source.pop()
  if (!item) return doc
  item.merge = ''
  target.push(item)
  return apply(doc, item.record, undo)
}

// 一次操作可同时删除任务和修改工作流。整条移除，避免只撤销一半。
export function discardChangedHistory(history, changes) {
  if (!changes.length) return
  const changed = new Set(changes.map(({ list, id }) => list + ':' + id))
  const keep = ({ record }) => !record.some(({ list, id }) => changed.has(list + ':' + id))
  history.past = history.past.filter(keep)
  history.future = history.future.filter(keep)
}
