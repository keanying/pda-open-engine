/**
 * [INPUT]: 上线单、登录人的上线审批及发布权限和当前操作环境。
 * [OUTPUT]: 按事件生成审批链路，计算当前处理人、可用动作与搜索结果。
 * [POS]: PDS 列表与详情共享展示规则。审批权限由服务端复核。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { can } from '../../store/identity.js'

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
    review: target && ticket.status === 'pending' && can('approveRelease',user),
    publish:
      target &&
      ticket.status === 'approved' &&
      can('publish',user) &&
      !!ticket.events?.length &&
      ticket.events.at(-1).user !== user.id
  }
}
export function handlerNames(ticket) {
  if (!['pending', 'approved'].includes(ticket.status)) return '—'
  return ticket.handlers?.map((person) => person.name).join('、') || '暂无可处理人'
}

export function approvalSteps(ticket) {
  const events = ticket.events || []
  const waiting = ticket.status === 'pending' || ticket.status === 'approved'
  const nodes = events.map((event) => ({
    title: { submit: '提交', approve: '审批', reject: '审批', deploy: '发布', withdraw: '撤回' }[event.action],
    state: event.action === 'reject' ? 'rejected' : event.action === 'withdraw' ? 'withdrawn' : 'done',
    label: { submit: '已提交', approve: '已通过', reject: '已驳回', deploy: '已发布', withdraw: '已撤回' }[event.action],
    name: event.name,
    stage: event.stage,
    time: event.time,
    comment: event.comment
  }))
  if (waiting) {
    nodes.push({
      title: ticket.status === 'pending' ? '审批' : '发布',
      state: ticket.handlers?.length ? 'current' : 'blocked',
      label: labels[ticket.status],
      name: handlerNames(ticket),
      stage: ticket.target,
      hint: !ticket.handlers?.length ? '请联系平台管理员配置独立处理人' : ticket.handlers.length > 1 ? '任一人处理' : ''
    })
  }
  if (nodes.length < 3) {
    nodes.push({ title: '发布', stage: ticket.target, state: 'inactive', label: waiting ? '待审批通过' : '已终止' })
  }
  return nodes
}

export function filterTickets(list, term, status) {
  const query = term.toLowerCase().trim()
  return list.filter(
    (row) =>
      (!status || row.status === status) &&
      [row.id, row.reason, row.name, row.applicant, ...(row.handlers || []).flatMap((u) => [u.id, u.name])]
        .join(' ')
        .toLowerCase()
        .includes(query)
  )
}
