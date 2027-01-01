/**
 * [INPUT]: 本地替代的 PDQ 请求、状态和分页，以及内存中的浏览器历史。
 * [OUTPUT]: 验证 StarRocks 授权目录、提交次数、快照读取、会话失效、切换与取消。检查两个模块的历史边界。
 * [POS]: 覆盖浏览器与服务端执行协议。测试不依赖真实网络或云身份。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { queryMode, requestQuery, readQuery, cancelQuery, failure } from '../src/api/queryExecution.js'
import { submitQuery, followQuery } from '../src/modules/pdq/queryRun.js'

const cache = new Map()
globalThis.localStorage = {
  getItem: (k) => cache.get(k) ?? null,
  setItem: (k, v) => cache.set(k, v)
}
const saved = () => JSON.parse(cache.get('pda.tables.v7.history')).find((r) => r.id === 'q1')
const job = { id: 'q1', started: Date.now(), mode: 'local', log: [], ms: 1, total: 0, status: 'running' }
const done = { ...job, total: 12, status: 'success' }
const response = (v, code = 200) => new Response(JSON.stringify(v), { status: code })
function simulate(t, handle) {
  const calls = []
  t.mock.method(globalThis, 'fetch', async (path, params) => {
    if (path === '/runtime-config.json') return response({ api: '/api' })
    const url = path.slice('/api/pdq/queries'.length)
    const method = params.method || 'GET'
    calls.push([method, url])
    return handle(url, method, params.body ? JSON.parse(params.body) : undefined)
  })
  return calls
}

test('即席查询只下发一次，分页与历史只读快照，行内容不写入浏览器存储', async (t) => {
  const calls = simulate(t, (path, method, body) => {
    if (path === '/options') return response({ mode: 'local' })
    if (method === 'POST') {
      assert.deepEqual(body, { sql: 'SELECT 1', mode: 'local' })
      return response(job, 202)
    }
    if (path === '/q1') return response(done)
    return response({
      rows: [[path.includes('offset=10') ? 'page2' : 'preview-secret']],
      columns: ['value'],
      total: 12
    })
  })
  const opts = await queryMode()
  const entry = await submitQuery('每日查询', 'SELECT 1', opts.mode)
  assert.equal(saved().status, 'running')
  const first = await followQuery(entry, () => true, assert.fail)
  assert.equal(first.rows[0][0], 'preview-secret')
  assert.equal((await first.loadPage(10, 10)).rows[0][0], 'page2')
  const again = await followQuery(saved(), () => true, assert.fail)
  assert.deepEqual(again.rows, first.rows)
  assert.equal(saved().status, 'success')
  assert(!cache.get('pda.tables.v7.history').includes('preview-secret'))
  assert.equal(calls.filter(([method]) => method === 'POST').length, 1)
  assert(calls.some(([, path]) => path === '/q1/rows?offset=10&limit=10'))
})

test('开发查询仅传运行参数，取消后不读取行，不修改即席历史', async (t) => {
  const history = cache.get('pda.tables.v7.history')
  const calls = simulate(t, (path, method, body) => {
    if (!path) {
      assert.deepEqual(body.parameters, [{ name: 'day', type: 'date', value: 'T-1', relative: true }])
      assert.equal(body.mode, 'local')
      return response(job)
    }
    if (path === '/q1/cancel') return response({ ...job, status: 'canceling' })
    return response({ ...job, status: 'canceled' })
  })
  assert.throws(() => requestQuery('SELECT 1', ''), /确认数据来源/)
  const v = await requestQuery('SELECT ${day}', 'local', [
    { name: 'day', type: 'date', value: 'T-1', relative: true, desc: '不会发送' }
  ])
  await cancelQuery(v.id)
  assert.equal((await readQuery(v.id, () => true, assert.fail)).status, '已取消')
  assert.deepEqual(calls, [
    ['POST', ''],
    ['POST', '/q1/cancel'],
    ['GET', '/q1']
  ])
  assert.equal(cache.get('pda.tables.v7.history'), history)
})

test('切换文件后到达的状态不触发取数', async (t) => {
  let live = true
  const calls = simulate(t, () => {
    live = false
    return response(done)
  })
  assert.equal(await readQuery('q1', () => live, assert.fail, assert.fail), undefined)
  assert.deepEqual(calls, [['GET', '/q1']])
})

test('过期快照不重新提交，待确认的历史不再显示运行中', async (t) => {
  const calls = simulate(t, () => response({}, 404))
  await assert.rejects(
    () => followQuery({ ...job, queryId: 'q1', sql: 'select 1', values: ['历史'] }, () => true, assert.fail),
    (error) => {
      assert.equal(failure(error).status, '已失效')
      return true
    }
  )
  assert.equal(saved().status, 'expired')
  assert.deepEqual(calls, [['GET', '/q1']])
})

test('PDQ 与 PDG 显式选择 StarRocks，按授权目录提交并记入历史', async t => {
 const models={ticket:{name:'票务',fields:['poi']}}
 const calls=simulate(t,(path,method,body)=>{
  if(path==='/options')return response({mode:'starrocks',engine:'StarRocks',models})
  assert.deepEqual(body,{mode:'starrocks',sql:'SELECT poi FROM ticket'})
  return response({...job,id:'sr1',mode:'starrocks'},202)
 })
 const opts=await queryMode()
 assert.deepEqual(opts.models,models)
 const entry=await submitQuery('票务','SELECT poi FROM ticket',opts.mode)
 assert.equal(entry.values[1],'StarRocks')
 assert.equal(entry.mode,'starrocks')
 assert.throws(()=>requestQuery('SELECT 1','other'),/连接查询服务/)
 assert.deepEqual(calls,[['GET','/options'],['POST','']])
})
