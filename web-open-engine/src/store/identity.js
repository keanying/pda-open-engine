/**
 * [INPUT]: 平台登录返回的账号、管理员姓名、角色和授权快照。浏览器只保留展示信息。
 * [OUTPUT]: 记录会话入口。判断页面访问、模型字段、标签和导出操作范围、个人草稿命名空间与离开前保存入口。
 * [POS]: 登录完成后再加载业务页面。正式账号与本机演示数据分开。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export const identity = { mode: '', user: null, service: 'pdg', accessContacts: [] }
export const roleLabels = { developer: '开发', reviewer: '审批人', publisher: '发布人', viewer: '只读', admin: '平台管理员' }
export const can = (role) => !!identity.user?.roles.includes(role)
export const rolesOf = (user) => user.roles.map((r) => roleLabels[r] || r).join(' / ')

// 首页固定开放。PDA 其余页面与每个独立模块分别授权。
export const canModule = (code, user = identity.user) => !!user?.modules?.includes(code)
export const canPage = (route, user = identity.user) =>
  route.page === 'home' || canModule(route.group, user)
export const canExport = (user = identity.user) => canModule('PDQ', user) && !!user.data?.export
export const canModel = (name, data = identity.user?.data) =>
  !identity.user || !!(data?.allModels || data?.models?.includes(name))
export const canField = (name, field, data = identity.user?.data) =>
  canModel(name, data) && (!data?.fields?.[name] || data.fields[name].includes(field))
export const canTag = (code, data = identity.user?.data) =>
  !identity.user || !!(data?.allTags || data?.tags?.includes(code))

export function scoped(key) {
  const { mode, user } = identity
  // 沿用原演示账号的本机文件和历史。
  if (!user || (mode === 'demo' && user.id === 'lin')) return key
  return 'pda.user.' + mode + ':' + user.id + ':' + key
}

export async function leaveWorkspace() {
  const tasks = []
  window.dispatchEvent(new CustomEvent('pda-leave', { detail: tasks }))
  await Promise.all(tasks)
}
