/**
 * [INPUT]: 编辑租约、上线锁快照、提交回执、当前环境、窗口标识与工作区同步回调。calendar.js 提供本地日期与时间。
 * [OUTPUT]: 上线锁覆盖旧令牌，禁止手动接管。lockTip 返回简短提示，lockReason 说明操作受阻原因。向工作区报告锁快照中的版本。工作流只认上线锁。进入空闲任务自动申请锁。提交时只为任务补锁。抢锁须确认持有人和时间。
 * [POS]: 令牌仅驻留本窗口。主动释放后须重新进入文件。轮询和普通校验不领取锁。目录和页签共用锁提示。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { reactive, ref } from 'vue'
import { developer, site } from '../../../store/pdgEnvironment.js'
import { lockRequest } from '../../../api/pdg.js'
import { nowParts } from '../../../components/base/calendar.js'
import { newId } from './cache.js'

const SYNC_INTERVAL = 2000
const client = newId()
const tokens = new Map()
const preparing = reactive(new Set())
const released = reactive(new Set())
export const leases = reactive(new Map())
export const lockIssue = ref('')
export const remoteVersion = ref(0)
export const claiming = (id) => preparing.has(id)
export const releaseLocked = (id) => !!leases.get(id)?.releaseId
export const canEditFlow = (id) => developer.value && !!id && !releaseLocked(id)
export const owns = (id) => developer.value && !claiming(id) && !releaseLocked(id) && !!leases.get(id)?.mine
export const canReference = (id) => developer.value && !claiming(id) && (!leases.has(id) || owns(id))
export const canSaveDraft = (id) => canReference(id) && !released.has(id)
export function showLock(id) {
  const row = leases.get(id)
  // 领锁后同步版本期间仍不可写。用窗口令牌的归属判断图标，避免闪出自己的锁。
  return row ? !row.mine : !developer.value
}
export function lockTip(id) {
  const row = leases.get(id)
  if (row?.releaseId) return (row.name || row.owner) + ' 上线锁定中'
  if (row) return (row.name || row.owner) + ' 锁定于 ' + since(row.since)
  return lockIssue.value || (developer.value ? '当前无人占锁' : '只读')
}
export function lockReason(id) {
  const row = leases.get(id)
  if (row?.releaseId) {
    const status = { pending: '待审批', approved: '待发布' }[row.releaseStatus]
    return `上线锁定中 · ${status || '处理中'} · 单号 ${row.releaseId.slice(0, 10)} · ${row.name || row.owner} 提交于 ${since(row.since)}。上线成功、审批驳回或提交人撤回后解锁。`
  }
  return lockTip(id)
}
export const leaseTokens = () => Object.fromEntries(tokens)
export function since(value) {
  const { day, time } = nowParts(new Date(value))
  return day + ' ' + time
}
let space,
  onVersion,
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
    if (row.releaseId) {
      drop(id)
    } else if (row.token) {
      released.delete(id)
      tokens.set(id, row.token)
    } else if (
      tokens.has(id) &&
      (prior?.since !== row.since || prior?.owner !== row.owner || (action === 'renew' && ids.includes(id)))
    )
      drop(id)
    leases.set(id, { ...row, token: undefined, mine: tokens.has(id) })
  }
  for (const id of [...leases.keys()]) {
    if (valid.has(id)) continue
    tokens.delete(id)
    leases.delete(id)
  }
  lockIssue.value = ''
  onVersion?.(result.revision)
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
      if (current === generation && space) timer = setTimeout(() => tick(current), SYNC_INTERVAL)
    })
}
export async function connectLocks(id, observeVersion) {
  if (site.stage !== site.editor || space) return
  space = id
  onVersion = observeVersion
  const current = ++generation
  try {
    await serial(() => current === generation && sync())
  } catch {
    /* 读取失败时仍允许查看，下一轮自动重试。 */
  }
  if (current === generation && space) timer = setTimeout(() => tick(current), SYNC_INTERVAL)
}
export function disconnectLocks() {
  generation++
  clearTimeout(timer)
  const id = space,
    keys = [...tokens.keys()]
  space = null
  onVersion = undefined
  if (keys.length) {
    const body = { action: 'release', client, ids: keys, tokens: leaseTokens() }
    pending = Promise.all([pending, lockRequest(id, body, true).catch(() => {})]).then(() => {})
  }
  lastRenew = 0
  remoteVersion.value = 0
  tokens.clear()
  leases.clear()
  preparing.clear()
  released.clear()
}
function missingLock(id, name) {
  const label = name ? '「' + name + '」' : ''
  if (releaseLocked(id)) return Object.assign(Error(label + lockReason(id)), { status: 423 })
  if (leases.has(id)) return Object.assign(Error(label + lockTip(id) + '，请点击锁图标确认抢锁'), { status: 423 })
  if (released.has(id)) return Error(label + '已主动释放编辑锁，请先打开该文件再提交')
  return Error(label + '尚未持锁，请先打开文件或按草稿提示占锁')
}
export function requireFlowAccess(changes) {
  if (!developer.value) throw Error('当前身份或环境仅允许查看')
  for (const { list, id } of changes) {
    if (list === 'flows' && releaseLocked(id)) throw missingLock(id)
  }
}
export function requireLocks(ids, nameOf = () => '') {
  if (!developer.value) throw Error('当前身份或环境仅允许查看')
  for (const id of ids) {
    if (owns(id)) continue
    if (claiming(id)) throw Error('正在占锁，请稍后重试')
    throw missingLock(id, nameOf(id))
  }
}
export function release(ids, { all = false, manual = false } = {}) {
  const current = generation
  return serial(async () => {
    if (current !== generation) return
    const list = all ? [...tokens.keys()] : ids.filter((id) => tokens.has(id))
    if (!list.length) return
    await sync('release', list)
    if (current !== generation) return
    for (const id of list) {
      drop(id)
      if (manual) released.add(id)
    }
  })
}
// 与在途轮询串行应用提交回执。即使版本号未变或下次刷新失败，也立即关闭本窗口的编辑权。
export function applyReleaseLock(ticket) {
  const current = generation
  return serial(() => {
    if (!space || current !== generation || ticket.source !== site.stage || ticket.editScope?.workspace !== space) return
    for (const id of ticket.editScope.ids) {
      drop(id)
      leases.set(id, {
        id, owner: ticket.applicant, name: ticket.name, since: ticket.created,
        releaseId: ticket.id, releaseStatus: ticket.status, mine: false
      })
    }
  })
}
export async function pollLocks() {
  return serial(() => sync())
}

// 失败的操作不能再续期。网络异常时服务端会在租约到期后回收。
async function abandonLocks(ids) {
  const current = generation
  try {
    await release(ids)
  } catch {
    if (current === generation) for (const id of ids) drop(id)
  }
}

// 刷新、离开开发页或关闭页签会交还锁，未提交内容仍在本机。
// 共用服务端的批量事务。有人先拿到任一锁时整批失败，绝不调用 take。
export async function withDraftLocks(ids, nameOf, write) {
  const current = generation
  const acquired = await serial(async () => {
    if (current !== generation || !space || !developer.value) throw Error('当前工作区无法提交，请重新进入开发页')
    const missing = [...new Set(ids)].filter((id) => !owns(id))
    if (!missing.length) return []
    if (missing.some((id) => leases.has(id))) await sync()
    if (current !== generation) throw Error('工作区已更换，请刷新')
    requireLocks(missing.filter((id) => !canSaveDraft(id)), nameOf)
    for (const id of missing) preparing.add(id)
    try {
      await sync('acquire', missing)
      if (current !== generation) throw Error('工作区已更换，请刷新')
      return missing
    } catch (e) {
      if (e.status === 423 && current === generation) {
        const locked = missing.find((id) => leases.get(id)?.mine === false)
        if (locked) throw missingLock(locked, nameOf(locked))
      }
      throw e
    } finally {
      if (current === generation) for (const id of missing) preparing.delete(id)
    }
  })
  if (current !== generation) throw Error('工作区已更换，请刷新')
  try {
    requireLocks(ids, nameOf)
    return await write()
  } catch (e) {
    if (current === generation && acquired.length) await abandonLocks(acquired)
    // 校验到写入之间仍可能被抢锁。立即更新持有人并关闭旧窗口的编辑权。
    if (current === generation && e.status === 423) {
      await pollLocks().catch(() => {})
      const locked = ids.find((id) => leases.get(id)?.mine === false)
      if (locked) throw missingLock(locked, nameOf(locked))
    }
    throw e
  }
}
// 自动进入只允许领取空闲锁。接管须携带确认时的快照，由服务端再次核对。
export async function startEditing(id, refresh, { explicit = false, previous } = {}) {
  if (!id || !space || !developer.value || owns(id) || claiming(id)) return false
  if (!explicit && (previous || leases.has(id))) return false
  if (releaseLocked(id)) throw missingLock(id)
  if (previous ? previous.id !== id : leases.has(id)) throw Error('请确认当前文件的编辑锁')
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
    // 同时进入时，另一窗口先取得锁。sync 已更新持锁人，当前窗口保持只读。
    if (!explicit && e.status === 423 && !leases.get(id)?.mine) return false
    if (leases.get(id)?.mine) await abandonLocks([id])
    throw e
  } finally {
    if (current === generation) preparing.delete(id)
  }
}
