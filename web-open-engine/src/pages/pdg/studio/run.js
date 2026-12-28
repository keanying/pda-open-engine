/**
 * [INPUT]: session 当前项目与 plan 的拓扑执行计划。
 * [OUTPUT]: 维护跨标签页签的运行状态。结束时保存实例摘要和异常任务。
 * [POS]: 开发画布与运维页共用。发送的仅为实例记录。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { computed, shallowReactive, ref } from 'vue'
import { doc, project, notify, uid, describe } from './session'
import { savePart, loadProject } from './client'
import { advance, plan, counts, labels } from './plan'
import { isFlow } from './design'
const runs = shallowReactive(new Map())
export const run = computed(() => runs.get(project.value?.id))
export const clock = ref(Date.now())
export function clearRun() {
  if (run.value?.status !== 'running') runs.delete(project.value.id)
}
export function stop() {
  if (run.value?.status === 'running') run.value.stop()
}
export async function updateOps(data, p = project.value) {
  const res = await savePart(p.id, 'ops', p.opsRevision, data)
  if (project.value?.id === p.id) project.value = { ...project.value, ops: data, opsRevision: res.opsRevision }
}
async function logRun(r) {
  const p = project.value?.id === r.project ? project.value : await loadProject(r.project)
  const record = {
    id: r.id,
    name: r.name,
    target: r.target,
    started: r.start,
    finished: r.end,
    status: labels[r.status],
    counts: counts(r),
    details: Object.values(r.nodes).map((n) => ({
      name: n.name,
      status: labels[n.status],
      start: n.start,
      end: n.end,
      error: n.error || ''
    }))
  }
  const instances = [record, ...p.ops.instances].slice(0, 60)
  await updateOps({ ...p.ops, instances }, p)
}
export function start(target, selection) {
  try {
    if (run.value?.status === 'running') throw Error('本项目已有运行中的实例')
    if (!target) throw Error('运行对象已被移除')
    const flow = isFlow(target) ? target : { nodes: [{ taskId: target.id }], edges: [] }
    const data = plan(flow, doc.value.tasks, selection)
    const r = {
      ...data,
      id: uid(),
      target: target.id,
      project: project.value.id,
      name: target.name,
      status: 'running',
      start: Date.now(),
      duration: data.order.length > 80 ? 240 : 780
    }
    let timer
    const tick = (cancel) => {
      const now = Date.now()
      advance(r, now, cancel)
      clock.value = now
      runs.set(r.project, { ...r })
      if (r.end) {
        clearInterval(timer)
        logRun(r).catch((e) => notify('实例记录保存失败，' + describe(e), true))
      }
    }
    r.stop = () => tick(true)
    timer = setInterval(() => tick(false), 120)
    tick(false)
  } catch (e) {
    notify(e.message, true)
  }
}
