/**
 * [INPUT]: PDG 类型与引擎目录、PDS 启用列表和配置版本。
 * [OUTPUT]: 解析配置，计算可用选择、首个可选值和待保存差异。
 * [POS]: PDS 设置页和 PDG 新建任务共用。不改写已有任务。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { TASK_TYPES, SQL_ENGINES } from './tasks.js'

export const policyGroups = [
  { key: 'taskTypes', title: '任务类型', items: TASK_TYPES },
  { key: 'sqlEngines', title: 'SQL 执行引擎', items: SQL_ENGINES }
]

// 配置缺失、版本不兼容时提示刷新，不能把空值当成全部启用。
export function readPolicy(raw) {
  if (!Number.isSafeInteger(raw?.revision) || raw.revision < 0) throw Error('任务配置版本无效，请重新加载')
  const data = { revision: raw.revision }
  for (const { key, items } of policyGroups) {
    const ids = raw[key]
    if (!Array.isArray(ids)) throw Error('任务配置不完整，请重新加载')
    data[key] = items.map((item) => item.id).filter((id) => ids.includes(id))
    if (data[key].length !== ids.length) throw Error('任务配置选项已变化，请刷新页面')
  }
  return data
}

export function taskChoices(policy) {
  const engines = SQL_ENGINES.filter((item) => policy.sqlEngines.includes(item.id))
  const types = TASK_TYPES.filter((item) => policy.taskTypes.includes(item.id) && (item.id !== 'sql' || engines.length))
  return { types, engines: policy.taskTypes.includes('sql') ? engines : [] }
}

// 保留仍然可用的选择，停用后按平台目录顺序重新定位。
export function chooseTask(options, current) {
  const pick = (list, id) => (list.some((item) => item.id === id) ? id : list[0]?.id || '')
  return { type: pick(options.types, current.type), engine: pick(options.engines, current.engine) }
}

export function policyChanges(saved, draft) {
  return policyGroups.flatMap(({ key, title, items }) =>
    items
      .filter(({ id }) => saved[key].includes(id) !== draft[key].includes(id))
      .map(({ id, label }) => ({ key: key + '/' + id, title, label, enabled: draft[key].includes(id) }))
  )
}
