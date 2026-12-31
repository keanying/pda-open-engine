/**
 * [INPUT]: 当前环境的个人记录与旧版收藏与资产检索返回的访问状态。
 * [OUTPUT]: 按环境和账号保存个人收藏。资产页签按同一规则判断归属。
 * [POS]: 数据资产列表和我的资产计数共用同一份收藏。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { ref } from 'vue'
import { scoped } from '../../store/identity.js'
import { readRecords, writeRecords } from '../../store/records.js'

const key = scoped('pda.favorites')
export const favorites = ref(readRecords('favorites', () => null)?.map(row => row.values[0]) ?? JSON.parse(localStorage.getItem(key) || '[]'))

export function favorite(item) {
  const before = favorites.value
  favorites.value = before.includes(item.name) ? before.filter(n => n !== item.name) : [...before, item.name]
  const rows = favorites.value.map((name, i) => ({ id: i + 1, values: [name] }))
  if (!writeRecords('favorites', rows)) localStorage.setItem(key, JSON.stringify(favorites.value))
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
