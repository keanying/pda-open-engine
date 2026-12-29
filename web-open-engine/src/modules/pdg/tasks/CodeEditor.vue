<!--
[INPUT]: 可切换的只读状态、当前任务代码、共享按键、代码视图、格式化线程和平台文件头。
[OUTPUT]: 提供代码横向滚动、批量选择说明与只读预览。只把格式化结果应用到未再修改的文档。
[POS]: 按需加载编辑器。切换任务时销毁实例和进行中的格式化线程。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ref, onMounted, onBeforeUnmount, watch } from 'vue'
import { codeView } from './codeView'
import EditorShortcuts from '../../../components/editor/EditorShortcuts.vue'
import { sqlHeader, withSQLBody } from '../../../store/sqlFile'
import { taskLabel } from './tasks'
import { notify } from '../workspace/session'

const props = defineProps({ task: { type: Object, required: true }, readonly: Boolean, schema: Object })
const emit = defineEmits(['change'])
const host = ref(),
  status = ref(''),
  wrapped = ref(false),
  busy = ref(false)
let editor, worker, timer
function reset() {
  clearTimeout(timer)
  worker?.terminate()
  worker = null
  busy.value = false
}
function format() {
  if (props.readonly || busy.value || !editor) return
  const { type, engine } = props.task
  const before = editor.text()
  const header = sqlHeader(before)
  const code = before.slice(header.length)
  if (!code.trim()) return notify('暂无可格式化的代码')
  const fail = (message) => {
    reset()
    notify(message, true)
  }
  try {
    busy.value = true
    worker = new Worker(new URL('./formatter.js', import.meta.url), { type: 'module' })
    worker.onmessage = ({ data }) => {
      reset()
      if (data.error) return notify(data.error, true)
      if (editor.text() !== before) return notify('代码已更改，保留本次编辑')
      const result = withSQLBody(header, data.result)
      if (result !== before) editor.replace(result)
      notify('格式化完成')
    }
    worker.onerror = () => fail('格式化组件加载失败')
    timer = setTimeout(() => fail('格式化超时，请缩小代码范围'), 20000)
    worker.postMessage({ type, engine, code })
  } catch (e) {
    fail(e.message)
  }
}
function mount() {
  editor?.destroy()
  wrapped.value = false
  editor = codeView(host.value, {
    task: props.task,
    schema: props.schema,
    readonly: props.readonly,
    format,
    change: (value) => emit('change', value),
    status: (s) => (status.value = s),
    languageError: () => notify('语言包未加载，仍可编辑和保存代码', true)
  })
}
watch(
  () => [props.task.id, props.task.engine, props.task.type, props.readonly].join(':'),
  () => {
    reset()
    mount()
  }
)
watch(
  () => props.task.code,
  (text) => {
    if (editor && editor.text() !== text) editor.replace(text || '', true)
  }
)
watch(
  () => props.schema,
  (value) => editor?.schema(value)
)
onMounted(mount)
onBeforeUnmount(() => {
  reset()
  editor?.destroy()
})
defineExpose({ insert: (text) => editor?.insert(text), selection: () => editor?.selection(), format })
</script>
<template>
  <section class="dg-stack dg-code flex-1">
    <header class="dg-bar py-2">
      <slot />
      <div class="dg-actions ml-auto">
        <template v-if="!readonly">
          <button class="op-icon" v-tip="'撤销代码修改'" aria-label="撤销代码修改" @click="editor.undo()">
            <i class="fa-solid fa-rotate-left"></i>
          </button>
          <button class="op-icon" v-tip="'重做代码修改'" aria-label="重做代码修改" @click="editor.redo()">
            <i class="fa-solid fa-rotate-right"></i>
          </button>
        </template>
        <button class="minor" @click="editor.search()">
          <i class="fa-solid fa-magnifying-glass"></i>{{ readonly ? '查找' : '查找替换' }}
        </button>
        <button class="minor" @click="wrapped = editor.wrap()" :aria-pressed="wrapped">
          <i class="fa-solid fa-align-left"></i>{{ wrapped ? '取消换行' : '自动换行' }}
        </button>
        <button v-if="!readonly" class="minor" @click="format" v-tip="'Shift+Alt+F'" :disabled="busy">
          <i class="fa-solid fa-align-left"></i>{{ busy ? '格式化中…' : '格式化' }}
        </button>
      </div>
    </header>
    <div ref="host" class="editor-host"></div>
    <footer class="dg-bar hint pt-2">
      <span>{{ status }}</span>
      <EditorShortcuts v-if="!readonly" />
      <span :class="{ 'ml-auto': readonly }">{{ taskLabel(task) }} · UTF-8</span>
    </footer>
  </section>
</template>
<style scoped>
.editor-host {
  flex: 1;
  min-height: 7rem;
  overflow: hidden;
  border-radius: 7px;
  background: #1e1f22;
}
/* 仅在不换行且代码溢出时展示底部横向滚动条。 */
.dg-code .editor-host :deep(.cm-scroller) {
  scrollbar-width: thin;
  scrollbar-color: #656c7e #262930;
}
@supports selector(::-webkit-scrollbar) {
  .dg-code .editor-host :deep(.cm-scroller) {
    scrollbar-width: auto;
    scrollbar-color: auto;
  }
  .dg-code .editor-host :deep(.cm-scroller::-webkit-scrollbar) {
    display: block;
    height: 10px;
    width: 0;
  }
  .dg-code .editor-host :deep(.cm-scroller::-webkit-scrollbar-track) {
    background: #262930;
  }
  .dg-code .editor-host :deep(.cm-scroller::-webkit-scrollbar-thumb) {
    background: #656c7e;
    border: 2px solid #262930;
    border-radius: 6px;
  }
  .dg-code .editor-host :deep(.cm-scroller::-webkit-scrollbar-thumb:hover) {
    background: #8792a9;
  }
}
.dg-code {
  overflow: auto;
}
.dg-code header .dg-actions {
  flex-wrap: wrap;
  justify-content: flex-end;
  max-width: 100%;
}
</style>
