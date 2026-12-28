/**
 * [INPUT]: 任务语言、Hive 等 SQL 方言和无文件头的源码。
 * [OUTPUT]: 在独立工作线程中返回排版后的文本或格式错误。
 * [POS]: 只做语法排版。Python 和 Shell 的 WASM 来自本地构建资源。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { format as sql } from 'sql-formatter'
import initPython, { format as python } from '@wasm-fmt/ruff_fmt/vite'
import initShell, { format as shell } from '@wasm-fmt/shfmt/vite'

async function format({ code, type, engine }) {
  if (type === 'sql') {
    const language =
      { spark: 'spark', hive: 'hive', presto: 'trino', mysql: 'mysql', starrocks: 'mysql', flink: 'sql' }[
        engine
      ] || 'sql'
    return sql(code, {
      language,
      tabWidth: 2,
      keywordCase: 'upper',
      paramTypes: { custom: [{ regex: '\\$\\{[^}]+\\}' }] }
    })
  }
  if (type === 'python') {
    await initPython()
    return python(code, 'task.py', { indent_width: 4, line_width: 88 })
  }
  if (type === 'shell') {
    await initShell()
    return shell(code, 'task.sh', { indent: 2 })
  }
  throw Error('未支持的代码类型')
}
self.onmessage = async ({ data }) => {
  try {
    self.postMessage({ result: await format(data) })
  } catch (e) {
    self.postMessage({ error: String(e.message || e).slice(0, 240) })
  }
}
