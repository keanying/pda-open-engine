/**
 * [INPUT]: session 的工作区与开发版本。api/pdg 请求运行与运维接口。plan 适配服务端实例与基线摘要。
 * [OUTPUT]: 提交、跟踪、停止和恢复实例。只向当前版本的画布提供运行标记。
 * [POS]: ProjectFrame 挂载期间订阅状态。离开页面停止轮询，服务端继续执行。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { computed, ref, shallowRef, watch } from 'vue'
import { doc, project, notify, state, describe } from '../workspace/session'
import { savePart, loadProject, loadRuns, startRun, getRun, cancelRun } from '../../../api/pdg'
import { instanceRecord, baselineRecords } from './plan'

const history = shallowRef([])
const earlier = shallowRef([])
export const run = shallowRef()
const draftRun = shallowRef()
export const canvasRun = computed(() => {
  const instance = run.value
  const current = project.value
  if (!instance || !current || instance.project !== current.id || instance.revision !== current.revision) return
  if (instance.draft) {
    if (draftRun.value?.id === instance.id && draftRun.value.doc === doc.value) return instance
  } else if (!state.dirty && !state.conflict) return instance
})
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

async function refreshRuns(id) {
  const turn = ++sequence
  const res = await loadRuns(id)
  if (turn !== sequence || project.value?.id !== id) return
  history.value = res.runs
  earlier.value = res.earlier || []
  mode.value = res.mode
  scheduler.value = res.scheduler
  timezone.value = res.timezone
  clockOffset = res.now - Date.now()
  clock.value = serverTime()
  const live = res.runs.find((v) => v.status === 'running')
  const latest = res.runs.find((v) => v.id === run.value?.id)
  run.value = live || latest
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
      async function tick() {
        clearTimeout(timer)
        const step = ++generation
        try {
          if (!lastError && run.value?.status === 'running' && Date.now() - full < 12000) {
            const key = run.value.id
            const turn = ++sequence
            const v = await getRun(id, key)
            if (turn === sequence && run.value?.id === key) updateOne(v)
          } else {
            await refreshRuns(id)
            full = Date.now()
          }
          lastError = false
        } catch (e) {
          if (!lastError && !closed) notify('运行状态读取失败，' + describe(e), true)
          lastError = true
        }
        if (!closed && generation === step) {
          const active = run.value?.status === 'running'
          timer = setTimeout(tick, lastError ? 5000 : active ? (mode.value === 'dlc' ? 1200 : 300) : 15000)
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
export async function refreshOps() {
  const fresh = await loadProject()
  if (fresh.id !== project.value.id) throw Error('工作区已更换，请刷新页面')
  if (fresh.opsRevision >= project.value.opsRevision)
    project.value = { ...project.value, ops: fresh.ops, opsRevision: fresh.opsRevision }
  await refreshRuns(fresh.id)
}
export async function updateOps(data, p = project.value) {
  const res = await savePart(p.id, 'ops', p.opsRevision, data)
  if (project.value?.id === p.id) project.value = { ...project.value, ops: data, opsRevision: res.opsRevision }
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
