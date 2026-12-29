/**
 * [INPUT]: 开发工作区、手选工作流与任务，服务端预检差异。
 * [OUTPUT]: 展开关联任务、上游与手动排除项。按行对比代码和配置。
 * [POS]: 上线表单只发标识。最终清单和代码由服务端组装。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export const labels = {
  pending: '待审批',
  approved: '待发布',
  withdrawn: '已撤回',
  rejected: '已驳回',
  deployed: '已发布'
}
export const actions = { submit: '提交', approve: '通过', reject: '驳回', withdraw: '撤回', deploy: '发布' }
export const kinds = { folder: '目录', flow: '工作流', task: '任务' }
export const changes = { added: '新增', modified: '修改', same: '无变化', retained: '沿用目标版本' }
export const timeOf = (value) => new Date(value).toLocaleString('zh-CN', { hour12: false })
export const matches = (item, term) =>
  [item.name, item.table, item.id].join(' ').toLowerCase().includes(term.trim().toLowerCase())

export function collect(doc, flows, tasks, exclude) {
  const byFlow = new Map(doc.flows.map((f) => [f.id, f]))
  const byTask = new Map(doc.tasks.map((t) => [t.id, t]))
  const included = new Set(flows)
  const linked = new Set()
  for (const k of included) {
    const row = byFlow.get(k)
    for (const id of row?.dependsOn || []) included.add(id)
    for (const n of row?.nodes || []) linked.add(n.taskId)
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

export function textOf(entry, code) {
  if (!entry) return ''
  if (code) return entry.code || ''
  const { code: ignored, ...settings } = entry
  return JSON.stringify(settings, null, 2)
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
