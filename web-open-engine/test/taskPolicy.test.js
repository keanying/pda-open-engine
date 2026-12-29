/**
 * [INPUT]: Node 测试框架和 PDG 全量任务目录。
 * [OUTPUT]: 验证 PDS 开关、停用回退、配置差异、Flink 固定实时和请求权限范围。
 * [POS]: 用隔离响应核对配置接口和任务弹窗共用的规则。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { TASK_TYPES, SQL_ENGINES, normalizeTask, taskTemplate } from '../src/modules/pdg/tasks/tasks.js'
import { readPolicy, taskChoices, chooseTask, policyChanges } from '../src/modules/pdg/tasks/taskPolicy.js'
import { loadTaskPolicy, saveTaskPolicy, loadAudit, loadAccounts } from '../src/api/pds.js'
import { identity } from '../src/store/identity.js'

const ids = (list) => list.map((entry) => entry.id)
const full = { revision: 1, taskTypes: ids(TASK_TYPES), sqlEngines: ids(SQL_ENGINES) }

test('PDS 只提交已知选项，空列表保留，禁用 SQL 或全部引擎后不显示 SQL', () => {
  const data = readPolicy({ ...full, updatedBy: 'admin' })
  assert.deepEqual(data, full)
  assert.equal(policyChanges(full, data).length, 0)
  data.sqlEngines = []
  assert.equal(policyChanges(full, data).length, 7)
  const filtered = taskChoices(data)
  assert.deepEqual(ids(filtered.types), ['python', 'spark_jar', 'flink_jar', 'shell'])
  assert.equal(filtered.engines.length, 0)
  assert.deepEqual(taskChoices(readPolicy({ ...data, taskTypes: [] })), { types: [], engines: [] })
  const jars = taskChoices({ ...full, taskTypes: ['flink_jar'] })
  assert.deepEqual(ids(jars.types), ['flink_jar'])
  assert.deepEqual(jars.engines, [])
  assert.equal(full.sqlEngines.length, 7)
})

test('新建任务保留仍启用的选项，仅对不可用项选择首个可用值', () => {
  const data = readPolicy({ ...full, sqlEngines: ['mysql', 'hive', 'flink'] })
  const options = taskChoices(data)
  assert.deepEqual(chooseTask(options, { type: 'sql', engine: 'spark' }), { type: 'sql', engine: 'hive' })
  assert.deepEqual(chooseTask(options, { type: 'sql', engine: 'mysql' }), { type: 'sql', engine: 'mysql' })
  assert.equal(chooseTask(taskChoices({ ...full, sqlEngines: [] }), { type: 'sql' }).type, 'python')
  assert.equal(chooseTask(taskChoices({ ...full, taskTypes: [] }), {}).type, '')
  assert.deepEqual(policyChanges(data, full).map((c) => c.label), ['Spark','Presto','StarRocks','通用'])
})

test('配置为空、缺失、未知、重复或版本错误均不放开选项', () => {
  for (const bad of [null, {}, { ...full, sqlEngines: null }, { ...full, taskTypes: ['shell', 'shell'] },
    { ...full, revision: -1 }, { ...full, sqlEngines: ['oracle'] }]) assert.throws(() => readPolicy(bad))
})

test('Flink SQL 和 Flink JAR 固定实时，旧任务对象不被改写', () => {
  for (const type of ['sql', 'flink_jar']) {
    const original = { type, engine: 'flink', mode: 'batch' }
    assert.equal(normalizeTask(original).mode, 'streaming')
    assert.equal(original.mode, 'batch')
    if (type === 'sql') {
      assert.match(taskTemplate(original, '测试人'), /STREAMING/)
      assert.doesNotMatch(taskTemplate(original, '测试人'), /BATCH/)
    }
  }
  for (const engine of full.sqlEngines.filter((id) => id !== 'flink')) {
    assert.equal(normalizeTask({ type: 'sql', engine, mode: 'streaming' }).mode, 'batch')
  }
})

test('账号目录使用登录服务。全局开关与操作审计校验账号且不发送开发环境', async (t) => {
  const calls = []
  const old = { ...identity }
  t.after(() => Object.assign(identity, old))
  Object.assign(identity, { service: 'pdq', user: { id: 'admin', roles: ['admin'] } })
  t.mock.method(globalThis, 'fetch', async (url, options) => {
    if (url === '/runtime-config.json') return Response.json({ api: '/api' })
    calls.push({ url, ...options })
    return Response.json({})
  })
  await loadAccounts()
  await loadTaskPolicy()
  await saveTaskPolicy(full)
  await loadAudit({ actor: ' test ', action: 'taskPolicy.update', before: '51' })
  assert.deepEqual(calls.map((c) => c.url), [
    '/api/pdq/session/accounts', '/api/pdg/task-policy', '/api/pdg/task-policy',
    '/api/pdg/audit?actor=test&action=taskPolicy.update&before=51'
  ])
  for (const call of calls) {
    assert.equal(call.headers['X-PDA-Account'], 'admin')
    assert.equal(call.headers['X-PDA-Environment'], undefined)
  }
  assert.equal(calls[2].method, 'PUT')
  assert.deepEqual(JSON.parse(calls[2].body), full)
})
