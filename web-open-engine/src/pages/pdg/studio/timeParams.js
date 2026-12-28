/**
 * [INPUT]: 日期、时间或日期时间参数及本次调度的本地时间。calendar.js 校验固定值。
 * [OUTPUT]: 提供可选格式、偏移单位、参数校验和取值。兼容已有业务日表达式。
 * [POS]: 参数预览、模拟运行和数据查询共用换日规则。保存时保留相对值。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { normalizeTemporal, nowParts } from '../../../components/base/calendar.js'

const days = { day: '天', week: '周', month: '月' }
const times = { hour: '小时', minute: '分钟', second: '秒' }
export const units = { date: days, time: times, 'datetime-local': { ...days, ...times } }
export const formats = {
  date: ['yyyy-MM-dd', 'yyyyMMdd', 'yyyy/MM/dd', 'yyyy-MM', 'yyyyMM'],
  time: ['HH:mm:ss', 'HH:mm', 'HHmmss', 'HHmm'],
  'datetime-local': ['yyyy-MM-dd HH:mm:ss', 'yyyyMMddHHmmss', 'yyyy-MM-dd HH:mm', 'yyyy/MM/dd HH:mm:ss']
}
const offset = /^T([+-]\d+)?$/i
export const isTemporal = (type) => Object.hasOwn(formats, type)
export const defaultUnit = (type) => (type === 'time' ? 'hour' : 'day')

// 按本地日历偏移。月底移到较短的月份时，取该月最后一天。
function shifted(now, n, unit) {
  const d = new Date(now)
  switch (unit) {
    case 'month': {
      const day = d.getDate()
      d.setMonth(d.getMonth() + n + 1, 0)
      d.setDate(Math.min(day, d.getDate()))
      break
    }
    case 'hour':
      d.setHours(d.getHours() + n)
      break
    case 'minute':
      d.setMinutes(d.getMinutes() + n)
      break
    case 'second':
      d.setSeconds(d.getSeconds() + n)
      break
    default:
      d.setDate(d.getDate() + n * (unit === 'week' ? 7 : 1))
  }
  return d
}
function formatParts({ day = '', time = '' }, format) {
  const [yyyy, MM, dd] = day.split('-')
  const [HH, mm, ss] = time.split(':')
  const fields = { yyyy, MM, dd, HH, mm, ss }
  return format.replace(/yyyy|MM|dd|HH|mm|ss/g, (key) => fields[key])
}
function formatDate(date, format) {
  return Number.isFinite(date.getTime()) ? formatParts(nowParts(date), format) : ''
}
export function resolveDate(value, now = new Date()) {
  return String(value ?? '').replace(/\$\[(yyyy-?MM-?dd)([+-]\d+)?\]/g, (_, format, step) =>
    formatDate(shifted(now, Number(step || 0), 'day'), format)
  )
}
export function resolveParameter(p, now = new Date()) {
  if (p.type === 'expression') {
    const match = offset.exec(String(p.value).trim())
    return match ? formatDate(shifted(now, Number(match[1] || 0), 'day'), 'yyyy-MM-dd') : resolveDate(p.value, now)
  }
  if (!isTemporal(p.type)) return p.value
  const format = p.format || formats[p.type][0]
  if (p.relative) {
    const match = offset.exec(String(p.value).trim())
    if (!match) return ''
    return formatDate(shifted(now, Number(match[1] || 0), p.unit || defaultUnit(p.type)), format)
  }
  if (!p.format || !p.value) return p.value
  // 固定值不经浏览器时区转换。夏令时跳过的小时也按用户输入预览。
  const fixed = normalizeTemporal(p.value, p.type, true)
  if (!fixed) return ''
  const [day, time] = fixed.split('T')
  return formatParts(p.type === 'time' ? { time: fixed } : { day, time }, format)
}
export function timeError(p) {
  const value = String(p.value).trim()
  const typedOffset = p.type === 'expression' && /^T\s*[+-]/i.test(value)
  if ((typedOffset || (isTemporal(p.type) && p.relative)) && !offset.test(value))
    return '偏移量请填 T、T+1 或 T-1 等整数形式'
  if (!isTemporal(p.type)) return ''
  if (p.format && !formats[p.type].includes(p.format)) return '请选择有效的时间格式'
  if (p.relative && p.unit && !Object.hasOwn(units[p.type], p.unit)) return '请选择有效的时间单位'
  if ((p.relative || p.format) && !resolveParameter(p)) return '请填写有效的日期或时间'
  return ''
}
