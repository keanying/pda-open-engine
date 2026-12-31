/**
 * [INPUT]: 工作流、任务、目录和关联配置的目标版本及源版本。
 * [OUTPUT]: 提供调度与基线计数、差异文字、对象搜索、稳定的字段比较值和代码逐行对比。
 * [POS]: PDG 环境对比、上线预检和 PDS 冻结快照共用。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export const kinds = { folder: '目录', flow: '工作流', task: '任务', schedule: '调度', baseline: '数据基线' }
export const changes = { added: '新增', modified: '内容变更', same: '未变更', retained: '沿用目标版本' }
export const matches = (item, term) =>
  [item.name, item.table ?? item.after?.table, item.id, item.binding, kinds[item.kind]].join(' ').toLowerCase().includes(term.trim().toLowerCase())

export function settingsSummary(manifest) {
  const totals = { schedule: 0, baseline: 0 }
  for (const { kind, status } of manifest.items) {
    if (Object.hasOwn(totals, kind) && status !== 'retained') totals[kind]++
  }
  return Object.entries(totals).filter(([, n]) => n).map(([kind, n]) => kinds[kind] + ' ' + n + ' 项').join(' · ')
}

export function textOf(entry, code) {
  if (!entry) return ''
  if (code) return entry.code || ''
  const { code: ignored, ...settings } = entry
  return stableValue(settings, 2)
}

// 对象键顺序不表示发布差异。保留数组、节点和依赖的原序。
export function stableValue(entry, spaces) {
  return JSON.stringify(
    entry,
    (_, value) =>
      value && typeof value === 'object' && !Array.isArray(value)
        ? Object.fromEntries(
            Object.keys(value)
              .sort()
              .map((key) => [key, value[key]])
          )
        : value,
    spaces
  )
}

// 只对变化段计算最长公共子序列。大文件保留完整两栏，限制差异矩阵的大小。
export function lineDiff(left, right) {
  const a = left ? left.split('\n') : [],
    b = right ? right.split('\n') : []
  let i = 0,
    endA = a.length,
    endB = b.length
  const out = []
  const push = (x, y, mark = false) =>
    out.push({
      a: x === null ? null : x + 1,
      b: y === null ? null : y + 1,
      left: a[x] ?? '',
      right: b[y] ?? '',
      mark
    })
  while (i < endA && i < endB && a[i] === b[i]) {
    push(i, i)
    i++
  }
  while (i < endA && i < endB && a[endA - 1] === b[endB - 1]) {
    endA--
    endB--
  }
  let j = i
  const start = i,
    width = endB - i + 1,
    size = (endA - i + 1) * width
  const matrix = size <= 300000 ? new Uint32Array(size) : null
  const idx = (x, y) => (x - start) * width + y - start
  if (matrix)
    for (let x = endA - 1; x >= i; x--)
      for (let y = endB - 1; y >= j; y--) {
        const at = idx(x, y)
        matrix[at] = a[x] === b[y] ? 1 + matrix[at + width + 1] : Math.max(matrix[at + width], matrix[at + 1])
      }
  while (i < endA || j < endB) {
    if (i < endA && j < endB && a[i] === b[j]) {
      push(i++, j++)
      continue
    }
    const x = i,
      y = j
    while (i < endA || j < endB) {
      if (i < endA && j < endB && a[i] === b[j]) break
      if (!matrix) {
        if (i < endA) i++
        if (j < endB) j++
      } else if (j === endB || (i < endA && matrix[idx(i + 1, j)] >= matrix[idx(i, j + 1)])) i++
      else j++
    }
    for (let n = 0; n < Math.max(i - x, j - y); n++) push(x + n < i ? x + n : null, y + n < j ? y + n : null, true)
  }
  while (i < a.length) push(i++, j++)
  return out
}
