/**
 * [INPUT]: 当前工作区查询版本、PDA 查询文件头和编辑器保存钩子。
 * [OUTPUT]: 按工作区恢复查询草稿、文件夹、打开的文件与历史。手动保存校验服务端版本。
 * [POS]: 与开发草稿分开存储。关闭页签不删除文件。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { computed, ref, watch, shallowRef } from 'vue'
import { mock } from '../../../mock/mock'
import { useEditorSave } from '../../../store/editorSave'
import { createSQLFile, renameSQLFile, sqlBody } from '../../../store/sqlFile'
import { project, saveSection, notify, describe, uid } from './session'
import { paramError } from './parameters'
const root = 'qroot'
const template =
  'SELECT store_id, COUNT(order_id) AS order_cnt\nFROM dwd_order_detail\nGROUP BY store_id\nORDER BY order_cnt DESC;'
function file(name, folderId, code = template) {
  return {
    id: uid(),
    name,
    type: 'sql',
    engine: 'spark',
    folderId,
    parameters: [],
    code: createSQLFile(name, mock.currentUser.name, new Date(), code)
  }
}
function fresh() {
  return {
    folders: [{ name: '查询目录', id: root, parentId: '' }],
    tasks: [file('门店订单数', root)],
    history: []
  }
}
function get(key) {
  try {
    return JSON.parse(localStorage.getItem(key))
  } catch {
    return null
  }
}
export function useQueries() {
  const p = project.value
  const key = 'pda.pdg.queries.' + p.id
  const saved = get(key),
    ui = get(key + '.ui')
  const remote = p.queries?.folders ? p.queries : fresh()
  const files = shallowRef(saved?.files || remote)
  const dirty = ref(!!saved || !p.queries?.folders),
    busy = ref(false)
  const conflict = ref(!!saved && saved.rev !== p.queryRevision)
  let version = saved?.rev ?? p.queryRevision,
    stamp = saved?.stamp
  const getTask = (id) => files.value.tasks.find((t) => t.id === id)
  const initial = files.value.tasks[0]?.id
  const opened = ref((ui?.opened || [initial]).filter(getTask))
  const id = ref(opened.value.includes(ui?.id) ? ui.id : opened.value.at(-1))
  const active = computed(() => getTask(id.value))
  const tabs = computed(() => opened.value.map(getTask).filter(Boolean))
  const saveLocal = () => {
    if (!dirty.value) return
    stamp = uid()
    localStorage.setItem(key, JSON.stringify({ rev: version, stamp, files: files.value }))
  }
  const { state, schedule, flush, reset } = useEditorSave(saveLocal, () => false)
  const status = computed(() =>
    busy.value
      ? '保存中…'
      : conflict.value
        ? '版本有冲突'
        : state.value === 'failed'
          ? '本地保存失败'
          : state.value === 'pending'
            ? '保存草稿中…'
            : dirty.value
              ? '本地草稿'
              : '已保存'
  )
  watch(
    [id, opened],
    () => localStorage.setItem(key + '.ui', JSON.stringify({ id: id.value, opened: opened.value })),
    { deep: true }
  )
  function set(next) {
    files.value = { ...files.value, ...next }
    dirty.value = true
    schedule()
  }
  function open(key) {
    if (!getTask(key)) return
    if (!opened.value.includes(key)) opened.value.push(key)
    id.value = key
  }
  function close(key) {
    const i = opened.value.indexOf(key)
    if (i === -1) return
    opened.value.splice(i, 1)
    if (id.value === key) id.value = opened.value[i] || opened.value.at(-1)
  }
  function change(patch) {
    const tasks = files.value.tasks.map((t) => (t.id === id.value ? { ...t, ...patch } : t))
    set({ tasks })
  }
  function update({ kind, item = {}, list = 'tasks', parentId, name, code }) {
    const docs = files.value[list],
      folder = list === 'folders',
      parent = folder ? 'parentId' : 'folderId'
    if (kind === 'delete') {
      if (
        folder &&
        [...files.value.folders, ...files.value.tasks].some((t) => (t.parentId || t.folderId) === item.id)
      )
        throw Error('请先移走目录下的内容')
      close(item.id)
      set({ [list]: docs.filter((r) => r.id !== item.id) })
      return
    }
    if (!name.trim()) throw Error('请输入名称')
    if (docs.some((t) => t.id !== item.id && t[parent] === parentId && t.name === name.trim()))
      throw Error('该目录已存在同名文件或文件夹')
    if (item.id) {
      const next = { ...item, name, [parent]: parentId }
      if (!folder) next.code = renameSQLFile(item.code, name)
      set({ [list]: docs.map((t) => (t.id === item.id ? next : t)) })
    } else {
      const row = folder ? { name, parentId, id: uid() } : file(name, parentId, code)
      set({ [list]: [...docs, row] })
      if (!folder) open(row.id)
    }
  }
  function restoreRun(record) {
    if (getTask(record.id)?.code === record.code) return open(record.id)
    const name = record.name + ' · 历史 ' + (files.value.tasks.length + 1)
    const next = file(name, root, sqlBody(record.code))
    next.engine = record.engine
    next.parameters = record.parameters || []
    set({ tasks: [...files.value.tasks, next] })
    open(next.id)
  }
  function remember(r) {
    set({ history: [r, ...files.value.history].slice(0, 40) })
  }
  async function save() {
    if (busy.value) return
    const snapshot = files.value
    for (const task of snapshot.tasks) {
      const error = paramError(task.parameters)
      if (error) {
        open(task.id)
        notify(task.name + ' · ' + error, true)
        return
      }
    }
    if (conflict.value) {
      notify('本地草稿和服务端版本不同，请先导出草稿再重新加载', true)
      return
    }
    flush()
    busy.value = true
    const submitted = stamp
    try {
      await saveSection('queries', snapshot)
      if (project.value?.id !== p.id) return
      version = project.value.queryRevision
      dirty.value = files.value !== snapshot
      if (!dirty.value) {
        reset()
        if (get(key)?.stamp === submitted) localStorage.removeItem(key)
      } else saveLocal()
      notify('数据查询已保存')
    } catch (e) {
      if (e.status === 409) conflict.value = true
      notify(describe(e), true)
    } finally {
      busy.value = false
    }
  }
  function discard() {
    reset()
    localStorage.removeItem(key)
    window.location.reload()
  }
  return {
    root,
    files,
    opened,
    active,
    id,
    tabs,
    busy,
    status,
    conflict,
    open,
    close,
    change,
    update,
    restoreRun,
    remember,
    save,
    discard
  }
}
