/**
 * [INPUT]: PDQ 当前环境的授权模型、字段选择、固定筛选与排序。
 * [OUTPUT]: 生成可复核的单条查询。简单投影保留模型来源，含筛选或排序时携带等价 SQL。
 * [POS]: 模型面板、执行与转 API 共用一次选择。后端逐表复核授权并绑定常量。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
const identifier = /^[a-zA-Z_][a-zA-Z_0-9]{0,127}$/
const quote = name => '`' + name + '`'
export const operators = ['=', '!=', '>', '>=', '<', '<=', 'LIKE', 'IS NULL', 'IS NOT NULL']
export const isUnary = op => op === 'IS NULL' || op === 'IS NOT NULL'

export function chooseModel(code, models) {
  return { code, selected: [...(models[code]?.fields || [])].slice(0,128), filters: [], order: '', desc: false }
}

function condition(rule, columns) {
  if (!columns.includes(rule.field) || !operators.includes(rule.op)) throw Error('请重新选择筛选字段和条件')
  const left = quote(rule.field) + ' ' + rule.op
  if (isUnary(rule.op)) return left
  const value = rule.value
  if (typeof value !== 'string' || !value.trim()) throw Error('请填写筛选值')
  if (rule.type === 'number' && rule.op !== 'LIKE') {
    if (!/^-?(0|[1-9][0-9]*)(\.[0-9]+)?$/.test(value) || value.replace(/[-.]/g, '').length > 38) {
      throw Error('请填写 38 位以内的整数或小数')
    }
    return left + ' ' + value
  }
  if (/[\\\r\n\0]/.test(value)) throw Error('文本条件不支持反斜线、换行和空字符')
  return left + " '" + value.replaceAll("'", "''") + "'"
}

export function modelQuery(models, draft) {
  try {
    const { code, selected, filters, order, desc } = draft
    const model = Object.hasOwn(models, code) && models[code]
    if (!model || !identifier.test(code)) throw Error('请选择已授权的数据模型')
    const columns = model.fields.filter(field => identifier.test(field))
    const fields = columns.filter(field => selected.includes(field))
    if (!fields.length || fields.length > 128) throw Error('请选择 1 至 128 个返回字段')
    if (fields.length !== selected.length) throw Error('模型字段已变化，请重新选择')
    const fixed = filters.map(rule => condition(rule, columns))
    let sql = 'SELECT ' + fields.map(quote).join(', ') + '\nFROM ' + quote(code)
    if (fixed.length) sql += '\nWHERE ' + fixed.join('\n  AND ')
    if (order) {
      if (!fields.includes(order)) throw Error('排序字段必须在返回字段中')
      sql += '\nORDER BY ' + quote(order) + (desc ? ' DESC' : ' ASC')
    }
    const native = !order && !filters.length
    return { sql, name: model.name || code, model: native ? code : '', fields, error: '' }
  } catch (e) {
    return { sql: '', error: e.message }
  }
}

// 仅对当前授权目录做编辑提示，不将物理库名或行规则写入查询文件。
export function modelTerms(models) {
  const columns = new Map()
  const terms = []
  for (const [name, model] of Object.entries(models)) {
    terms.push({ name, kind: 'table', signature: model.name || '模型' })
    for (const field of model.fields) {
      if (!columns.has(field)) columns.set(field, [])
      columns.get(field).push(name)
    }
  }
  for (const [name, owners] of columns) terms.push({ name, kind: 'property', signature: owners.join(' · ') })
  return terms
}
