/**
 * [INPUT]: api/pdg 的工作区、leases 的云端版本和编辑锁、cache 的个人草稿、history 的增量记录和 submit 的提交结果。
 * [OUTPUT]: 独立同步新增文件与画布成员。向运维页提供已提交的保障对象和调度对象。刷新时保留不冲突的草稿并清理过期撤销记录。
 * [POS]: 协调开发草稿、锁和服务端版本。开发同步不替换查询和运维版本。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { computed, reactive, ref, shallowRef, onMounted, onBeforeUnmount, toRaw } from 'vue'
import { workspaceError } from '../../../store/health'
import { site, applySite, developer } from '../../../store/pdgEnvironment.js'
import { loadProject, savePart, getMetadata, loadEnvironments } from '../../../api/pdg'
import { requireFlowAccess, requireLocks, connectLocks, disconnectLocks, release, remoteVersion, pollLocks } from './leases'
import { submitAddition, submitDraft } from './submit.js'
import { edits, rebase } from './rebase'
import { restore, persist, clearDraft, newId } from './cache'
import { remember, replay, discardChangedHistory } from './history'

export const project = shallowRef()
export const doc = shallowRef()
export const metadata = shallowRef()
export const historyState = reactive({ past: 0, future: 0 })
export const hiddenLockTarget = shallowRef()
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
  baseDocument,
  noticeTimer,
  metaRequest,
  refreshing,
  loading
// 目录使用草稿。运维页只能按最后一次提交的对象配置规则和定位实例。
export const committed = computed(() => project.value && baseDocument)
export function findCommitted(id) {
  const data = committed.value
  return data?.flows.find((f) => f.id === id) || data?.tasks.find((t) => t.id === id)
}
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
  if (e.message?.includes('节点缺失或重复'))
    return e.message + '。请点“自检”定位问题。若未发现异常，请同步新版前后端并重启 PDG 服务'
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
    await persist(id, doc.value, history, baseRevision, state.dirty, baseDocument)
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
const lockIds = (changes) => changes.filter((c) => c.list !== 'folders').map((c) => c.id)
export function changedIds() {
  return doc.value && baseDocument ? lockIds(edits(baseDocument, doc.value)) : []
}
function checkLocks(changes) {
  requireFlowAccess(changes)
  const tasks = changes.filter((c) => c.list === 'tasks').map((c) => c.id)
  requireLocks(tasks, (id) => {
    const file = findDoc(id)
    if (file) return file.name
    // 草稿中已删除的文件没有目录入口。恢复草稿或撤销时仍需用户亲自占锁。
    const change = changes.find((c) => c.id === id)
    hiddenLockTarget.value = change.before || change.after
    return hiddenLockTarget.value?.name
  })
}
export async function addToWorkspace(entry, attachment, onAdded) {
  if (state.submitting) throw Error('请等待提交完成')
  if (state.conflict) throw Error('请先处理无法比对的本地草稿')
  const source = project.value
  state.submitting = true
  try {
    const fresh = await submitAddition(source, baseDocument, doc.value, entry, attachment)
    if (project.value?.id !== source.id) return
    await acceptWorkspace(fresh)
    // 在画布上建节点不会打开其代码，不持续占用新任务的编辑权。
    if (attachment && entry?.list === 'tasks')
      await release([entry.id]).catch((e) => notify(describe(e), true))
    onAdded?.()
  } finally {
    state.submitting = false
  }
}
export function update(changes, mergeKey) {
  if (!changes.length) return
  checkLocks(changes)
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
  const record = (back ? history.past : history.future).at(-1)?.record
  if (!record || !developer.value || state.submitting) return
  try {
    checkLocks(record)
  } catch (e) {
    notify(e.message, true)
    return
  }
  const next = replay(history, doc.value, back)
  if (next !== doc.value) {
    doc.value = next
    changed()
  }
}
// 同步完成就更新本地基线和撤销记录。刷新页面不能再次恢复被云端替换的内容。
async function checkpoint() {
  version++
  state.pending = true
  await flush().catch(() => notify(state.localError, true))
}
async function read(fresh) {
  const p = fresh || (await loadProject())
  const saved = fresh || !developer.value ? {} : await restore(p.id).catch(() => ({}))
  const { workspace, ...record } = p
  const draft = saved.latest
  const stale = draft && draft.revision !== p.revision
  // 无基线的旧格式草稿及服务端版本回退无法按文件比较，保留手动恢复入口。
  state.conflict = !!stale && (!draft.base || draft.revision > p.revision)
  hiddenLockTarget.value = null
  project.value = record
  baseDocument = workspace
  baseRevision = p.revision
  doc.value = stale && !state.conflict ? rebase(draft.base, draft.doc, workspace) : draft?.doc || workspace
  state.dirty = !!draft && (state.conflict || edits(workspace, doc.value).length > 0)
  state.pending = false
  state.localError = ''
  const own = saved.own
  const sameSnapshot = own && own.revision === (draft?.revision ?? p.revision) && (!draft || draft.at === own.at)
  history = sameSnapshot && !state.conflict ? own.history : empty()
  if (sameSnapshot && stale && !state.conflict) discardChangedHistory(history, edits(draft.base, workspace))
  version++
  counts()
  if (draft && !state.conflict && (stale || !state.dirty)) await checkpoint()
}
async function ensure() {
  if (project.value) {
    if (site.stage !== site.editor) await read(await loadProject())
    return
  }
  return (loading ??= loadEnvironments()
    .then(applySite)
    .then(() => read())
    .finally(() => {
      loading = null
    }))
}
export function useProject() {
  let alive = true
  const error = workspaceError
  const ready = ref(false)
  let syncFailed = false
  async function observeVersion(revision) {
    if (!alive || state.submitting || state.conflict || revision <= baseRevision) return
    try {
      await refreshBase()
      syncFailed = false
    } catch (e) {
      if (!alive || state.submitting) return
      if (!syncFailed) notify('云端版本同步失败，将自动重试。' + describe(e), true)
      syncFailed = true
    }
  }
  const visible = () => {
    if (!document.hidden && ready.value && site.stage === site.editor) pollLocks().catch(() => {})
  }
  async function load() {
    error.value = ''
    try {
      await ensure()
      if (alive) {
        await connectLocks(project.value.id, observeVersion)
        ready.value = true
      }
    } catch (e) {
      error.value = describe(e)
    }
  }
  const save = () => flush().catch(() => notify(state.localError, true))
  const leave = (e) => e.detail.push(flush().then(() => release([], { all: true })))
  const hide = () => {
    save()
    disconnectLocks()
  }
  const show = (e) => {
    if (e.persisted) location.reload()
  }
  onMounted(() => {
    load()
    document.addEventListener('visibilitychange', visible)
    window.addEventListener('pagehide', hide)
    window.addEventListener('pageshow', show)
    window.addEventListener('pda-leave', leave)
  })
  onBeforeUnmount(() => {
    alive = false
    hide()
    document.removeEventListener('visibilitychange', visible)
    window.removeEventListener('pagehide', hide)
    window.removeEventListener('pageshow', show)
    window.removeEventListener('pda-leave', leave)
  })
  return { error, ready, load }
}
// 新增回执和轮询快照使用同一基线，保留请求期间发生的独立修改。
async function acceptWorkspace(fresh) {
  if (fresh.revision <= baseRevision) return
  const hadDraft = state.dirty
  const next = hadDraft ? rebase(baseDocument, doc.value, fresh.workspace) : fresh.workspace
  discardChangedHistory(history, edits(baseDocument, fresh.workspace))
  counts()
  baseDocument = fresh.workspace
  baseRevision = fresh.revision
  project.value = { ...project.value, revision: fresh.revision, updatedAt: fresh.updatedAt }
  doc.value = next
  state.dirty = hadDraft && edits(baseDocument, next).length > 0
  if (hiddenLockTarget.value && !changedIds().includes(hiddenLockTarget.value.id)) hiddenLockTarget.value = null
  if (hadDraft || state.pending) await checkpoint()
}
// 同一个版本只读一次。轮询、手动刷新和进入编辑页共用同一个请求。
export async function refreshBase() {
  if (state.submitting) throw Error('请等待提交完成')
  if (state.conflict) throw Error('本地草稿无法比对，请先导出或放弃修改')
  const id = project.value.id
  if (!refreshing || refreshing.id !== id || refreshing.revision < remoteVersion.value)
    refreshing = { id, revision: remoteVersion.value, request: loadProject() }
  const pending = refreshing
  try {
    const fresh = await pending.request
    if (fresh.id !== project.value?.id || fresh.id !== id) throw Error('工作区已更换，请刷新')
    if (state.submitting) throw Error('请等待提交完成')
    // 等待更新的快照再放开编辑权限，避免抢锁后在旧内容上输入。
    if (fresh.revision < remoteVersion.value && baseRevision < remoteVersion.value) {
      if (refreshing !== pending && refreshing?.id === id) return refreshBase()
      throw Error('云端版本已更新，请稍后重试')
    }
    await acceptWorkspace(fresh)
  } finally {
    if (refreshing === pending) refreshing = undefined
  }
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
  if (!developer.value || !project.value || state.submitting || !state.dirty) return
  if (state.conflict) {
    notify('请先导出本地草稿，再重新加载服务端版本', true)
    return
  }
  state.submitting = true
  const p = project.value,
    docAtStart = doc.value
  try {
    const { result, current, written, cloud } = await submitDraft(p, baseDocument, docAtStart, (file) => {
      hiddenLockTarget.value = file
    })
    if (project.value?.id !== p.id) return
    if (cloud) discardChangedHistory(history, edits(baseDocument, cloud))
    project.value = { ...project.value, revision: result.revision, updatedAt: result.updatedAt }
    // 请求进行时还能输入。只有云端也改过的文件才放弃本地修改。
    doc.value = doc.value === docAtStart ? current : rebase(docAtStart, doc.value, current)
    baseRevision = result.revision
    baseDocument = current
    state.dirty = edits(current, doc.value).length > 0
    if (history.past.length) history.past.at(-1).merge = ''
    counts()
    await checkpoint()
    if (!state.localError) notify(written ? (state.dirty ? '已提交，仍有新修改' : '已提交到服务端') : '已同步云端版本')
  } catch (e) {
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
    data instanceof Blob
      ? data
      : new Blob([typeof data === 'string' ? data : JSON.stringify(data, null, 2)], { type })
  )
  a.download = name
  a.click()
  setTimeout(() => URL.revokeObjectURL(a.href), 1500)
}
