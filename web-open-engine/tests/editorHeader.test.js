/**
 * [INPUT]: CodeMirror 文档事务、折叠标记和平台文件头。
 * [OUTPUT]: 验证手填项导航、折叠、全选粘贴、删除、撤销和旧文件兼容。
 * [POS]: 即席分析和数据开发共用同一套编辑行为。用内存文档验证原文。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import test from 'node:test'
import assert from 'node:assert/strict'
import { EditorState } from '@codemirror/state'
import { foldEffect, foldable } from '@codemirror/language'
import { history, undo } from '@codemirror/commands'
import { headerEditing, headerFold, headerKey } from '../src/components/business/editorHeader.js'
import { createSQLFile, sqlHeader, emptyChange } from '../src/store/sqlFile.js'

const header = createSQLFile('嘿嘿', '林晓', new Date(2026, 11, 28), '').replace('# 用途   : ', '# 用途   : 对账')
const doc = header + 'SELECT 1'
function editor(text = doc) {
  const view = {
    state: EditorState.create({ doc: text, extensions: [headerEditing, headerFold, history()] }),
    dispatch(change) {
      view.state = change.startState ? change.state : view.state.update(change).state
    }
  }
  return view
}

test('全选粘贴保留本文件的手填注释，撤销还原正文，删除只清空正文', () => {
  for (const prefix of ['', '#!/usr/bin/env bash\n']) {
    const original = prefix + doc
    const view = editor(original)
    for (const replacement of ['SELECT 2', createSQLFile('其他', '王洋', new Date(), 'SELECT 2'), '']) {
      view.dispatch({ selection: { anchor: 0, head: original.length } })
      view.dispatch({
        ...view.state.replaceSelection(replacement),
        userEvent: replacement ? 'input.paste' : 'delete.backward'
      })
      assert.equal(view.state.sliceDoc(), prefix + header + (replacement ? 'SELECT 2' : ''))
      assert.equal(view.state.selection.main.head, view.state.doc.length)
      assert(undo(view))
      assert.equal(view.state.sliceDoc(), original)
    }
  }
})

test('Tab 切换用途、说明和变更列，回车续写记录，折叠时移至正文', () => {
  const view = editor()
  const key = (name) => assert(headerKey(view, name))
  key('Tab')
  assert.equal(view.state.sliceDoc(view.state.selection.main.from, view.state.selection.main.to), '对账')
  key('Tab')
  const note = view.state.selection.main.head
  assert.equal(view.state.doc.lineAt(note).number, 6)
  key('Shift-Tab')
  assert.equal(view.state.doc.lineAt(view.state.selection.main.head).number, 3)
  key('Tab')
  assert.equal(view.state.selection.main.head, note)
  for (const value of ['1', '2026-12-28', '林晓', '新建', '初版']) {
    key('Tab')
    view.dispatch(view.state.replaceSelection(value))
  }
  key('Enter')
  assert.equal(view.state.doc.line(12).text, '# 1    | 2026-12-28 | 林晓   | 新建     | 初版')
  assert.equal(view.state.doc.line(13).text, emptyChange)
  const before = view.state.sliceDoc()
  const fold = foldable(view.state, 0, view.state.doc.line(1).to)
  assert.equal(fold.from, 0)
  view.dispatch({ effects: foldEffect.of(fold) })
  assert.equal(view.state.selection.main.head, sqlHeader(before).length)
  assert.equal(view.state.sliceDoc(), before)
})

test('普通注释和历史代码不套用平台文件头按键', () => {
  const text = '# 查询说明\nSELECT 1'
  const view = editor(text)
  assert.equal(headerKey(view, 'Tab'), false)
  assert.equal(foldable(view.state, 0, view.state.doc.line(1).to), null)
  view.dispatch({ selection: { anchor: 0, head: text.length } })
  view.dispatch({ ...view.state.replaceSelection('SELECT 3'), userEvent: 'input.paste' })
  assert.equal(view.state.sliceDoc(), 'SELECT 3')
})
