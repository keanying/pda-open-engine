/**
 * [INPUT]: 已恢复的环境会话、当前环境可访问的业务集合及有变更的个人记录。
 * [OUTPUT]: 挂载前加载集合。按版本成批写入。切换前等待保存。保留冲突副本，复核丢失的写入回执。
 * [POS]: 只同步服务端返回的集合。登录凭据、查询行集、密钥和编辑器草稿不进入此通道。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { ref } from 'vue'
import { identity, scoped } from './identity.js'
import { serviceRequest } from '../api/http.js'

const path = '/session/records'
const copy = rows => JSON.parse(JSON.stringify(rows))
const pending = new Map()
// 当授权暂时收回时，不重放对应集合，也不能因其他集合保存成功而删除它的本地副本。
const inactive = []
let base = null, key, timer, sending
export const recordIssue = ref('')

function remember() {
  try {
    if (pending.size || inactive.length) sessionStorage.setItem(key, JSON.stringify([...inactive, ...pending.values()]))
    else sessionStorage.removeItem(key)
    return true
  } catch {
    return false
  }
}

// 服务端 JSON 列可能重排属性。比较内容时忽略对象键顺序，保留数组顺序。
function same(a, b) {
  if (a === b) return true
  if (a === null || b === null || typeof a !== 'object' || typeof b !== 'object' || Array.isArray(a) !== Array.isArray(b)) return false
  return Object.keys(a).length === Object.keys(b).length && Object.keys(a).every(k => Object.hasOwn(b, k) && same(a[k], b[k]))
}

async function loadRecords() {
  const lists = await serviceRequest(identity.service, path, { cache: 'no-store' })
  if (!lists || typeof lists !== 'object' || Array.isArray(lists)) throw new Error('读取当前环境的业务记录失败')
  for (const [name, list] of Object.entries(lists)) {
    if (!list || list.name !== name || !Number.isSafeInteger(list.revision) || list.revision < 0 || !Array.isArray(list.rows)) {
      throw new Error('业务记录格式无效，请刷新重试')
    }
  }
  return lists
}

export async function openRecords(session) {
  if (!session.records) return
  base = await loadRecords()
  key = scoped('pda.records.pending.v1')
  let cached
  try { cached = JSON.parse(sessionStorage.getItem(key) || '[]') } catch { cached = [] }
  for (const change of Array.isArray(cached) ? cached : []) {
    if (!change || !Number.isSafeInteger(change.revision) || change.revision < 0 || !Array.isArray(change.rows)) continue
    if (!Object.hasOwn(base, change.name)) {
      inactive.push(change)
      continue
    }
    const current = base[change.name]
    // 请求成功但回执丢失时，无需重复提交。
    if (current.revision && same(current.rows, change.rows)) continue
    pending.set(change.name, change)
  }
  if (pending.size) schedule()
  else remember()
}

export function readRecords(name, fallback) {
  if (!base || !Object.hasOwn(base, name)) return fallback()
  const source = pending.get(name) || base[name]
  // 版本 0 表示从未保存过。明确删空的集合不得再次使用旧记录或样例。
  if (!source.revision && !pending.has(name)) return fallback()
  return copy(source.rows)
}

export function writeRecords(name, rows) {
  if (!base || !Object.hasOwn(base, name)) return false
  const revision = pending.get(name)?.revision ?? base[name].revision
  pending.set(name, { name, revision, rows: copy(rows) })
  remember()
  schedule()
  return true
}

function schedule() {
  clearTimeout(timer)
  timer = setTimeout(() => flushRecords().catch(() => {}), 120)
}

async function saveBatch(changes, keepalive) {
  const body = JSON.stringify({ environment: identity.environment, changes })
  try {
    return await serviceRequest(identity.service, path, {
      method: 'PUT', body, keepalive: keepalive && new Blob([body]).size < 60 * 1024,
      headers: { 'Content-Type': 'application/json' }
    })
  } catch (error) {
    if (error.status !== 409) throw error
    // 上次 PUT 可能已经提交。仅在版本和每个集合的内容都一致时确认，不覆盖其他窗口的修改。
    const actual = await loadRecords()
    const revisions = {}
    for (const item of changes) {
      const saved = actual[item.name]
      if (saved?.revision !== item.revision + 1 || !same(saved.rows, item.rows)) throw error
      revisions[item.name] = saved.revision
    }
    return revisions
  }
}

async function drain(keepalive) {
  while (pending.size) {
    const changes = [...pending.values()]
    const result = await saveBatch(changes, keepalive)
    if (changes.some(item => result?.[item.name] !== item.revision + 1)) throw new Error('保存版本未确认，请重试')
    for (const item of changes) {
      const revision = result[item.name]
      base[item.name] = { ...item, revision }
      const next = pending.get(item.name)
      if (next === item) pending.delete(item.name)
      else next.revision = revision
    }
    remember()
  }
  recordIssue.value = ''
}

export function flushRecords(keepalive = false) {
  clearTimeout(timer)
  if (!sending && pending.size) {
    sending = drain(keepalive).catch(error => {
      recordIssue.value = error.message + (remember() ? '' : '。浏览器存储不足，请先导出草稿。')
      throw error
    }).finally(() => { sending = null })
  }
  return sending || Promise.resolve()
}

export function backupRecords() {
  const a = document.createElement('a')
  const raw = JSON.stringify({ environment: identity.environment, changes: [...pending.values()] }, null, 2)
  a.href = URL.createObjectURL(new Blob([raw], { type: 'application/json' }))
  a.download = '业务记录草稿-' + identity.environment + '.json'
  a.click()
  setTimeout(() => URL.revokeObjectURL(a.href), 1000)
}

export function discardRecords() {
  if (sending || !window.confirm('将清除本窗口未同步的业务记录并重新加载当前环境。确定继续？')) return
  pending.clear()
  remember()
  location.reload()
}

export function warnUnsaved(event) {
  if (!pending.size) return
  if (remember()) {
    flushRecords(true).catch(() => {})
    return
  }
  event.preventDefault()
  event.returnValue = true
}
