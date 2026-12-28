<!--
[INPUT]: HH:mm 或 HH:mm:ss 文本。seconds 启用秒列。
[OUTPUT]: 按列选择时、分、秒。支持方向键和首尾定位。
[POS]: DatePicker 的时间区。只改动待确认的钟面时间。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { pad } from './calendar.js'

const props = defineProps({ time: String, seconds: Boolean })
const emit = defineEmits(['pick'])
const root = ref()
const parts = computed(() => props.time.split(':').map(Number))
const units = computed(() => (props.seconds ? ['时', '分', '秒'] : ['时', '分']))
function align() {
  for (const el of root.value.querySelectorAll('[aria-selected="true"]')) {
    const list = el.parentNode
    list.scrollTop = el.offsetTop - (list.clientHeight - el.offsetHeight) / 2
  }
}
function pick(column, value) {
  const result = parts.value.slice(0, units.value.length)
  result[column] = value
  emit('pick', result.map(pad).join(':'))
}
function focus(column = 0) {
  root.value.querySelectorAll('[aria-selected="true"]')[column]?.focus({ preventScroll: true })
}
function key(event, column) {
  const key = event.key
  if (!['ArrowUp', 'ArrowDown', 'ArrowLeft', 'ArrowRight', 'Home', 'End'].includes(key)) return
  event.preventDefault()
  if (key === 'ArrowLeft' || key === 'ArrowRight') return focus(column + (key === 'ArrowLeft' ? -1 : 1))
  const count = column ? 60 : 24
  const index = (parts.value[column] + (key === 'ArrowUp' ? -1 : 1) + count) % count
  pick(column, key === 'Home' ? 0 : key === 'End' ? count - 1 : index)
  nextTick(() => focus(column))
}
onMounted(() => nextTick(align))
watch(() => props.time, align, { flush: 'post' })
defineExpose({ focus })
</script>

<template>
  <div ref="root" class="time-columns">
    <div v-for="(unit, i) in units" :key="unit">
      <div class="time-label">{{ unit }}</div>
      <div role="listbox" :aria-label="unit" @keydown="key($event, i)">
        <button
          v-for="n in i === 0 ? 24 : 60"
          :key="n"
          type="button"
          role="option"
          :aria-selected="parts[i] === n - 1"
          :tabindex="parts[i] === n - 1 ? 0 : -1"
          @click="pick(i, n - 1)"
        >
          {{ pad(n - 1) }}
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.time-columns {
  display: flex;
  padding: 0.65rem 0.4rem;
  gap: 0.15rem;
  text-align: center;
}
.time-label {
  padding: 0.35rem;
  font-weight: 600;
  color: #475569;
}
[role='listbox'] {
  width: 4.2rem;
  height: calc(7 * var(--unit-height));
  --unit-height: clamp(26px, 4.4vh, 2.3rem);
  position: relative;
  overflow: auto;
  overscroll-behavior: contain;
  scrollbar-width: thin;
  scrollbar-color: #dddfea transparent;
}
button {
  width: 100%;
  height: var(--unit-height);
  display: block;
  border-radius: 5px;
  outline-offset: -2px;
}
button:hover {
  background: #f4f5f8;
}
[aria-selected='true'] {
  color: #484ae1;
  font-weight: 600;
  background: #e9ebff;
}
</style>
