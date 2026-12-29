/**
 * [INPUT]: 统一身份返回的授权版本、内嵌模型目录、字段说明和标签编码。
 * [OUTPUT]: 按单一角色生成模块、功能和数据授权草稿和提交快照。校验模型、字段及单字段行范围。按行分隔原始值，保留值内逗号。
 * [POS]: PDS 账号列表与授权表单复用。服务端独立验证每次变更。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import specs from '../../../../shared/samples/pdq.json' with { type: 'json' }
import { profiles } from '../../store/identity.js'
import { resources } from '../../mock/resources.js'

export const sections = {
  modules: '模块权限', features: '功能授权', models: '模型权限', fields: '字段权限', rows: '行级权限', tags: '标签权限'
}
export const products = {
  PDA: '平台其他页面', PDT: '标签中心', PDQ: '即席分析', PDD: '数据服务', PDG: '数据开发'
}
export const tables = resources.models.seed.filter(([, code]) => Object.hasOwn(specs, code))
export const fieldsOf = code => specs[code]?.fields || []
export const labels = resources.definition.seed
// 只取目录元数据。优先使用字段标注的更高等级。
export const fieldCatalog = tables.flatMap(([model, code, , , ,base]) =>
  fieldsOf(code).map(([field, name, , note]) => ({
    model, code, field, name,
    level: [base, note?.match(/F[1-4]/)?.[0] || base].sort()[1],
    masked: !!note?.includes('脱敏')
  }))
)

export function editPolicy(account) {
  const { roles, modules, revision, data } = account
  const rows = Object.fromEntries(Object.entries(data.rows || {}).map(([key, rule]) =>
    [key, { field: rule.field, values: rule.values.join('\n') }]
  ))
  return {
    revision, roles: [...roles], modules: [...modules], features: [...(account.features ?? profiles[roles[0]]?.features ?? [])],
    data: {
      allModels: data.allModels, models: [...(data.models || [])],
      fields: Object.fromEntries(Object.entries(data.fields || {}).map(([key, cols]) => [key, [...cols]])),
      rows, allTags: data.allTags, tags: [...(data.tags || [])], export: data.export, dlc: data.dlc
    }
  }
}

export function toPolicy({ revision, roles, modules, features, data }) {
  if (roles.length !== 1) throw new Error('请选择一个平台角色')
  if (!modules.includes('PDQ') && (data.export || data.dlc)) throw new Error('需要 PDQ 才能授予导出或 DLC 权限')
  const models = data.allModels ? [] : data.models
  const fields = {}, rows = {}
  for (const [name, code] of tables) {
    if (!data.allModels && !models.includes(code)) continue
    const selected = data.fields[code]
    if (selected) {
      if (!selected.length) throw new Error(name + '至少选择一个可读字段，或取消该模型的授权')
      fields[code] = selected
    }
    const rule = data.rows[code]
    if (rule) {
      const values = [...new Set(rule.values.split('\n').map(v => v.trim()).filter(Boolean))]
      if (!rule.field || !values.length || values.length > 100) throw new Error('请为' + name + '设置过滤字段与 1 至 100 个允许值')
      rows[code] = { field: rule.field, values }
    }
  }
  return { revision, roles, modules, features, data: {
    ...data, models, fields, rows, tags: data.allTags ? [] : data.tags
  } }
}

export function accessSummary({ data, modules, features }, section) {
  const count = data.allModels ? tables.length : data.models?.length || 0
  switch (section) {
    case 'modules': return [modules.includes('PDA') ? 'PDA' : '工作台', ...modules.filter(code=>code!=='PDA')].join(' · ')
    case 'features': return (features?.length || 0) + ' 项功能'
    case 'models': return data.allModels ? '全部模型' : count + ' 个模型'
    case 'tags': return data.allTags ? '全部标签' : (data.tags?.length || 0) + ' 个标签'
    default: {
      if (!count) return '未授权模型'
      const limited = Object.keys(data[section] || {}).length
      return limited ? limited + ' 个模型已限定' : '已授权模型内不限'
    }
  }
}
