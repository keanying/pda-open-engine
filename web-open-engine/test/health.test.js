/**
 * [INPUT]: Node 测试框架和可替换的健康检查请求。
 * [OUTPUT]: 验证检查地址、模块异常、工作区失败及请求错误说明。
 * [POS]: 隔离真实网络，保护顶栏颜色和健康详情的判断依据。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { checkHealth, summarizeHealth } from '../src/store/health.js'
import { readJSON } from '../src/api/http.js'

const config = { api: '/v2/api', services: [{ id: 'pdd' }, { id: 'pdg' }] }
const ok = (id) => ({ id, status: 'ok' })

test('按运行时服务清单检查，全部身份和状态匹配才正常', async () => {
  const paths = []
  const rows = await checkHealth(async (url, options) => {
    paths.push(url)
    assert.equal(options.cache, 'no-store')
    if (url === '/runtime-config.json') return config
    return ok(url.split('/').at(-2))
  })
  assert.deepEqual(paths, ['/runtime-config.json', '/v2/api/pdd/health', '/v2/api/pdg/health'])
  assert.equal(summarizeHealth(rows).state, 'ok')
  assert.equal(summarizeHealth([]).state, 'pending')
  assert.equal(summarizeHealth([], '服务不可用').state, 'error')
})

test('空清单和错误前缀不能显示为正常', async () => {
  for (const value of [{}, { ...config, services: [] }, { ...config, api: '//other' }])
    await assert.rejects(
      checkHealth(async () => value),
      /服务清单无效/
    )
})

test('错误的服务标识、异常状态与网络故障只标记受影响的模块', async () => {
  for (const result of [ok('pdt'), { id: 'pdg', status: 'error' }, new TypeError('Failed to fetch')]) {
    const rows = await checkHealth(async (url) => {
      if (url === '/runtime-config.json') return config
      if (url.includes('/pdd/')) return ok('pdd')
      if (result instanceof Error) throw result
      return result
    })
    assert.equal(rows[0].issue, '')
    assert.ok(rows[1].issue)
    assert.equal(summarizeHealth(rows).failed, 1)
    assert.equal(summarizeHealth(rows).state, 'error')
  }
})

test('工作区失败独立于存活检查，重试恢复不污染上一次检查结果', () => {
  const rows = [{ id: 'pdg', issue: '' }]
  const health = summarizeHealth(rows, '', '服务不可用')
  assert.equal(health.state, 'error')
  assert.equal(health.services[0].issue, '工作区加载失败')
  assert.equal(summarizeHealth(rows, '', '').state, 'ok')
})

test('请求失败提供中文说明，并保留服务端的业务校验信息', async (t) => {
  const request = t.mock.method(globalThis, 'fetch', async () => {
    throw new TypeError('Failed to fetch')
  })
  await assert.rejects(readJSON('/test'), /无法连接服务/)
  request.mock.mockImplementation(async () => {
    throw new DOMException('Timeout', 'TimeoutError')
  })
  await assert.rejects(readJSON('/test'), /请求超时/)
  request.mock.mockImplementation(async () => new Response('<html></html>'))
  await assert.rejects(readJSON('/test'), /服务响应格式异常/)
  request.mock.mockImplementation(async () => new Response('版本冲突', { status: 409 }))
  await assert.rejects(readJSON('/test'), { status: 409, message: '版本冲突' })
})
