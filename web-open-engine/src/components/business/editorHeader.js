/**
 * [INPUT]: 平台文件头的字段范围、CodeMirror 按键与文档事务。
 * [OUTPUT]: 文件头折叠、手填项切换、续写变更记录和全选替换时的注释保护。
 * [POS]: PDG 脚本、数据查询与 PDQ 共享。未带平台头的旧文件保持普通编辑行为。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { EditorState, Transaction, Prec } from '@codemirror/state'
import { EditorView, keymap } from '@codemirror/view'
import { foldEffect, foldService } from '@codemirror/language'
import { sqlHeader, sqlBody, fileFields, alignChange, emptyChange } from '../../store/sqlFile.js'

// 复用平台的文件头字段边界。正文与普通 SQL 仍使用编辑器默认快捷键。
export function headerKey(view, key) {
  const { state } = view
  const range = state.selection.main
  if (view.composing || state.selection.ranges.length !== 1) return false
  const header = sqlHeader(state.doc.toString())
  if (!header || range.to > header.length || (range.from === header.length && key !== 'Shift-Tab')) return false
  const fields = fileFields(header)
  const cell = fields.find((c) => c.key === 'change' && c.start <= range.from && range.to <= c.end)
  let destination, changes
  if (key === 'Enter') {
    if (!range.empty || !cell || cell !== fields.findLast((c) => c.key === 'change') || range.head !== cell.end) {
      if (range.to >= header.trimEnd().length) return false
      view.dispatch({ ...state.replaceSelection('\n# '), userEvent: 'input.type', scrollIntoView: true })
      return true
    }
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

// 折叠不重写原文。光标若落在即将隐藏的文件头内，将它移至正文。
function protectHeader(tr) {
  const { doc, selection } = tr.startState
  if (tr.effects.some((e) => e.is(foldEffect) && e.value.from === 0)) {
    const header = sqlHeader(doc.toString())
    if (header && selection.main.head < header.length) return [tr, { selection: { anchor: header.length } }]
  }
  if (!tr.docChanged || selection.ranges.length !== 1 || !(tr.isUserEvent('input') || tr.isUserEvent('delete')))
    return tr
  const { from, to } = selection.main
  if (from !== 0 || to !== doc.length || !to) return tr
  const header = sqlHeader(doc.toString())
  if (!header) return tr
  const insert = sqlBody(tr.newDoc.toString())
  const prefix = insert && !header.endsWith('\n') ? '\n\n' : ''
  return {
    changes: { from: header.length, to, insert: prefix + insert },
    selection: { anchor: header.length + prefix.length + insert.length },
    userEvent: tr.annotation(Transaction.userEvent),
    scrollIntoView: true
  }
}

export const headerEditing = [
  Prec.high(keymap.of(['Enter', 'Tab', 'Shift-Tab'].map((key) => ({ key, run: (view) => headerKey(view, key) })))),
  EditorState.transactionFilter.of(protectHeader),
  EditorView.clipboardInputFilter.of((text, state) => {
    if (state.selection.ranges.length !== 1 || !text.includes('\n')) return text
    const { from, to } = state.selection.main
    const header = sqlHeader(state.doc.toString())
    if (!header || (!from && to === state.doc.length)) return text
    return to < header.trimEnd().length ? text.replace(/\n(?!#)/g, '\n# ') : text
  })
]

export const headerFold = foldService.of((state, start) => {
  if (start !== 0) return null
  const header = sqlHeader(state.doc.toString())
  if (!header) return null
  return { from: 0, to: header.length - (header.endsWith('\n') ? 1 : 0) }
})
