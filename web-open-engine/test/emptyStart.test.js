/**
 * [INPUT]: 页面资源定义、空白浏览器存储、会话目录和本机预览。
 * [OUTPUT]: 验证首次打开不生成业务数据。显式新建的首条记录可读。换环境后清空目录。
 * [POS]: 独立 Node 测试进程。不加载业务场景或外部服务。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import test from 'node:test'
import { resources } from '../src/mock/resources.js'
import { mock } from '../src/mock/mock.js'
import { assist, orderModel, runSql } from '../src/mock/sqlrun.js'
import { installCatalog, tables, specs, labels, tablesBySource } from '../src/store/catalog.js'
import { sqlBody } from '../src/store/sqlFile.js'
import { activeTaskId, addTask, queryTree, tasks } from '../src/store/queries.js'
import { list } from '../src/store/ledger.js'

const saved = new Map()
globalThis.localStorage = { getItem: k => saved.get(k) ?? null, setItem: (k, v) => saved.set(k, v) }

test('资源定义、资产搜索和即席查询初次打开均为空，浏览不会创建记录', () => {
  for (const [key, resource] of Object.entries(resources)) {
    assert.deepEqual(resource.seed, [], key)
    assert.deepEqual([...list(key, resource.seed)], [], key)
  }
  assert.deepEqual(mock.search('', '全部'), [])
  assert.equal(activeTaskId(), 0)
  assert.equal(queryTree().tasks.length, 0)
  assert.equal(queryTree().dirs.length, 0)
  assert.equal(saved.size, 0)
})

test('空环境不从演示订单生成建议、业务列或执行结果', () => {
  assert.equal(orderModel(), '')
  assert.equal(assist('各门店实付金额').sql, undefined)
  const result = runSql('SELECT * FROM dwd_order_detail')
  assert.equal(result.ok, false)
  assert.deepEqual(result.columns, [])
  assert.deepEqual(result.rows, [])
})

test('新建命令只写入一个空白 SQL 文件，查询历史仍为空', () => {
  const row = addTask('', '我的查询')
  assert.equal(tasks().length, 1)
  assert.equal(activeTaskId(), row.id)
  assert.equal(sqlBody(row.values[2]).trim(), '')
  assert.deepEqual([...list('history')], [])
})

test('环境目录只安装声明的元数据，清空时移除表、字段、来源和标签', () => {
  installCatalog({ models: { metrics: { name: '指标', source: 'warehouse', level: 'F2', fields: ['k'] } },
    tags: { tag_a: '指标标签' } })
  assert.equal(tables.length, 1)
  assert.deepEqual(specs.metrics.fields.map(f => f[0]), ['k'])
  assert.deepEqual(specs.metrics.rows, [])
  assert.equal(tablesBySource.warehouse[0][0], 'metrics')
  assert.deepEqual(labels, [['指标标签', 'tag_a']])
  installCatalog(null)
  for (const index of [tables, specs, labels, tablesBySource]) assert.equal(Object.keys(index).length, 0)
})
