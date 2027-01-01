/**
 * [INPUT]: 受权字段、原始行、可视化定义或单聚合 SQL。
 * [OUTPUT]: 共享标签导入时保留常量原文。解析维度和筛选，按完整维度键汇总，输出分组及明细回填位置。
 * [POS]: PDT 预览和 PDD 本机调试共用。禁止执行输入的任意 SQL。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export function dimensions(grain) {
  const items = Array.isArray(grain) ? grain : String(grain || '').split(',')
  return items.map(s => s.trim()).filter(Boolean)
}

const simple = /^(?:[a-z_]\w*\.)?([a-z_]\w*)$/i
const field = s => s.trim().match(simple)?.[1]
const valid = (v) => v !== '' && v !== '—' && v != null
const numberOf = v => Number(String(v).replaceAll(',', ''))

// 拒绝不能完整解释的分组和条件。避免截掉第二个分组或忽略 OR。
export function predicates(text = '', preserveNumbers = false) {
  if (!text.trim()) return []
  const result = []
  let rest = text.trim()
  while (rest) {
    const m = rest.match(/^(?:[a-z_]\w*\.)?([a-z_]\w*)\s*(>=|<=|!=|=|>|<)\s*('(?:[^']|'')*'|-?\d+(?:\.\d+)?)(?:\s+AND\s+(?=\S)|$)/i)
    if (!m) throw Error('仅支持字段与常量比较，多个条件用 AND 连接')
    result.push({field:m[1], op:m[2], value:m[3][0] === "'" ? m[3].slice(1,-1).replaceAll("''","'") : preserveNumbers ? m[3] : Number(m[3])})
    rest = rest.slice(m[0].length)
  }
  return result
}

export function parseSql(sql, expectedTable) {
  const query = sql.trim().replace(/;$/, '').trim()
  const m = query.match(/^select\s+(.+?)\s+from\s+([a-z_]\w*)(?:\s+(?:as\s+)?a)?(?:\s+left\s+join\s+([a-z_]\w*)\s+b\s+on\s+a\.(\w+)\s*=\s*b\.(\w+))?(?:\s+where\s+(.+?))?(?:\s+group\s+by\s+(.+))?$/is)
  if (!m || (expectedTable && m[2] !== expectedTable)) return null
  const fields = m[1].split(',').map(s=>s.trim())
  const agg = fields.pop().match(/^(SUM|COUNT|AVG|MAX|MIN)\s*\(\s*(DISTINCT\s+)?((?:\w+\.)?\w+)\s*\)(?:\s+(?:as\s+)?\w+)?$/i)
  if (!agg || (agg[2] && agg[1].toUpperCase() !== 'COUNT')) return null
  const groups = m[7] ? m[7].split(',').map(field) : []
  if (groups.some(k=>!k) || new Set(groups).size !== groups.length ||
      fields.length !== groups.length || fields.some((k,i)=>field(k)!==groups[i])) return null
  const filter = m[6]?.trim() || ''
  try { predicates(filter) } catch { return null }
  return {fn:agg[2]?'COUNT_DISTINCT':agg[1].toUpperCase(), field:field(agg[3]), grain:groups.join(','), filter,
    ...(m[3]?{join:{table:m[3],key:m[4],on:m[5]}}:{})}
}

function passes(row, filters) {
  return filters.every(({field,op,value:b})=>{
    if (!valid(row[field])) return false
    const a = typeof b === 'number' ? numberOf(row[field]) : String(row[field])
    return {'=':a===b, '!=':a!==b, '>':a>b, '<':a<b, '>=':a>=b, '<=':a<=b}[op]
  })
}

function aggregate(fn, values) {
  const cells = values.filter(valid)
  if (fn === 'COUNT') return String(cells.length)
  if (fn === 'COUNT_DISTINCT') return String(new Set(cells).size)
  if (!cells.length) return '—'
  const nums = cells.map(numberOf)
  if (!nums.every(Number.isFinite)) throw Error('聚合字段必须为数值')
  let result
  if (fn === 'MAX') result = nums.reduce((a,b)=>Math.max(a,b))
  else if (fn === 'MIN') result = nums.reduce((a,b)=>Math.min(a,b))
  else if (fn === 'SUM' || fn === 'AVG') result = nums.reduce((a,b)=>a+b,0)/(fn==='AVG'?nums.length:1)
  else throw Error('不支持该聚合方式')
  return result.toLocaleString('en-US',{minimumFractionDigits:2,maximumFractionDigits:2})
}

function records(table) {
  return table.rows.map(row=>Object.fromEntries(table.fields.map(({field},i)=>[field,row[i]])))
}

export function groupMetric(spec, table, joined, accept, group = dimensions(spec.grain)) {
  const rows = records(table)
  const names = new Set(table.fields.map(f=>f.field))
  const filters = predicates(spec.filter)
  if (spec.join) {
    const {key,on} = spec.join
    if (!joined?.fields.some(f=>f.field===on) || !names.has(key)) throw Error('请确认模型关联键')
    const index = new Map()
    for (const row of records(joined)) {
      if (!valid(row[on])) continue
      if (index.has(row[on])) throw Error('关联键匹配多行，请调整维度或先汇总关联模型')
      index.set(row[on],row)
    }
    const extra = joined.fields.map(f=>f.field).filter(f=>!names.has(f))
    for (const row of rows) for (const k of extra) row[k]=index.get(row[key])?.[k]
    extra.forEach(k=>names.add(k))
  }
  for (const k of [...group,spec.field,...filters.map(f=>f.field)]) {
    if (!names.has(k)) throw Error('字段不可用，请核对授权或修改定义 · '+k)
  }
  if (new Set(group).size!==group.length) throw Error('统计维度不能重复')
  const buckets = new Map(), keys = []
  rows.forEach((row,i)=>{
    const flag = spec.fn==='FLAG'
    const tuple = flag ? [i+1] : group.map(k=>row[k])
    const key = JSON.stringify(tuple)
    keys.push(key)
    if (accept && !accept(row)) return
    const hit = passes(row,filters)
    if (!flag && !hit) return
    if (!buckets.has(key)) buckets.set(key,{tuple,values:[]})
    buckets.get(key).values.push(flag ? Number(hit) : row[spec.field])
  })
  for (const bucket of buckets.values()) {
    bucket.value = spec.fn==='FLAG'?String(bucket.values[0]):aggregate(spec.fn,bucket.values)
  }
  return {buckets,keys}
}
