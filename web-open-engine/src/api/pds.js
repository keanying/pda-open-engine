/**
 * [INPUT]: 统一登录使用的服务入口和 PDG 全局治理接口。
 * [OUTPUT]: 读取账号目录、新增账号、保存授权，提交与处理申请、下载已批导出、查询授权与操作审计，读取和保存新建任务配置。
 * [POS]: PDS 使用统一请求层校验当前账号。配置跨环境共享，无需切换工作区。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { serviceRequest, serviceJSON } from './http.js'
import { identity } from '../store/identity.js'

export const loadAccounts = () => serviceRequest(identity.service, '/session/accounts')
const writeAccount = (path, method, data) => serviceRequest(identity.service, '/session/accounts' + path, {
  method,
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify(data)
})
export const createAccount = (data) => writeAccount('', 'POST', data)
export const saveAccess = (id, data) => writeAccount('/' + encodeURIComponent(id), 'PUT', data)
const requests = '/session/requests'
export const loadRequests = (box='mine') => serviceRequest(identity.service, requests + '?box=' + encodeURIComponent(box), {cache:'no-store'})
export const sendRequest = input => serviceJSON(identity.service, requests, input)
export const actOnRequest = (id, action, comment) =>
  serviceJSON(identity.service, requests + '/' + encodeURIComponent(id) + '/' + action, { comment })
export const submitExport = (id, input) => serviceJSON('pdq', '/queries/' + encodeURIComponent(id) + '/exports', input)
export const downloadExport = id => serviceRequest(identity.service, requests + '/' + encodeURIComponent(id) + '/download', { cache:'no-store' })

export const loadTaskPolicy = () => serviceRequest('pdg', '/task-policy', { cache: 'no-store' })
export const saveTaskPolicy = (data) => serviceRequest('pdg', '/task-policy', {
  method: 'PUT',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify(data)
})

export function loadAccessAudit({ actor, account, page }) {
  const query = new URLSearchParams({ actor: actor.trim(), account: account.trim(), page })
  return serviceRequest(identity.service, '/session/access-audit?' + query, { cache: 'no-store' })
}

export function loadAudit({ actor, action, before }) {
  const query = new URLSearchParams()
  if (actor?.trim()) query.set('actor', actor.trim())
  if (action) query.set('action', action)
  if (before) query.set('before', before)
  return serviceRequest('pdg', '/audit?' + query)
}
