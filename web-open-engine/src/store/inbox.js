/**
 * [INPUT]: 已登录账号的 PDS 本人申请列表。浏览器只保存当前环境与该账号已读的事件标识。
 * [OUTPUT]: 顶栏未读数、本人申请状态和按事件时间排列的通知。
 * [POS]: PDA 消息与工作台共用状态。PDS 读取本人申请时同步更新。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { computed, ref, shallowRef } from 'vue'
import { identity, environmentKey } from './identity.js'
import { loadRequests } from '../api/pds.js'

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
export const eventKey = r => r.id + ':' + r.state + ':' + r.trail.length
export const eventTime = r => r.state==='expired' ? r.until : r.trail.at(-1).time
export const notices = computed(() => requests.value.filter(r => !['pending','withdrawn'].includes(r.state))
  .sort((a,b) => eventTime(b) - eventTime(a)))
export const isUnread = r => !read.value.has(eventKey(r))
export const unread = computed(() => notices.value.filter(isUnread).length)
export function markRead(rows) {
  const next = new Set([...read.value,...rows.map(eventKey)])
  read.value = next
  try {
    const keys = notices.value.map(eventKey).filter(k=>next.has(k))
    localStorage.setItem(key(),JSON.stringify(keys))
  } catch { /* 禁用本地存储时只更新当前页面。 */ }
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
  active = loadRequests().then(rows => {
    if (start===generation) syncInbox(rows)
  }).catch(e => {
    if (start===generation) failure.value = e.message
  }).finally(() => {
    active = null
    loading.value = false
  })
  return active
}
