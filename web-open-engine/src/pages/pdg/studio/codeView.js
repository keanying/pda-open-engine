/**
 * [INPUT]: 平台 editorSetup、CodeMirror 语言包、任务类型和字段目录。
 * [OUTPUT]: 挂载开发脚本与数据查询的代码视图，提供换行、查找、撤销和语言切换。
 * [POS]: 开发和查询共用实例工厂。编辑行为与工作区数据分离。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { editorSetup, editorStatus } from '../../../components/business/editorSetup.js'
import { Compartment } from '@codemirror/state'
import { EditorView } from '@codemirror/view'
import { undo, redo } from '@codemirror/commands'
import { HighlightStyle, StreamLanguage, syntaxHighlighting } from '@codemirror/language'
import { sql, MySQL, SQLDialect, StandardSQL } from '@codemirror/lang-sql'
import { openSearchPanel } from '@codemirror/search'
import { tags as t } from '@lezer/highlight'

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
export function codeView(parent, { task, schema, readonly, format, change, status, languageError }) {
  const wrapping = new Compartment(),
    language = new Compartment()
  const script = task.type === 'python' || task.type === 'shell'
  let alive = true
  let wrap = false,
    silent = false
  const report = (state) => status(editorStatus(state))
  const view = new EditorView({
    parent,
    doc: task.code || '',
    extensions: [
      editorSetup({
        label: readonly ? '查看代码' : '任务代码编辑器',
        format,
        readonly,
        tabSize: task.type === 'python' ? 4 : 2
      }),
      highlight,
      language.of(script ? [] : sqlLanguage(task, schema)),
      wrapping.of([]),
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
