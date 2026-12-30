/**
 * [INPUT]: api/pdg 的环境快照、leases 的独占令牌、cache 的个人草稿与 history 的增量记录。兼容旧服务的节点报错。顶栏和工作区共用 workspaceError。
 * [OUTPUT]: 开发、查询、基线和运维共享工作区。创建只领取新文件的锁。修改、撤销与提交只核验已有锁。提交时合并不同对象的独立修改。
 * [POS]: 重进受控环境重新读取上线版本。协调开发草稿与冲突。导出 JSON 草稿，下载程序包时保留二进制原文。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { computed, reactive, ref, shallowRef, onMounted, onBeforeUnmount, toRaw } from 'vue'
import { workspaceError } from '../../../store/health'
import { site, applySite, developer } from '../../../store/pdgEnvironment.js'
import { loadProject, savePart, getMetadata, loadEnvironments } from '../../../api/pdg'
import { startEditing, requireLocks, leaseTokens, connectLocks, disconnectLocks, release, remoteVersion } from './leases'
import { edits, rebase } from './rebase'
import { restore, persist, clearDraft, newId } from './cache'
import { remember, replay } from './history'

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
  requireLocks(lockIds(changes), (id) => {
    const file = findDoc(id)
    if (file) return file.name
    // 草稿中已删除的文件没有目录入口。恢复草稿或撤销时仍需用户亲自占锁。
    const change = changes.find((c) => c.id === id)
    hiddenLockTarget.value = change.before || change.after
    return hiddenLockTarget.value?.name
  })
}
export async function createFile(entry, references) {
  const snapshot = doc.value
  const { id, list } = entry
  if (findDoc(id) || baseDocument[list].some((item) => item.id === id)) throw Error('文件标识已存在')
  checkLocks(references)
  const ready = await startEditing(id, () => {
    if (snapshot !== doc.value) throw Error('工作区已变化，请重新创建')
    checkLocks(references)
  }, { explicit: true })
  if (!ready) throw Error('未取得新文件的编辑锁，请重新创建')
  update([entry, ...references])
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
async function read(fresh) {
  const p = fresh || (await loadProject())
  const saved = fresh || !developer.value ? {} : await restore(p.id).catch(() => ({}))
  const { workspace, ...record } = p
  const draft = saved.latest
  hiddenLockTarget.value = null
  project.value = record
  baseDocument = draft?.base || workspace
  doc.value = draft?.doc || workspace
  baseRevision = draft?.revision ?? p.revision
  state.conflict = baseRevision !== p.revision
  if (state.conflict && draft?.base) {
    try {
      doc.value = rebase(draft.base, draft.doc, workspace)
      baseRevision = p.revision
      baseDocument = workspace
      state.conflict = false
    } catch (e) {
      notify(e.message, true)
    }
  }
  state.dirty = !!draft
  state.pending = false
  state.localError = ''
  history =
    saved.own?.revision === p.revision && (!draft || draft.at === saved.own.at) ? saved.own.history : empty()
  version++
  counts()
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
  async function load() {
    error.value = ''
    try {
      await ensure()
      if (alive) {
        await connectLocks(project.value.id)
        ready.value = true
      }
    } catch (e) {
      error.value = describe(e)
    }
  }
  const save = () => flush().catch(() => notify(state.localError, true))
  const leave = (e) => e.detail.push(flush().then(() => release([], true)))
  const hide = () => {
    save()
    disconnectLocks()
  }
  const show = (e) => {
    if (e.persisted) location.reload()
  }
  onMounted(() => {
    load()
    window.addEventListener('pagehide', hide)
    window.addEventListener('pageshow', show)
    window.addEventListener('pda-leave', leave)
  })
  onBeforeUnmount(() => {
    alive = false
    hide()
    window.removeEventListener('pagehide', hide)
    window.removeEventListener('pageshow', show)
    window.removeEventListener('pda-leave', leave)
  })
  return { error, ready, load }
}
export async function refreshBase() {
  if (state.submitting) throw Error('请等待提交完成')
  const fresh = await loadProject()
  if (fresh.id !== project.value?.id) throw Error('工作区已更换，请刷新')
  // 手动刷新、占锁与提交可同时请求工作区。迟到的旧快照不能覆盖新版本。
  if (state.submitting) throw Error('请等待提交完成')
  if (fresh.revision <= baseRevision) return
  if (state.conflict) throw Error('本地草稿已过期，请先导出或放弃修改')
  let next = fresh.workspace
  if (state.dirty) {
    try {
      next = rebase(baseDocument, doc.value, fresh.workspace)
    } catch (e) {
      if (e.status === 409) state.conflict = true
      throw e
    }
  }
  const { workspace, ...summary } = fresh
  project.value = summary
  baseRevision = fresh.revision
  baseDocument = workspace
  doc.value = next
  history = empty()
  counts()
  if (state.dirty) changed()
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
    checkLocks(edits(baseDocument, docAtStart))
    let current = docAtStart,
      rev = p.revision,
      merged = false
    if (remoteVersion.value > p.revision) {
      const fresh = await loadProject()
      current = rebase(baseDocument, current, fresh.workspace)
      rev = fresh.revision
      merged = true
    }
    let result
    try {
      result = await savePart(p.id, 'workspace', rev, current, leaseTokens())
    } catch (e) {
      if (e.status !== 409 || merged) throw e
      const fresh = await loadProject()
      current = rebase(baseDocument, docAtStart, fresh.workspace)
      result = await savePart(p.id, 'workspace', fresh.revision, current, leaseTokens())
      merged = true
    }
    if (project.value?.id !== p.id) return
    project.value = { ...project.value, revision: result.revision, updatedAt: result.updatedAt }
    baseRevision = result.revision
    state.dirty = doc.value !== docAtStart
    baseDocument = current
    if (merged) {
      doc.value = state.dirty ? rebase(docAtStart, doc.value, current) : current
      history = empty()
      counts()
    }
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
    data instanceof Blob
      ? data
      : new Blob([typeof data === 'string' ? data : JSON.stringify(data, null, 2)], { type })
  )
  a.download = name
  a.click()
  setTimeout(() => URL.revokeObjectURL(a.href), 1500)
}
