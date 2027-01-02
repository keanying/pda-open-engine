/**
 * [INPUT]: api/http.js 同源请求与 store/pdgEnvironment.js 的当前环境。
 * [OUTPUT]: 封装工作区、负责人、个人基线消息、执行、环境对比和发布请求。本人申请限定来源环境。审批和部署显式指定目标环境。
 * [POS]: PDG 接口层只组装请求。工作区负责状态和交互。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { site } from '../store/pdgEnvironment.js'
import { serviceRequest } from './http.js'

export const loadEnvironments = () => serviceRequest('pdg', '/environments')
const base = (id) => '/workspace/' + encodeURIComponent(id)
const stageHeader = (stage = site.stage) => ({ 'X-PDA-Environment': stage })
const send = (path, method = 'GET', data, keepalive = false, stage = site.stage) =>
  serviceRequest('pdg', path, {
    method,
    keepalive,
    signal: AbortSignal.timeout(30000),
    headers: { ...stageHeader(stage), ...(data === undefined ? {} : { 'Content-Type': 'application/json' }) },
    ...(data === undefined ? {} : { body: JSON.stringify(data) })
  })
export const loadBaselineOwners = () => send('/baseline-owners')
export const loadBaselineNotices = () => send('/baseline-notices')
export const markBaselineNotices = (seen) => send('/baseline-notices/read', 'POST', seen)
export const loadProject = () => send('/workspace')
export const savePart = (id, part, revision, data, locks) =>
  send(base(id) + '/' + part, 'PUT', { revision, data, locks })
export const lockRequest = (id, data, keepalive) =>
  send(base(id) + '/locks', data ? 'POST' : 'GET', data, keepalive)
export const compareEnvironments = (data) => send('/releases/compare', 'POST', data)
export const releasePreview = (data) => send('/releases/preview', 'POST', data)
export const submitRelease = (data) => send('/releases', 'POST', data)
// 审批页明确传递操作环境，不改变已打开的开发工作区。
export const listMyReleases = () => serviceRequest('pdg', '/releases?scope=mine', { cache: 'no-store' })
export const listReleases = (stage) => send('/releases', 'GET', undefined, false, stage)
export const releaseDetails = (stage, id) =>
  send('/releases/' + encodeURIComponent(id), 'GET', undefined, false, stage)
export const transitionRelease = (stage, id, action, comment) =>
  send('/releases/' + encodeURIComponent(id) + '/' + action, 'POST', { comment }, false, stage)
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
export const previewRun = (id, data) => send(runs(id) + '/preview', 'POST', data)
export const startRun = (id, data) => send(runs(id), 'POST', data)
export const getRun = (id, key) => send(runs(id) + '/' + encodeURIComponent(key))
export const cancelRun = (id, key) => send(runs(id) + '/' + encodeURIComponent(key) + '/cancel', 'POST', {})
