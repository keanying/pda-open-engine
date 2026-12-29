/**
 * [INPUT]: 服务端占锁快照、当前环境与随机窗口标识。
 * [OUTPUT]: 序列化领取、续约、抢占和释放。主动释放后阻止隐式领取。只在本窗口内存保留提交令牌。
 * [POS]: 锁和草稿分开。丢失令牌后禁止自动重新领取并覆盖新持有人。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { reactive, ref } from 'vue'
import { developer, site } from '../../../store/pdgEnvironment.js'
import { lockRequest } from '../../../api/pdg'
import { newId } from './cache'

const client = newId()
const tokens = new Map()
const lost = reactive(new Set())
export const leases = reactive(new Map())
export const lockIssue = ref('')
export const remoteVersion = ref(0)
export const owns = (id) => developer.value && !!leases.get(id)?.mine
export const blocked = (id) => !developer.value || lost.has(id) || (leases.has(id) && !owns(id))
export function lockTip(id) {
  const row = leases.get(id)
  if (row) return row.name + ' · ' + since(row.since) + ' 占锁'
  return lockIssue.value || (developer.value ? '' : '只读')
}
export const leaseTokens = () => Object.fromEntries(tokens)
const clock = new Intl.DateTimeFormat('zh-CN', {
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
  lost.add(id)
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
      lost.delete(id)
    } else if (
      tokens.has(id) &&
      (prior?.since !== row.since || prior?.owner !== row.owner || (action === 'renew' && ids.includes(id)))
    )
      drop(id)
    leases.set(id, { ...row, token: undefined, mine: tokens.has(id) })
  }
  for (const id of [...leases.keys()]) {
    if (valid.has(id)) continue
    if (tokens.has(id) && action !== 'release') drop(id)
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
      leases.set(id, { ...row, mine: false })
      lockIssue.value = '续期超时，请重新获取编辑锁'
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
}
export async function acquire(ids, explicit = false) {
  if (!developer.value) throw Error('当前身份或环境仅允许查看')
  return serial(async () => {
    const missing = [...new Set(ids.filter((id) => id && !owns(id)))]
    if (!missing.length) return
    for (const id of missing) {
      const held = leases.get(id)
      if (held) throw Error(held.name + ' 已占锁，当前只读')
      if (!explicit && lost.has(id)) throw Error('请点击对应页签的锁图标，重新领取编辑锁')
    }
    await sync('acquire', missing)
    if (!missing.every(owns)) throw Error('未能领取全部编辑锁')
  })
}
export function take(row) {
  return serial(() => sync('take', [row.id], { owner: row.owner, since: row.since }))
}
export function release(ids, all = false, { keepReadOnly = false } = {}) {
  return serial(async () => {
    const list = all ? [...tokens.keys()] : ids.filter((id) => tokens.has(id))
    if (!list.length) return
    await sync('release', list)
    for (const id of list) {
      tokens.delete(id)
      if (keepReadOnly) lost.add(id)
      else lost.delete(id)
      if (leases.has(id)) leases.get(id).mine = false
    }
  })
}
export async function pollLocks() {
  return serial(() => sync())
}
export function activate(id) {
  if (!developer.value || !id || lost.has(id) || leases.has(id)) return
  return acquire([id])
}
