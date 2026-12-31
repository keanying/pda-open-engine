/**
 * [INPUT]: 登录会话返回的当前环境授权目录，不包含业务行。
 * [OUTPUT]: 安装受信模型、字段和标签元数据。缺省为空。
 * [POS]: PDS 授权与 PDT 模型同步共用目录，切换环境清空旧目录。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export const tables = []
export const labels = []
export const specs = Object.create(null)
export const tablesBySource = Object.create(null)

export function installCatalog(catalog) {
  tables.length = labels.length = 0
  for (const index of [specs, tablesBySource]) {
    for (const key of Object.keys(index)) delete index[key]
  }
  for (const [code, model] of Object.entries(catalog?.models || {})) {
    const { name, fields, level, source = '' } = model
    tables.push([name, code, source, '', '', level])
    specs[code] = { fields: fields.map(field => [field, field, '', '']), rows: [] }
    if (source) (tablesBySource[source] ||= []).push([code, name, '—', level, fields.length])
  }
  for (const [code, name] of Object.entries(catalog?.tags || {})) labels.push([name, code])
}
