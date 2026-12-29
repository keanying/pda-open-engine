/**
 * [INPUT]: 任务类型、执行引擎、运行模式、创建人和平台文件头。
 * [OUTPUT]: 将任务类型与 SQL 引擎映射到附件中的 SVG 标识。生成文件头和注释示例。自检时区分空正文和未完成的配置。
 * [POS]: 沿用案例的任务约定。由目录、编辑器和模拟运行共用。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { createSQLFile } from '../../../store/sqlFile.js'

export const TASK_TYPES = [
  { id: 'sql', label: 'SQL', extension: 'sql', description: 'Spark / Hive / Flink / Presto / StarRocks / MySQL' },
  { id: 'python', label: 'Python', extension: 'py', description: 'Python 脚本' },
  { id: 'spark_jar', label: 'Spark JAR', extension: 'jar', description: 'Spark 程序包', jar: true },
  { id: 'flink_jar', label: 'Flink JAR', extension: 'jar', description: 'Flink 程序包', jar: true },
  { id: 'shell', label: 'Shell', extension: 'sh', description: 'Shell 脚本' }
]
export const SQL_ENGINES = [
  { id: 'spark', label: 'Spark' },
  { id: 'hive', label: 'Hive' },
  { id: 'flink', label: 'Flink' },
  { id: 'presto', label: 'Presto' },
  { id: 'starrocks', label: 'StarRocks' },
  { id: 'mysql', label: 'MySQL' },
  { id: 'sql', label: '通用' }
]
export const typeOf = (t) => TASK_TYPES.find((k) => k.id === t.type) || TASK_TYPES[0]
export const isJar = (t) => !!typeOf(t).jar
export const modeLabel = (t) => (t.mode === 'streaming' ? '实时' : '离线')
export function taskLabel(t) {
  if (t.type !== 'sql') return typeOf(t).label
  const engine = SQL_ENGINES.find((e) => e.id === t.engine)?.label
  if (!engine) return 'SQL'
  return engine.endsWith('SQL') ? engine : engine + ' SQL'
}
const sqlIcons = { hive: 'icon-Hive', spark: 'icon-sparkSQL', flink: 'icon-Flink' }
export function taskIcon(task) {
  if (isJar(task)) return 'icon-jar-ract'
  if (task.type === 'python') return 'icon-python'
  if (task.type === 'shell') return 'icon-shell'
  return Object.hasOwn(sqlIcons, task.engine) ? sqlIcons[task.engine] : 'icon-SQL'
}
export const defaultMode = (type, engine) =>
  type === 'flink_jar' || (type === 'sql' && engine === 'flink') ? 'streaming' : 'batch'
export function normalizeTask(t) {
  const type = TASK_TYPES.some((k) => k.id === t.type) ? t.type : 'sql'
  const engine =
    type === 'sql'
      ? SQL_ENGINES.some((e) => e.id === t.engine)
        ? t.engine
        : 'spark'
      : { spark_jar: 'spark', flink_jar: 'flink', python: 'python', shell: 'bash' }[type]
  return {
    ...t,
    type,
    engine,
    mode:
      defaultMode(type, engine) === 'batch'
        ? 'batch'
        : ['batch', 'streaming'].includes(t.mode)
          ? t.mode
          : defaultMode(type, engine),
    code: typeof t.code === 'string' ? t.code : '',
    jar: { uri: '', mainClass: '', args: '', ...(t.jar || {}) }
  }
}
export function taskTemplate(t, author, created = new Date()) {
  if (isJar(t)) return ''
  const directive = t.type === 'shell' ? '#!/usr/bin/env bash\n' : ''
  // 新任务的示例不能充当真实代码。保留示例，用户补写正文后才参加运行。
  const prefix = t.type === 'sql' ? '-- ' : '# '
  const example = sourceTemplate(t)
    .split('\n')
    .map((line) => (!line || line.startsWith(prefix) ? line : prefix + line))
    .join('\n')
  return directive + createSQLFile(t.name || '新任务', author, created, example)
}
function sourceTemplate(t) {
  if (t.type === 'python')
    return `from datetime import date\n\n\ndef main():\n    biz_date = date.today().isoformat()\n    print(f"业务日期: {biz_date}")\n    # 在此编写数据处理逻辑\n\n\nif __name__ == "__main__":\n    main()\n`
  if (t.type === 'shell')
    return `set -euo pipefail\n\nBIZ_DATE="\${1:-$(date +%F)}"\nprintf '业务日期: %s\\n' "$BIZ_DATE"\n# 在此编写处理命令\n`
  if (t.engine === 'flink')
    return `-- 先定义 source_table 和 sink_table 的字段及连接器\nSET 'execution.runtime-mode' = '${t.mode === 'streaming' ? 'STREAMING' : 'BATCH'}';\n\nINSERT INTO sink_table\nSELECT\n    *\nFROM source_table;\n`
  if (t.engine === 'spark') return `-- Spark SQL\n\nSELECT\n    *\nFROM source_table\nWHERE dt = '\${bizdate}';\n`
  return `-- ${taskLabel(t)}\n\nSELECT\n    *\nFROM source_table\nLIMIT 100;\n`
}
export function validateJar(jar) {
  if (!jar.uri?.trim()) return '请填写程序包地址'
  if (!/\.jar(?:[?#].*)?$/i.test(jar.uri.trim())) return '程序包地址应指向 .jar 文件'
  if (!jar.mainClass?.trim()) return '请填写入口类'
  if (!/^[A-Za-z_$][\w$]*(\.[A-Za-z_$][\w$]*)*$/.test(jar.mainClass.trim()))
    return '入口类格式不正确，例如 com.example.Main'
  return null
}

// 与服务端 EmptyReason 保持一致。只用于自检提示，实际执行范围以服务端为准。
export function emptyTask(t) {
  if (isJar(t)) return ![t.jar?.uri, t.jar?.mainClass, t.jar?.args].some((part) => part?.trim())
  let code = (t.code || '').trim()
  if (t.type !== 'sql') return !code.split('\n').some((s) => s.trim() && !s.trimStart().startsWith('#'))
  while (code) {
    if (code.startsWith(';')) code = code.slice(1).trimStart()
    else if (code.startsWith('/*') && !code.startsWith('/*!')) {
      const end = code.indexOf('*/', 2)
      if (end === -1) return false
      code = code.slice(end + 2).trimStart()
    } else if (code.startsWith('--') || (code.startsWith('#') && !code.startsWith('#{'))) {
      const end = code.search(/[\r\n]/)
      if (end === -1) return true
      code = code.slice(end + 1).trimStart()
    } else return false
  }
  return true
}
