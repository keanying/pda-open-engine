/**
 * [INPUT]: api/http.js 同源请求与 store/pdgEnvironment.js 的当前环境。
 * [OUTPUT]: 封装环境列表、工作区分区、编辑锁、上线单、运行和程序包请求。
 * [POS]: PDG 接口层只组装请求。工作区负责状态和交互。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { site } from '../store/pdgEnvironment.js'
import { serviceRequest } from './http.js'

export const loadEnvironments = () => serviceRequest('pdg', '/environments')
const base = (id) => '/workspace/' + encodeURIComponent(id)
const stageHeader = () => ({ 'X-PDA-Environment': site.stage })
const send = (path, method = 'GET', data, keepalive = false) =>
  serviceRequest('pdg', path, {
    method,
    keepalive,
    signal: AbortSignal.timeout(30000),
    headers: { ...stageHeader(), ...(data === undefined ? {} : { 'Content-Type': 'application/json' }) },
    ...(data === undefined ? {} : { body: JSON.stringify(data) })
  })
export const loadProject = () => send('/workspace')
export const savePart = (id, part, revision, data, locks) =>
  send(base(id) + '/' + part, 'PUT', { revision, data, locks })
export const lockRequest = (id, data, keepalive) =>
  send(base(id) + '/locks', data ? 'POST' : 'GET', data, keepalive)
export const listReleases = () => send('/releases')
export const releaseDetails = (id) => send('/releases/' + encodeURIComponent(id))
export const releasePreview = (data) => send('/releases/preview', 'POST', data)
export const submitRelease = (data) => send('/releases', 'POST', data)
export const transitionRelease = (id, action, comment) =>
  send('/releases/' + encodeURIComponent(id) + '/' + action, 'POST', { comment })
export const streamRequest = (id, task, data) =>
  send(base(id) + '/streams/' + encodeURIComponent(task), data ? 'POST' : 'GET', data)
export const getMetadata = () => send('/metadata')
export const downloadJar = (id, file) =>
  serviceRequest(
    'pdg',
    base(id) + '/jars/' + encodeURIComponent(file),
    {
      headers: stageHeader(),
      signal: AbortSignal.timeout(120000)
    },
    'blob'
  )
export function uploadJar(id, file) {
  if (!/\.jar$/i.test(file.name) || file.size > 50 * 1024 * 1024) throw Error('请选择不超过 50 MB 的 JAR 文件')
  return serviceRequest('pdg', base(id) + '/jars?name=' + encodeURIComponent(file.name), {
    method: 'POST',
    headers: { ...stageHeader(), 'Content-Type': 'application/octet-stream' },
    body: file,
    signal: AbortSignal.timeout(120000)
  })
}

const runs = (id) => base(id) + '/runs'
export const loadRuns = (id) => send(runs(id))
export const startRun = (id, data) => send(runs(id), 'POST', data)
export const getRun = (id, key) => send(runs(id) + '/' + encodeURIComponent(key))
export const cancelRun = (id, key) => send(runs(id) + '/' + encodeURIComponent(key) + '/cancel', 'POST', {})
