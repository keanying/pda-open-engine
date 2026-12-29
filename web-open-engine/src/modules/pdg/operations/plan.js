/**
 * [INPUT]: 服务端实例、当日基线摘要和工作流节点 ID。
 * [OUTPUT]: 映射状态文字、完成比例、运维列表和基线记录。不在浏览器生成运行事件。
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
export function instanceRecord(r) {
  return {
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
    status: labels[r.status],
    counts: counts(r),
    details: r.order.map((id) => ({ ...r.nodes[id], status: labels[r.nodes[id].status] })),
    log: r.log
  }
}

// 完整记录和移出运维列表的当日摘要按结束时间合并。摘要由服务端按执行模式隔离。
export function baselineRecords(runs, earlier, mode) {
  return [
    ...runs.filter((r) => !r.draft && !r.partial && r.end && r.status !== 'skipped' && r.mode === mode),
    ...earlier
  ]
    .map((r) => ({ id: r.id, target: r.target, finished: r.end, status: labels[r.status] }))
    .sort((a, b) => b.finished - a.finished)
}
