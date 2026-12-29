/**
 * [INPUT]: api/http.js 的 readJSON、运行时服务清单和 PDG 工作区加载错误。
 * [OUTPUT]: checkHealth 并发读取模块状态。workspaceError 记录最近一次工作区加载错误。
 * [POS]: 顶栏复用服务端路由。工作区读取失败时，存活检查成功也要提示异常。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { ref } from 'vue'
import { readJSON } from '../api/http.js'

export const workspaceError = ref('')
const names = { pdd: '数据服务', pdt: '标签中心', pdq: '即席分析', pdg: '数据开发', pdk: '知识服务' }
const options = { cache: 'no-store' }

export async function checkHealth(request = readJSON) {
  const { api, services } = await request('/runtime-config.json', options)
  if (
    !/^(\/[\w-]+)+$/.test(api) ||
    !Array.isArray(services) ||
    !services.length ||
    services.some((s) => !/^[a-z][\w-]*$/i.test(s?.id || ''))
  ) {
    throw new Error('服务清单无效，请检查运行时配置')
  }
  return Promise.all(
    services.map(async ({ id, name }) => {
      const row = { id, name: name || names[id] || id, issue: '' }
      try {
        const data = await request(api + '/' + id + '/health', options)
        if (data?.id !== id || data.status !== 'ok') row.issue = '状态异常'
        else row.name = data.name || row.name
      } catch (e) {
        row.issue = e.status ? 'HTTP ' + e.status : e.cause?.name === 'TimeoutError' ? '检查超时' : '连接失败'
      }
      return row
    })
  )
}

export function summarizeHealth(rows, failure, workspace) {
  const services = rows.map((row) =>
    row.id === 'pdg' && !row.issue && workspace ? { ...row, issue: '工作区加载失败' } : row
  )
  const failed = services.filter((s) => s.issue).length
  const state = failure || failed || workspace ? 'error' : services.length ? 'ok' : 'pending'
  return { state, services, failed }
}
