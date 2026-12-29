/**
 * [INPUT]: 当前平台身份、开发与分环境运维权限和浏览器环境偏好。
 * [OUTPUT]: 保存当前文件、可用环境和操作权限，切换环境前刷新草稿。
 * [POS]: 仅保留界面状态。workspace/session.js 从服务端加载后写入。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { reactive, computed } from 'vue'
import { can, identity, scoped, leaveWorkspace } from './identity.js'

export const site = reactive({ stages: [], stage: '', editor: '', runtime: '', mode: '' })
export const stageName = { dev: '开发', pre: '预发', prod: '生产' }
export const developer = computed(() => site.stage === site.editor && can('develop'))
export const operator = computed(() => site.stage === site.editor ? can('develop') :
  can('operate') || can('requestOps') && !!identity.user?.operationStages?.includes(site.stage))
export const nextStage = computed(() => site.stages[site.stages.indexOf(site.stage) + 1])
export const activeFile = reactive({ id: '' })
const preference = () => scoped('pda.pdg.environment')
export function applySite(config) {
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
