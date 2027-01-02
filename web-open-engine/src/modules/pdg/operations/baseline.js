/**
 * [INPUT]: 每日保障时间、告警规则、当前执行模式的完整实例与服务端时区和时钟。
 * [OUTPUT]: 按创建环境校验基线名称。计算基线状态、告警内容和触发实例。区分失败、上游阻塞与待核对。
 * [POS]: 基线列表与运维监控共用。局部运行不代表整个工作流已就绪。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export const events = { warning: '临近保障时间', late: '超时未就绪', failed: '运行失败' }

export function checkBaseline(row, rows) {
  if (!row.name.trim()) return '请填写基线名称'
  if (rows.some((other) => other.id !== row.id && other.originStage === row.originStage && other.name === row.name.trim())) return '基线名称重复'
  if (!row.target) return '请选择保障对象'
  if (!/^([01]\d|2[0-3]):[0-5]\d$/.test(row.time)) return '请填写每日保障时间'
  if (row.events.includes('warning') && (!Number.isInteger(row.lead) || row.lead < 1 || row.lead > 1440))
    return '提前预警时间应为 1 至 1440 分钟的整数'
  return ''
}

// 将同一时区的年月日与钟点映射到可比较的数字，浏览器所在位置不参与判断。
function wallClock(zone) {
  const format = new Intl.DateTimeFormat('en-GB', {
    timeZone: zone,
    dateStyle: 'short',
    timeStyle: 'medium',
    hourCycle: 'h23'
  })
  return (stamp) => {
    const p = Object.fromEntries(format.formatToParts(stamp).map(({ type, value }) => [type, Number(value)]))
    return Date.UTC(p.year, p.month - 1, p.day, p.hour, p.minute, p.second) + (stamp % 1000)
  }
}

export function evaluateBaseline(row, instances, now, zone, mode = 'preview') {
  if (!row.enabled) return { status: '已暂停', tone: 'gray' }
  if (!row.target) return { status: '待配置', tone: 'gray' }
  const [hour, minute] = row.time.split(':').map(Number)
  const local = wallClock(zone)
  const current = local(now)
  const start = new Date(current).setUTCHours(0, 0, 0, 0)
  const deadline = start + (hour * 60 + minute) * 60000
  // 实例按完成时间倒序保存。新一轮完整运行覆盖同一天的旧状态。
  const last = instances.find(
    (r) =>
      r.target === row.target &&
      !r.partial &&
      !r.draft &&
      r.status !== '跳过' &&
      r.finished &&
      r.finished <= now &&
      local(r.finished) >= start
  )
  const source = last && { runId: last.id, finished: last.finished }
  if (last?.status === '成功')
    return local(last.finished) <= deadline
      ? { ...source, status: '已就绪', tone: 'good' }
      : { ...source, status: '延迟就绪', tone: 'warn' }
  const failure = { 失败: '运行失败', 待核对: '待核对', 上游阻塞: '上游阻塞' }[last?.status]
  const failed = !!failure
  const late = current >= deadline
  const near = !late && current >= deadline - row.lead * 60000
  const triggers = []
  const enabled = row.events ?? []
  if (failed && enabled.includes('failed')) triggers.push('failed')
  if (late && enabled.includes('late')) triggers.push('late')
  if (near && enabled.includes('warning')) triggers.push('warning')
  const key = triggers.length ? [mode, zone, deadline, ...triggers, failed ? last.id : ''].join('/') : ''
  return {
    ...source,
    status: failed ? failure : late ? '已超时' : near ? '即将到期' : '等待就绪',
    tone: failed || late ? 'bad' : near ? 'warn' : 'gray',
    alert: triggers.map((t) => t === 'failed' ? failure : events[t]).join('、'),
    key,
    acknowledged: !!key && row.ack === key
  }
}
