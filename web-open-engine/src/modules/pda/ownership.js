/**
 * [INPUT]: 登录账号的存储命名空间与资产检索返回的访问状态。
 * [OUTPUT]: 共享收藏开关和资产页签的归属判断。
 * [POS]: 数据资产列表和我的资产计数共用同一份收藏。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { ref } from 'vue'
import { scoped } from '../../store/identity.js'

const key = scoped('pda.favorites')
export const favorites = ref(JSON.parse(localStorage.getItem(key) || '[]'))

export function favorite(item) {
  const before = favorites.value
  favorites.value = before.includes(item.name) ? before.filter(n => n !== item.name) : [...before, item.name]
  localStorage.setItem(key, JSON.stringify(favorites.value))
}

export function matchesTab(item, tab, owner) {
  switch (tab) {
    case '已收藏': return favorites.value.includes(item.name)
    case '我负责的': return item.owner === owner
    case '我创建的': return item.owner === owner && item.type !== '字段'
    case '已获权': return item.access === '可直接使用'
    default: return true
  }
}
