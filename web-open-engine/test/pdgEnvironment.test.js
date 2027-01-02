/**
 * [INPUT]: 平台身份、浏览器存储与模拟 HTTP 请求。
 * [OUTPUT]: 核对链接环境、账号偏好、切换前保存和 PDS 操作环境隔离。
 * [POS]: 串联 PDG 状态层和接口层，不挂载组件。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import test from 'node:test'
import { identity, scoped } from '../src/store/identity.js'
import { applySite, developer, operator, nextStage, site, switchStage } from '../src/store/pdgEnvironment.js'
import {
  loadEnvironments,
  savePart,
  lockRequest,
  compareEnvironments,
  listReleases,
  releaseDetails,
  transitionRelease
} from '../src/api/pdg.js'

test('切换环境先保存草稿，账号隔离环境偏好，写入请求使用当前环境', async (t) => {
  const prefs = new Map()
  let reloads = 0
  globalThis.sessionStorage = { getItem: (key) => prefs.get(key), setItem: (key, value) => prefs.set(key, value) }
  globalThis.window = new EventTarget()
  globalThis.location = {
    hash: '#/development',
    replace(url) {
      assert.equal(url, '?env=prod#/development')
      reloads++
    }
  }
  const requests = []
  const previous = globalThis.fetch
  globalThis.fetch = async (url, opts) => {
    requests.push({ url, ...opts })
    if (url.endsWith('/session')) {
      return Response.json({ mode: identity.mode, user: identity.user, environment: opts.headers['X-PDA-Environment'] })
    }
    return Response.json(url === '/runtime-config.json' ? { api: '/app/api' } : {})
  }
  t.after(() => {
    globalThis.fetch = previous
    delete globalThis.window
    delete globalThis.location
    delete globalThis.sessionStorage
  })
  const config = { stages: ['pre', 'prod'], editor: 'pre', runtime: 'prod', mode: 'preview' }
  identity.mode = 'platform'
  identity.user = { id: 'first', roles: ['developer'] }
  const pref = scoped('pda.pdg.environment')
  prefs.set(pref, 'disabled')
  applySite(config)
  assert.equal(site.stage, 'pre')
  assert.equal(developer.value, true)
  assert.equal(nextStage.value, 'prod')
  await loadEnvironments()
  await savePart('a/b', 'develop', 3, { tasks: [] }, { task: 'proof' })
  assert.deepEqual(
    requests.map((x) => x.url),
    ['/runtime-config.json', '/app/api/pdg/environments', '/app/api/pdg/workspace/a%2Fb/develop']
  )
  const saved = requests.at(-1)
  assert.equal(saved.headers['X-PDA-Environment'], 'pre')
  assert.equal(saved.headers['X-PDA-Account'], 'first')
  assert.equal(saved.method, 'PUT')
  assert.deepEqual(JSON.parse(saved.body), { revision: 3, data: { tasks: [] }, locks: { task: 'proof' } })
  const versions = { source: 'pre', target: 'prod', revision: 3, targetRevision: 1, kind: 'task', id: 'daily' }
  await compareEnvironments(versions)
  await listReleases('prod')
  await releaseDetails('prod', 'a/b')
  await transitionRelease('prod', 'a/b', 'reject', '缺少验证')
  const [compare, list, detail, action] = requests.slice(-4)
  assert.deepEqual(
    [compare, list, detail, action].map((x) => [x.method, x.url, x.headers['X-PDA-Environment']]),
    [
      ['POST', '/app/api/pdg/releases/compare', 'pre'],
      ['GET', '/app/api/pdg/releases', 'prod'],
      ['GET', '/app/api/pdg/releases/a%2Fb', 'prod'],
      ['POST', '/app/api/pdg/releases/a%2Fb/reject', 'prod']
    ]
  )
  assert.deepEqual(JSON.parse(compare.body), versions)
  assert.deepEqual(JSON.parse(action.body), { comment: '缺少验证' })
  assert.equal(site.stage, 'pre')
  assert.equal(prefs.get(pref), 'disabled')
  window.addEventListener('pda-leave', (e) => e.detail.push(Promise.reject(new Error('草稿保存失败'))), {
    once: true
  })
  await switchStage('dev')
  await assert.rejects(switchStage('prod'), /草稿保存失败/)
  assert.equal(reloads, 0)
  assert.equal(prefs.get(pref), 'disabled')
  await switchStage('prod')
  assert.equal(reloads, 1)
  assert.equal(identity.environment, 'pre')
  identity.environment = ''
  applySite(config)
  assert.equal(site.stage, 'prod')
  assert.equal(developer.value, false)
  assert.equal(operator.value, false)
  await lockRequest('id')
  assert.equal(requests.at(-1).headers['X-PDA-Environment'], 'prod')
  assert.equal(requests.at(-1).method, 'GET')
  identity.environment = ''
  identity.user = { id: 'second', roles: ['publisher'] }
  applySite(config)
  assert.equal(site.stage, 'pre')
  await lockRequest('id')
  assert.equal(requests.at(-1).headers['X-PDA-Account'], 'second')
  assert.equal(requests.at(-1).headers['X-PDA-Environment'], 'pre')
})
