/**
 * [INPUT]: api.js 的运行时前缀和同源请求。
 * [OUTPUT]: 提供工作区读写、分区版本、运行实例和程序包上传下载。
 * [POS]: PDG 只从此处访问 Go 服务。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { serviceRequest, servicePath } from '../../../api'
const base = (id) => '/workspace/' + encodeURIComponent(id)
const send = (path, method = 'GET', data) =>
  serviceRequest('pdg', path, {
    method,
    signal: AbortSignal.timeout(30000),
    ...(data === undefined ? {} : { headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(data) })
  })
export const loadProject = () => send('/workspace')
export const savePart = (id, part, revision, data) => send(base(id) + '/' + part, 'PUT', { revision, data })
export const getMetadata = () => send('/metadata')
export const jarURL = (id, file) => servicePath('pdg', base(id) + '/jars/' + encodeURIComponent(file))
export function uploadJar(id, file) {
  if (!/\.jar$/i.test(file.name) || file.size > 50 * 1024 * 1024) throw Error('请选择不超过 50 MB 的 JAR 文件')
  return serviceRequest('pdg', base(id) + '/jars?name=' + encodeURIComponent(file.name), {
    method: 'POST',
    headers: { 'Content-Type': 'application/octet-stream' },
    body: file,
    signal: AbortSignal.timeout(120000)
  })
}

const runs = (id) => base(id) + '/runs'
export const loadRuns = (id) => send(runs(id))
export const startRun = (id, data) => send(runs(id), 'POST', data)
export const getRun = (id, key) => send(runs(id) + '/' + encodeURIComponent(key))
export const cancelRun = (id, key) => send(runs(id) + '/' + encodeURIComponent(key) + '/cancel', 'POST', {})
