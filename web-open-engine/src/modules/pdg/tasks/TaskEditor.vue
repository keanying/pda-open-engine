<!--
[INPUT]: 当前开发任务、编辑锁、元数据索引与工作区写入操作。
[OUTPUT]: 在开发代码、表结构、血缘、质量、依赖间切换。按任务类型打开编辑器。只读时拦截代码回写。
[POS]: 任务代码留在项目草稿。字段链接以表和列作为定位条件。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, watch, defineAsyncComponent } from 'vue'
import { getMeta, project, metadata, modify, describe } from '../workspace/session'
import { isJar, taskLabel, modeLabel } from './tasks'
import JarEditor from './JarEditor.vue'
import TaskMeta from './TaskMeta.vue'
const CodeEditor = defineAsyncComponent(() => import('./CodeEditor.vue'))
const props = defineProps({ task: { type: Object, required: true }, location: Object, readonly: Boolean })
defineEmits(['open'])
const part = ref('code'),
  error = ref(''),
  loading = ref(false)
const sections = computed(() => [
  ['code', isJar(props.task) ? '程序包配置' : '开发代码'],
  ...(project.value.hasMetadata
    ? [
        ['ddl', '表 DDL'],
        ['columns', '字段与血缘'],
        ['rules', '质量规则']
      ]
    : []),
  ['deps', '调度依赖']
])
async function load() {
  if (!project.value.hasMetadata || metadata.value) return
  error.value = ''
  loading.value = true
  try {
    await getMeta()
  } catch (e) {
    error.value = describe(e)
  } finally {
    loading.value = false
  }
}
watch(
  () => props.location,
  (anchor) => {
    if (anchor?.column) part.value = 'columns'
  },
  { immediate: true }
)
watch(
  part,
  (v) => {
    if (v !== 'code') load()
  },
  { immediate: true }
)
function code(value) {
  if (props.readonly) return
  modify('tasks', props.task.id, (t) => (t.code = value), 'code')
}
</script>
<template>
  <div class="dg-stack px-4 pb-3 flex-1">
    <nav class="dg-tabs" aria-label="任务信息">
      <button v-for="[key, label] in sections" :key="key" :class="{ on: part === key }" @click="part = key">
        {{ label }}
      </button>
    </nav>
    <JarEditor v-if="isJar(task)" v-show="part === 'code'" :task="task" :readonly="readonly" />
    <CodeEditor v-else v-show="part === 'code'" :task="task" :readonly="readonly" @change="code">
      <span class="dg-chip">{{ taskLabel(task) }}</span
      ><span class="dg-chip gray">{{ modeLabel(task) }}</span>
    </CodeEditor>
    <template v-if="part !== 'code'">
      <p v-if="loading" class="m-auto hint">正在读取数仓元数据…</p>
      <p v-else-if="error" class="m-auto">{{ error }} <button class="dg-link" @click="load">重试</button></p>
      <TaskMeta
        v-else
        :task="task"
        :part="part"
        :column="location?.column"
        @open="(id, loc) => $emit('open', id, loc)"
      />
    </template>
  </div>
</template>
