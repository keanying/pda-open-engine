/**
 * [INPUT]: session 项目、页面路由和待定位的任务。
 * [OUTPUT]: 按项目保存打开的标签页。从运维或字段血缘定位文档。
 * [POS]: 标签页只保存标识，编辑内容来自同一份工作区。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { computed, ref, watch, nextTick } from 'vue'
import { doc, project, findDoc, notify } from './session'
import { go } from '../../../store/workspace'

let requested
export function toDev(id) {
  requested = { project: project.value.id, id }
  go('development')
}
export function useTabs() {
  const key = 'pda.pdg.tabs.' + project.value.id
  let saved
  try {
    saved = JSON.parse(sessionStorage.getItem(key))
  } catch {
    saved = null
  }
  const first = doc.value.flows[0]?.id || doc.value.tasks[0]?.id
  const ids = ref((Array.isArray(saved?.ids) ? saved.ids : [first]).filter(findDoc))
  const active = ref(ids.value.includes(saved?.active) ? saved.active : ids.value.at(-1))
  const target = computed(() => findDoc(active.value))
  const tabs = computed(() => ids.value.map(findDoc).filter(Boolean))
  const strip = ref(),
    location = ref(null)
  function reveal() {
    nextTick(() => strip.value?.querySelector('.on')?.scrollIntoView({ block: 'nearest', inline: 'nearest' }))
  }
  function open(id, anchor = null) {
    if (!findDoc(id)) {
      notify('工作流或任务已删除', true)
      return
    }
    if (!ids.value.includes(id)) ids.value.push(id)
    active.value = id
    location.value = anchor
    reveal()
  }
  function close(id) {
    const i = ids.value.indexOf(id)
    if (i < 0) return
    ids.value.splice(i, 1)
    if (id === active.value) {
      active.value = ids.value[i] || ids.value.at(-1)
      location.value = null
      reveal()
    }
  }
  watch(doc, () => {
    for (const id of [...ids.value]) if (!findDoc(id)) close(id)
  })
  watch([ids, active], () => sessionStorage.setItem(key, JSON.stringify({ ids: ids.value, active: active.value })), {
    deep: true
  })
  if (requested?.project === project.value.id && requested.id) open(requested.id)
  requested = null
  return { target, active, tabs, strip, location, open, close }
}
