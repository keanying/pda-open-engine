<!--
[INPUT]: 当前工作流或开发任务。parameters 生成环境变量并校验名称。
[OUTPUT]: 编辑有类型的参数列表。查询参数交给查询页，其他参数写入开发草稿。
[POS]: 开发和查询的右栏。收展状态交由 Dock 保存。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, nextTick } from 'vue'
import Dock from './Dock.vue'
import { modify } from './session'
import { listOf, isFlow } from './design'
import { paramError, envOf, types, fieldType } from './parameters'
const props = defineProps({ target: { type: Object, required: true }, query: Boolean })
const emit = defineEmits(['replace'])
const key = props.query ? 'pda.pdg.queryParamsPinned' : 'pda.pdg.paramsPinned'
const table = ref()
const title = computed(() => (props.query ? '查询参数' : isFlow(props.target) ? '工作流参数' : '任务参数'))
const rows = computed(() => props.target.parameters || [])
const error = computed(() => paramError(rows.value))
function edit(fn, merge) {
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
        if (v === 'boolean') p.value = 'true'
        else if (fieldType(v) !== 'text') p.value = ''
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
    <template #badge
      ><b class="dg-chip !px-1" :class="{ bad: error }">{{ rows.length }}</b></template
    >
    <section class="param-body dg-stack flex-1">
      <header class="dg-bar">
        <h2>
          {{ title }} <small>{{ rows.length }}</small>
        </h2>
        <button class="minor ml-auto" @click="add"><i class="fa-solid fa-plus"></i>添加参数</button>
      </header>
      <p class="hint mt-1 mb-2 truncate">{{ target.name }}</p>
      <div class="dg-table-wrap" ref="table">
        <p v-if="!rows.length" class="hint py-4 text-center">暂无参数</p>
        <div class="param-row" v-for="(p, i) in rows" :key="i">
          <input
            class="dg-input"
            :aria-label="'参数名 ' + (i + 1)"
            :value="p.name"
            @input="change(i, 'name', $event.target.value)"
            placeholder="参数名"
            v-tip="p.name"
          />
          <select
            class="dg-input"
            :aria-label="'参数类型 ' + (i + 1)"
            :value="p.type"
            @change="change(i, 'type', $event.target.value)"
          >
            <option v-for="(label, id) in types" :value="id" :key="id">{{ label }}</option>
          </select>
          <select
            v-if="p.type === 'boolean'"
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
      <p v-if="error" role="alert" class="text-rose-600 py-2">{{ error }}</p>
      <p class="hint pt-2">
        时间表达式以调度时间为准，如 $[yyyyMMdd-1] 表示前一天。{{
          query ? '修改后随查询保存。' : '修改后随开发内容提交。'
        }}
      </p>
    </section>
  </Dock>
</template>
<style scoped>
.param-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(78px, 38%) 1.8rem;
  gap: 0.38rem;
  align-items: center;
  padding: 0.65rem 0;
  border-top: 1px solid var(--dg-line);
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
