/**
 * [INPUT]: 当前环境的个人记录、旧版名称收藏和资产归属。
 * [OUTPUT]: 联机资产按类型与编码收藏。按账号 ID 判断归属，兼容旧名称记录。
 * [POS]: 数据资产列表和我的资产计数共用同一份收藏。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { ref } from 'vue'
import { scoped } from '../../store/identity.js'
import { readRecords, writeRecords } from '../../store/records.js'

const key = scoped('pda.favorites')
export const favorites = ref(readRecords('favorites', () => null)?.map(row => row.values[0]) ?? JSON.parse(localStorage.getItem(key) || '[]'))

const favoriteKey=item=>item.live||item.apiId?JSON.stringify([item.type,item.apiId||item.code]):item.name
export const isFavorite=item=>favorites.value.includes(favoriteKey(item)) || favorites.value.includes(item.name)

export function favorite(item) {
  const before = favorites.value
  const id=favoriteKey(item)
  favorites.value = isFavorite(item) ? before.filter(n => n !== item.name && n !== id) : [...before, id]
  const rows = favorites.value.map((name, i) => ({ id: i + 1, values: [name] }))
  if (!writeRecords('favorites', rows)) localStorage.setItem(key, JSON.stringify(favorites.value))
}

export function matchesTab(item, tab, owner) {
  switch (tab) {
    case '已收藏': return isFavorite(item)
    case '我负责的': return item.own ?? (item.owner === owner)
    case '我创建的': return item.own ?? (item.owner === owner && item.type !== '字段')
    case '已获权': return item.access === '可直接使用'
    default: return true
  }
}
