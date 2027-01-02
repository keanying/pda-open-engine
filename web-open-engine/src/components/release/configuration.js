/**
 * [INPUT]: 已冻结的变更项或环境对比明细、两侧配置与稳定序列化。
 * [OUTPUT]: configuration 按变量名与路径生成配置差异，隐藏敏感值。基线展示负责人账号。baselineSource 标明创建环境。
 * [POS]: 按对象类型注册展示规则。未知字段逐层展开，代码另由 ReleaseDiff 展示。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { stableValue } from './difference.js'

const word = (dict, key) => Object.hasOwn(dict, key) ? dict[key] : key
const minutes = (n) => n + ' 分钟'
const labels = {
  id: '标识', name: '名称', target: '关联对象', owner: '负责人', ownerId: '负责人账号', description: '说明', desc: '说明',
  folderId: '所属目录', parentId: '上级目录', type: '任务类型', engine: '执行引擎', mode: '运行模式',
  table: '表名', layer: '数仓分层', enabled: '启用状态', dependsOn: '上游依赖', args: '启动参数',
  mainClass: '入口类', uri: '程序包地址', originStage: '创建环境', dir: '画布方向', edge: '连线方式',
  taskId: '任务', flowId: '子工作流', collapsed: '收起', ids: '成员', x: '横坐标', y: '纵坐标',
  cron: 'Cron 表达式', cycle: '调度周期', clock: '运行时间', minute: '每小时触发分钟', weekday: '星期',
  monthday: '每月触发日', timezone: '时区', start: '生效时间', end: '失效时间', execution: '执行方式',
  concurrency: '并发策略', retries: '重试次数', retryMinutes: '重试间隔', timeout: '超时时间',
  sla: '保障要求', time: '每日保障时间', events: '告警条件', lead: '提前预警', parameters: '参数',
  env: '环境变量', nodes: '工作流节点', edges: '依赖连线', groups: '分组', view: '画布', jar: '程序包'
}
const glossary = {
  cycle: { hourly: '每小时', daily: '每天', weekly: '每周', monthly: '每月', cron: '自定义 Cron' },
  execution: { dlc: 'DLC', preview: '本地校验' },
  type: { sql: 'SQL', python: 'Python', shell: 'Shell', spark_jar: 'Spark JAR', flink_jar: 'Flink JAR' },
  mode: { batch: '离线', streaming: '实时' },
  engine: { hive: 'Hive', mysql: 'MySQL', spark: 'Spark', flink: 'Flink', starrocks: 'StarRocks', presto: 'Presto' },
  concurrency: { skip: '跳过本次', queue: '排队等候', parallel: '并行运行' },
  originStage: { dev: '开发', pre: '预发', prod: '生产' },
  events: { warning: '临近保障时间', late: '超时未就绪', failed: '运行失败' },
  dir: { LR: '从左到右', TB: '从上到下' }, edge: { curve: '曲线', straight: '直线' }
}
export function baselineSource(item) {
  if (item.kind !== 'baseline') return ''
  const origin = item.originStage || item.after?.originStage || item.before?.originStage
  return origin ? word(glossary.originStage, origin) + '创建' : '历史配置'
}
const types = { string: '文本', number: '数字', boolean: '布尔', date: '日期', time: '时间',
  'datetime-local': '日期时间', expression: '时间表达式' }
const units = { year: '年', month: '月', day: '天', hour: '小时', minute: '分钟', second: '秒', week: '周' }

// 新增配置类型时只需登记分组和字段。未登记的数据保留原字段名。
const schemas = {
  schedule: [
    ['调度', ['enabled', 'execution', 'cycle', 'cron', 'timezone', 'clock', 'minute', 'weekday', 'monthday', 'start', 'end', 'time']],
    ['运行策略', ['concurrency', 'timeout', 'retries', 'retryMinutes', 'sla']]
  ],
  baseline: [['数据基线', ['originStage', 'enabled', 'time', 'owner', 'ownerId', 'events', 'lead']]],
  task: [['任务设置', ['type', 'engine', 'mode', 'table', 'layer', 'dependsOn']], ['程序包', ['jar']]],
  flow: [['工作流依赖', ['dependsOn', 'edges']], ['工作流节点', ['nodes']], ['分组与画布', ['groups', 'view']]]
}
const environment = ['环境变量', ['env', 'parameters', 'envVars', 'environmentVariables']]
const basic = ['基本信息', ['name', 'id', 'target', 'folderId', 'parentId', 'description', 'desc', 'owner']]
const sensitive = /pass(word|wd)|^pwd$|secret|token|api[_-]?key|private[_-]?key|access[_-]?key|credential|authorization|密码|密钥/i
const masked = '••••••'
const plain = (value) => value !== null && typeof value === 'object' && !Array.isArray(value)
const render = (key, value) => {
  if (value === null) return '空值'
  if (typeof value === 'boolean') return key === 'enabled' ? (value ? '已启用' : '已停用') : (value ? '是' : '否')
  if (Array.isArray(value)) return value.length ? value.map((v) => render(key, v)).join('、') : '空列表'
  if (plain(value)) return '空对象'
  if (key === 'start' || key === 'end') return value ? String(value).replace('T', ' ') : '不限制'
  if (value === '') return '空字符串'
  if (key === 'weekday' && '日一二三四五六'[value]) return '星期' + '日一二三四五六'[value]
  if (key === 'monthday') return value + ' 日'
  if (key === 'retries') return value + ' 次'
  if (['retryMinutes', 'timeout', 'lead'].includes(key)) return minutes(value)
  return String(word(Object.hasOwn(glossary, key) ? glossary[key] : {}, value))
}

function parameter(row) {
  const { name, value, type, unit, relative, format, desc, ...rest } = row
  if (sensitive.test(name) || row.sensitive === true) return { text: masked }
  const label = [word(types, type), relative && '相对时间', format, desc].filter(Boolean)
  for (const [k, v] of Object.entries(rest)) label.push(k + ' ' + (sensitive.test(k) ? masked : render(k, v)))
  return {
    text: [render('', value), unit && word(units, unit)].filter(Boolean).join(' '),
    note: label.join(' · ')
  }
}

function variables(settings, put) {
  const { parameters, env } = settings
  const rows = Array.isArray(parameters) ? parameters.filter((row) => row?.name) : []
  if (typeof env !== 'string' || !env) return
  // 编辑器同步生成的 NAME=VALUE 与参数表是同一份数据，只展示一次。
  const normalized = env.replaceAll('\r\n', '\n')
  if (normalized.trimEnd() === rows.map((v) => v.name + '=' + v.value).join('\n').trimEnd()) return
  for (const line of normalized.split('\n')) {
    const pos = line.indexOf('=')
    const key = pos > 0 ? line.slice(0, pos).trim() : ''
    if (!key && !line.trim()) continue
    const value = key ? line.slice(pos + 1) : line
    put('环境变量', ['env', key], key || '未命名变量', value, {
      text: sensitive.test(key || line) ? masked : render('', value), note: '环境变量文本'
    })
  }
}

function collect(kind, data) {
  const fields = new Map()
  const counts = new Map()
  const put = (group, path, label, raw, display) => {
    const pathKey = JSON.stringify(path)
    const count = (counts.get(pathKey) || 0) + 1
    counts.set(pathKey, count)
    fields.set(pathKey + '#' + count, { group, label: label + (count > 1 ? ' (' + count + ')' : ''), raw, display })
  }
  function walk(group, path, label, value) {
    const key = path.at(-1)
    if (sensitive.test(key) || (plain(value) && (value.sensitive === true || sensitive.test(value.name || value.key || ''))))
      return put(group, path, label, value, { text: masked })
    if (plain(value) && Object.keys(value).length) {
      for (const k of Object.keys(value).sort()) {
        const title = label && label !== group ? label + ' · ' + word(labels, k) : word(labels, k)
        walk(group, [...path, k], title, value[k])
      }
    } else if (Array.isArray(value) && value.some((v) => typeof v === 'object' && v !== null)) {
      value.forEach((item, i) => {
        const name = item?.name || item?.key
        if (group === '环境变量' && typeof name === 'string' && name) {
          put(group, [...path, name], name, item, parameter({ ...item, name }))
          return
        }
        const id = item?.taskId || item?.flowId || item?.id || i + 1
        const title = label === group ? String(id) : label + ' ' + id
        if (key === 'edges' && Array.isArray(item)) {
          put(group, [...path, id], title, item, { text: item.join(' → ') })
        } else walk(group, [...path, id], title, item)
      })
    } else put(group, path, label, value, { text: render(key, value) })
  }
  if (!data) return fields
  variables(data, put)
  const used = new Set(['code'])
  if (Array.isArray(data.parameters) && !data.parameters.length) used.add('parameters')
  if (typeof data.env === 'string') used.add('env')
  if (kind === 'schedule') {
    if (data.time === data.cron + ' · ' + data.timezone) used.add('time')
    // 表单保留上一个周期的输入。只展示本周期参与计算的字段。
    const active = { hourly: ['minute'], daily: ['clock'], weekly: ['clock', 'weekday'], monthly: ['clock', 'monthday'], cron: [] }
    if (Object.hasOwn(active, data.cycle)) {
      for (const k of ['clock', 'minute', 'weekday', 'monthday']) if (!active[data.cycle].includes(k)) used.add(k)
    }
  }
  for (const [group, keys] of [environment, ...(Object.hasOwn(schemas, kind) ? schemas[kind] : []), basic, ['其他配置', Object.keys(data).sort()]]) {
    for (const key of keys) {
      if (used.has(key) || !Object.hasOwn(data, key)) continue
      used.add(key)
      const title = kind === 'schedule' && key === 'time' ? '调度说明' : word(labels, key)
      walk(group, [key], title, data[key])
    }
  }
  return fields
}

export function configuration(item) {
  if (!item) return []
  const before = collect(item.kind, item.before)
  const kept = item.status === 'retained'
  const after = kept ? before : collect(item.kind, item.after)
  const sections = new Map()
  for (const key of new Set([...after.keys(), ...before.keys()])) {
    const a = before.get(key), b = after.get(key)
    const { group, label } = b || a
    if (!sections.has(group)) sections.set(group, { title: group, changes: 0, rows: [] })
    const section = sections.get(group)
    const status = !a ? 'added' : !b ? 'removed' : stableValue(a.raw) === stableValue(b.raw) ? 'same' : 'modified'
    if (status === 'modified' && typeof a.raw !== typeof b.raw && a.display.text === b.display.text && a.display.text !== masked) {
      for (const side of [a, b]) side.display.note = word(types, typeof side.raw)
    }
    if (status !== 'same') section.changes++
    section.rows.push({ key, label, before: a?.display, after: b?.display, status })
  }
  for (const section of sections.values()) section.rows.sort((a, b) => (a.status === 'same') - (b.status === 'same'))
  return [...sections.values()].sort((a, b) => (a.changes === 0) - (b.changes === 0))
}
