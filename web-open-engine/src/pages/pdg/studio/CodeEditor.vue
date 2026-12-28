<!--
[INPUT]: 当前任务代码、代码视图、格式化线程和平台 SQL 文件头。
[OUTPUT]: 提供代码编辑、批量选择快捷键说明与只读预览。只把格式化结果应用到未再修改的文档。
[POS]: 按需加载编辑器。切换任务时销毁实例和进行中的格式化线程。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ref, onMounted, onBeforeUnmount, watch } from 'vue'
import { codeView } from './codeView'
import Modal from './Modal.vue'
import { sqlHeader, sqlBody, withSQLBody } from '../../../store/sqlFile'
import { taskLabel } from './tasks'
import { notify } from './session'

const props = defineProps({ task: { type: Object, required: true }, readonly: Boolean, schema: Object })
const emit = defineEmits(['change'])
const shortcuts = [
  ['按列框选', 'Shift + Alt + 左键拖动'],
  ['按列框选', '中键拖动 或 Shift + 右键拖动'],
  ['向上或向下添加光标', 'Shift + Alt + ↑ / ↓ 或 Ctrl + Alt + ↑ / ↓'],
  ['在指定位置添加光标', 'Ctrl + 左键单击'],
  ['选中当前词，再选下一处', 'Ctrl + D'],
  ['选中全部匹配项', 'Alt + F3'],
  ['多行选区拆为逐行选区', 'Ctrl + Shift + L'],
  ['退出多选', 'Esc'],
  ['格式化', 'Shift + Alt + F']
]
const help = ref(false)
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
  const header = type === 'sql' ? sqlHeader(before) : ''
  const code = header ? sqlBody(before) : before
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
  () => [props.task.id, props.task.engine, props.task.type].join(':'),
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
      <button v-if="!readonly" class="dg-link ml-auto" type="button" aria-label="编辑快捷键" @click="help = true">
        <i class="fa-regular fa-keyboard"></i> 快捷键
      </button>
      <span :class="{ 'ml-auto': readonly }">{{ taskLabel(task) }} · UTF-8</span>
    </footer>
    <Modal v-if="help" title="编辑快捷键" ok="知道了" dismiss @close="help = false" @submit="help = false">
      <div class="dg-bar justify-between" v-for="[action, key] in shortcuts" :key="key">
        <span>{{ action }}</span
        ><kbd class="rounded bg-slate-100 px-2 py-1 text-xs">{{ key }}</kbd>
      </div>
    </Modal>
  </section>
</template>
<style scoped>
/* JetBrains Mono 的半角字宽为 0.6em。让汉字占两列，缩放后仍与英文对齐。 */
@font-face {
  font-family: 'PDG CJK';
  src:
    local('Microsoft YaHei'), local('PingFang SC'), local('Noto Sans Mono CJK SC'), local('Noto Sans CJK SC'),
    local('Source Han Sans SC'), local('SimSun');
  unicode-range: U+2E80-9FFF, U+F900-FAFF, U+FF01-FF60, U+FFE0-FFE6, U+20000-2FFFF;
  size-adjust: 120%;
}
.editor-host {
  flex: 1;
  min-height: 7rem;
  overflow: hidden;
  border-radius: 7px;
  background: #1e1f22;
}
.dg-code {
  overflow: auto;
}
.dg-code header .dg-actions {
  flex-wrap: wrap;
  justify-content: flex-end;
  max-width: 100%;
}
.editor-host :deep(.cm-panel.cm-search) {
  color: #dde4f2;
  background: #282b31;
  font-size: 12px;
  padding: 0.5rem;
}
.editor-host :deep(.cm-search .cm-button) {
  color: white;
  background: #444956;
  border-radius: 4px;
  border: none;
  padding: 3px 6px;
}
.editor-host :deep(.cm-search .cm-textfield) {
  background: #151619;
  color: #fff;
  border-radius: 4px;
  border-color: #525a70;
}
.editor-host :deep(.cm-panel input[type='checkbox']) {
  margin-right: 4px;
}
</style>
