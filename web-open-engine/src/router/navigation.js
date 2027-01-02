/**
 * [INPUT]: 已登录的账号、环境和授权版本。routes 提供目标页面和模块。
 * [OUTPUT]: 同模块使用原标签页。跨模块同步打开新页。仅交接目标页所需的字段，登录后复核并读取一次。
 * [POS]: App 的链接和 workspace 的业务跳转共用模块边界。查询正文、搜索词和申请意图不写入地址。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { pageName, pageUrl, routes } from './routes.js'
import { can, canCreateApi, canPage, identity } from '../store/identity.js'

const transferKey = 'pda.navigation'
const fields = {
  catalog: ['keyword'],
  query: ['queryModel', 'metricQuestion', 'queryTask', 'asset', 'sql'],
  endpoints: ['apiIntent'],
  documentation: ['endpointId', 'endpoint'],
  subscriptions: ['subscriptionTarget'],
  apply: ['accessIntent', 'asset'],
  review: ['requestFocus', 'requestBox'],
  approvals: ['requestFocus']
}
export function routeFor(hash) {
  const page = pageName(hash)
  return routes.find(r => r.page === page) || routes[0]
}

// 原生链接仍可复制和用中键打开。只为当前环境的站内链接选择目标标签页。
export function moduleLink(event) {
  const link = event.target.closest('a[href^="#/"]')
  if (!link) return
  link.target = routeFor(link.hash).group === routeFor(location.hash).group ? '_self' : '_blank'
  link.rel = 'noopener'
}

function scope(route) {
  const { user, mode, environment } = identity
  return JSON.stringify([mode, user.id, user.revision, user.scope, environment, route.page])
}
function allowedFields(route) {
  if (!canPage(route) || (route.page === 'query' && !can('query')) ||
      (route.page === 'endpoints' && !canCreateApi())) return []
  return fields[route.page] || []
}

export function navigate(page, ui) {
  const target = routeFor('#/' + page)
  if (target.group === routeFor(location.hash).group) {
    location.hash = '/' + page
    return
  }
  const tab = window.open('', '_blank')
  if (!tab || tab.closed || tab === window) return window.alert('浏览器拦截了新标签页，请允许本站打开新标签页后重试')
  tab.opener = null
  try {
    // 空白新页会复制来源页的会话存储。丢弃这份副本，避免重放待保存记录和开发租约。
    tab.sessionStorage.clear()
    const data = {}
    for (const key of allowedFields(target)) {
      if (ui[key] != null && ui[key] !== '') data[key] = key === 'endpoint' ? [ui.endpoint[0]] : ui[key]
    }
    if (Object.keys(data).length) {
      tab.sessionStorage.setItem(transferKey, JSON.stringify({ scope: scope(target), data }))
    }
    tab.location.replace(new URL(pageUrl(target.page, identity.environment), location.href).href)
    for (const key of Object.keys(data)) ui[key] = typeof ui[key] === 'string' ? '' : null
  } catch {
    tab.close()
    window.alert('未能在新标签页打开，请检查浏览器的会话存储后重试')
  }
}

export function restoreNavigation(ui) {
  try {
    const raw = sessionStorage.getItem(transferKey)
    if (!raw) return
    sessionStorage.removeItem(transferKey)
    const intent = JSON.parse(raw)
    const route = routeFor(location.hash)
    if (intent.scope !== scope(route)) return
    for (const key of allowedFields(route)) {
      if (Object.hasOwn(intent.data, key)) ui[key] = intent.data[key]
    }
  } catch { /* 本页没有可用的交接信息时只加载授权目录。 */ }
}
