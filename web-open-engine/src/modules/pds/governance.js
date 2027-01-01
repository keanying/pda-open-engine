/**
 * [INPUT]: 共享角色矩阵、登录账号目录以及 PDG 操作代码。
 * [OUTPUT]: 角色表和建号预览共用模块和功能清单。切换超级管理员角色时重置数据范围。按名称、账号和角色过滤成员。按账号和申请计算安全告警。
 * [POS]: 用于 PDS 列表展示。请求的读写权限由服务端复核。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { roleLabels, featureLabels, profiles, can, identity } from '../../store/identity.js'

export const permissions = Object.fromEntries(Object.entries(profiles).map(([key, spec]) => {
  const modules = ['工作台', ...spec.modules]
  const features = spec.features.length ? spec.features.map(id => featureLabels[id]) : ['查看本人申请']
  return [key, { modules, features, scope: modules.join(' · '), rights: features.join('、') }]
}))
export const privileged = role => ['admin','superadmin','ops'].includes(role)
export const assignable = (actor = identity.user) => Object.keys(profiles).filter(role =>
  can('elevate',actor) || can('grant',actor) && !privileged(role))
export const mayManage = (row, actor = identity.user) => can('grant',actor) &&
  (can('elevate',actor) || actor.id !== row.id && !row.roles.some(privileged))

export function applyRole(draft, role) {
  const spec = profiles[role]
  const full = !!spec.fullData
  if (full || profiles[draft.roles[0]]?.fullData || role === 'ordinary') {
    Object.assign(draft.data, { allModels:full, models:[], fields:{}, rows:{}, allTags:full, tags:[], export:full, dlc:full })
  }
  draft.roles = [role]
  draft.modules = [...spec.modules]
  draft.features = [...spec.features]
  if (!spec.modules.includes('PDQ')) {
    Object.assign(draft.data, { export: false, dlc: false })
  }
}

export function filterAccounts(accounts, keyword, role) {
  const term = keyword.trim().toLowerCase()
  return accounts.filter(({ id, name, roles }) =>
    (!role || roles.includes(role)) &&
    [id, name, ...roles, ...roles.map((r) => roleLabels[r])].join(' ').toLowerCase().includes(term)
  )
}

export const auditActions = {
  'taskPolicy.update': '修改新建任务配置',
  acquire: '编辑占锁', take: '抢占编辑锁',
  submit: '提交上线单', approve: '审批通过', reject: '审批驳回', withdraw: '撤回上线单', deploy: '发布上线单',
  'oceanus.start': '启动实时作业', 'oceanus.resume': '恢复实时作业', 'oceanus.pause': '暂停实时作业',
  'oceanus.stop': '停止实时作业', 'oceanus.status': '查询作业状态'
}

// 从当前权限和未结束的申请计算待核查项，避免把过期记录当作实时告警。
export function securityAlerts(accounts, requests, now = Date.now()) {
  const result = []
  for (const row of requests) {
    const pending = row.state === 'pending'
    const expiredSoon = row.state === 'approved' && row.until > now && row.until - now <= 86400000
    const missing = pending && !row.handlers?.length
    if (!missing && !(pending && now - row.created >= 86400000) && !expiredSoon) continue
    result.push({
      key:row.id, owner:row.owner, name:row.name, request:row,
      category:missing ? '无审批人' : pending ? '待审超时' : '即将到期',
      detail:missing ? '缺少申请人以外的审批人' : pending ? '已等待至少 24 小时' : '将在 24 小时内到期'
    })
  }
  for (const user of accounts) {
    if (profiles[user.roles?.[0]]?.fullData) continue
    const data = user.data || {}
    const scopes = [data.allModels && '全部模型', data.allTags && '全部标签', data.dlc && 'DLC 查询'].filter(Boolean)
    if (scopes.length) result.push({
      key:'account:'+user.id, owner:user.id, name:user.name, category:'宽范围授权', detail:scopes.join('、')
    })
  }
  return result
}
