/**
 * [INPUT]: queryExecution 的执行状态和快照、查询历史列表和本次执行的 SQL 快照。
 * [OUTPUT]: 将执行状态合并到当前用户的即席查询记录。历史只保存执行摘要、引擎和 SQL。
 * [POS]: 即席查询与历史回看共用。同一次查询仅在用户点运行时下发。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { active, labels, requestQuery, readQuery } from '../../api/queryExecution.js'
import { commit, list, readList } from '../../store/ledger.js'
import { resources } from '../../mock/resources.js'

function record(v, name, sql) {
  const entry = {
    id: v.id,
    queryId: v.id,
    started: v.started,
    sql,
    log: v.log,
    mode: v.mode,
    status: v.status,
    error: v.error,
    values: [
      name,
      v.mode === 'starrocks' ? 'StarRocks' : v.mode === 'dlc' ? 'DLC' : 'SQL',
      v.ms + 'ms',
      String(v.total) + (v.truncated ? '+' : ''),
      labels[v.status]
    ],
    at: new Date(v.started).toLocaleString('zh-CN', { hour12: false }).replace(/^\d+\//, '')
  }
  // 多窗口共用历史，每次按最新列表合并。禁止把行集存入 localStorage。
  try {
    list('history', resources.history.seed)
    commit('history', entry, false, readList('history', resources.history.seed))
  } catch {
    entry.log = [...entry.log, { time: '', level: 'WARN', text: '浏览器存储不足，本次查询未写入历史' }]
  }
  return entry
}

export async function submitQuery(name, sql, mode) {
  const v = await requestQuery(sql, mode)
  return record(v, name, sql)
}

export async function followQuery(entry, current, progress) {
  const { queryId: id, sql } = entry
  let saved = entry
  try {
    const out = await readQuery(id, current, progress, (v) => {
      if (entry.status !== v.status) saved = record(v, entry.values[0], sql)
      return saved
    })
    if (out) return { ...out, sql }
  } catch (e) {
    if (e.status === 404 && active(saved) && current()) {
      record(
        {
          id,
          mode: saved.mode,
          status: 'expired',
          started: saved.started || Date.now(),
          ms: 0,
          total: 0,
          log: saved.log,
          error: '原会话不可用，无法确认最终状态'
        },
        entry.values[0],
        sql
      )
    }
    throw e
  }
}
