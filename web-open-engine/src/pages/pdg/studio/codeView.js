/**
 * [INPUT]: CodeMirror 6 语言包、任务类型、selection 多选行为、字段目录与平台 SQL 文件头字段。
 * [OUTPUT]: 提供批量选择、查找、换行、撤销、文件头跳转与变更记录追加。
 * [POS]: 开发和查询共用实例工厂。编辑行为与工作区数据分离。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { basicSetup } from 'codemirror'
import { selectionKeys } from './selection'
import { EditorState, Compartment, Prec } from '@codemirror/state'
import { EditorView, keymap } from '@codemirror/view'
import { undo, redo, indentWithTab } from '@codemirror/commands'
import { HighlightStyle, StreamLanguage, indentUnit, syntaxHighlighting } from '@codemirror/language'
import { sql, MySQL, SQLDialect, StandardSQL } from '@codemirror/lang-sql'
import { openSearchPanel } from '@codemirror/search'
import { tags as t } from '@lezer/highlight'
import { sqlHeader, fileFields, alignChange, emptyChange } from '../../../store/sqlFile.js'

const dark = EditorView.theme(
  {
    '&': { height: '100%', color: '#c7d0df', backgroundColor: '#1e1f22', fontSize: '13px' },
    '&.cm-focused': { outline: 'none' },
    '.cm-scroller': {
      fontFamily: '"JetBrains Mono", "PDG CJK", Consolas, monospace',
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
const highlight = syntaxHighlighting(
  HighlightStyle.define([
    { tag: [t.keyword, t.operatorKeyword, t.controlKeyword, t.modifier], color: '#f29967' },
    {
      tag: [t.function(t.variableName), t.function(t.propertyName), t.standard(t.variableName)],
      color: '#69baff'
    },
    { tag: [t.typeName, t.className, t.namespace, t.number, t.bool], color: '#56bbc4' },
    { tag: [t.propertyName, t.attributeName, t.definition(t.variableName)], color: '#ce8ed7' },
    { tag: [t.string, t.regexp, t.special(t.string)], color: '#82af6d' },
    { tag: t.comment, color: '#929ba8' },
    { tag: t.invalid, color: '#ff7474' }
  ])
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
// 平台 SQL 文件以 # 注释开头。切换业务引擎时同样识别文件头。
const platformSQL = SQLDialect.define({ ...StandardSQL.spec, hashComments: true })
function sqlLanguage(task, schema) {
  const dialect = ['starrocks', 'mysql'].includes(task.engine) ? MySQL : platformSQL
  return sql({ dialect, upperCaseKeywords: true, schema })
}
async function scriptLanguage(type) {
  if (type === 'python') return (await import('@codemirror/lang-python')).python()
  const { shell } = await import('@codemirror/legacy-modes/mode/shell')
  return StreamLanguage.define(shell)
}
// 复用平台的文件头字段边界。正文与普通 SQL 仍使用编辑器默认快捷键。
function headerKey(view, key) {
  const { state } = view
  const range = state.selection.main
  if (view.composing || state.selection.ranges.length !== 1) return false
  const header = sqlHeader(state.doc.toString())
  if (!header || range.to > header.length) return false
  const fields = fileFields(header)
  const cell = fields.find((c) => c.key === 'change' && c.start <= range.from && range.to <= c.end)
  let destination, changes
  if (key === 'Enter') {
    if (!range.empty || !cell || cell !== fields.findLast((c) => c.key === 'change') || range.head !== cell.end)
      return false
    const line = state.doc.lineAt(range.head)
    const insert = alignChange(line.text) + '\n' + emptyChange
    changes = { from: line.from, to: line.to, insert }
    const updated = header.slice(0, line.from) + insert + header.slice(line.to)
    destination = fileFields(updated).find(
      (c) => c.key === 'change' && c.start > line.from + insert.length - emptyChange.length
    )
  } else {
    destination =
      key === 'Shift-Tab' ? fields.findLast((c) => c.end < range.from) : fields.find((c) => c.start > range.from)
    if (!destination) return false
    if (key === 'Tab' && cell && header[cell.end] === '\n') {
      const line = state.doc.lineAt(cell.end)
      const insert = alignChange(line.text)
      if (insert !== line.text) {
        const shift = insert.length - line.length
        changes = { from: line.from, to: line.to, insert }
        destination = { start: destination.start + shift, end: destination.end + shift }
      }
    }
  }
  if (!destination) return false
  view.dispatch({ changes, selection: { anchor: destination.start, head: destination.end }, scrollIntoView: true })
  return true
}
const headerKeys = ['Enter', 'Tab', 'Shift-Tab'].map((key) => ({ key, run: (view) => headerKey(view, key) }))
export function codeView(parent, { task, schema, readonly, format, change, status, languageError }) {
  const wrapping = new Compartment(),
    language = new Compartment()
  const script = task.type === 'python' || task.type === 'shell'
  let alive = true
  let wrap = false,
    silent = false
  function report(state) {
    const selection = state.selection.main
    const line = state.doc.lineAt(selection.head)
    const ranges = state.selection.ranges
    const size = ranges.reduce((n, range) => n + range.to - range.from, 0)
    status(
      '行 ' +
        line.number +
        '，列 ' +
        (selection.head - line.from + 1) +
        ' · ' +
        state.doc.lines +
        ' 行' +
        (ranges.length > 1 ? ' · ' + ranges.length + ' 个选区' : '') +
        (size ? ' · 已选 ' + size + ' 个字符' : '')
    )
  }
  const view = new EditorView({
    parent,
    doc: task.code || '',
    extensions: [
      selectionKeys,
      basicSetup,
      dark,
      highlight,
      phrases,
      language.of(script ? [] : sqlLanguage(task, schema)),
      EditorState.tabSize.of(task.type === 'python' ? 4 : 2),
      indentUnit.of(task.type === 'python' ? '    ' : '  '),
      EditorState.readOnly.of(readonly),
      EditorView.editable.of(!readonly),
      EditorView.contentAttributes.of({
        'aria-label': readonly ? '查看代码' : '任务代码编辑器',
        spellcheck: 'false'
      }),
      wrapping.of([]),
      Prec.high(
        keymap.of(
          readonly
            ? []
            : [
                ...(script ? [] : headerKeys),
                {
                  key: 'Shift-Alt-f',
                  run: () => {
                    format()
                    return true
                  }
                },
                indentWithTab
              ]
        )
      ),
      EditorView.updateListener.of((u) => {
        if (!silent && u.docChanged) change(u.state.doc.toString())
        if (u.selectionSet || u.docChanged) report(u.state)
      })
    ]
  })
  const setLanguage = (extension) => {
    if (alive) view.dispatch({ effects: language.reconfigure(extension) })
  }
  if (script)
    scriptLanguage(task.type)
      .then(setLanguage)
      .catch(() => {
        if (alive) languageError()
      })
  report(view.state)
  function replace(text, external = false) {
    silent = external
    try {
      view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: text } })
    } finally {
      silent = false
    }
    if (!external) view.focus()
  }
  return {
    text: () => view.state.doc.toString(),
    destroy: () => {
      alive = false
      view.destroy()
    },
    replace,
    schema: (value) => {
      if (!script) setLanguage(sqlLanguage(task, value))
    },
    search: () => openSearchPanel(view),
    undo: () => {
      undo(view)
      view.focus()
    },
    redo: () => {
      redo(view)
      view.focus()
    },
    wrap: () => {
      wrap = !wrap
      view.dispatch({ effects: wrapping.reconfigure(wrap ? EditorView.lineWrapping : []) })
      return wrap
    },
    insert: (text) => {
      view.dispatch(view.state.replaceSelection(text))
      view.focus()
    },
    selection: () => view.state.sliceDoc(view.state.selection.main.from, view.state.selection.main.to)
  }
}
