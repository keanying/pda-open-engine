<!--
[INPUT]: 当前开发任务、元数据索引和工作区写入操作。
[OUTPUT]: 在开发代码、表结构、血缘、质量、依赖间切换。按任务类型打开编辑器。
[POS]: 任务代码留在项目草稿。字段链接以表和列作为定位条件。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, watch, defineAsyncComponent } from 'vue'
import { getMeta, project, metadata, modify, describe, download } from './session'
import { isJar, taskLabel, modeLabel, typeOf } from './tasks'
import JarEditor from './JarEditor.vue'
import TaskMeta from './TaskMeta.vue'
const CodeEditor = defineAsyncComponent(() => import('./CodeEditor.vue'))
const props = defineProps({ task: { type: Object, required: true }, location: Object })
defineEmits(['open', 'settings'])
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
  modify('tasks', props.task.id, (t) => (t.code = value), 'code')
}
function saveSource() {
  const ext = '.' + typeOf(props.task).extension
  const name = props.task.name
  download(name.toLowerCase().endsWith(ext) ? name : name + ext, props.task.code, 'text/plain;charset=utf-8')
}
</script>
<template>
  <div class="dg-stack px-4 pb-3 flex-1">
    <nav class="dg-tabs" aria-label="任务信息">
      <button v-for="[key, label] in sections" :key="key" :class="{ on: part === key }" @click="part = key">
        {{ label }}
      </button>
      <button class="ml-auto" @click="$emit('settings')"><i class="fa-solid fa-gear mr-1"></i>任务设置</button>
    </nav>
    <JarEditor v-if="isJar(task)" v-show="part === 'code'" :task="task" />
    <CodeEditor v-else v-show="part === 'code'" :task="task" @change="code">
      <span class="dg-chip">{{ taskLabel(task) }}</span
      ><span class="dg-chip gray">{{ modeLabel(task) }}</span>
      <span class="hint truncate max-w-[18vw]" v-tip="task.table">{{ task.table }}</span>
      <button class="op-icon" aria-label="下载代码" v-tip="'下载代码'" @click="saveSource">
        <i class="fa-solid fa-download"></i>
      </button>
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
