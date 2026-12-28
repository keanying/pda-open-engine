/**
 * [INPUT]: 项目字段定义、查询参数与业务日期。
 * [OUTPUT]: 按字段类型生成只读演示行，展开查询文本中的调度参数。
 * [POS]: 只向浏览器查询器提供模拟数据。不会加载仓库里的真实分区。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export function resolveDate(value, now = new Date()) {
  return String(value ?? '').replace(/\$\[(yyyy-?MM-?dd)([+-]\d+)?\]/g, (_, format, step) => {
    const date = new Date(now)
    date.setDate(date.getDate() + Number(step || 0))
    const pad = (n) => String(n).padStart(2, '0')
    return [date.getFullYear(), pad(date.getMonth() + 1), pad(date.getDate())].join(format.includes('-') ? '-' : '')
  })
}
export function injectParams(code, parameters, now) {
  const vars = new Map(parameters.map((p) => [p.name, p.type === 'expression' ? resolveDate(p.value, now) : p.value]))
  return code.replace(/\$\{([\w.]+)\}/g, (raw, name) => vars.get(name) ?? raw)
}
function synthetic(c, i, now) {
  const name = c.name.toLowerCase()
  if (/phone|mobile/.test(name)) return '13*****' + String(1000 + i)
  if (/card_no|id_no|id_card|contact|email/.test(name)) return '******'
  if (/^(dt|travel_date|bizdate|part_date)$/.test(name)) return resolveDate('$[yyyyMMdd-1]', now)
  if (/time|timestamp/i.test(c.type)) return resolveDate('$[yyyy-MM-dd-1]', now) + ' 10:' + String(10 + i) + ':00'
  if (/date/i.test(c.type)) return resolveDate('$[yyyy-MM-dd-1]', now)
  if (/decimal|float|double/i.test(c.type)) return ((i + 2) * 12.35).toFixed(2)
  if (/bool/i.test(c.type)) return i % 2 ? 'true' : 'false'
  if (/int/i.test(c.type)) return String(i + 1)
  if (/status/.test(name)) return i % 5 ? 'SUCCESS' : 'REFUND'
  if (/channel/.test(name)) return ['MP', 'PC', 'H5'][i % 3]
  if (/name|desc|city/.test(name)) return '示例' + (i + 1)
  return 'DEMO_' + String(i + 1).padStart(3, '0')
}
export function sampleModel(t, now = new Date()) {
  if (!t?.columns?.length) return null
  const fields = t.columns.map((c) => ({ field: c.name }))
  const rows = Array.from({ length: 12 }, (_, i) =>
    Object.fromEntries(t.columns.map((c) => [c.name, synthetic(c, i, now)]))
  )
  return { fields, rows, model: t.cn, level: '模拟', generated: true }
}
