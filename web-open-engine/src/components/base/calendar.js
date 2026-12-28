/**
 * [INPUT]: 本地日期或钟面时间字符串。日期时间使用 T 或空格分隔。
 * [OUTPUT]: 校验和规范化固定值，生成日历、跨月移动及本地当前时间。
 * [POS]: DatePicker 与 PDG 参数校验共用。只对年月日做日历运算，不转换业务时区。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export const pad = (n) => String(n).padStart(2, '0')
const iso = (year, month, day) => String(year).padStart(4, '0') + '-' + pad(month) + '-' + pad(day)

export function nowParts(date = new Date()) {
  return {
    day: iso(date.getFullYear(), date.getMonth() + 1, date.getDate()),
    time: [date.getHours(), date.getMinutes(), date.getSeconds()].map(pad).join(':')
  }
}

// 仅使用 UTC 做整数日期运算，避免夏令时使一天少一小时。
function calendarDate(year, month, day) {
  const d = new Date(0)
  d.setUTCFullYear(year, month - 1, day)
  return d
}

export function normalizeTemporal(input, type, seconds = false) {
  const value = String(input ?? '').trim()
  const [day, clock, extra] = type === 'time' ? [null, value] : value.split(/[T ]/)
  if (extra !== undefined) return ''
  if (type !== 'time') {
    if (!/^\d{4}-\d{2}-\d{2}$/.test(day)) return ''
    const [y, m, d] = day.split('-').map(Number)
    if (!y || m < 1 || m > 12 || d < 1 || d > calendarDate(y, m + 1, 0).getUTCDate()) return ''
    if (type === 'date') return clock === undefined ? day : ''
  }
  if (!clock || !/^([01]\d|2[0-3]):[0-5]\d(:[0-5]\d)?$/.test(clock)) return ''
  if (!seconds && clock.length > 5 && !clock.endsWith(':00')) return ''
  const normalized = seconds ? (clock.length === 5 ? clock + ':00' : clock) : clock.slice(0, 5)
  return type === 'time' ? normalized : day + 'T' + normalized
}

export function moveDay(day, days, months = 0) {
  const [y, m, d] = day.split('-').map(Number)
  const last = calendarDate(y, m + months + 1, 0).getUTCDate()
  const next = calendarDate(y, m + months, Math.min(d, last) + days)
  if (next.getUTCFullYear() < 1 || next.getUTCFullYear() > 9999) return ''
  return next.toISOString().slice(0, 10)
}

export function monthGrid(day) {
  const first = day.slice(0, 8) + '01'
  const start = (calendarDate(...first.split('-').map(Number)).getUTCDay() + 6) % 7
  return Array.from({ length: 42 }, (_, i) => moveDay(first, i - start))
}
