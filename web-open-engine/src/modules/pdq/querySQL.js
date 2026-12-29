/**
 * [INPUT]: sqlLanguage 词法区间、补全规则和 PDQ 返回的词表。
 * [OUTPUT]: 将文本区间标为 CodeMirror 装饰，按当前输入补全并定位函数参数。
 * [POS]: 即席分析只使用后端词条。编辑层直接呈现原文，不叠加第二个文本层。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { Decoration, EditorView, keymap } from '@codemirror/view'
import { EditorState, Prec } from '@codemirror/state'
import { autocompletion, acceptCompletion, pickedCompletion } from '@codemirror/autocomplete'
import { codeFolding } from '@codemirror/language'
import { completeSQL, sqlTokens, suggestSQL } from '../../components/editor/sqlLanguage.js'

export function queryLanguage(catalog) {
  function suggest(context) {
    const { state, pos, explicit } = context
    if (state.selection.ranges.length !== 1 || !state.selection.main.empty) return null
    const match = suggestSQL(state.doc.toString(), pos, catalog, explicit)
    if (!match) return null
    return {
      from: match.start,
      to: match.end,
      filter: false,
      options: match.items.map((item) => ({
        label: item.name,
        type: item.kind,
        detail: item.signature?.startsWith(item.name)
          ? item.signature.slice(item.name.length)
          : item.signature || (item.kind === 'function' ? '函数' : '关键字'),
        info: item.description || undefined,
        apply(view, completion, start, end) {
          const { insert, caret } = completeSQL(view.state.doc.toString(), { start, end }, item)
          view.dispatch({
            changes: { from: start, to: end, insert },
            selection: { anchor: caret },
            annotations: pickedCompletion.of(completion),
            userEvent: 'input.complete',
            scrollIntoView: true
          })
        }
      }))
    }
  }
  return [
    EditorView.decorations.compute(['doc'], (state) => {
      const marks = []
      for (const { start, end, type } of sqlTokens(state.doc.toString(), catalog)) {
        marks.push(Decoration.mark({ class: 'tk-' + type }).range(start, end))
      }
      return Decoration.set(marks)
    }),
    autocompletion({
      override: [suggest],
      activateOnTypingDelay: 60,
      interactionDelay: 0,
      maxRenderedOptions: 60
    }),
    Prec.highest(keymap.of([{ key: 'Tab', run: acceptCompletion }])),
    EditorState.languageData.of(() => [{ commentTokens: { line: '--' } }]),
    EditorState.phrases.of({
      'Fold line': '收起文件注释',
      'Unfold line': '展开文件注释',
      'folded code': '文件注释',
      unfold: '展开文件注释'
    }),
    codeFolding({ placeholderText: '文件注释' })
  ]
}
