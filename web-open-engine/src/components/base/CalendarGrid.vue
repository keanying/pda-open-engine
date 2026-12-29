<!--
[INPUT]: 本地 ISO 日期、今天和可选日期边界。calendar.js 提供六周日历与跨月移动。
[OUTPUT]: 切换年月或用方向键定位日期。选中有效日期后发出 pick。
[POS]: DatePicker 的日期区。浏览位置独立于已选值，切换月份不改动表单。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, nextTick, ref, watch } from 'vue'
import { monthGrid, moveDay } from './calendar.js'

const props = defineProps({ day: String, today: String, min: String, max: String })
const emit = defineEmits(['pick'])
const view = ref('days')
const grid = ref()
const cursor = ref('')
const year = computed(() => Number(cursor.value.slice(0, 4)))
const month = computed(() => Number(cursor.value.slice(5, 7)))
const firstYear = computed(() => Math.max(1, Math.min(9988, Math.floor(year.value / 12) * 12)))
const days = computed(() => monthGrid(cursor.value))
function blocked(value) {
  return !value || (!!props.min && value < props.min) || (!!props.max && value > props.max)
}
watch(
  () => props.day,
  (day) => {
    const start = day || props.today
    cursor.value = props.min && start < props.min ? props.min : props.max && start > props.max ? props.max : start
    view.value = 'days'
  },
  { immediate: true }
)

function shift(amount) {
  const step = view.value === 'years' ? 144 : view.value === 'months' ? 12 : 1
  return moveDay(cursor.value, 0, amount * step)
}
function jump(n) {
  const years = view.value === 'years'
  const delta = years ? (firstYear.value + n - 1 - year.value) * 12 : n - month.value
  cursor.value = moveDay(cursor.value, 0, delta)
  view.value = years ? 'months' : 'days'
}
async function focus() {
  await nextTick()
  grid.value?.querySelector('button[tabindex="0"]')?.focus({ preventScroll: true })
}
function key(event) {
  const delta = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: -7, ArrowDown: 7 }
  const page = { PageUp: -1, PageDown: 1 }
  if (!(event.key in delta || event.key in page)) return
  event.preventDefault()
  const next = moveDay(cursor.value, delta[event.key] || 0, page[event.key] || 0)
  if (blocked(next)) return
  cursor.value = next
  focus()
}
function select(day) {
  cursor.value = day
  emit('pick', day)
}
defineExpose({ focus })
</script>

<template>
  <div class="calendar-grid">
    <div class="calendar-head">
      <button
        type="button"
        class="op-icon"
        :aria-label="view === 'days' ? '上个月' : '上一年段'"
        :disabled="!shift(-1)"
        @click="cursor = shift(-1)"
      >
        <i class="fa-solid fa-chevron-left"></i>
      </button>
      <div class="flex items-center" aria-live="polite">
        <button
          type="button"
          class="calendar-title"
          aria-label="选择年份"
          @click="view = view === 'years' ? 'days' : 'years'"
        >
          {{ view === 'years' ? firstYear + ' – ' + (firstYear + 11) : year + ' 年' }}
        </button>
        <button
          v-if="view !== 'years'"
          type="button"
          class="calendar-title"
          aria-label="选择月份"
          @click="view = view === 'months' ? 'days' : 'months'"
        >
          {{ month }} 月
        </button>
      </div>
      <button
        type="button"
        class="op-icon"
        :aria-label="view === 'days' ? '下个月' : '下一年段'"
        :disabled="!shift(1)"
        @click="cursor = shift(1)"
      >
        <i class="fa-solid fa-chevron-right"></i>
      </button>
    </div>
    <div v-if="view === 'days'" ref="grid" class="days" @keydown="key">
      <span v-for="s in '一二三四五六日'" :key="s">{{ s }}</span>
      <button
        v-for="(d, i) in days"
        :key="i"
        type="button"
        :aria-label="d"
        :aria-pressed="d === day"
        :aria-current="d === today ? 'date' : undefined"
        :disabled="blocked(d)"
        :class="{ other: d.slice(0, 7) !== cursor.slice(0, 7) }"
        :tabindex="d === cursor ? 0 : -1"
        @click="select(d)"
      >
        {{ d ? Number(d.slice(8)) : '' }}
      </button>
    </div>
    <div v-else class="periods">
      <button
        v-for="n in 12"
        :key="n"
        type="button"
        @click="jump(n)"
        :aria-pressed="view === 'years' ? firstYear + n - 1 === year : n === month"
      >
        {{ view === 'years' ? firstYear + n - 1 : n + ' 月' }}
      </button>
    </div>
  </div>
</template>

<style scoped>
.calendar-grid {
  width: 20.5rem;
  padding: 0.65rem;
  --cell: clamp(26px, 4.4vh, 2.3rem);
}
.calendar-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0.1rem 0.3rem 0.35rem;
}
.calendar-title {
  padding: 0.24rem 0.5rem;
  border-radius: 5px;
  font-weight: 600;
}
.calendar-title:hover,
.days button:enabled:hover,
.periods button:hover {
  color: #4749d9;
  background: #eef0ff;
}
.days,
.periods {
  display: grid;
  grid-template-columns: repeat(7, minmax(0, 1fr));
  justify-items: center;
  align-items: center;
  text-align: center;
  height: calc(7 * var(--cell));
}
.days span {
  color: #8693a7;
  font-size: 0.92em;
}
.days button {
  position: relative;
  border-radius: 50%;
  width: var(--cell);
  height: var(--cell);
}
.periods {
  grid-template-columns: repeat(3, 1fr);
}
.periods button {
  border-radius: 6px;
  width: 90%;
  height: 70%;
}
.other,
.calendar-grid button:disabled {
  color: #bbc2ce;
}
.days button:disabled {
  cursor: not-allowed;
}
.days button[aria-current] {
  color: #5254e4;
  font-weight: 700;
}
.days button[aria-current]::after {
  content: '';
  position: absolute;
  bottom: 2px;
  left: calc(50% - 1.5px);
  width: 3px;
  height: 3px;
  background: currentColor;
  border-radius: 50%;
}
.calendar-grid button[aria-pressed='true']:enabled {
  color: white;
  background: #5d5fef;
}
</style>
