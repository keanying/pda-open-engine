/**
 * [INPUT]: 登录账号、环境、工作区标识、标签页会话和未提交的工作区。
 * [OUTPUT]: IndexedDB 保留草稿和本标签页的撤销栈。提交后只移除对应草稿。
 * [POS]: 自动保存只写浏览器。服务端版本由 session.js 控制。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { scoped } from '../../../store/identity.js'
const key = scoped('pda.pdg.session')
const token = sessionStorage.getItem(key) || newId()
export function newId() {
  if (crypto.randomUUID) return crypto.randomUUID()
  return Array.from(crypto.getRandomValues(new Uint8Array(16)), (n) => n.toString(16).padStart(2, '0')).join('')
}
sessionStorage.setItem(key, token)
// 跨标签页恢复的草稿只有在内容版本未变时才允许清除。
const restored = new Map()
let opening
function db() {
  return (opening ??= new Promise((resolve, reject) => {
    const req = indexedDB.open('pda.pdg.development', 1)
    req.onupgradeneeded = () => req.result.createObjectStore('documents')
    req.onsuccess = () => resolve(req.result)
    req.onerror = () => reject(req.error)
  }))
}
export async function restore(id) {
  id = scoped(id)
  const store = (await db()).transaction('documents').objectStore('documents')
  const read = (k) =>
    new Promise((resolve, reject) => {
      const req = store.get(k)
      req.onerror = () => reject(req.error)
      req.onsuccess = () => resolve(req.result)
    })
  const [own, latest] = await Promise.all([read(token + ':' + id), read('draft:' + id)])
  restored.set(id, latest && { token: latest.token, at: latest.at })
  return { own, latest }
}
function clearCurrent(store, id) {
  const saved = restored.get(id)
  const req = store.get('draft:' + id)
  req.onsuccess = () => {
    const row = req.result
    if (row && (row.token === token || (row.token === saved?.token && row.at === saved.at)))
      store.delete('draft:' + id)
  }
}
export async function persist(id, doc, history, revision, dirty, base) {
  id = scoped(id)
  const tx = (await db()).transaction('documents', 'readwrite')
  const store = tx.objectStore('documents')
  const state = { history, revision, at: Date.now() }
  store.put(state, token + ':' + id)
  if (dirty) store.put({ doc, revision, token, at: state.at, base }, 'draft:' + id)
  else clearCurrent(store, id)
  return new Promise((resolve, reject) => {
    tx.oncomplete = resolve
    tx.onabort = () => reject(tx.error || Error('浏览器未保存草稿'))
  })
}
export async function clearDraft(id, deleted = false) {
  id = scoped(id)
  const tx = (await db()).transaction('documents', 'readwrite')
  const store = tx.objectStore('documents')
  store.delete(token + ':' + id)
  if (deleted) store.delete('draft:' + id)
  else clearCurrent(store, id)
  return new Promise((resolve, reject) => {
    tx.oncomplete = resolve
    tx.onabort = () => reject(tx.error)
  })
}
