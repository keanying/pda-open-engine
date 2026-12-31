/**
 * [INPUT]: 当前环境的模型和标签目录。已验证的会话、服务端启用顺序和当前标签页的账号偏好。
 * [OUTPUT]: 业务页面挂载前恢复所属环境。切换先确认目标会话，再保存原环境草稿和释放租约。
 * [POS]: 统一顶栏和 PDG 共用。刷新前不改变请求作用域，避免旧窗口把草稿写入新库。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { installCatalog } from './catalog.js'
import { reactive } from 'vue'
import { identity, accountKey, leaveWorkspace } from './identity.js'
import { serviceRequest } from '../api/http.js'

export const site = reactive({ stages: [], stage: '', editor: '', runtime: '', mode: '' })
export const stageName = { dev: '开发', pre: '预发', prod: '生产' }
// 升级前的 PDG 标签页偏好仍有效。偏好本身只按账号隔离。
const preference = () => accountKey('pda.pdg.environment')
function preferred(stages, fallback) {
  try {
    const saved = sessionStorage.getItem(preference())
    return stages.includes(saved) ? saved : fallback
  } catch {
    return fallback
  }
}

function select(config, stage) {
  if (!config.stages?.includes(stage) || !Object.hasOwn(stageName, stage)) {
    throw new Error('环境配置已更新，请刷新页面')
  }
  site.stages = config.stages
  site.editor = config.editor
  site.runtime = config.runtime
  site.stage = identity.environment = stage
}

async function confirmStage(stage) {
  const session = await serviceRequest(identity.service, '/session', {
    cache: 'no-store', headers: { 'X-PDA-Environment': stage }
  })
  if (session.environment !== stage || session.user?.id !== identity.user.id || session.mode !== identity.mode) {
    throw new Error('账号或环境已变更，请刷新页面')
  }
  return session
}

export async function restoreEnvironment(session) {
  identity.user = session.user
  identity.mode = session.mode
  try {
    const stage = preferred(session.stages, session.editor)
    const current = stage === session.environment ? session : await confirmStage(stage)
    select(current, stage)
    identity.user = current.user
    installCatalog(current.catalog)
    identity.accessContacts = current.accessContacts || []
    return current
  } catch (error) {
    identity.environment = ''
    identity.user = null
    installCatalog()
    throw error
  }
}

export function applySite(config) {
  // 兼容独立载入工作区的场景。已登录的平台以本页会话为准。
  const stage = preferred(config.stages, config.editor)
  if (identity.environment && config.environment && config.environment !== identity.environment) {
    throw new Error('数据开发环境与平台不一致，请刷新页面')
  }
  select(config, identity.environment || config.environment || stage)
  site.mode = config.mode
}

export async function switchStage(stage) {
  if (stage === site.stage || !site.stages.includes(stage)) return
  await confirmStage(stage)
  await leaveWorkspace()
  sessionStorage.setItem(preference(), stage)
  location.reload()
}
