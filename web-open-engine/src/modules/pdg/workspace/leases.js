/**
 * [INPUT]: 服务端编辑锁快照、当前环境、窗口标识与工作区同步回调。
 * [OUTPUT]: 目录和页签共用持锁人、加锁时间和占锁状态。占锁并同步版本后开放编辑。
 * [POS]: 令牌仅驻留本窗口。查看被锁文件、失锁和主动释放后须显式占锁。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { reactive, ref } from 'vue'
import { developer, site } from '../../../store/pdgEnvironment.js'
import { lockRequest } from '../../../api/pdg.js'
import { newId } from './cache.js'

const client = newId()
const tokens = new Map()
const needsClaim = reactive(new Set())
const preparing = reactive(new Set())
export const leases = reactive(new Map())
export const lockIssue = ref('')
export const remoteVersion = ref(0)
export const claiming = (id) => preparing.has(id)
export const owns = (id) => developer.value && !claiming(id) && !!leases.get(id)?.mine
export const blocked = (id) => !developer.value || claiming(id) || needsClaim.has(id) || (leases.has(id) && !owns(id))
export function lockTip(id) {
  const row = leases.get(id)
  if (row) return '编辑锁 · ' + (row.name || row.owner) + ' 于 ' + since(row.since) + ' 加锁'
  return lockIssue.value || (developer.value ? '当前无人占锁' : '只读')
}
export const leaseTokens = () => Object.fromEntries(tokens)
const clock = new Intl.DateTimeFormat('zh-CN', {
  year: 'numeric',
  month: '2-digit',
  day: '2-digit',
  hour: '2-digit',
  minute: '2-digit',
  second: '2-digit',
  hour12: false
})
export const since = (value) => (value ? clock.format(value) : '')
let space,
  timer,
  generation = 0,
  lastRenew = 0,
  pending = Promise.resolve(),
  skew = 0
function serial(fn) {
  const task = pending.then(fn)
  pending = task.catch(() => {})
  return task
}
function drop(id) {
  tokens.delete(id)
  needsClaim.add(id)
  if (leases.has(id)) leases.get(id).mine = false
}
function accept(result, action, ids) {
  remoteVersion.value = result.revision
  skew = result.now - Date.now()
  const valid = new Set()
  for (const row of Object.values(result.locks)) {
    const id = row.id,
      prior = leases.get(id)
    valid.add(id)
    if (row.token) {
      tokens.set(id, row.token)
      needsClaim.delete(id)
    } else if (
      tokens.has(id) &&
      (prior?.since !== row.since || prior?.owner !== row.owner || (action === 'renew' && ids.includes(id)))
    )
      drop(id)
    leases.set(id, { ...row, token: undefined, mine: tokens.has(id) })
  }
  for (const id of [...leases.keys()]) {
    if (valid.has(id)) continue
    if (tokens.has(id) && (action !== 'release' || !ids.includes(id))) drop(id)
    tokens.delete(id)
    leases.delete(id)
  }
  lockIssue.value = ''
}

async function sync(action, ids = [], expected) {
  if (!space || site.stage !== site.editor) return
  const current = generation,
    id = space
  const body = action && {
    action,
    ids,
    client,
    tokens: Object.fromEntries(ids.map((id) => [id, tokens.get(id)])),
    expected
  }
  try {
    const result = await lockRequest(id, body)
    if (current !== generation) {
      // 切换页面后才返回的领取结果不属于新编辑器。
      if (action === 'take' || action === 'acquire') {
        const values = Object.values(result.locks).filter((v) => v.token)
        if (values.length)
          await lockRequest(
            id,
            {
              action: 'release',
              client,
              ids: values.map((v) => v.id),
              tokens: Object.fromEntries(values.map((v) => [v.id, v.token]))
            },
            true
          )
      }
      return
    }
    accept(result, action, ids)
  } catch (e) {
    if (current !== generation) return
    if (action && (e.status === 423 || e.status === 409)) await sync()
    else lockIssue.value = e.message
    throw e
  }
}
function tick(current) {
  if (current !== generation || !space) return
  for (const [id, row] of leases) {
    if (row.mine && row.expires <= Date.now() + skew) {
      drop(id)
      lockIssue.value = '续期超时，请重新占锁'
    }
  }
  const busy = tokens.size && Date.now() - lastRenew > 20000
  if (busy) lastRenew = Date.now()
  serial(() => current === generation && (busy && tokens.size ? sync('renew', [...tokens.keys()]) : sync()))
    .catch(() => {})
    .finally(() => {
      if (current === generation && space) timer = setTimeout(() => tick(current), 4000)
    })
}
export async function connectLocks(id) {
  if (site.stage !== site.editor || space) return
  space = id
  const current = ++generation
  try {
    await serial(() => current === generation && sync())
  } catch {
    /* 读取失败时仍允许查看，下一轮自动重试。 */
  }
  if (current === generation && space) timer = setTimeout(() => tick(current), 4000)
}
export function disconnectLocks() {
  generation++
  clearTimeout(timer)
  const id = space,
    keys = [...tokens.keys()]
  space = null
  if (keys.length) {
    const body = { action: 'release', client, ids: keys, tokens: leaseTokens() }
    pending = Promise.all([pending, lockRequest(id, body, true).catch(() => {})]).then(() => {})
  }
  lastRenew = 0
  remoteVersion.value = 0
  tokens.clear()
  leases.clear()
  preparing.clear()
}
export async function acquire(ids) {
  if (!developer.value) throw Error('当前身份或环境仅允许查看')
  return serial(async () => {
    const missing = [...new Set(ids.filter((id) => id && !owns(id)))]
    if (!missing.length) return
    for (const id of missing) {
      const held = leases.get(id)
      if (claiming(id)) throw Error('正在占锁，请稍后重试')
      if (held) throw Error(lockTip(id) + '，请先点击「占锁」')
      if (needsClaim.has(id)) throw Error('请在对应任务或工作流上点击「占锁」后再编辑')
    }
    await sync('acquire', missing)
    if (!missing.every(owns)) throw Error('未能领取全部编辑锁')
  })
}
export function release(ids, all = false, { keepReadOnly = false } = {}) {
  return serial(async () => {
    const list = all ? [...tokens.keys()] : ids.filter((id) => tokens.has(id))
    if (!list.length) return
    await sync('release', list)
    for (const id of list) {
      tokens.delete(id)
      if (keepReadOnly) needsClaim.add(id)
      else needsClaim.delete(id)
      if (leases.has(id)) leases.get(id).mine = false
    }
  })
}
export async function pollLocks() {
  return serial(() => sync())
}
// 只读打开过的文件，即使持有人稍后释放，也不因切换页签而自动进入编辑。
export async function startEditing(id, refresh, { explicit = false, previous } = {}) {
  if (!id || !space || !developer.value || owns(id) || claiming(id)) return false
  if (!explicit && (needsClaim.has(id) || leases.has(id))) {
    needsClaim.add(id)
    return false
  }
  if (previous && (!explicit || previous.id !== id)) throw Error('请确认当前文件的编辑锁')
  const current = generation
  const expected = previous && { owner: previous.owner, since: previous.since }
  preparing.add(id)
  try {
    await serial(() => current === generation && sync(expected ? 'take' : 'acquire', [id], expected))
    if (current !== generation) return false
    if (!leases.get(id)?.mine) throw Error('未取得编辑锁，请重新占锁')
    await refresh()
    return current === generation && !!leases.get(id)?.mine
  } catch (e) {
    if (current !== generation) return false
    needsClaim.add(id)
    // 同步失败时即使网络中断，也不允许本地继续用新令牌编辑或续约。
    if (leases.get(id)?.mine) {
      await release([id], false, { keepReadOnly: true }).catch(() => {
        if (current === generation) drop(id)
      })
    }
    if (!explicit && e.status === 423) return false
    throw e
  } finally {
    if (current === generation) preparing.delete(id)
  }
}
