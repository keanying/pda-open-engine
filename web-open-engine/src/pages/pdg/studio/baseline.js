/**
 * [INPUT]: 每日保障时间、告警规则、模拟实例与浏览器本地时间。
 * [OUTPUT]: 计算基线状态、告警内容和本次告警标识。
 * [POS]: 基线列表与运维监控共用。局部运行不代表整个工作流已就绪。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export const events = { warning: '临近保障时间', late: '超时未就绪', failed: '运行失败' }

export function checkBaseline(row, rows) {
  if (!row.name.trim()) return '请填写基线名称'
  if (rows.some((other) => other.id !== row.id && other.name === row.name.trim())) return '基线名称重复'
  if (!row.target) return '请选择保障对象'
  if (!/^([01]\d|2[0-3]):[0-5]\d$/.test(row.time)) return '请填写每日保障时间'
  if (row.events.includes('warning') && (!Number.isInteger(row.lead) || row.lead < 1 || row.lead > 1440))
    return '提前预警时间应为 1 至 1440 分钟的整数'
  return ''
}

export function evaluateBaseline(row, instances, now) {
  if (!row.enabled) return { status: '已暂停', tone: 'gray' }
  if (!row.target) return { status: '待配置', tone: 'gray' }
  const [hour, minute] = row.time.split(':').map(Number)
  const day = new Date(now)
  const start = day.setHours(0, 0, 0, 0)
  const deadline = day.setHours(hour, minute)
  // 实例按完成时间倒序保存。新一轮完整运行覆盖同一天的旧状态。
  const last = instances.find(
    (r) => r.target === row.target && !r.partial && r.finished >= start && r.finished <= now
  )
  if (last?.status === '成功')
    return last.finished <= deadline ? { status: '已就绪', tone: 'good' } : { status: '延迟就绪', tone: 'warn' }
  const failed = last?.status === '失败'
  const late = now >= deadline
  const near = !late && now >= deadline - row.lead * 60000
  const triggers = []
  const enabled = row.events ?? []
  if (failed && enabled.includes('failed')) triggers.push('failed')
  if (late && enabled.includes('late')) triggers.push('late')
  if (near && enabled.includes('warning')) triggers.push('warning')
  const key = triggers.length ? [deadline, ...triggers, failed ? last.id : ''].join('/') : ''
  return {
    status: failed ? '运行失败' : late ? '已超时' : near ? '即将到期' : '等待就绪',
    tone: failed || late ? 'bad' : near ? 'warn' : 'gray',
    alert: triggers.map((t) => events[t]).join('、'),
    key,
    acknowledged: !!key && row.ack === key
  }
}
