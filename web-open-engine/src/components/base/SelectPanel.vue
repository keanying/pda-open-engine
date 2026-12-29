<!--
[INPUT]: v-choice 提供当前 select。选项内容、分组、选中和禁用状态均取自该控件。
[OUTPUT]: 短列表直接选择，长列表可搜索。确认后按原索引触发 input 和 change。
[POS]: App 仅挂载一个面板。PopupPanel 在表格和对话框中为它定位。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, nextTick, ref, watch } from 'vue'
import { activeSelect as source, closeSelect } from '../../directives/choice'
import PopupPanel from './PopupPanel.vue'

const list = ref()
const search = ref()
const term = ref('')
const active = ref(-1)
const options = computed(() =>
  Array.from(source.value?.options || [])
    .filter((o) => !o.hidden && !o.parentElement.hidden)
    .map((o) => ({
      index: o.index,
      label: o.label,
      group: o.parentElement.tagName === 'OPTGROUP' ? o.parentElement.label : '',
      selected: o.selected,
      disabled: o.matches(':disabled')
    }))
)
const searchable = computed(() => options.value.length >= 8 || source.value?.hasAttribute('data-searchable'))
const shown = computed(() => {
  const query = term.value.toLowerCase().trim()
  return options.value.filter((o) => (o.group + ' ' + o.label).toLowerCase().includes(query))
})
const enabled = computed(() => shown.value.filter((o) => !o.disabled))
const label = computed(
  () =>
    source.value?.getAttribute('aria-label') ||
    source.value?.labels?.[0]?.firstChild?.textContent?.trim() ||
    '选择选项'
)
const activeId = computed(() => (active.value < 0 ? undefined : 'choice-' + active.value))

watch(source, (el, old) => {
  if (el !== old) term.value = ''
})
watch(enabled, (items) => {
  active.value = (items.find((o) => o.selected) || items[0])?.index ?? -1
  reveal()
})
async function reveal() {
  await nextTick()
  list.value?.querySelector('[data-current="true"]')?.scrollIntoView({ block: 'nearest' })
}
function ready() {
  ;(search.value || list.value).focus({ preventScroll: true })
  reveal()
}
function clearSearch() {
  term.value = ''
  search.value.focus()
}
function pick(index) {
  const el = source.value
  const option = el?.options[index]
  if (!option || option.matches(':disabled')) return
  closeSelect(true)
  if (el.selectedIndex === index) return
  el.selectedIndex = index
  el.dispatchEvent(new Event('input', { bubbles: true }))
  el.dispatchEvent(new Event('change', { bubbles: true }))
}
function key(event) {
  if (event.isComposing) return
  const k = event.key
  if (k === 'Tab') return closeSelect(true)
  if (k === 'Enter' || (k === ' ' && !searchable.value)) {
    event.preventDefault()
    return pick(active.value)
  }
  if (!['ArrowDown', 'ArrowUp', 'Home', 'End'].includes(k)) return
  event.preventDefault()
  const items = enabled.value
  if (!items.length) return
  const i = items.findIndex((o) => o.index === active.value)
  const next = (i + (k === 'ArrowDown' ? 1 : -1) + items.length) % items.length
  active.value = items[k === 'Home' ? 0 : k === 'End' ? items.length - 1 : next].index
  reveal()
}
</script>

<template>
  <PopupPanel
    v-if="source"
    :anchor="source"
    class="choice-panel"
    match-width
    @ready="ready"
    @close="closeSelect"
    @keydown.stop="key"
  >
    <div v-if="searchable" class="choice-search">
      <i class="fa-solid fa-magnifying-glass" aria-hidden="true"></i>
      <input
        ref="search"
        v-model="term"
        role="combobox"
        aria-expanded="true"
        aria-controls="choice-options"
        :aria-activedescendant="activeId"
        :placeholder="source.dataset.searchable || '搜索选项'"
        aria-label="搜索选项"
        autocomplete="off"
      />
      <button v-if="term" type="button" aria-label="清空搜索" @click="clearSearch">
        <i class="fa-solid fa-circle-xmark" aria-hidden="true"></i>
      </button>
    </div>
    <div
      id="choice-options"
      ref="list"
      role="listbox"
      :aria-label="label"
      tabindex="-1"
      :aria-activedescendant="activeId"
      class="choice-list"
    >
      <template v-for="(item, i) in shown" :key="item.index">
        <div v-if="item.group && shown[i - 1]?.group !== item.group" class="choice-group">{{ item.group }}</div>
        <div
          role="option"
          :id="'choice-' + item.index"
          :aria-selected="item.selected"
          :aria-disabled="item.disabled"
          :aria-label="item.group ? item.group + ' · ' + item.label : item.label"
          class="dd-item"
          :class="{ on: item.selected }"
          :data-current="active === item.index"
          @pointermove="!item.disabled && (active = item.index)"
          @mousedown.prevent
          @click="pick(item.index)"
        >
          <UserCell v-if="source.hasAttribute('data-people') && item.label" :name="item.label" />
          <span v-else>{{ item.label }}</span>
          <i v-if="item.selected" class="fa-solid fa-check ml-auto" aria-hidden="true"></i>
        </div>
      </template>
      <p v-if="!shown.length" class="text-center text-slate-400 py-4">
        {{ term ? '没有匹配的选项' : '暂无选项' }}
      </p>
    </div>
  </PopupPanel>
</template>

<style>
select[data-choice] {
  appearance: none;
  cursor: pointer;
  text-overflow: ellipsis;
  padding-right: 1.85rem !important;
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 12 12'%3E%3Cpath d='m2.25 4.25 3.75 3.5 3.75-3.5' fill='none' stroke='%23647084' stroke-width='1.5' stroke-linecap='round' stroke-linejoin='round'/%3E%3C/svg%3E") !important;
  background-position: right 0.55rem center !important;
  background-size: 0.9rem !important;
  background-repeat: no-repeat !important;
}
select[data-choice]:disabled {
  cursor: not-allowed;
  opacity: 0.55;
}
select[data-choice][aria-expanded='true'] {
  background-color: #fff !important;
  border-color: #5d5fef !important;
}
.choice-panel {
  width: max-content;
  min-width: min(max(9rem, var(--trigger-width)), calc(100vw - 16px));
  max-width: min(max(26rem, var(--trigger-width)), calc(100vw - 16px));
  max-height: 21rem;
  padding: 4px;
}
.choice-search {
  position: sticky;
  top: -4px;
  display: flex;
  align-items: center;
  gap: 0.6rem;
  padding: 0.6rem 0.75rem;
  background: white;
  color: #8694aa;
  border-bottom: 1px solid #eeeef4;
}
.choice-search input {
  width: 0;
  flex: 1;
  outline: none;
  color: #1c1f23;
  background: transparent;
}
.choice-list {
  outline: none;
}
.choice-group {
  color: #768195;
  padding: 0.55rem 0.75rem 0.25rem;
  font-size: 0.9em;
}
.choice-list .dd-item {
  min-height: 2.35rem;
  padding: 0.45rem 0.75rem;
  scroll-margin-block: 2.7rem 0.25rem;
  cursor: pointer;
}
.choice-list .dd-item.on {
  background: #f6f6ff;
}
.choice-list .dd-item[data-current='true'] {
  background: #ebedff;
}
.choice-list .dd-item[aria-disabled='true'] {
  background: transparent;
  cursor: not-allowed;
}
</style>
