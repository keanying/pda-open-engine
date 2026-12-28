/**
 * [INPUT]: 开发任务或工作流的参数行。
 * [OUTPUT]: 统一参数类型、名称校验和环境变量文本。
 * [POS]: 编辑与提交共用校验规则，表达式原样交给调度配置。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export const types = {
  string: '文本',
  number: '数字',
  boolean: '布尔',
  date: '日期',
  time: '时间',
  'datetime-local': '日期时间',
  expression: '时间表达式'
}
export const fieldType = (type) => (['date', 'time', 'datetime-local', 'number'].includes(type) ? type : 'text')
export const envOf = (rows) =>
  rows
    .filter((p) => p.name)
    .map((p) => p.name + '=' + p.value)
    .join('\n')
export function paramError(rows = []) {
  const names = new Set()
  for (const [i, p] of rows.entries()) {
    if (!p.name) return '第 ' + (i + 1) + ' 个参数缺少名称'
    if (!/^[a-zA-Z_][\w.]*$/.test(p.name)) return '参数名以字母或下划线开头，可包含数字和点'
    if (names.has(p.name)) return '参数名重复 · ' + p.name
    names.add(p.name)
  }
  return ''
}
export function invalidParameters(doc) {
  for (const entry of [...doc.flows, ...doc.tasks]) {
    const error = paramError(entry.parameters)
    if (error) return { id: entry.id, message: entry.name + ' · ' + error }
  }
}
