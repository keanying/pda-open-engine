/**
 * [INPUT]: client 的服务端快照、cache 的浏览器草稿与 history 的增量记录。顶栏和工作区共用 workspaceError。
 * [OUTPUT]: 开发、查询、基线和运维共享单一工作区。显式提交使用独立版本号。
 * [POS]: 页面仅持有界面状态，切页不销毁任务和模拟运行。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { computed, reactive, shallowRef, onMounted, onBeforeUnmount, toRaw } from 'vue'
import { workspaceError } from '../../../store/health'
import { loadProject, savePart, getMetadata } from './client'
import { restore, persist, clearDraft, newId } from './cache'
import { remember, replay } from './history'
import './studio.css'

export const project = shallowRef()
export const doc = shallowRef()
export const metadata = shallowRef()
export const historyState = reactive({ past: 0, future: 0 })
export const state = reactive({
  dirty: false,
  pending: false,
  submitting: false,
  localError: '',
  conflict: false,
  notice: '',
  failure: false
})
const empty = () => ({ past: [], future: [] })
let history = empty(),
  timer,
  version = 0,
  baseRevision,
  noticeTimer,
  metaRequest,
  loading
export const uid = newId
export const findDoc = (id) =>
  doc.value?.flows.find((f) => f.id === id) || doc.value?.tasks.find((t) => t.id === id)
export const taskMap = computed(() => new Map(doc.value?.tasks.map((t) => [t.id, t]) || []))
export const taskByTable = computed(() => new Map(doc.value?.tasks.map((t) => [t.table, t]) || []))
export function notify(message, failure = false) {
  clearTimeout(noticeTimer)
  state.notice = message
  state.failure = failure
  noticeTimer = setTimeout(
    () => {
      state.notice = ''
    },
    failure ? 6500 : 2700
  )
}
export function describe(e) {
  return e.status === 404 ? '数据开发服务不可用，请检查服务地址' : e.message || '操作失败'
}
export function getMeta() {
  if (!project.value?.hasMetadata) return Promise.resolve()
  return (metaRequest ??= getMetadata()
    .then((value) => (metadata.value = value))
    .catch((e) => {
      metaRequest = null
      throw e
    }))
}
function counts() {
  historyState.past = history.past.length
  historyState.future = history.future.length
}
export async function flush() {
  clearTimeout(timer)
  if (!project.value || !state.pending) return
  const current = version
  const id = project.value.id
  try {
    await persist(id, doc.value, history, baseRevision, state.dirty)
    if (current === version) {
      state.pending = false
      state.localError = ''
    }
  } catch (e) {
    state.localError = '浏览器草稿保存失败，请立即提交或导出'
    throw e
  }
}
function changed() {
  counts()
  version++
  state.dirty = true
  state.pending = true
  clearTimeout(timer)
  timer = setTimeout(() => flush().catch(() => notify(state.localError, true)), 450)
}
export function update(changes, mergeKey) {
  if (!changes.length) return
  doc.value = remember(history, doc.value, changes, mergeKey)
  changed()
}
export const put = (list, value) => ({ list, id: value.id, value })
export const remove = (list, id) => ({ list, id })
export function modify(list, id, fn, mergeKey) {
  const original = doc.value[list].find((t) => t.id === id)
  if (!original) throw Error('对象已移除')
  const value = structuredClone(original)
  fn(value)
  update([put(list, value)], mergeKey)
}
export function undo(back = true) {
  const next = replay(history, doc.value, back)
  if (next !== doc.value) {
    doc.value = next
    changed()
  }
}
async function read(fresh) {
  const p = fresh || (await loadProject())
  const saved = fresh ? {} : await restore(p.id).catch(() => ({}))
  const { workspace, ...record } = p
  const draft = saved.latest
  project.value = record
  doc.value = draft?.doc || workspace
  baseRevision = draft?.revision ?? p.revision
  state.conflict = baseRevision !== p.revision
  state.dirty = !!draft
  state.pending = false
  state.localError = ''
  history =
    saved.own?.revision === p.revision && (!draft || draft.at === saved.own.at) ? saved.own.history : empty()
  version++
  counts()
}
async function ensure() {
  if (project.value) return
  return (loading ??= read().finally(() => {
    loading = null
  }))
}
export function useProject() {
  const error = workspaceError
  const ready = computed(() => !!project.value && !!doc.value)
  async function load() {
    error.value = ''
    try {
      await ensure()
    } catch (e) {
      error.value = describe(e)
    }
  }
  const save = () => flush().catch(() => notify(state.localError, true))
  onMounted(() => {
    load()
    window.addEventListener('pagehide', save)
  })
  onBeforeUnmount(() => {
    save()
    window.removeEventListener('pagehide', save)
  })
  return { error, ready, load }
}
export async function reload() {
  const id = project.value.id
  const fresh = await loadProject()
  if (fresh.id !== id) throw Error('工作区已更换，请刷新页面')
  clearTimeout(timer)
  await clearDraft(id)
  await read(fresh)
}
export async function commit() {
  if (!project.value || state.submitting || !state.dirty) return
  if (state.conflict) {
    notify('请先导出本地草稿，再重新加载服务端版本', true)
    return
  }
  state.submitting = true
  const p = project.value,
    docAtStart = doc.value
  try {
    const result = await savePart(p.id, 'workspace', p.revision, docAtStart)
    if (project.value?.id !== p.id) return
    project.value = { ...project.value, revision: result.revision, updatedAt: result.updatedAt }
    baseRevision = result.revision
    state.dirty = doc.value !== docAtStart
    if (history.past.length) history.past.at(-1).merge = ''
    state.pending = true
    await flush()
    notify(state.dirty ? '已提交，仍有新修改' : '已提交到服务端')
  } catch (e) {
    if (project.value?.id === p.id && e.status === 409) state.conflict = true
    notify(describe(e), true)
  } finally {
    state.submitting = false
  }
}
export async function saveSection(part, data) {
  const p = project.value
  const key = part === 'queries' ? 'queryRevision' : 'opsRevision'
  const result = await savePart(p.id, part, p[key], data)
  if (project.value?.id === p.id)
    project.value = { ...project.value, [part]: toRaw(data), [key]: result[key], updatedAt: result.updatedAt }
}
export function download(name, data, type = 'application/json') {
  const a = document.createElement('a')
  a.href = URL.createObjectURL(
    new Blob([typeof data === 'string' ? data : JSON.stringify(data, null, 2)], { type })
  )
  a.download = name
  a.click()
  setTimeout(() => URL.revokeObjectURL(a.href), 1500)
}
