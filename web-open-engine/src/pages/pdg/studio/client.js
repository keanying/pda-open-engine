/**
 * [INPUT]: api.js 的同源请求与服务端启用环境。
 * [OUTPUT]: 按当前环境读写工作区、编辑锁、上线单、运行和程序包。
 * [POS]: PDG 只从此处访问 Go 服务。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { reactive, computed } from 'vue'
import { can, scoped, leaveWorkspace } from '../../../identity'
import { serviceRequest } from '../../../api'
const base = (id) => '/workspace/' + encodeURIComponent(id)
export const site = reactive({ stages: [], stage: '', editor: '', runtime: '', mode: '' })
export const stageName = { dev: '开发', pre: '预发', prod: '生产' }
export const developer = computed(() => site.stage === site.editor && can('developer'))
export const operator = computed(() => (site.stage === site.editor ? can('developer') : can('publisher')))
export const nextStage = computed(() => site.stages[site.stages.indexOf(site.stage) + 1])
export const activeFile = reactive({ id: '' })
const preference = () => scoped('pda.pdg.environment')
export async function initSite() {
  const config = await serviceRequest('pdg', '/environments')
  const saved = sessionStorage.getItem(preference())
  site.stages = config.stages
  site.editor = config.editor
  site.runtime = config.runtime
  site.mode = config.mode
  site.stage = config.stages.includes(saved) ? saved : config.editor
}
export async function switchStage(stage) {
  if (stage === site.stage || !site.stages.includes(stage)) return
  await leaveWorkspace()
  sessionStorage.setItem(preference(), stage)
  location.reload()
}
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
