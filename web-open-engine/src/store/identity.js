/**
 * [INPUT]: 平台登录返回的账号、管理员姓名、角色、有效授权和共享角色目录。浏览器只保留展示信息。
 * [OUTPUT]: 记录会话入口。判断页面、上线、API 和数据权限。识别仅增加查询权限的会话。按环境和账号隔离业务存储，在离开前保存工作区。
 * [POS]: 登录完成后再加载业务页面。正式账号与本机演示数据分开。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export const identity = { mode: '', environment:'', user: null, service: 'pdg', accessContacts: [] }
import matrix from '../../../shared/permissions.json' with { type: 'json' }

export const profiles = matrix.roles
export const featureLabels = matrix.features
export const roleLabels = Object.fromEntries(Object.entries(profiles).map(([key, spec]) => [key, spec.name]))
export const rolesOf = (user) => user.roles.map((r) => roleLabels[r] || r).join(' / ')
export const can = (feature, user = identity.user) => {
  if (user?.features) return user.features.includes(feature)
  return !!user?.roles?.some(role => profiles[role]?.features.includes(feature) ||
    (role === 'reviewer' && feature === 'approveRelease') ||
    (role === 'publisher' && ['publish', 'operate'].includes(feature)))
}

export const canModule = (code, user = identity.user) => !!user?.modules?.includes(code)
export const canCreateApi = (user = identity.user) =>
  canModule('PDD', user) && can('query', user) && can('develop', user)
export const mayApply = (user = identity.user) =>
  !!user?.roles?.length && !user.roles.includes('ops') &&
  (['PDA','PDT','PDQ'].some(m => canModule(m,user)) ||
   canModule('PDG',user) && can('requestOps',user) && !can('operate',user))
export const mayRelease = (user = identity.user) => can('approveRelease',user) || can('publish',user)
export const mayListMyReleases = (user = identity.user) =>
  mayRelease(user) || (can('pack', user) && canModule('PDG', user))
export const reviewLabel = (user = identity.user) => can('review',user) ? '权限审核' : can('approveOps',user) ? '运维审批' : '我的申请'

// 运维仅进入运维审批。其余账号保留本人记录入口。
export function canPage(route, user = identity.user) {
  if (route.page === 'home') return true
  if (!user) return false
  if (route.group !== 'PDS') return canModule(route.group, user)
  switch (route.page) {
    case 'review': return user.roles?.includes('ops') ? can('approveOps',user) : !!user.roles?.length
    case 'apply': return mayApply(user)
    case 'releases': return mayRelease(user)
    case 'audit': return can('audit',user)
    case 'revoke': return can('review',user)
    case 'taskPolicy': case 'credentials': case 'alerts': return can('system',user)
    case 'auth': case 'users': case 'roles': case 'moduleAccess': case 'modelAccess':
    case 'fieldAccess': case 'rowAccess': case 'tagAccess': case 'levels': case 'masking':
      return can('grant',user)
    default: return false
  }
}

export function securityMenu(items, user = identity.user) {
  const rows = []
  let section
  for (const item of items) {
    if (item.section) { section = item; continue }
    if (!canPage({group:'PDS',page:item.page},user)) continue
    if (section) { rows.push(section); section = null }
    if (item.page === 'review') rows.push({ ...item, label: reviewLabel(user) })
    else rows.push(item)
  }
  return rows
}
export const canExport = (user = identity.user) => canModule('PDQ', user) && !!user.data?.export && (!user.features || can('query',user))
// 仅用于已授权目录的展示。条目未登记或没有归属时不推断分享。
export const isShared = (item, user = identity.user) =>
  item.shared === true || (item.shared == null && !!user?.id && !!item.owner && item.owner !== user.id)
export const canModel = (name, data = identity.user?.data) =>
  !identity.user || !!(data?.allModels || data?.models?.includes(name))
export const canField = (name, field, data = identity.user?.data) =>
  canModel(name, data) && (!data?.fields?.[name] || data.fields[name].includes(field))
export const canTag = (code, data = identity.user?.data) =>
  !identity.user || !!(data?.allTags || data?.tags?.includes(code))

// 原地更新只接受增量。权限回收、角色变更或行范围变化须卸载旧工作区。
export function extendsQueryAccess(before, after) {
  if (!before?.id || !before.scope || !before.data || !after?.data || !after.accessExpires || !after.scope || before.scope === after.scope) return false
  for (const key of ['id','revision','roles','modules','features','operationStages']) {
    if (JSON.stringify(before[key]) !== JSON.stringify(after[key])) return false
  }
  const a = before.data, b = after.data
  if (['allModels','allTags','export','dlc'].some(k => a[k] !== b[k])) return false
  if (a.tags?.some(tag => !b.tags?.includes(tag))) return false
  const existing = a.allModels
    ? new Set([a.fields,b.fields,a.rows,b.rows].flatMap(map => Object.keys(map || {})))
    : a.models || []
  for (const key of existing) {
    if (!b.allModels && !b.models?.includes(key)) return false
    if (JSON.stringify(a.rows?.[key]) !== JSON.stringify(b.rows?.[key])) return false
    const cols = b.fields?.[key]
    if (cols && !a.fields?.[key]?.every(field => cols.includes(field))) return false
  }
  return true
}

export function accountKey(key) {
  const { mode, user } = identity
  // 沿用原演示账号的本机文件和历史。
  if (!user || (mode === 'demo' && user.id === 'lin')) return key
  return 'pda.user.' + mode + ':' + user.id + ':' + key
}

// 原有个人数据只归入开发环境，预发担任开发端时也不能继承。
export function environmentKey(key) {
  const stage = identity.environment
  return !stage || stage === 'dev' ? key : 'pda.env.' + stage + ':' + key
}
export function scoped(key) {
  return accountKey(environmentKey(key))
}

export async function leaveWorkspace() {
  const tasks = []
  window.dispatchEvent(new CustomEvent('pda-leave', { detail: tasks }))
  await Promise.all(tasks)
}
