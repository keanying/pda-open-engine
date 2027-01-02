/**
 * [INPUT]: 服务端实例、当前工作区版本、草稿实例标识和当日基线摘要。
 * [OUTPUT]: 匹配画布版本和工作流范围。标记排队、重跑和补数，按运行快照区分可重跑的失败和停止。基线排除历史时点。运维行保留实例原始快照。
 * [POS]: 数据开发、画布与运维读取同一份实例，按节点终态计算进度。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export const labels = {
  waiting: '等待',
  running: '运行中',
  success: '成功',
  failed: '失败',
  skipped: '跳过',
  stopped: '已停止',
  unknown: '待核对'
}
// 子工作流沿用父实例的成员快照。其他窗口的草稿即使版本号相同也不能套用。
export function includesFlow(run, id) {
  return !!run && (run.target === id || Object.hasOwn(run.subflows || {}, id))
}
export function matchesCanvas(run, project, dirty, draftId) {
  if (!run || !project || run.project !== project.id || run.revision !== project.revision) return false
  return run.draft ? !!draftId && run.id === draftId : !dirty
}

export function counts(run, ids = run.order) {
  const values = { total: 0, waiting: 0, running: 0, success: 0, failed: 0, skipped: 0, stopped: 0, unknown: 0 }
  for (const id of ids) {
    const n = run.nodes[id]
    if (n) {
      values.total++
      values[n.status]++
    }
  }
  values.finished = values.total - values.running - values.waiting
  return values
}
export function runPercent(run) {
  if (!run?.order.length) return 0
  const stat = counts(run)
  return Math.floor((100 * (stat.finished - stat.stopped - stat.unknown)) / stat.total)
}
export const runLabel = (snapshot) =>
  snapshot.status === 'running' && snapshot.queued ? '排队中' : labels[snapshot.status]

export const triggerLabel = (trigger) =>
  ({ schedule: '定时', rerun: '重跑', backfill: '补数' })[trigger] || '手动'

export function canRerun(snapshot, mode, records) {
  return !!snapshot?.end && snapshot.mode === mode && !snapshot.draft && !snapshot.partial &&
    ['failed', 'stopped'].includes(snapshot.status) &&
    !records.some((item) => item.snapshot?.rerunOf === snapshot.id)
}

// 手动触发也能带调度编号。只有定时触发归属系统，旧记录不推断运行人。
export function runBy(record, withAccount = false) {
  if (record.trigger === 'schedule') return '系统'
  const user = record.snapshot?.initiator
  if (!user?.name) return user?.id || '未记录'
  return withAccount && user.id && user.id !== user.name ? `${user.name}（${user.id}）` : user.name
}

export function instanceRecord(r) {
  return {
    snapshot: r,
    id: r.id,
    target: r.target,
    name: r.name,
    revision: r.revision,
    mode: r.mode,
    partial: r.partial,
    draft: r.draft,
    trigger: r.trigger,
    planned: r.planned,
    started: r.start,
    finished: r.end,
    status: runLabel(r),
    counts: counts(r),
    details: r.order.map((id) => ({ ...r.nodes[id], status: labels[r.nodes[id].status] })),
    log: r.log
  }
}

// 完整记录和移出运维列表的当日摘要按结束时间合并。摘要由服务端按执行模式隔离。
export function baselineRecords(runs, earlier, mode) {
  return [
    ...runs.filter((r) => !r.draft && !r.partial && !r.historical && r.end && r.status !== 'skipped' && r.mode === mode),
    ...earlier
  ]
    .map((r) => ({ id: r.id, target: r.target, finished: r.end, status: r.status === 'blocked' ? '上游阻塞' : labels[r.status] }))
    .sort((a, b) => b.finished - a.finished)
}
