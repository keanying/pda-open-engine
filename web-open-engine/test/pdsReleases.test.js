/**
 * [INPUT]: PDS 上线单的来源环境和个人申请列表、单据状态、冻结或补验凭据和测试账号。
 * [OUTPUT]: 核对来源时区、禁止自审、本人和管理员发布、授权回收、源环境确认、阻断提示、候选人、解锁和筛选。
 * [POS]: 与后端 Ticket.Transition 的校验保持一致。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */

import test from 'node:test'
import assert from 'node:assert/strict'
import { available, releaseDecision, filterTickets, handlerNames, approvalSteps, timeOf } from '../src/modules/pds/tickets.js'

import { filterRequests, personalRequests, requestStates } from '../src/modules/pds/requests.js'

test('上线运行依据与个人列表沿用来源时区，兼容旧单与未知时区', () => {
  const created = Date.UTC(2027, 0, 2, 0, 29, 2)
  const ticket = { source: 'dev', target: 'pre', applicant: 'a', created, timezone: 'Asia/Shanghai' }
  const [row] = personalRequests([], [ticket], 'a', 'dev')
  assert.equal(row.timezone, ticket.timezone)
  assert.equal(timeOf(row.created, row.timezone, true), '2027/1/2 08:29:02 · Asia/Shanghai')
  assert.match(timeOf(created, 'America/New_York'), /2027\/1\/1 19:29:02/)
  assert.match(timeOf(created, '', true), /本机时间/)
  assert.equal(timeOf(created, 'Invalid/Unknown'), '2027-01-02 00:29:02 UTC')
})

const actor = (id) => ({ id, roles: ['developer', 'reviewer', 'publisher'] })
const ticket = {
  id: 'REL01',
  source: 'pre',
  target: 'prod',
  name: '林晓',
  applicant: 'author',
  status: 'pending',
  reason: '门店指标调整',
  events: [{ action: 'submit', stage: 'pre', user: 'author' }]
}
const approval = { action: 'approve', stage: 'prod', user: 'reviewer' }
const approved = {
  ...ticket,
  status: 'approved',
  events: [...ticket.events, approval],
  handlers: ['author', 'reviewer', 'publisher'].map((id) => ({ id }))
}
const developer = { id: 'author', roles: ['developer'], modules: ['PDG'], features: ['develop', 'pack'] }
const none = { withdraw: false, review: false, publish: false }
const proof = { source: 'pre', revision: 4, mode: 'preview', runs: [{ target: 'daily', count: 2, runId: 'run01' }] }

test('新单与原包补验成功的旧单都显示审批通过，空工作流保留结构也能审批', () => {
  const empty = { ...proof, runs: [{ target: 'empty', count: 0, empty: 1 }] }
  for (const detail of [
    { manifest: { verification: proof } },
    { manifest: {}, recheck: proof },
    { manifest: {}, recheck: empty }
  ]) {
    const d = releaseDecision(ticket, detail, actor('reviewer'), 'prod')
    assert.equal(d.primary, 'approve')
    assert.equal(d.label, '审批通过')
    assert.equal(d.reason, '')
    assert.equal(d.proof, detail.manifest.verification || detail.recheck)
    assert.equal(d.rechecked, !!detail.recheck)
  }
})

test('未匹配的旧单保留通过入口，说明具体原因、谁撤回及操作环境', () => {
  for (const detail of [
    { manifest: {} },
    { manifest: {}, recheck: { ...proof, runs: [] } },
    { manifest: {}, blocked: '原包与提交版本的内容不一致' },
    { manifest: { verification: proof }, blocked: '目标版本已变更' }
  ]) {
    const reviewer = releaseDecision(ticket, detail, actor('reviewer'), 'prod')
    assert.equal(reviewer.label, '审批通过')
    assert.equal(reviewer.primary, 'approve')
    assert(reviewer.reason.includes(detail.blocked || '缺少提交前的整体运行依据'))
    assert.match(reviewer.reason, /林晓在预发环境撤回，重新预检并提交/)
    assert(reviewer.review)
    const author = releaseDecision(ticket, detail, actor('author'), 'pre')
    assert(author.withdraw)
    assert.equal(author.primary, '')
    assert.equal(releaseDecision(ticket, detail, actor('reviewer'), 'pre').primary, '')
  }
  const busy = releaseDecision(ticket, { manifest: {}, checkUnavailable: true }, actor('reviewer'), 'prod')
  assert.match(busy.reason, /稍后重新打开/)
  assert.doesNotMatch(busy.reason, /撤回/)
})

test('发布只采用确认审批时冻结的补验依据，终态不使用详情中的临时结果', () => {
  const detail = { manifest: {}, recheck: proof }
  const publisher = actor('publisher')
  assert(releaseDecision(approved, detail, publisher, 'prod').reason)
  const saved = { ...approved, reviewVerification: proof }
  const publish = releaseDecision(saved, detail, publisher, 'prod')
  assert.equal(publish.primary, 'deploy')
  assert.equal(publish.label, '发布到生产')
  assert.equal(publish.reason, '')
  assert.equal(releaseDecision(saved, detail, actor('reviewer'), 'prod').primary, 'deploy')
  for (const status of ['withdrawn', 'rejected']) {
    const closed = releaseDecision({ ...ticket, status }, { ...detail, blocked: '旧单' }, publisher, 'prod')
    assert.equal(closed.proof, null)
    assert.equal(closed.reason, '')
    assert.equal(closed.label, '关闭')
  }
})

test('上线单只能由本人在源环境撤回，由其他审批人在目标环境审批', () => {
  assert.deepEqual(available(ticket, actor('author'), 'pre'), { ...none, withdraw: true })
  assert.deepEqual(available(ticket, actor('author'), 'prod'), none)
  assert.deepEqual(available(ticket, actor('reviewer'), 'pre'), none)
  assert.deepEqual(available(ticket, actor('reviewer'), 'prod'), { ...none, review: true })
  assert.deepEqual(available(ticket, { id: 'reader', roles: ['viewer'] }, 'prod'), none)
})

test('审批后提交人、有发布权限的审批人和其他管理员均能发布，终态不可操作', () => {
  assert.deepEqual(available(approved, actor('author'), 'pre'), { ...none, withdraw: true })
  assert.deepEqual(available(approved, developer, 'prod'), { ...none, publish: true })
  assert.deepEqual(available(approved, { id: 'reviewer', roles: ['admin'] }, 'prod'), { ...none, publish: true })
  assert.deepEqual(available(approved, { id: 'publisher', roles: ['superadmin'] }, 'prod'), { ...none, publish: true })
  assert.deepEqual(available(approved, actor('publisher'), 'pre'), none)
  assert.deepEqual(available(approved, actor('publisher'), 'prod'), { ...none, publish: true })
  assert.deepEqual(available({ ...approved, events: [] }, actor('publisher'), 'prod'), none)
  for (const status of ['withdrawn', 'rejected', 'deployed']) {
    assert.deepEqual(available({ ...approved, status }, actor('author'), 'pre'), none)
    assert.deepEqual(available({ ...approved, status }, actor('publisher'), 'prod'), none)
    assert.deepEqual(available({ ...approved, status }, developer, 'prod'), none)
  }
})

test('源环境可以发起目标发布，也能撤回。审批操作只在目标环境出现', () => {
  const detail = { manifest: { verification: proof } }
  for (const user of [developer, { id: 'reviewer', roles: ['admin'] }, { id: 'publisher', roles: ['superadmin'] }]) {
    const source = releaseDecision(approved, detail, user, 'pre')
    assert.equal(source.label, '发布到生产')
    assert.equal(source.primary, 'deploy')
    assert.equal(source.withdraw, user.id === 'author')
    assert.equal(releaseDecision(approved, detail, user, 'prod').withdraw, false)
    assert.equal(releaseDecision(approved, detail, user, 'dev').primary, '')
    assert.equal(releaseDecision(ticket, detail, user, 'pre').primary, '')
  }
  const blocked = releaseDecision(approved, { ...detail, blocked: '目标版本已变更' }, developer, 'pre')
  assert(blocked.withdraw)
  assert.match(blocked.reason, /目标版本已变更/)
  assert.equal(releaseDecision(ticket, detail, developer, 'prod').primary, '')
})

test('他人单据、授权回收、运维和缺少独立审批的单据均不放行', () => {
  for (const user of [
    { ...developer, id: 'publisher' },
    { ...developer, modules: [] },
    { ...developer, features: ['develop'] },
    { id: 'author', roles: ['admin'], modules: ['PDG'], features: ['pack', 'approveRelease'] },
    { id: 'author', roles: ['ops'] },
    { id: 'reviewer', roles: ['reviewer'] }
  ]) assert.deepEqual(available(approved, user, 'prod'), none)
  for (const change of [
    { handlers: [] },
    { handlers: [{ id: 'other' }] },
    { events: [ticket.events[0]] },
    { events: [{ ...approval, user: 'author' }] },
    { events: [{ ...approval, action: 'reject' }] },
    { events: [{ ...approval, stage: 'pre' }] }
  ]) assert.deepEqual(available({ ...approved, ...change }, developer, 'prod'), none)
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

test('驳回时审批链路终止，保留意见且不再显示撤回操作', () => {
  const row = {
    ...ticket, status: 'rejected', developmentLocked: false,
    events: [{ action: 'submit', user: 'author' }, { action: 'reject', user: 'review', comment: '补充说明' }]
  }
  const decision = releaseDecision(row, { manifest: {} }, actor('author'), 'pre')
  assert(!decision.withdraw && !decision.review && !decision.publish)
  assert.equal(decision.reason, '')
  assert.equal(handlerNames(row), '—')
  const steps = approvalSteps(row)
  assert.deepEqual(steps.map((step) => step.label), ['已提交', '已驳回', '已终止'])
  assert.equal(steps[1].comment, '补充说明')
  assert(!steps.some((step) => step.state === 'current'))
})

test('本人申请只合并当前来源环境并按提交时间排序，同名他人单不进入列表，权限通过和待发布分开筛选', () => {
  const access = { id:'REL01', kind:'model', owner:'author', created:20, state:'approved', asset:'订单', actions:[] }
  const tickets = [
    { ...ticket, status:'approved', created:30, handlers:[{ name:'李审批' }] },
    { ...ticket, id:'REL02', status:'deployed', created:10 },
    { ...ticket, id:'FROM_DEV', source:'dev', target:'pre', status:'approved', created:50 },
    { ...ticket, id:'OTHER', applicant:'other', created:40 }
  ]
  const rows = personalRequests([access], tickets, 'author', 'pre')
  assert.deepEqual(personalRequests([], tickets, 'author', 'dev').map(r => r.id), ['FROM_DEV'])
  assert.deepEqual(personalRequests([], tickets, 'author', 'prod'), [])
  assert.deepEqual(rows.map(r => [r.kind,r.state]), [['release','ready'],['model','approved'],['release','deployed']])
  assert.deepEqual(filterRequests(rows,'李审批','ready','release'), [rows[0]])
  assert.deepEqual(filterRequests(rows,'门店指标','deployed',''), [rows[2]])
  assert.deepEqual(filterRequests(rows,'开发 → 预发','',''), [])
  assert.deepEqual(filterRequests(rows,'预发 → 生产','',''), [rows[0],rows[2]])
  assert.deepEqual(filterRequests(rows,'rel01','','release'), [rows[0]])
  assert.deepEqual(filterRequests(rows,'','approved',''), [access])
  assert.equal(filterRequests(rows,'上线申请','','').length,2)
  assert.deepEqual(rows[0].actions,[])
  assert.equal(requestStates(true,'release').ready,'待发布')
  assert.equal(requestStates(true,'release').approved,undefined)
  assert.equal(requestStates(true,'').deployed,'已发布')
  assert.equal(requestStates(false,'').ready,undefined)
  assert.equal(requestStates(true,'export').deployed,undefined)
  assert.deepEqual(personalRequests([], tickets, '', 'pre'),[])
})
