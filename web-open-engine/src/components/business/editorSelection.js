/**
 * [INPUT]: CodeMirror 文档、视图坐标和鼠标修饰键。
 * [OUTPUT]: 按屏幕列框选，逐行拆分普通选区，批量选择同名词。
 * [POS]: PDQ 即席分析与 PDG 共用。位置交给编辑器测量，避免按字符数猜测中文宽度。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { EditorSelection, Prec } from '@codemirror/state'
import { EditorView, keymap } from '@codemirror/view'
import { addCursorAbove, addCursorBelow } from '@codemirror/commands'
import { selectSelectionMatches, selectNextOccurrence } from '@codemirror/search'

export function splitLines({ state, dispatch }) {
  const ranges = []
  for (const { from, to } of state.selection.ranges) {
    const first = state.doc.lineAt(from)
    for (let n = first.number; n <= state.doc.lines; n++) {
      const line = state.doc.line(n)
      if (n !== first.number && line.from >= to) break
      ranges.push(EditorSelection.range(Math.max(from, line.from), Math.min(to, line.to)))
      if (to <= line.to) break
    }
  }
  dispatch({ selection: EditorSelection.create(ranges), userEvent: 'select' })
  return true
}

function allMatches(view) {
  if (view.state.selection.main.empty) selectNextOccurrence(view)
  return selectSelectionMatches(view)
}

function columnSelection(view, event) {
  if (!(event.button === 0 && event.altKey) && event.button !== 1 && !(event.button === 2 && event.shiftKey))
    return null
  // 以内容区为原点，滚动时随内容移动。纵向使用行块，跳过已折叠的行。
  const x0 = event.clientX - view.contentDOM.getBoundingClientRect().left
  const y0 = event.clientY - view.documentTop
  const initial = view.state.selection
  return {
    update() {},
    get(current, extend, multiple) {
      const top = view.documentTop
      const left = view.contentDOM.getBoundingClientRect().left + x0
      const bottom = current.clientY - top
      const low = Math.min(y0, bottom)
      const high = Math.max(y0, bottom)
      const ranges = multiple ? [...initial.ranges] : []
      const height = view.defaultLineHeight
      let block = view.lineBlockAtHeight(Math.max(0, low))
      while (block.top <= high) {
        // 自动换行时每个视觉行分别命中，短行由编辑器限制在行末。
        const rows = view.lineWrapping ? Math.max(1, Math.round(block.height / height)) : 1
        const step = block.height / rows
        for (let row = 0; row < rows; row++) {
          const start = block.top + row * step
          if (start + step <= low || start > high) continue
          const y = top + start + step / 2
          const a = view.posAtCoords({ x: left, y }, false)
          const b = view.posAtCoords({ x: current.clientX, y }, false)
          ranges.push(EditorSelection.range(a, b))
        }
        if (block.to >= view.state.doc.length || block.bottom > high) break
        const next = view.lineBlockAt(block.to + 1)
        if (next.to <= block.to) break
        block = next
      }
      return ranges.length ? EditorSelection.create(ranges, bottom < y0 ? 0 : ranges.length - 1) : initial
    }
  }
}

export const selectionKeys = Prec.high([
  EditorView.mouseSelectionStyle.of(columnSelection),
  EditorView.domEventHandlers({
    contextmenu(event) {
      if (event.shiftKey && event.button === 2) {
        event.preventDefault()
        return true
      }
      return false
    }
  }),
  keymap.of([
    { key: 'Shift-Alt-ArrowUp', run: addCursorAbove, preventDefault: true },
    { key: 'Shift-Alt-ArrowDown', run: addCursorBelow, preventDefault: true },
    { key: 'Mod-Shift-l', run: splitLines, preventDefault: true },
    { key: 'Alt-F3', run: allMatches, preventDefault: true }
  ])
])
