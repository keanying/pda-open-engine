/**
 * [INPUT]: session 的工作区与开发版本。api/pdg 请求运行与运维接口。plan 适配服务端实例与基线摘要。
 * [OUTPUT]: 提交、跟踪、停止和恢复实例。多个实例并行时优先显示已出队的实例。进入实例列表时立即刷新。手动刷新复用轮询，按工作流范围与版本恢复最近一次运行。开发页调度前和运维版本变化时同步计划和告警确认。
 * [POS]: ProjectFrame 挂载期间订阅状态。离开页面停止轮询，服务端继续执行。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { computed, ref, shallowRef, watch } from 'vue'
import { doc, project, notify, state, describe } from '../workspace/session'
import { activeFile } from '../../../store/pdgEnvironment.js'
import { savePart, loadProject, loadRuns, startRun, getRun, cancelRun } from '../../../api/pdg'
import { instanceRecord, baselineRecords, includesFlow, matchesCanvas } from './plan'

const history = shallowRef([])
const earlier = shallowRef([])
export const run = shallowRef()
const draftRun = shallowRef()
function visibleOnCanvas(instance) {
  const draftId = draftRun.value?.doc === doc.value ? draftRun.value?.id : undefined
  return !state.conflict && matchesCanvas(instance, project.value, state.dirty, draftId)
}
export const canvasRun = computed(() => (visibleOnCanvas(run.value) ? run.value : undefined))
export const clock = ref(Date.now())
export const busyRun = ref(false)
export const mode = ref('')
export const scheduler = ref(false)
export const timezone = ref('')
let clockOffset = 0
export const serverTime = () => Date.now() + clockOffset
export const executionLabel = computed(() =>
  mode.value === 'dlc' ? 'DLC' : mode.value === 'preview' ? '本地校验' : '正在连接'
)
export const records = computed(() =>
  [
    ...history.value.map(instanceRecord),
    ...(mode.value === 'preview' ? project.value?.ops.instances || [] : [])
  ].slice(0, 60)
)
export const baselineRuns = computed(() => baselineRecords(history.value, earlier.value, mode.value))

let sequence = 0
let wake
export function clearRun() {
  if (run.value?.status === 'running') return
  run.value = undefined
  draftRun.value = undefined
}

function updateOne(v) {
  if (project.value?.id !== v.project) return
  clock.value = serverTime()
  const found = history.value.some((row) => row.id === v.id)
  history.value = found ? history.value.map((row) => (row.id === v.id ? v : row)) : [v, ...history.value]
  if (!run.value || run.value.id === v.id || run.value.status !== 'running') run.value = v
}

async function refreshRuns(id, flowId) {
  const turn = ++sequence
  const res = await loadRuns(id)
  if (turn !== sequence || project.value?.id !== id) return
  history.value = res.runs
  earlier.value = [...(res.members || []), ...(res.earlier || [])]
  mode.value = res.mode
  scheduler.value = res.scheduler
  timezone.value = res.timezone
  clockOffset = res.now - Date.now()
  clock.value = serverTime()
  const active = res.runs.filter((v) => v.status === 'running')
  const live = active.find((v) => !v.queued) || active[0]
  // 普通轮询保留用户关注的实例。手动刷新按返回顺序查找本画布最近一次可用结果。
  const latest = flowId && activeFile.id === flowId
    ? res.runs.find((v) => v.mode === res.mode && includesFlow(v, flowId) && visibleOnCanvas(v))
    : res.runs.find((v) => v.id === run.value?.id)
  run.value = live || latest
  if (res.opsRevision > project.value.opsRevision) await readOps(id)
}

export function refreshFlowRuns(flowId) {
  return wake?.(flowId)
}

// 切到运行实例时也要看到其他账号和系统刚发起的任务，复用当前轮询避免响应乱序。
export function refreshInstanceList() {
  return wake?.(undefined, true)
}

export function useRuns() {
  watch(
    () => project.value?.id,
    (id, previous, cleanup) => {
      if (!id) return
      if (id !== previous && run.value?.project !== id) {
        timezone.value = ''
        run.value = undefined
        draftRun.value = undefined
        history.value = []
        earlier.value = []
        mode.value = ''
      }
      let timer,
        closed = false,
        lastError = false,
        generation = 0,
        full = 0
      async function tick(flowId, forceList = false) {
        clearTimeout(timer)
        const step = ++generation
        try {
          if (!forceList && !flowId && !lastError && run.value?.status === 'running' && Date.now() - full < 12000 &&
              !history.value.some((v) => v.id !== run.value.id && v.status === 'running')) {
            const key = run.value.id
            const turn = ++sequence
            const v = await getRun(id, key)
            if (turn === sequence && run.value?.id === key) {
              updateOne(v)
              if (v.status !== 'running') await refreshRuns(id)
            }
          } else {
            await refreshRuns(id, flowId)
            full = Date.now()
          }
          lastError = false
        } catch (e) {
          if (!closed && generation === step && (flowId || !lastError)) notify('运行状态读取失败，' + describe(e), true)
          lastError = true
        }
        if (!closed && generation === step) {
          const active = run.value?.status === 'running'
          timer = setTimeout(tick, lastError ? 5000 : active ? (mode.value === 'dlc' ? 1200 : 300) : 15000)
          return !lastError
        }
      }
      wake = tick
      tick()
      cleanup(() => {
        closed = true
        sequence++
        clearTimeout(timer)
        if (wake === tick) wake = undefined
      })
    },
    { immediate: true }
  )
}

export async function stop(id = run.value?.id) {
  if (!id) return
  try {
    const v = await cancelRun(project.value.id, id)
    sequence++
    updateOne(v)
    wake?.()
  } catch (e) {
    notify(describe(e), true)
  }
}
export async function readOps(id) {
  const fresh = await loadProject()
  if (fresh.id !== id || id !== project.value?.id) throw Error('工作区已更换，请刷新页面')
  if (fresh.opsRevision > project.value.opsRevision)
    project.value = { ...project.value, ops: fresh.ops, opsRevision: fresh.opsRevision }
}
export async function refreshOps() {
  const id = project.value.id
  await readOps(id)
  await refreshRuns(id)
}
export async function updateOps(data, p = project.value) {
  const res = await savePart(p.id, 'ops', p.opsRevision, data)
  if (project.value?.id === p.id && res.opsRevision > project.value.opsRevision)
    project.value = { ...project.value, ops: data, opsRevision: res.opsRevision }
}

export async function start(target, selection, scheduleId) {
  if (busyRun.value) return
  busyRun.value = true
  try {
    if (!target) throw Error('运行对象已被移除')
    if (!mode.value) throw Error('请等待执行服务连接完成')
    if (run.value?.status === 'running') throw Error('已有运行中的实例')
    if (state.conflict) throw Error('开发版本有冲突，请重新加载后运行')
    if (state.dirty && (mode.value === 'dlc' || scheduleId)) throw Error('请先提交开发内容再运行')
    const p = project.value
    const data = {
      mode: mode.value,
      target: target.id,
      revision: p.revision,
      scheduleId,
      opsRevision: scheduleId ? p.opsRevision : undefined,
      selection: selection ? [...selection] : undefined
    }
    if (state.dirty) data.draft = doc.value
    const { id } = await startRun(p.id, data)
    const v = await getRun(p.id, id)
    if (project.value?.id !== p.id) return
    sequence++
    draftRun.value = data.draft ? { id, doc: data.draft } : undefined
    run.value = v
    updateOne(v)
    wake?.()
  } catch (e) {
    notify(describe(e), true)
  } finally {
    busyRun.value = false
  }
}
