<!--
[INPUT]: 本地日期、时间或日期时间。seconds 控制秒精度。min 和 max 限制可选范围。
[OUTPUT]: 单日点选即生效，带时间时确认后提交。支持键入、清除与取消。
[POS]: CalendarGrid 与 TimeColumns 共用待选值。PopupPanel 负责对话框内的浮层定位。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, nextTick, ref, useId, watch } from 'vue'
import { normalizeTemporal, nowParts } from './calendar.js'
import PopupPanel from './PopupPanel.vue'
import CalendarGrid from './CalendarGrid.vue'
import TimeColumns from './TimeColumns.vue'

const props = defineProps({
  modelValue: String,
  label: { type: String, required: true },
  type: { type: String, default: 'date' },
  seconds: Boolean,
  required: Boolean,
  disabled: Boolean,
  min: String,
  max: String
})
const emit = defineEmits(['update:modelValue'])
const id = useId()
const field = ref()
const input = ref()
const calendar = ref()
const clock = ref()
const open = ref(false)
const typed = ref(null)
const day = ref('')
const time = ref('')
const today = ref('')
const hasDay = computed(() => props.type !== 'time')
const hasTime = computed(() => props.type !== 'date')
const format = computed(() =>
  [hasDay.value && 'YYYY-MM-DD', hasTime.value && (props.seconds ? 'HH:mm:ss' : 'HH:mm')].filter(Boolean).join(' ')
)
const display = (v) => (v || '').replace('T', ' ')
const normalize = (s) => normalizeTemporal(s, props.type, props.seconds)
const draft = computed(() => [hasDay.value && day.value, hasTime.value && time.value].filter(Boolean).join('T'))
const empty = computed(() => typed.value === '' && !props.required)
const error = computed(() => {
  if (empty.value) return ''
  if (typed.value !== null && !normalize(typed.value)) return '请按 ' + format.value + ' 输入'
  if (props.min && draft.value < props.min) return '不能早于 ' + display(props.min)
  if (props.max && draft.value > props.max) return '不能晚于 ' + display(props.max)
  return ''
})

function seed(value) {
  const current = nowParts()
  today.value = current.day
  const parts = value.split('T')
  day.value = (hasDay.value && parts[0]) || today.value
  time.value = (parts[hasDay.value ? 1 : 0] || '00:00:00').slice(0, props.seconds ? 8 : 5)
}
function show() {
  if (open.value || props.disabled) return
  seed(normalize(props.modelValue) || props.min || props.max || '')
  open.value = true
}
function cancel(restore = false) {
  typed.value = null
  open.value = false
  if (restore) input.value.focus({ preventScroll: true })
}
function commit(value, restore = true) {
  cancel(restore)
  if (value !== props.modelValue) emit('update:modelValue', value)
}
function confirm(restore = true) {
  if (!error.value) commit(empty.value ? '' : draft.value, restore)
}
function dismiss(escape) {
  if (escape || typed.value === null) return cancel(escape)
  if (error.value) {
    // 保留无效输入，让原生表单校验阻止提交上一次的值。
    open.value = false
    return
  }
  confirm(false)
}
function edit(event) {
  show()
  typed.value = event.target.value
  const value = normalize(typed.value)
  if (value) seed(value)
}
function choose(date) {
  typed.value = null
  day.value = date
  if (!hasTime.value && !error.value) commit(date)
}
function chooseTime(value) {
  typed.value = null
  time.value = value
}
function now() {
  const current = nowParts()
  time.value = current.time.slice(0, props.seconds ? 8 : 5)
  choose(current.day)
}
function key(event) {
  if (event.isComposing) return
  if (event.key === 'Tab') return dismiss(false)
  if (!['Enter', 'ArrowDown'].includes(event.key)) return
  event.preventDefault()
  if (event.key === 'Enter' && open.value) {
    confirm()
    return
  }
  show()
  nextTick(() => (calendar.value || clock.value)?.focus())
}
watch([error, typed], () => input.value?.setCustomValidity(typed.value === null ? '' : error.value))
watch(
  () => [props.modelValue, props.type, props.disabled],
  () => cancel()
)
</script>

<template>
  <span class="date-picker" ref="field">
    <input
      ref="input"
      type="text"
      class="dg-input"
      :aria-label="label"
      :aria-expanded="open"
      role="combobox"
      aria-haspopup="dialog"
      :aria-controls="open ? id : undefined"
      :required="required"
      :disabled="disabled"
      :aria-invalid="(open || typed !== null) && !!error"
      :placeholder="format"
      :value="typed ?? display(modelValue)"
      autocomplete="off"
      @click.stop="show"
      @input="edit"
      @keydown="key"
      @invalid="show"
    />
    <i class="fa-regular" :class="hasDay ? 'fa-calendar' : 'fa-clock'" aria-hidden="true"></i>
    <button
      v-if="(modelValue || typed) && !required && !disabled"
      type="button"
      class="date-clear"
      :aria-label="'清除' + label"
      @click.prevent.stop="commit('')"
    >
      <i class="fa-solid fa-circle-xmark"></i>
    </button>
  </span>
  <PopupPanel
    v-if="open"
    :id="id"
    :anchor="field"
    role="dialog"
    :aria-label="label + '选择器'"
    class="date-panel"
    @close="dismiss"
    @keydown.stop
  >
    <div class="date-body">
      <CalendarGrid
        ref="calendar"
        v-if="hasDay"
        :day="day"
        :today="today"
        :min="min?.slice(0, 10)"
        :max="max?.slice(0, 10)"
        @pick="choose"
      />
      <TimeColumns
        ref="clock"
        v-if="hasTime"
        :time="time"
        :seconds="seconds"
        @pick="chooseTime"
      />
    </div>
    <p v-if="error" role="alert" class="px-3 py-1 text-rose-600">{{ error }}</p>
    <div class="date-actions">
      <button type="button" class="text-brand-600 mr-auto" @click="now">{{ hasTime ? '此刻' : '今天' }}</button>
      <template v-if="hasTime">
        <button type="button" class="minor" @click="cancel(true)">取消</button>
        <button type="button" class="primary" :disabled="!!error" @click="confirm()">确定</button>
      </template>
      <button v-else-if="!required" type="button" class="text-brand-600" @click="commit('')">清除</button>
    </div>
  </PopupPanel>
</template>

<style scoped>
.date-picker {
  display: flex;
  align-items: center;
  position: relative;
  min-width: 0;
  width: 100%;
}
.date-picker input.dg-input {
  width: 100%;
  padding-right: 2.1rem;
  text-overflow: ellipsis;
}
.date-picker input[aria-expanded='true'] {
  background-color: white;
  border-color: #5d5fef;
}
.date-picker input[aria-invalid='true'] {
  border-color: #ed5573;
}
.date-picker > i,
.date-clear {
  position: absolute;
  right: 0;
  width: 2.1rem;
  color: #737f95;
  text-align: center;
  pointer-events: none;
}
.date-clear {
  opacity: 0;
  height: 100%;
  pointer-events: auto;
}
.date-picker:has(.date-clear):is(:hover, :focus-within) > i {
  opacity: 0;
}
.date-picker:is(:hover, :focus-within) .date-clear {
  opacity: 1;
}
:global(.date-panel) {
  width: max-content;
  padding: 0;
}
.date-body {
  display: flex;
}
.date-body > * + * {
  border-left: 1px solid #edf0f5;
}
.date-actions {
  border-top: 1px solid #edf0f5;
  display: flex;
  align-items: center;
  gap: 0.55rem;
  padding: 0.6rem 0.9rem;
  position: sticky;
  bottom: 0;
  background: white;
}
.date-actions .primary:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}
</style>
