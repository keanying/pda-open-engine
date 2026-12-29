/**
 * [INPUT]: PDS 上线单的操作环境、单据状态和测试账号。
 * [OUTPUT]: 核对提交、审批和发布分权、候选人、链路终态和列表筛选。
 * [POS]: 与后端 Ticket.Transition 的校验保持一致。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */

import test from 'node:test'
import assert from 'node:assert/strict'
import { available, filterTickets, handlerNames, approvalSteps } from '../src/modules/pds/tickets.js'

const actor = (id) => ({ id, roles: ['developer', 'reviewer', 'publisher'] })
const ticket = {
  id: 'REL01',
  source: 'pre',
  target: 'prod',
  name: '林晓',
  applicant: 'author',
  status: 'pending',
  reason: '门店指标调整',
  events: [{ user: 'author' }]
}
const none = { withdraw: false, review: false, publish: false }

test('上线单只能由本人在源环境撤回，由其他审批人在目标环境审批', () => {
  assert.deepEqual(available(ticket, actor('author'), 'pre'), { ...none, withdraw: true })
  assert.deepEqual(available(ticket, actor('author'), 'prod'), none)
  assert.deepEqual(available(ticket, actor('reviewer'), 'pre'), none)
  assert.deepEqual(available(ticket, actor('reviewer'), 'prod'), { ...none, review: true })
  assert.deepEqual(available(ticket, { id: 'reader', roles: ['viewer'] }, 'prod'), none)
})

test('审批通过后需要独立发布人，终态单据不可操作', () => {
  const approved = { ...ticket, status: 'approved', events: [...ticket.events, { user: 'reviewer' }] }
  assert.deepEqual(available(approved, actor('author'), 'pre'), { ...none, withdraw: true })
  assert.deepEqual(available(approved, actor('author'), 'prod'), none)
  assert.deepEqual(available(approved, actor('reviewer'), 'prod'), none)
  assert.deepEqual(available(approved, actor('publisher'), 'pre'), none)
  assert.deepEqual(available(approved, actor('publisher'), 'prod'), { ...none, publish: true })
  assert.deepEqual(available({ ...approved, events: [] }, actor('publisher'), 'prod'), none)
  for (const status of ['withdrawn', 'rejected', 'deployed']) {
    assert.deepEqual(available({ ...approved, status }, actor('author'), 'pre'), none)
    assert.deepEqual(available({ ...approved, status }, actor('publisher'), 'prod'), none)
  }
})
test('单号、提交账号、姓名和说明均可与状态筛选组合', () => {
  const rows = [ticket, { ...ticket, id: 'REL02', status: 'withdrawn' }]
  for (const term of [' rel01 ', 'Author', '林晓', '指标']) {
    assert.deepEqual(filterTickets(rows, term, 'pending'), [ticket])
  }
  assert.deepEqual(filterTickets(rows, 'rel02', 'pending'), [])
  assert.deepEqual(filterTickets(rows, '', ''), rows)
})

test('按处理人或账号搜索当前单据，提交、审批和发布依次显示实际人和目标环境', () => {
  const submit = { action: 'submit', name: '林晓', user: 'author', stage: 'pre', time: 42, comment: '变更原因' }
  const approve = { action: 'approve', name: '周敏', user: 'review', stage: 'prod', time: 56, comment: '通过' }
  const row = { ...ticket, events: [submit], handlers: [{ id: 'review', name: '周敏' }, { id: 'audit', name: '王丽' }] }
  assert.deepEqual(filterTickets([row], 'Review', 'pending'), [row])
  assert.deepEqual(filterTickets([row], '周敏', ''), [row])
  assert.equal(handlerNames(row), '周敏、王丽')
  const [first, next, end] = approvalSteps(row)
  assert.equal(first.time, 42)
  assert.equal(first.comment, '变更原因')
  assert.equal(next.hint, '任一人处理')
  assert.equal(next.stage, 'prod')
  assert.equal(next.state, 'current')
  assert.equal(end.state, 'inactive')
  assert.equal(approvalSteps({ ...row, handlers: [] })[1].state, 'blocked')
  const approved = { ...row, status: 'approved', events: [submit, approve], handlers: [{ id: 'publisher', name: '陈辰' }] }
  assert.equal(approvalSteps(approved)[2].name, '陈辰')
  const closed = { ...approved, status: 'deployed', events: [submit, approve, { action: 'deploy', name: '陈辰', stage: 'prod' }] }
  assert.equal(handlerNames(closed), '—')
  assert.deepEqual(approvalSteps(closed).map((step) => step.name), ['林晓', '周敏', '陈辰'])
  assert(approvalSteps(closed).every((step) => step.state === 'done'))
  const withdrawn = approvalSteps({ ...approved, status: 'withdrawn', events: [submit, approve, { ...submit, action: 'withdraw' }] })
  assert.deepEqual(withdrawn.map((step) => step.title), ['提交', '审批', '撤回'])
  assert.equal(withdrawn[2].stage, 'pre')
  const rejected = approvalSteps({ ...row, status: 'rejected', events: [submit, { ...approve, action: 'reject', comment: '缺少说明' }] })
  assert.equal(rejected[1].comment, '缺少说明')
  assert.equal(rejected[2].label, '已终止')
})
