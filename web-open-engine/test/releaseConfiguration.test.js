/**
 * [INPUT]: 调度规则、时间参数、环境变量、基线、未知字段和冻结对比快照。
 * [OUTPUT]: 验证字段级变化、敏感值遮盖、按名称对齐、告警来源、负责人账号及扩展类型。
 * [POS]: 覆盖 PDG 与 PDS 共用的配置展示逻辑，不依赖浏览器。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import test from 'node:test'
import assert from 'node:assert/strict'
import { configuration, baselineSource } from '../src/components/release/configuration.js'
import { checkBaseline } from '../src/modules/pdg/operations/baseline.js'

const rowsOf = (item) => configuration(item).flatMap((g) => g.rows)
const byLabel = (rows, name) => rows.find((r) => r.label === name)

test('调度与重试按字段显示，空值、零和关闭状态均可辨别', () => {
  const before = { enabled: false, target: 'flow', cycle: 'daily', timezone: 'UTC', retries: 0, timeout: 10,
    cron: '0 0 * * *', time: '0 0 * * * · UTC', start: '', concurrency: 'skip' }
  const after = { ...before, enabled: true, retries: 1, timeout: 60, start: '2026-01-01T00:30', concurrency: 'queue' }
  const groups = configuration({ kind: 'schedule', before, after })
  assert.deepEqual(groups.map((g) => [g.title, g.changes]), [['调度', 2], ['运行策略', 3], ['基本信息', 0]])
  const rows = groups.flatMap((g) => g.rows)
  assert.equal(byLabel(rows, '启用状态').before.text, '已停用')
  assert.equal(byLabel(rows, '启用状态').after.text, '已启用')
  assert.equal(byLabel(rows, '重试次数').before.text, '0 次')
  assert.equal(byLabel(rows, '并发策略').after.text, '排队等候')
  assert.equal(byLabel(rows, '生效时间').before.text, '不限制')
  assert.equal(byLabel(rows, '生效时间').after.text, '2026-01-01 00:30')
  assert.equal(byLabel(rows, '超时时间').after.text, '60 分钟')
  assert.equal(byLabel(rows, '调度说明'), undefined)
  assert.equal(byLabel(rows, 'Cron 表达式').status, 'same')
})

test('按变量名对齐，避免镜像文本重复，显示日期偏移和说明，保留真实变化', () => {
  const date = { name: 'bizdate', value: 'T-1', relative: true, type: 'date', unit: 'day', format: 'yyyyMMdd', desc: '营业日' }
  const area = { name: 'area', type: 'string', value: '华东' }
  const before = { code: 'SELECT 1', parameters: [date, area] }
  const after = { code: 'SELECT 2', parameters: [area, { ...date, value: 'T-2' }], env: 'area=华东\nbizdate=T-2' }
  const groups = configuration({ kind: 'flow', before, after })
  assert.equal(groups.length, 1)
  assert.equal(groups[0].title, '环境变量')
  assert.equal(groups[0].changes, 1)
  assert.equal(groups[0].rows.length, 2)
  const [first, second] = groups[0].rows
  assert.equal(first.label, 'bizdate')
  assert.equal(first.after.text, 'T-2 天')
  assert.match(first.after.note, /日期.*相对时间.*yyyyMMdd.*营业日/)
  assert.equal(second.status, 'same')
  assert(!JSON.stringify(groups).includes('SELECT'))
})

test('文本环境变量保留等号和重复键，隐藏口令后仍能区分变更', () => {
  const before = { env: 'HOST=db\r\nPASSWORD=old-value\nOLD=foo\nURL=a=b\nHOST=test' }
  const after = { env: 'HOST=db\nPASSWORD=new-value\nURL=a=b\nHOST=test\nADD=0', parameters: [{ name: 'API_KEY', value: 'never-shown' }] }
  const rows = rowsOf({ kind: 'task', before, after })
  assert.equal(byLabel(rows, 'URL').after.text, 'a=b')
  assert.equal(byLabel(rows, 'OLD').status, 'removed')
  assert.equal(byLabel(rows, 'ADD').status, 'added')
  assert.equal(byLabel(rows, 'HOST (2)').status, 'same')
  assert.equal(byLabel(rows, 'PASSWORD').status, 'modified')
  assert.doesNotMatch(JSON.stringify(rows), /old-value|new-value|never-shown/)
})

test('可扩展配置保留未知字段、类型变化和空列表，目标独有项不显示成删除', () => {
  const before = { nested: { a: 1, nestedSecret: 'test-token' }, flags: [], inherit: null, trial: false }
  const after = { nested: { nestedSecret: 'test-token', a: '1' }, flags: [], inherit: false, trial: false }
  const rows = rowsOf({ kind: 'extension', before, after })
  assert.equal(byLabel(rows, 'nested · a').status, 'modified')
  assert.equal(byLabel(rows, 'nested · a').before.note, '数字')
  assert.equal(byLabel(rows, 'nested · a').after.note, '文本')
  assert.equal(byLabel(rows, 'flags').after.text, '空列表')
  assert.equal(byLabel(rows, 'inherit').before.text, '空值')
  assert.equal(byLabel(rows, 'inherit').after.text, '否')
  assert.doesNotMatch(JSON.stringify(rows), /test-token/)
  assert(rowsOf({ kind: 'extension', before, status: 'retained' }).every((row) => row.status === 'same'))
  assert.deepEqual(configuration(null), [])
})

test('不同来源允许同名基线，目标独立保存自己的规则', () => {
  const b = { id: 'dev1', ownerId: 'ops', originStage: 'dev', enabled: true, target: 'flow', time: '06:30', name: '日结', events: ['late', 'failed'] }
  assert.equal(checkBaseline({ ...b, id: 'pre1', originStage: 'pre' }, [b]), '')
  assert.match(checkBaseline({ ...b, id: 'dev2' }, [b]), /重复/)
  const rows = rowsOf({ kind: 'baseline', after: b })
  assert.equal(byLabel(rows, '创建环境').after.text, '开发')
  assert.equal(byLabel(rows, '负责人账号').after.text, 'ops')
  assert.equal(byLabel(rows, '告警条件').after.text, '超时未就绪、运行失败')
})

test('变量对象数组按键名对齐，同名基线区分创建环境', () => {
  const before = { envVars: [{ key: 'PASSWORD', value: 'private-1' }, { name: 'store', value: 3 }] }
  const after = { envVars: [{ name: 'store', value: 3 }, { key: 'PASSWORD', value: 'private-2' }],
    parameters: [{ name: 'REGION', sensitive: true, value: 'private-3', desc: 'private-3' }] }
  const rows = rowsOf({ kind: 'task', before, after })
  assert.equal(byLabel(rows, 'store').status, 'same')
  assert.equal(byLabel(rows, 'PASSWORD').status, 'modified')
  assert.doesNotMatch(JSON.stringify(rows), /private-/)
  assert.equal(baselineSource({ kind: 'baseline', originStage: 'dev' }), '开发创建')
  assert.equal(baselineSource({ kind: 'baseline', before: { originStage: 'pre' } }), '预发创建')
  assert.equal(baselineSource({ kind: 'baseline' }), '历史配置')
  assert.equal(baselineSource({ kind: 'flow' }), '')
})

test('Cron 和每周调度只展示生效的时间输入', () => {
  const defaults = { clock: '08:00', minute: 1, monthday: 5, weekday: 2, cron: '0 8 * * 2' }
  const cron = rowsOf({ kind: 'schedule', after: { ...defaults, cycle: 'cron' } })
  assert.deepEqual(cron.map((v) => v.label), ['调度周期', 'Cron 表达式'])
  const weekly = rowsOf({ kind: 'schedule', after: { ...defaults, cycle: 'weekly' } })
  assert.equal(byLabel(weekly, '星期').after.text, '星期二')
  assert.equal(byLabel(weekly, '运行时间').after.text, '08:00')
  assert.equal(byLabel(weekly, '每月触发日'), undefined)
})
