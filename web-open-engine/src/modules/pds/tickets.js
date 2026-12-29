/**
 * [INPUT]: 上线单、登录人和当前操作环境。
 * [OUTPUT]: 提供状态、操作名称、时间格式和可用动作。
 * [POS]: PDS 列表与详情共享展示规则。审批权限由服务端复核。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export const labels = {
  pending: '待审批',
  approved: '待发布',
  withdrawn: '已撤回',
  rejected: '已驳回',
  deployed: '已发布'
}
export const actions = { submit: '提交', approve: '通过', reject: '驳回', withdraw: '撤回', deploy: '发布' }
export const timeOf = (value) => new Date(value).toLocaleString('zh-CN', { hour12: false })

export function available(ticket, user, stage) {
  const own = ticket.applicant === user.id
  const target = stage === ticket.target && !own
  return {
    withdraw: own && stage === ticket.source && ['approved', 'pending'].includes(ticket.status),
    review: target && ticket.status === 'pending' && user.roles.includes('reviewer'),
    publish:
      target &&
      ticket.status === 'approved' &&
      user.roles.includes('publisher') &&
      !!ticket.events?.length &&
      ticket.events.at(-1).user !== user.id
  }
}
export function filterTickets(list, term, status) {
  const query = term.toLowerCase().trim()
  return list.filter(
    (row) =>
      (!status || row.status === status) &&
      [row.id, row.reason, row.name, row.applicant].join(' ').toLowerCase().includes(query)
  )
}
