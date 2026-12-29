<!--
[INPUT]: 只读状态同时约束表单和参数回调。任务、工作流或查询参数。parameters 校验每行。timeParams 提供时间格式和预览。v-choice 列出格式。DatePicker 编辑固定时间。
[OUTPUT]: 逐行编辑固定值和相对时间。查询页接收参数副本。其他更改写入开发草稿。
[POS]: 开发和查询的右栏。收展状态交由 Dock 保存。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, nextTick } from 'vue'
import Dock from '../shared/Dock.vue'
import { modify } from '../workspace/session'
import { listOf, isFlow } from '../development/design'
import { parameterIssues, envOf, types, fieldType } from './parameters'
import { formats, units, isTemporal, defaultUnit, resolveParameter } from './timeParams'
const props = defineProps({ target: { type: Object, required: true }, query: Boolean, readonly: Boolean })
const emit = defineEmits(['replace'])
const key = props.query ? 'pda.pdg.queryParamsPinned' : 'pda.pdg.paramsPinned'
const table = ref()
const title = computed(() => (props.query ? '查询参数' : isFlow(props.target) ? '工作流参数' : '任务参数'))
const rows = computed(() => props.target.parameters || [])
const issues = computed(() => parameterIssues(rows.value))
const error = computed(() => issues.value.find(Boolean))
const hint = computed(
  () =>
    error.value ||
    'T 代表运行时刻。T-1 往前、T+1 往后，按所选单位计算。也可使用 $[yyyyMMdd-1] 表示前一天。' +
      (props.query ? '参数随查询保存。' : '参数随开发内容提交。')
)
function edit(fn, merge) {
  if (props.readonly) return
  if (props.query) {
    const data = structuredClone(rows.value)
    fn(data)
    emit('replace', data)
    return
  }
  modify(
    listOf(props.target),
    props.target.id,
    (t) => {
      fn((t.parameters ??= []))
      t.env = envOf(t.parameters)
    },
    merge
  )
}
function change(i, k, v) {
  edit(
    (rows) => {
      const p = rows[i]
      p[k] = v
      if (k === 'type') {
        delete p.relative
        delete p.format
        delete p.unit
        p.value = v === 'boolean' ? 'true' : ''
        if (isTemporal(v)) p.format = formats[v][0]
      }
      if (k === 'relative') {
        p.value = v ? 'T' : ''
        p.format ||= formats[p.type][0]
        if (v) p.unit = defaultUnit(p.type)
        else delete p.unit
      }
    },
    'param:' + i + k
  )
}
async function add() {
  edit((rows) => rows.push({ name: '', type: 'string', value: '', desc: '' }))
  await nextTick()
  table.value?.querySelector('.param-row:last-of-type input')?.focus()
}
</script>
<template>
  <Dock class="param-rail" right :preference="key" :title="title" icon="fa-sliders">
    <template #badge>
      <i v-if="error" class="fa-solid fa-circle-exclamation param-alert" v-tip="error" :aria-label="error"></i>
      <b v-else class="dg-chip !px-1">{{ rows.length }}</b>
    </template>
    <fieldset :disabled="readonly" class="param-body min-w-0 dg-stack flex-1">
      <header class="dg-bar">
        <h2 class="flex items-center gap-1">
          {{ title }} <small>{{ rows.length }}</small>
          <InfoTip :class="{ 'param-alert': error }" :label="error ? '参数错误' : '参数说明'" :text="hint" />
        </h2>
        <button v-if="!readonly" class="minor ml-auto" @click="add"><i class="fa-solid fa-plus"></i>添加参数</button>
      </header>
      <span v-if="error" class="sr-only" role="alert">{{ error }}</span>
      <div class="dg-table-wrap mt-2" ref="table">
        <p v-if="!rows.length" class="hint py-4 text-center">暂无参数</p>
        <div
          class="param-row"
          v-for="(p, i) in rows"
          :key="i"
          :class="{ invalid: issues[i] }"
          role="group"
          :aria-label="'参数 ' + (i + 1)"
          :aria-invalid="!!issues[i]"
        >
          <input
            class="dg-input"
            :aria-label="'参数名 ' + (i + 1)"
            :value="p.name"
            @input="change(i, 'name', $event.target.value)"
            placeholder="参数名"
            v-tip="p.name"
          />
          <select
            v-choice
            class="dg-input"
            :aria-label="'参数类型 ' + (i + 1)"
            :value="p.type"
            @change="change(i, 'type', $event.target.value)"
          >
            <option v-for="(label, id) in types" :value="id" :key="id">{{ label }}</option>
          </select>
          <div v-if="isTemporal(p.type)" class="temporal">
            <select
              v-choice
              class="dg-input"
              :aria-label="'取值方式 ' + (i + 1)"
              :value="p.relative ? 'relative' : 'fixed'"
              @change="change(i, 'relative', $event.target.value === 'relative')"
            >
              <option value="fixed">固定</option>
              <option value="relative">相对</option>
            </select>
            <select
              v-choice
              class="dg-input"
              :aria-label="'时间格式 ' + (i + 1)"
              :value="p.format || ''"
              @change="change(i, 'format', $event.target.value)"
            >
              <option v-if="!p.format" value="">原始格式</option>
              <option v-for="f in formats[p.type]" :key="f" :value="f">{{ f }}</option>
            </select>
            <div class="temporal-value">
              <input
                class="dg-input"
                :aria-label="'参数值 ' + (i + 1)"
                v-if="p.relative"
                :value="p.value"
                placeholder="T-1 / T+1"
                @input="change(i, 'value', $event.target.value)"
              />
              <DatePicker
                v-else
                :type="p.type"
                seconds
                :label="'参数值 ' + (i + 1)"
                :model-value="p.value"
                @update:model-value="change(i, 'value', $event)"
              />
              <select
                v-choice
                v-if="p.relative"
                class="dg-input"
                :aria-label="'偏移单位 ' + (i + 1)"
                :value="p.unit || defaultUnit(p.type)"
                @change="change(i, 'unit', $event.target.value)"
              >
                <option v-for="(label, id) in units[p.type]" :key="id" :value="id">{{ label }}</option>
              </select>
            </div>
            <small v-if="p.value && resolveParameter(p)" class="temporal-preview"
              >预览 {{ resolveParameter(p) }}</small
            >
          </div>
          <select
            v-choice
            v-else-if="p.type === 'boolean'"
            class="dg-input"
            :aria-label="'参数值 ' + (i + 1)"
            :value="p.value"
            @change="change(i, 'value', $event.target.value)"
          >
            <option>true</option>
            <option>false</option>
          </select>
          <input
            v-else
            class="dg-input"
            :aria-label="'参数值 ' + (i + 1)"
            :type="fieldType(p.type)"
            :step="p.type === 'number' ? 'any' : 1"
            :value="p.value"
            @input="change(i, 'value', $event.target.value)"
            :placeholder="p.type === 'expression' ? '$[yyyy-MM-dd-1]' : '值'"
            v-tip="p.value"
          />
          <input
            class="dg-input"
            :aria-label="'参数描述 ' + (i + 1)"
            :value="p.desc"
            @input="change(i, 'desc', $event.target.value)"
            placeholder="参数描述"
            v-tip="p.desc"
          />
          <button
            class="op-icon"
            :aria-label="'删除参数 ' + (i + 1)"
            @click="edit((r) => r.splice(i, 1))"
            v-tip="'删除参数'"
          >
            <i class="fa-solid fa-trash-can"></i>
          </button>
        </div>
      </div>
    </fieldset>
  </Dock>
</template>
<style scoped>
.param-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(78px, 38%) 1.8rem;
  gap: 0.38rem;
  align-items: center;
  padding: 0.6rem;
  background: #f2f4ff;
  border: 1px solid #e0e5f9;
  border-radius: 0.6rem;
}
.param-row + .param-row {
  margin-top: 0.55rem;
}
.param-row:nth-child(even) {
  background: #edf8f7;
  border-color: #dbeeea;
}
.param-row.invalid {
  border-color: #fda4af;
}
.param-alert,
.param-alert :deep(button) {
  color: #e11d48;
}
.param-row .dg-input:not(:focus) {
  background: white;
}
.temporal {
  display: grid;
  grid-template-columns: 5rem minmax(0, 1fr);
  gap: 0.38rem;
}
.temporal-value {
  display: flex;
  gap: 0.38rem;
  grid-column: 1/-1;
}
.temporal-value select {
  flex: 0 0 5rem;
}
.temporal-preview {
  grid-column: 1/-1;
  font-size: inherit;
  color: #52627a;
}

.param-row .dg-input {
  width: 100%;
  height: 2rem;
  text-overflow: ellipsis;
  padding: 0.25rem 0.4rem;
}
.param-row > :nth-child(3),
.param-row > :nth-child(4) {
  grid-column: 1 / -1;
}
.param-row > button {
  grid-area: 1 / 3;
}
</style>
