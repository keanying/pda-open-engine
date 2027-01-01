/**
 * [INPUT]: api/http.js 的同源 PDQ 接口、已显示的执行模式和可选开发参数。
 * [OUTPUT]: 标明本地只读、StarRocks 或 DLC。StarRocks 同步可读模型和字段。提交一次，跟踪状态，取消任务，读取指定快照的结果页。
 * [POS]: PDG 和 PDQ 共用。由调用页决定历史归属，不在这里保存查询或结果。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { serviceJSON } from './http.js'

const url = (id) => '/queries/' + encodeURIComponent(id)
export const queryMode = () => serviceJSON('pdq', '/queries/options')
export const cancelQuery = (id) => serviceJSON('pdq', url(id) + '/cancel', {})
export const labels = {
  running: '运行中',
  canceling: '取消中',
  canceled: '已取消',
  failed: '失败',
  unknown: '待核对',
  expired: '已失效',
  success: '成功'
}
export const engineName = (mode) => ({local:'本地只读',starrocks:'StarRocks',dlc:'腾讯云 DLC'}[mode] || '未连接')
export const active = (v) => ['running', 'canceling'].includes(v.status)

export function requestQuery(sql, mode, params) {
  if (!['local', 'starrocks', 'dlc'].includes(mode)) throw Error('请先连接查询服务并确认数据来源')
  const parameters = params?.map(({ name, type, value, unit, relative, format }) => ({
    name,
    type,
    value,
    unit,
    relative,
    format
  }))
  return serviceJSON('pdq', '/queries', { sql, mode, parameters })
}
export function pageOf(id, offset, limit) {
  return serviceJSON('pdq', url(id) + '/rows?offset=' + offset + '&limit=' + limit)
}

export function failure(error) {
  const missing = error.status === 404
  const message = missing ? '结果已过期或当前会话无法访问。需要新结果时，请重新运行。' : error.message
  return {
    ok: false,
    rows: [],
    total: 0,
    status: missing ? '已失效' : '读取失败',
    error: message,
    log: [{ time: '', level: 'ERROR', text: message }]
  }
}

export async function readQuery(id, current, progress, finish) {
  while (current()) {
    const v = await serviceJSON('pdq', url(id))
    if (!current()) return
    if (!active(v)) {
      const result = {
        ...v,
        ok: v.status === 'success',
        table: engineName(v.mode),
        rows: [],
        status: labels[v.status]
      }
      result.log = finish?.(v)?.log || v.log
      if (!result.ok) return result
      const page = await pageOf(id, 0, 10)
      if (!current()) return
      return { ...result, ...page, loadPage: (offset, limit) => pageOf(id, offset, limit) }
    }
    progress(v)
    await new Promise((resolve) => setTimeout(resolve, v.mode === 'dlc' ? 1000 : 250))
  }
}
