/**
 * [INPUT]: 上线单、服务端核验结果、账号权限和当前操作环境。
 * [OUTPUT]: 按事件生成审批链路。驳回后保留意见并终止后续步骤。分别计算操作资格、运行依据、受阻原因与搜索结果。
 * [POS]: PDS 列表与详情共享展示规则。审批权限由服务端复核。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { can } from '../../store/identity.js'
import { stageName } from '../../store/pdgEnvironment.js'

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

// 身份和环境决定操作入口。核验失败时保留入口和原因，不影响驳回及撤回。
export function releaseDecision(ticket, detail, user, stage) {
  const allowed = available(ticket, user, stage)
  const primary = allowed.review ? 'approve' : allowed.publish ? 'deploy' : ''
  const label = allowed.review ? '审批通过' : allowed.publish ? '发布到' + stageName[ticket.target] : '关闭'
  const pending = ticket.status === 'pending'
  const check = detail.manifest.verification || (pending ? detail.recheck : ticket.reviewVerification)
  const proof = Array.isArray(check?.runs) && check.runs.length ? check : null
  const result = { ...allowed, primary, label, proof, rechecked: !!proof && !detail.manifest.verification, reason: '' }
  if (!pending && ticket.status !== 'approved') return result
  if (detail.checkUnavailable) {
    result.reason = '暂时无法核验运行记录，请稍后重新打开上线单。'
    return result
  }
  const issue = detail.blocked || (!proof && '缺少提交前的整体运行依据')
  if (issue) {
    result.reason = `${issue}。请${ticket.name || '提交人'}在${stageName[ticket.source]}环境撤回，重新预检并提交。`
  }
  return result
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
