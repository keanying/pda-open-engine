/**
 * [INPUT]: 任务模式与正文、嵌套工作流与上游依赖，或周期表单。
 * [OUTPUT]: 列出可调度的对象，生成并校验五段 Cron。
 * [POS]: 排除含可执行实时任务的工作流。服务端按配置生成实例。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { emptyTask } from '../tasks/tasks.js'
import { nodeId } from '../workflow/references.js'

export const cycles = { hourly: '每小时', daily: '每天', weekly: '每周', monthly: '每月', cron: '自定义 Cron' }
export const zones = ['Asia/Shanghai', 'Asia/Hong_Kong', 'UTC', 'America/New_York', 'Europe/London']
// 从实时任务反向标记所有使用它的流程和下游，避免逐个展开大画布。
function streamingIds(tasks, flows) {
  const result = new Set()
  const parents = new Map()
  for (const item of [...tasks, ...flows]) {
    const live = item.mode === 'streaming' || item.engine === 'flink' || item.type === 'flink_jar'
    if (live && (typeof item.code !== 'string' || !emptyTask(item))) result.add(item.id)
    for (const id of [...(item.dependsOn || []), ...(item.nodes || []).map(nodeId)]) {
      if (!parents.has(id)) parents.set(id, [])
      parents.get(id).push(item.id)
    }
  }
  for (const id of result) for (const p of parents.get(id) || []) result.add(p)
  return result
}
export function streaming(t, tasks = [], flows = []) {
  if (!t) return false
  return streamingIds(tasks, flows.includes(t) || tasks.includes(t) ? flows : [...flows, t]).has(t.id)
}
export function targets(doc) {
  const live = streamingIds(doc.tasks, doc.flows)
  return [...doc.flows, ...doc.tasks].filter((t) => !live.has(t.id))
}
const ranges = [
  [0, 59],
  [0, 23],
  [1, 31],
  [1, 12],
  [0, 6]
]
export function validCron(value) {
  const parts = value.trim().split(/\s+/)
  return (
    parts.length === 5 &&
    parts.every((part, i) =>
      part.split(',').every((term) => {
        const m = term.match(/^(\*|\d+(?:-\d+)?)(?:\/(\d+))?$/)
        if (!m) return false
        const [min, max] = ranges[i]
        if (m[2] && (+m[2] < 1 || +m[2] > max - min + 1)) return false
        if (m[1] === '*') return true
        const n = m[1].split('-').map(Number)
        return n.every((x) => x >= min && x <= max) && (n.length === 1 || n[0] <= n[1])
      })
    )
  )
}
export function cron(s) {
  if (s.cycle === 'cron') return s.cron.trim().replace(/\s+/g, ' ')
  if (s.cycle === 'hourly') return s.minute + ' * * * *'
  const [h, m] = s.clock.split(':').map(Number)
  const day = s.cycle === 'monthly' ? s.monthday : '*'
  const week = s.cycle === 'weekly' ? s.weekday : '*'
  return [m, h, day, '*', week].join(' ')
}
export function scheduleError(s) {
  if (!s.target) return '请先选择工作流或离线任务'
  if (!s.name.trim()) return '请填写调度名称'
  if (!validCron(cron(s))) return 'Cron 需包含分、时、日、月、星期五段，请检查范围'
  if (s.start && s.end && s.start >= s.end) return '失效时间必须晚于生效时间'
  return ''
}
