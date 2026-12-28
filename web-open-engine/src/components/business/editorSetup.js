/**
 * [INPUT]: CodeMirror 基础编辑能力、editorSelection 多选扩展与 editorHeader 文件头操作。
 * [OUTPUT]: 共用按键、选区、行号、查找、格式化入口与行列状态。
 * [POS]: PDG 和 PDQ 分别提供语言能力及保存逻辑。此处不访问业务数据。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { basicSetup } from 'codemirror'
import { EditorState, Prec } from '@codemirror/state'
import { EditorView, keymap } from '@codemirror/view'
import { indentWithTab } from '@codemirror/commands'
import { indentUnit } from '@codemirror/language'
import { selectionKeys } from './editorSelection.js'
import { headerEditing, headerFold } from './editorHeader.js'
import './editor.css'

const dark = EditorView.theme(
  {
    '&': { fontWeight: '400', height: '100%', color: '#c7d0df', backgroundColor: '#1e1f22', fontSize: '13px' },
    '&.cm-focused': { outline: 'none' },
    '.cm-scroller': {
      fontFamily: '"JetBrains Mono", "PDA Code CJK", Consolas, monospace',
      lineHeight: '1.4',
      fontVariantLigatures: 'none',
      overflow: 'auto',
      scrollbarWidth: 'none'
    },
    '.cm-gutters': { color: '#7e889a', background: '#1e1f22', borderRight: '1px solid #363a41' },
    // 选区由 CodeMirror 画在文本下方。当前行必须透出选区，浏览器不再重复涂色。
    '.cm-activeLine': { backgroundColor: 'rgba(143, 164, 205, 0.085)' },
    '.cm-activeLineGutter': { backgroundColor: '#282b31' },
    '.cm-content': { caretColor: '#f4f5f6', padding: '6px 0' },
    '.cm-cursor': { borderLeftColor: '#f4f5f6' },
    '.cm-line': { padding: '0 6px' },
    '.cm-selectionBackground,&.cm-focused .cm-selectionBackground': {
      backgroundColor: '#325997 !important'
    },
    '.cm-searchMatch': { background: '#665216', outline: '1px solid #a29561' },
    '.cm-scroller::-webkit-scrollbar': { display: 'none' },
    '.cm-tooltip': { border: '1px solid #484a55', background: '#2d3039', color: '#d8e1f0' }
  },
  { dark: true }
)
const phrases = EditorState.phrases.of({
  Find: '查找',
  Replace: '替换',
  next: '下一个',
  previous: '上一个',
  all: '全选匹配',
  'match case': '区分大小写',
  regexp: '正则表达式',
  'by word': '全字匹配',
  replace: '替换',
  'replace all': '全部替换',
  close: '关闭',
  'Fold line': '折叠行',
  'Unfold line': '展开行'
})

export function editorStatus(state) {
  const { main, ranges } = state.selection
  const line = state.doc.lineAt(main.head)
  const size = ranges.reduce((n, range) => n + range.to - range.from, 0)
  const parts = [`行 ${line.number}，列 ${main.head - line.from + 1}`, `${state.doc.lines} 行`]
  if (ranges.length > 1) parts.push(`${ranges.length} 个选区`)
  if (size) parts.push(`已选 ${size} 个字符`)
  return parts.join(' · ')
}

export function editorSetup({ label, format, readonly = false, tabSize = 2 }) {
  return [
    selectionKeys,
    basicSetup,
    dark,
    phrases,
    headerFold,
    EditorState.tabSize.of(tabSize),
    indentUnit.of(' '.repeat(tabSize)),
    EditorState.readOnly.of(readonly),
    EditorView.editable.of(!readonly),
    EditorView.contentAttributes.of({
      'aria-label': label,
      spellcheck: 'false',
      autocorrect: 'off',
      autocapitalize: 'off',
      autocomplete: 'off'
    }),
    readonly
      ? []
      : [
          headerEditing,
          Prec.high(
            keymap.of([
              {
                key: 'Shift-Alt-f',
                run: () => {
                  format()
                  return true
                }
              },
              indentWithTab
            ])
          )
        ]
  ]
}
