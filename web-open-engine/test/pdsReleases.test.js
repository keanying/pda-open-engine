/**
 * [INPUT]: PDS 上线单的操作环境、单据状态和测试账号。
 * [OUTPUT]: 核对提交、审批和发布分权，以及列表条件组合。
 * [POS]: 与后端 Ticket.Transition 的校验保持一致。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */

import test from 'node:test'
import assert from 'node:assert/strict'
import { available, filterTickets } from '../src/modules/pds/tickets.js'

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
