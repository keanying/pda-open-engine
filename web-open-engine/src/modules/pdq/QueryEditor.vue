<!--
[INPUT]: PDQ 完整 SQL 文件、服务端词表、授权模型与格式化接口、共享编辑器扩展。
[OUTPUT]: 同步正文和主光标。AI 逐段写入已校验的 SQL。临时内容不触发保存或执行。完成后合并为一次可撤销修改。
[POS]: 只在即席查询挂载。父页按文件切换实例，负责保存、执行与结果展示。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { Compartment, Transaction, Prec, EditorState } from '@codemirror/state'
import { EditorView, keymap } from '@codemirror/view'
import { closeCompletion } from '@codemirror/autocomplete'
import { isolateHistory } from '@codemirror/commands'
import { sqlHeader, fileFields } from '../../store/sqlFile'
import { editorSetup, editorStatus } from '../../components/editor/editorSetup'
import { catalog, catalogError, loadCatalog, formatSQL } from '../../components/editor/sqlTools'
import { queryLanguage } from './querySQL'
import { modelTerms } from './modelQuery.js'
import EditorShortcuts from '../../components/editor/EditorShortcuts.vue'

const props = defineProps({ modelValue: { type: String, required: true }, models: Object })
function languageForModels() {
  const terms = props.models ? modelTerms(props.models) : []
  return queryLanguage({ ...catalog.value, terms: [...terms, ...catalog.value.terms] })
}
const emit = defineEmits(['update:modelValue', 'run'])
const host = ref()
const status = ref('')
const notice = ref('')
const formatting = ref(false)
const writing = ref(false)
const preview = new Compartment()
const language = new Compartment()
let view, timer, cancelWrite

function message(text) {
  clearTimeout(timer)
  notice.value = text
  timer = setTimeout(() => (notice.value = ''), 3000)
}

function run(editor) {
  if (writing.value || editor.composing) return false
  closeCompletion(editor)
  emit('run')
  return true
}

onMounted(() => {
  const doc = props.modelValue
  const purpose = fileFields(sqlHeader(doc)).find((f) => f.key === 'purpose')
  const focus = purpose && purpose.start === purpose.end
  view = new EditorView({
    parent: host.value,
    doc,
    selection: focus ? { anchor: purpose.start } : undefined,
    extensions: [
      preview.of([]),
      language.of(languageForModels()),
      editorSetup({ label: 'SQL', format }),
      Prec.highest(keymap.of([{ key: 'Mod-Enter', run }])),
      EditorView.updateListener.of((update) => {
        if (update.docChanged) {
          const text = update.state.doc.toString()
          if (!writing.value && text !== props.modelValue) emit('update:modelValue', text)
        }
        if (update.selectionSet || update.docChanged) status.value = editorStatus(update.state)
      })
    ]
  })
  status.value = editorStatus(view.state)
  if (focus) view.focus()
  loadCatalog()
})
watch([catalog, () => props.models], () => {
  if (view) view.dispatch({ effects: language.reconfigure(languageForModels()) })
})
// 更名或还原时只同步实际改动的一段，保留正文光标和撤销记录。
watch(
  () => props.modelValue,
  (text) => {
    if (!view) return
    cancelWrite?.()
    const current = view.state.doc.toString()
    if (text === current) return
    let start = 0,
      end = 0
    const limit = Math.min(current.length, text.length)
    while (start < limit && current[start] === text[start]) start++
    while (end < limit - start && current.at(-1 - end) === text.at(-1 - end)) end++
    view.dispatch({
      changes: { from: start, to: current.length - end, insert: text.slice(start, text.length - end) },
      annotations: Transaction.addToHistory.of(false)
    })
  }
)
onBeforeUnmount(() => {
  cancelWrite?.()
  clearTimeout(timer)
  view?.destroy()
  view = null
})

function bodyCaret() {
  if (!view) return 0
  return Math.max(0, view.state.selection.main.head - sqlHeader(view.state.doc.toString()).length)
}

function replace(from, to, insert, anchor, head = anchor) {
  closeCompletion(view)
  view.dispatch({
    changes: { from, to, insert },
    selection: { anchor, head },
    annotations: isolateHistory.of('full'),
    scrollIntoView: true
  })
}

function editBody(start, length, text) {
  if (!view || writing.value || view.state.doc.toString() !== props.modelValue) return false
  const header = sqlHeader(props.modelValue)
  const from = header.length + start
  const prefix = header && !header.endsWith('\n') ? '\n\n' : ''
  replace(from, from + length, prefix + text, from + prefix.length)
  return true
}

// 先在当前编辑器中预览变化区，完成时才通知文件保存。中止时恢复原选区、正文和撤销栈。
async function writeBody(start, length, text, signal) {
  if (!view || formatting.value || writing.value || signal?.aborted || view.state.doc.toString() !== props.modelValue) return false
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return editBody(start, length, text)
  const saved = view.state
  const from = sqlHeader(props.modelValue).length + start
  const before = saved.sliceDoc(from, from + length)
  if (before === text) return true
  let left = 0, right = 0
  while (left < Math.min(length, text.length) && before[left] === text[left]) left++
  while (right < Math.min(length, text.length) - left && before.at(-right - 1) === text.at(-right - 1)) right++
  const chars = Array.from(text.slice(left, text.length - right))
  if (!chars.length) return editBody(start, length, text)
  closeCompletion(view)
  writing.value = true
  view.dispatch({ effects: preview.reconfigure([EditorState.readOnly.of(true), EditorView.editable.of(false)]) })
  const completed = await new Promise(resolve => {
    let written = 0, pos = from + left, tick
    const size = Math.max(3, Math.ceil(chars.length / 50))
    function finish(done) {
      clearTimeout(tick)
      signal?.removeEventListener('abort', cancelWrite)
      cancelWrite = undefined
      view.setState(saved)
      writing.value = false
      resolve(done)
    }
    cancelWrite = () => finish(false)
    signal?.addEventListener('abort', cancelWrite, { once: true })
    function advance() {
      const insert = chars.slice(written, document.hidden ? chars.length : written + size).join('')
      const to = written ? pos : from + length - right
      view.dispatch({
        changes: { from: pos, to, insert },
        selection: { anchor: pos + insert.length },
        scrollIntoView: true,
        annotations: Transaction.addToHistory.of(false)
      })
      pos += insert.length
      written += document.hidden ? chars.length : size
      if (written >= chars.length) finish(true)
      else tick = setTimeout(advance, 22)
    }
    advance()
  })
  return completed && !signal?.aborted && editBody(start, length, text)
}

async function format() {
  if (!view || formatting.value || writing.value) return
  const { doc, selection } = view.state
  // 列选常包含不完整的 SQL 片段。多选时与数据开发一样排版整段正文。
  const range = selection.main
  const selected = selection.ranges.length === 1 && !range.empty
  const start = Math.max(sqlHeader(doc.toString()).length, selected ? range.from : 0)
  const end = selected ? range.to : doc.length
  if (start >= end) return message('仅格式化 SQL 正文')
  const source = doc.sliceString(start, end)
  if (!source.trim()) return message('选区中没有 SQL')
  formatting.value = true
  try {
    const formatted = await formatSQL(source)
    if (!view) return
    if (view.state.doc !== doc) return message('SQL 已修改，已保留最新内容')
    const result = selected ? source.replace(source.trim(), () => formatted) : formatted
    if (result !== source) replace(start, end, result, start, selected ? start + result.length : start)
    view.focus()
    message(result === source ? '格式无需调整' : selected ? '选中 SQL 已格式化' : 'SQL 已格式化')
  } catch (e) {
    if (!view) return
    if (e.name === 'TimeoutError') message('格式化超时，已保留原文')
    else if (e instanceof TypeError || e instanceof SyntaxError) message('格式化服务暂不可用，已保留原文')
    else message(e.message)
  } finally {
    formatting.value = false
  }
}
defineExpose({ bodyCaret, editBody, writeBody, writing, focus: () => view?.focus(), format, formatting })
</script>
<template>
  <div class="query-code flex flex-col h-full min-h-0 gap-1.5">
    <div class="relative flex-1 min-h-0">
      <div ref="host" class="editor-host h-full rounded-md overflow-hidden"></div>
      <div v-if="notice" role="status" class="editor-note">{{ notice }}</div>
      <button v-else-if="catalogError" class="editor-note" type="button" @click.stop="loadCatalog()">
        词表加载失败 · 点击重试
      </button>
    </div>
    <footer class="flex items-center gap-3 text-xs text-slate-500">
      <span class="truncate">{{ status }}</span>
      <EditorShortcuts query />
    </footer>
  </div>
</template>
<style scoped>
.editor-host:focus-within {
  box-shadow: 0 0 0 2px #818cf880;
}
.editor-host :deep(.tk-f) {
  font-style: italic;
}
.editor-host :deep(.cm-foldPlaceholder) {
  background: #34394b;
  color: #bcc8da;
  border: none;
  border-radius: 4px;
  padding: 0 6px;
}
.editor-host :deep(.cm-tooltip-autocomplete) {
  font-size: 12px;
  max-width: min(32rem, 80vw);
  border-radius: 6px;
  overflow: hidden;
}
.editor-host :deep(.cm-completionDetail) {
  font-style: normal;
  color: #c6cede;
  margin-left: 1rem;
}
.editor-note {
  position: absolute;
  bottom: 0.75rem;
  right: 0.75rem;
  max-width: 90%;
  padding: 0.375rem 0.75rem;
  border-radius: 6px;
  background: #3a3e51;
  color: white;
  font-size: 12px;
}
</style>
