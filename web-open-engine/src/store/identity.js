/**
 * [INPUT]: 平台登录返回的账号与角色。浏览器只保留展示信息。
 * [OUTPUT]: 记录会话入口。提供账号显示、平台管理和业务角色判断、个人草稿命名空间与离开前保存入口。
 * [POS]: 登录完成后再加载业务页面。正式账号与本机演示数据分开。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export const identity = { mode: '', user: null, service: 'pdg' }
export const roleLabels = { developer: '开发', reviewer: '审批人', publisher: '发布人', viewer: '只读', admin: '平台管理员' }
export const can = (role) => !!identity.user?.roles.includes(role)
export const rolesOf = (user) => user.roles.map((r) => roleLabels[r] || r).join(' / ')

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
