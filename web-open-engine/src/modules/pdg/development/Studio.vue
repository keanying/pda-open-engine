<!--
[INPUT]: 平台角色、对象锁、开发工作区、调度前的运维快照、节点自检、当前页签、画布选区与本环境执行模式。
[OUTPUT]: 配置调度前读取最新基线与计划。运行前自检当前依赖，提交前自检整个工作区。刷新接受云端更新，保留其他文件草稿。按钮和快捷键共用选区限制。DLC、受控环境和跨对象依赖要求完整计划。记住子工作流的来路。页签与目录共用编辑锁与上线锁。只读文件禁止修改。提交按草稿核验编辑锁并提示被锁文件。支持批量关闭页签、改名、移动和目录定位。
[POS]: 数据开发视图。工作流共享编辑。只为进入和提交的任务申请锁。右键主动释放后须重新进入。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, shallowRef, onMounted, onBeforeUnmount, watch } from 'vue'
import {
  project,
  doc,
  state,
  commit,
  flush,
  changedIds,
  findDoc,
  hiddenLockTarget,
  update,
  put,
  notify,
  describe,
  refreshBase,
  download,
  historyState,
  undo
} from '../workspace/session'
import { isFlow, manualRunScope } from './design'
import { site, activeFile, developer, operator } from '../../../store/pdgEnvironment.js'
import { owns, canEditFlow, claiming, leases, releaseLocked, canSaveDraft, pollLocks, startEditing, release, leaseTokens, remoteVersion, lockIssue } from '../workspace/leases'
import LockBar from './LockBar.vue'
import StreamDialog from '../tasks/StreamDialog.vue'
import InspectionDialog from './InspectionDialog.vue'
import { inspectWorkspace } from '../workflow/inspection'
import ContextMenu from '../../../components/base/ContextMenu.vue'
import DropdownItem from '../../../components/base/dropdown/DropdownItem.vue'
import DropdownDivider from '../../../components/base/dropdown/DropdownDivider.vue'
import TaskIcon from '../tasks/TaskIcon.vue'
import { useTabs } from '../workspace/tabs'
import { run, start, stop, busyRun, executionLabel, mode, refreshFlowRuns, readOps } from '../operations/run'
import { invalidParameters } from '../tasks/parameters'
import { streaming } from '../operations/schedule'
import DevTree from './DevTree.vue'
import EntryDialog from './EntryDialog.vue'
import EntryChange from './EntryChange.vue'
import RunBar from '../operations/RunBar.vue'
import TaskEditor from '../tasks/TaskEditor.vue'
import FlowCanvas from '../workflow/FlowCanvas.vue'
import Parameters from '../tasks/Parameters.vue'
import ScheduleDialog from '../operations/ScheduleDialog.vue'

const { target, active, tabs, strip, location, open: showFile, close, closeRange } = useTabs()
// 同一工作流能被多个总流程引用。按最近一次进入的画布返回。
const parents = ref(new Map())
const loadingSchedule = ref(false)
async function openSchedule() {
  const selected = active.value
  loadingSchedule.value = true
  try {
    await readOps(project.value.id)
    if (selected === active.value && !unavailable.value && !hasStream.value) schedule.value = true
  } catch (e) {
    notify(describe(e), true)
  } finally {
    loadingSchedule.value = false
  }
}
const parentFlow = computed(() => {
  const id = parents.value.get(active.value)
  return id && doc.value.flows.find((f) => f.id === id && f.nodes.some((n) => n?.flowId === active.value))
})
function enterFlow(id) {
  if (!doc.value.flows.some((flow) => flow.id === id)) return inspect('manual')
  parents.value.set(id, active.value)
  open(id)
}
const readOnly = computed(() => isFlow(target.value) ? !canEditFlow(active.value) : !owns(active.value))
const canWrite = computed(() => developer.value && !state.submitting)
const canChange = computed(() => canWrite.value && (!target.value || !readOnly.value))
// 保存独立目录或其他已持锁的修改，不要求占用当前正在查看的文件。
const hasReleaseLocks = computed(() => [...leases.values()].some((row) => row.releaseId))
const draftIds = computed(changedIds)
const lockedDraft = computed(() => state.dirty && hasReleaseLocks.value && draftIds.value.find(releaseLocked))
const canSave = computed(() => {
  if (!canWrite.value || !state.dirty || state.conflict || claiming(hiddenLockTarget.value?.id) || lockedDraft.value) return false
  return canChange.value || draftIds.value.every((id) => canSaveDraft(id) || !findDoc(id))
})
const streamOpen = ref(false)
const realTime = computed(() => target.value?.engine === 'flink' || target.value?.type === 'flink_jar')
const unavailable = computed(
  () => !target.value || !operator.value || (site.stage === site.editor && readOnly.value)
)
const menu = ref(),
  clicked = ref('')
const releasing = ref(false)
function tabMenu(e, id) {
  clicked.value = id
  menu.value.open(e.clientX, e.clientY)
}
async function releaseTab(id) {
  if (!owns(id) || state.submitting || releasing.value) return
  releasing.value = true
  try {
    await flush()
    if (owns(id) && !state.submitting && findDoc(id)) await release([id], { manual: true })
  } catch (e) {
    notify(describe(e), true)
  } finally {
    releasing.value = false
  }
}
async function enterEditor(id) {
  if (!id || !developer.value || isFlow(findDoc(id)) || owns(id) || claiming(id)) return
  try {
    // 刚释放的锁可能仍在上次快照里。只在进入时复核，不因轮询或失锁自动接管。
    if (leases.has(id)) await pollLocks()
    if (activeFile.id !== id || !findDoc(id)) return
    await startEditing(id, () => {
      if (remoteVersion.value > project.value.revision) return refreshBase()
    })
  } catch (e) {
    if (activeFile.id === id) notify(describe(e), true)
  }
}
function open(id, anchor) {
  const current = active.value === id
  showFile(id, anchor)
  if (current) enterEditor(id)
}
watch(
  active,
  (id) => {
    streamOpen.value = false
    activeFile.id = id || ''
    enterEditor(id)
  },
  { immediate: true }
)
watch(
  () => tabs.value.map((t) => t.id),
  (next, before) => {
    const closed = before.filter((id) => !next.includes(id))
    for (const id of closed) parents.value.delete(id)
    // 待删除的对象会从页签消失，提交删除前仍需保留令牌。
    if (closed.length && !state.submitting) release(closed.filter(findDoc)).catch((e) => notify(e.message, true))
  }
)
watch(() => state.submitting || state.dirty, (pending) => {
  if (pending) return
  hiddenLockTarget.value = null
  const openIds = new Set(tabs.value.map((file) => file.id))
  release(Object.keys(leaseTokens()).filter((id) => !openIds.has(id))).catch((e) => notify(e.message, true))
})
onBeforeUnmount(() => {
  activeFile.id = ''
  hiddenLockTarget.value = null
})
const devTree = ref()
const dialog = shallowRef(),
  schedule = ref(false),
  canvas = ref()
const hasStream = computed(() => streaming(target.value, doc.value.tasks, doc.value.flows))
const running = computed(() => run.value?.status === 'running')
const refreshing = ref(false)
async function syncTask() {
  try { await refreshBase() }
  catch (e) { notify(describe(e), true) }
}
async function refreshWorkflow() {
  if (refreshing.value) return
  const id = active.value
  refreshing.value = true
  try {
    await refreshBase()
    if (active.value !== id || !(await refreshFlowRuns(id))) return
    if (active.value === id) notify('已刷新工作流和运行状态')
  } catch (e) {
    notify(describe(e), true)
  } finally {
    refreshing.value = false
  }
}
const scope = computed(() =>
  manualRunScope(target.value, canvas.value?.selectedNodeIds, mode.value, {
    controlled: site.stage !== site.editor,
    workspace: doc.value
  })
)
const canRun = computed(
  () =>
    !unavailable.value &&
    !scope.value.blocked &&
    (!isFlow(target.value) || target.value.nodes.length > 0) &&
    !running.value &&
    !busyRun.value &&
    !refreshing.value &&
    !!mode.value
)
const inspection = shallowRef()
function inspect(mode) {
  const snapshot = doc.value
  const report = inspectWorkspace(snapshot, mode === 'run' ? active.value : undefined)
  if (mode !== 'manual' && !report.issues.length) return false
  inspection.value = { ...report, mode, snapshot }
  return true
}
function runCurrent() {
  if (!unavailable.value && scope.value.blocked) return notify(scope.value.hint, true)
  if (canRun.value && !inspect('run')) start(target.value, scope.value.selection)
}
const saveText = computed(() =>
  state.submitting
    ? '正在提交'
    : state.conflict
      ? '版本有冲突'
      : lockedDraft.value
        ? '「' + (findDoc(lockedDraft.value)?.name || lockedDraft.value) + '」上线锁定中，暂不能提交这份草稿'
        : state.localError || (state.pending ? '保存草稿中…' : state.dirty ? '草稿已保存' : '已提交')
)
const currentSchedule = computed(() => project.value.ops.schedules.find((s) => s.target === active.value))
function saveEntry(next) {
  const { list, kind } = dialog.value
  try {
    update([put(list, next)])
  } catch (e) {
    notify(e.message, true)
    return
  }
  devTree.value.revealEntry(list, next)
  dialog.value = null
  notify(kind === 'rename' ? '已重命名' : '已移动')
}
function create(kind) {
  dialog.value = { kind }
}
function save() {
  if (!canSave.value) return
  if (inspect('commit')) return
  const invalid = invalidParameters(doc.value)
  if (!invalid) return commit()
  open(invalid.id)
  notify(invalid.message + '，请展开参数面板检查', true)
}
function discard() {
  dialog.value = { kind: 'discard' }
}
function keyboard(e) {
  if (e.isComposing || e.defaultPrevented || document.querySelector('dialog[open]')) return
  const key = e.key.toLowerCase()
  if (!e.ctrlKey && !e.metaKey) return
  if (key === 's') {
    e.preventDefault()
    save()
    return
  }
  if (key === 'enter') {
    e.preventDefault()
    if (!e.repeat) runCurrent()
    return
  }
  if (e.target.closest('input,textarea,select,[contenteditable]')) return
  if (['z', 'y'].includes(key)) {
    e.preventDefault()
    if (canChange.value) undo(key === 'z' && !e.shiftKey)
  }
}
onMounted(() => window.addEventListener('keydown', keyboard, true))
onBeforeUnmount(() => window.removeEventListener('keydown', keyboard, true))
</script>

<template>
  <div class="dg-workbench flex flex-1 min-h-0 min-w-0 gap-2">
    <DevTree ref="devTree" :active="active" @open="open" @action="dialog = $event" />
    <section class="canvas-panel panel dg-stack flex-1 !p-0 overflow-hidden">
      <header class="studio-bar">
        <nav v-if="tabs.length" class="tab-strip" aria-label="打开的工作流和任务" ref="strip">
          <div
            v-for="t in tabs"
            class="file-tab"
            :class="{ on: active === t.id }"
            :key="t.id"
            @contextmenu.prevent="tabMenu($event, t.id)"
          >
            <button class="truncate" @click="open(t.id)" v-tip="t.name" @auxclick.middle.prevent="close(t.id)">
              <TaskIcon class="mr-2" :task="t" />{{ t.name }}
            </button>
            <LockBar :target="t" @open="open" />
            <button :aria-label="'关闭 ' + t.name" class="close" @click="close(t.id)">
              <i class="fa-solid fa-xmark"></i>
            </button>
          </div>
        </nav>
        <div class="dg-actions ml-auto">
          <button v-if="realTime" class="minor" @click="streamOpen = true"><i class="fa-solid fa-water"></i>Oceanus</button>
          <button v-if="target && !isFlow(target) && remoteVersion > project.revision" class="op-icon"
            aria-label="同步任务" v-tip="'同步云端已保存的任务'" :disabled="state.submitting"
            @click="syncTask"><i class="fa-solid fa-rotate"></i></button>
          <i v-if="lockIssue" class="fa-solid fa-circle-exclamation text-amber-600" role="img" :aria-label="lockIssue" v-tip="lockIssue"></i>
          <i
            v-if="state.conflict || state.localError"
            class="fa-solid fa-circle-exclamation text-rose-600"
            :aria-label="saveText"
            v-tip="saveText"
            role="img"
          ></i>
          <button
            class="op-icon"
            :disabled="!canChange || !historyState.past"
            aria-label="撤销"
            v-tip="'撤销 Ctrl+Z'"
            @click="undo()"
          >
            <i class="fa-solid fa-rotate-left"></i>
          </button>
          <button
            class="op-icon"
            :disabled="!canChange || !historyState.future"
            aria-label="重做"
            v-tip="'重做 Ctrl+Y'"
            @click="undo(false)"
          >
            <i class="fa-solid fa-rotate-right"></i>
          </button>
          <button
            v-if="state.dirty"
            class="op-icon"
            v-tip="'导出本地草稿'"
            aria-label="导出本地草稿"
            @click="download('数据开发草稿.json', doc)"
          >
            <i class="fa-solid fa-file-arrow-down"></i>
          </button>
          <button
            v-if="state.dirty"
            class="op-icon"
            v-tip="'放弃修改并重新加载'"
            aria-label="放弃修改"
            :disabled="state.submitting"
            @click="discard"
          >
            <i class="fa-solid fa-clock-rotate-left"></i>
          </button>
          <button class="minor" v-tip="'检查重复节点、失效引用和空内容'" @click="inspect('manual')">
            <i class="fa-solid fa-stethoscope"></i>自检
          </button>
          <button
            class="minor"
            :disabled="!canSave"
            v-tip="saveText + ' · 提交开发内容 Ctrl+S'"
            @click="save"
          >
            <i class="fa-solid fa-floppy-disk"></i>提交
          </button>
          <button
            class="minor"
            :disabled="unavailable || hasStream || loadingSchedule"
            v-tip="target && hasStream ? '实时作业不使用周期调度' : '设置周期调度'"
            @click="openSchedule"
          >
            <i class="fa-regular fa-clock"></i>调度
          </button>
          <button v-if="running" :disabled="!operator" class="primary danger" @click="stop()">
            <i class="fa-solid fa-stop"></i>停止
          </button>
          <button
            v-else
            class="primary"
            :disabled="!canRun"
            @click="runCurrent"
            v-tip="scope.blocked ? scope.hint : executionLabel + ' · ' + scope.hint + ' Ctrl+Enter'"
          >
            <i class="fa-solid fa-play"></i>{{ scope.label }}
          </button>
        </div>
      </header>
      <div v-if="hiddenLockTarget && developer && !owns(hiddenLockTarget.id)" class="draft-lock" role="group" aria-label="恢复草稿编辑锁">
        <span class="truncate" v-tip="hiddenLockTarget.name">「{{ hiddenLockTarget.name }}」{{ releaseLocked(hiddenLockTarget.id) ? '上线锁定中，暂不能提交删除' : '已从目录移除，继续操作前请先占锁' }}</span>
        <LockBar recovery :key="hiddenLockTarget.id" :target="hiddenLockTarget" @open="hiddenLockTarget = null" />
        <button type="button" class="op-icon ml-auto" aria-label="关闭占锁提示"
          :disabled="claiming(hiddenLockTarget.id)" @click="hiddenLockTarget = null">
          <i class="fa-solid fa-xmark"></i>
        </button>
      </div>
      <template v-if="target">
        <StreamDialog v-if="streamOpen && realTime" :task="target" @close="streamOpen = false" />
        <FlowCanvas
          :readonly="readOnly"
          v-if="isFlow(target)"
          :key="active"
          ref="canvas"
          :flow="target"
          :parent-flow="parentFlow"
          @enter="enterFlow"
          @inspect="inspect('manual')"
          :can-run="canRun"
          :selection-hint="scope.reason"
          :refreshing="refreshing"
          @refresh="refreshWorkflow"
          @run-selected="scope.selection && runCurrent()"
          @open="open"
          @action="dialog = $event"
        />
        <TaskEditor v-else :key="active" :task="target" :location="location" @open="open" :readonly="readOnly" />
      </template>
      <div v-else class="m-auto text-center grid gap-4 justify-items-center">
        <TaskIcon workflow decorative class="text-3xl" />
        <h2>数据开发</h2>
        <p v-if="developer" class="hint">从开发目录打开文件，或创建工作流来编排任务。</p>
        <p v-else-if="doc.flows.length || doc.tasks.length" class="hint">从开发目录打开已提交的工作流或任务。</p>
        <button v-if="doc.flows.length" class="minor" @click="open(doc.flows[0].id)">
          打开 {{ doc.flows[0].name }}
        </button>
        <button v-else-if="doc.tasks.length" class="minor" @click="open(doc.tasks[0].id)">
          打开 {{ doc.tasks[0].name }}
        </button>
        <button v-else-if="developer" class="primary" @click="create('flow')">创建第一个工作流</button>
        <p v-else class="hint">该环境暂无已上线内容</p>
      </div>
      <RunBar persistent :active="active" @open="open" />
    </section>
    <Parameters v-if="target" :target="target" :readonly="readOnly" />
  </div>
  <ContextMenu ref="menu">
    <DropdownItem @click="close(clicked)">关闭</DropdownItem>
    <DropdownItem :disabled="clicked === tabs.at(-1)?.id" @click="closeRange(clicked, 'right')"
      >关闭右侧全部</DropdownItem
    >
    <DropdownItem :disabled="clicked === tabs[0]?.id" @click="closeRange(clicked, 'left')"
      >关闭左侧全部</DropdownItem
    >
    <DropdownItem @click="closeRange(clicked, 'all')">全部关闭</DropdownItem>
    <template v-if="owns(clicked)">
      <DropdownDivider />
      <DropdownItem :disabled="state.submitting || releasing" @click="releaseTab(clicked)">释放编辑锁</DropdownItem>
    </template>
  </ContextMenu>
  <InspectionDialog v-if="inspection" :readonly="!canChange" :report="inspection" @open="open" @close="inspection = null" />
  <EntryChange
    v-if="dialog?.kind === 'rename' || dialog?.kind === 'move'"
    :spec="dialog"
    :files="doc"
    @save="saveEntry"
    @close="dialog = null"
  />
  <EntryDialog
    v-else-if="dialog"
    :key="dialog.kind"
    :spec="dialog"
    @new-flow="dialog = { ...dialog, kind: 'flow' }"
    @close="dialog = null"
    @open="open"
  />
  <ScheduleDialog v-if="schedule" :item="currentSchedule" :initial="active" @close="schedule = false" />
</template>
<style scoped>
.draft-lock {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.35rem 0.6rem;
  flex: none;
  font-size: .85rem;
  background: #f6f6ff;
  border-bottom: 1px solid var(--dg-line);
}
.studio-bar {
  display: flex;
  align-items: stretch;
  flex: none;
  min-width: 0;
  gap: 0.5rem;
  border-bottom: 1px solid var(--dg-line);
}
.studio-bar .dg-actions {
  flex: none;
  padding: 0.35rem 0.55rem;
  gap: 0.4rem;
  border-left: 1px solid var(--dg-line);
}
@container (max-width: 870px) {
  .studio-bar {
    flex-wrap: wrap;
    gap: 0;
  }
  .studio-bar .dg-actions {
    border-left: 0;
    flex-wrap: wrap;
    justify-content: flex-end;
  }
}
@media (max-width: 1023px) {
  .studio-bar,
  .studio-bar .dg-actions {
    gap: 0.35rem;
  }
  .studio-bar :is(.primary, .minor) {
    padding-inline: 0.5rem;
    font-size: 12px;
  }
}
.tab-strip {
  display: flex;
  align-items: stretch;
  flex: 1 1 12rem;
  min-width: 0;
  overflow-x: auto;
  overflow-y: hidden;
  min-height: 3rem;
  scrollbar-width: thin;
}
.file-tab {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  flex: none;
  max-width: 24rem;
  padding: 0 0.65rem 0 0.95rem;
  border-right: 1px solid var(--dg-line);
  border-top: 2px solid transparent;
  color: #627088;
}
.file-tab > button:first-child {
  height: 100%;
  text-align: left;
}
.file-tab.on {
  color: #4f51de;
  background: #f6f6ff;
  border-top-color: var(--dg-accent);
  font-weight: 600;
}
.file-tab:hover {
  background: #f4f5fb;
}
.close {
  width: 1.35rem;
  height: 1.35rem;
  flex: none;
  color: #93a1b7;
  border-radius: 4px;
}
.close:hover {
  color: #3c4563;
  background: #e3e6f5;
}
</style>
