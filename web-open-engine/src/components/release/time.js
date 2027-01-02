/**
 * [INPUT]: 毫秒时间戳与上线单冻结的来源时区。
 * [OUTPUT]: 按来源时区显示时间。旧记录沿用浏览器时区。无法识别时区时标明 UTC。
 * [POS]: PDG 运行依据和 PDS 申请、审批记录共用。排序仍使用原时间戳。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export function timeOf(value, timezone, showZone = false) {
  const date = new Date(value)
  if (!Number.isFinite(date.getTime())) return '—'
  try {
    const text = date.toLocaleString('zh-CN', { hour12: false, timeZone: timezone || undefined })
    return showZone ? text + ' · ' + (timezone || '本机时间') : text
  } catch {
    return date.toISOString().slice(0, 19).replace('T', ' ') + ' UTC'
  }
}
