/**
 * [INPUT]: 单选 select 的选项、焦点和原生事件。
 * [OUTPUT]: v-choice 打开共用 SelectPanel，保留原生表单校验和 Vue 值类型。
 * [POS]: 各模块和分页共用一个选项面板。仅在打开时保留触发元素。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { shallowRef, triggerRef } from 'vue'

export const activeSelect = shallowRef(null)

export function closeSelect(focus = false) {
  const el = activeSelect.value
  if (!el) return
  el.setAttribute('aria-expanded', 'false')
  el.removeAttribute('aria-controls')
  activeSelect.value = null
  if (focus) el.focus({ preventScroll: true })
}

function toggle(event) {
  const el = event.currentTarget
  if (el.disabled || el.matches(':disabled')) return
  if (event.type === 'keydown') {
    if (!['ArrowDown', 'ArrowUp', 'Enter', ' ', 'F4'].includes(event.key)) return
    event.preventDefault()
    event.stopPropagation()
  }
  if (activeSelect.value === el) return closeSelect(true)
  closeSelect()
  el.focus({ preventScroll: true })
  el.setAttribute('aria-expanded', 'true')
  el.setAttribute('aria-controls', 'choice-options')
  activeSelect.value = el
}

// 鼠标按下时阻止系统菜单。点击事件仍支持关联的 label 和辅助技术。
function press(event) {
  if (event.button === 0) event.preventDefault()
}

export const choice = {
  mounted(el) {
    el.dataset.choice = ''
    el.setAttribute('aria-expanded', 'false')
    el.addEventListener('mousedown', press)
    el.addEventListener('click', toggle)
    el.addEventListener('keydown', toggle)
  },
  updated(el) {
    if (el !== activeSelect.value) return
    if (el.matches(':disabled')) closeSelect()
    else triggerRef(activeSelect)
  },
  beforeUnmount(el) {
    if (el === activeSelect.value) closeSelect()
    el.removeEventListener('mousedown', press)
    el.removeEventListener('click', toggle)
    el.removeEventListener('keydown', toggle)
  }
}
