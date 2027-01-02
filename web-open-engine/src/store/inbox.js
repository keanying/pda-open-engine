/**
 * [INPUT]: 本人 PDS 申请和 PDG 基线消息。申请已读保存在当前环境本机。告警已读回写服务端。
 * [OUTPUT]: 顶栏未读数、按时间合并的通知、基线与实例链接。恢复事件使用新版本。
 * [POS]: PDA 消息与工作台共用状态。PDS 读取本人申请时同步更新。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { computed, ref, shallowRef } from 'vue'
import { identity, environmentKey, canModule } from './identity.js'
import { loadRequests } from '../api/pds.js'
import { loadBaselineNotices, markBaselineNotices } from '../api/pdg.js'
import { pageUrl } from '../router/routes.js'

const key = () => environmentKey('pda.notice.' + identity.mode + ':' + identity.user.id)
function saved() {
  try {
    const data = JSON.parse(localStorage.getItem(key()) || '[]')
    return new Set(Array.isArray(data) ? data : [])
  } catch { return new Set() }
}
const read = shallowRef(saved())
export const requests = shallowRef([])
export const failure = ref('')
export const loading = ref(false)
export const pending = computed(() => requests.value.filter(r => r.state==='pending'))
export const alerts = shallowRef([])
export const alertError = ref('')
export const eventKey = r => r.kind === 'baseline' ? r.id + ':' + r.changedAt : r.id + ':' + r.state + ':' + r.trail.length
export const eventTime = r => r.kind === 'baseline' ? r.changedAt : r.state==='expired' ? r.until : r.trail.at(-1).time
export const alertUrl = (r, run = r.recoveryRun || r.runId) =>
  pageUrl('operations', identity.environment, { run, baseline: r.baseline, target: r.target })
export const notices = computed(() => requests.value.filter(r => !['pending','withdrawn'].includes(r.state))
  .concat(alerts.value).sort((a,b) => eventTime(b) - eventTime(a)))
export const isUnread = r => r.kind === 'baseline' ? !r.readAt : !read.value.has(eventKey(r))
export const unread = computed(() => notices.value.filter(isUnread).length)
export async function markRead(rows) {
  const next = new Set([...read.value,...rows.filter(r => r.kind !== 'baseline').map(eventKey)])
  read.value = next
  try {
    const keys = notices.value.map(eventKey).filter(k=>next.has(k))
    localStorage.setItem(key(),JSON.stringify(keys))
  } catch { /* 禁用本地存储时只更新当前页面。 */ }
  const seen = rows.filter(r => r.kind === 'baseline' && !r.readAt).map(({ id, changedAt }) => ({ id, changedAt }))
  while (seen.length) {
    const batch = seen.splice(0, 500)
    try {
      await markBaselineNotices(batch)
      alertVersion++
      const versions = new Map(batch.map(r => [r.id, r.changedAt]))
      alerts.value = alerts.value.map(r => versions.get(r.id) === r.changedAt ? { ...r, readAt: Date.now() } : r)
      alertError.value = ''
    } catch (e) {
      alertError.value = e.message
      return
    }
  }
}

let alertVersion = 0
let checking
export function refreshAlerts() {
  if (!canModule('PDA') || !canModule('PDG')) return
  if (checking) return checking
  const version = alertVersion
  checking = loadBaselineNotices().then(rows => {
    if (version !== alertVersion) return
    alerts.value = rows.map(r => ({ ...r, kind: 'baseline' }))
    alertError.value = ''
  }).catch(e => {
    if (e.status === 403 || e.status === 404) alerts.value = []
    alertError.value = e.status === 404 ? '' : '基线消息加载失败，' + e.message
  }).finally(() => { checking = null })
  return checking
}

let generation = 0
let active
export function syncInbox(rows) {
  generation++
  requests.value = rows
  failure.value = ''
}
export function refreshInbox() {
  if (active) return active
  const start = generation
  loading.value = true
  const approvals = loadRequests().then(rows => {
    if (start===generation) syncInbox(rows)
  }).catch(e => {
    if (start===generation) failure.value = e.message
  })
  active = Promise.all([approvals, refreshAlerts()]).finally(() => {
    active = null
    loading.value = false
  })
  return active
}
