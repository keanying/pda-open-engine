<!--
[INPUT]: 运维列表的单条运行记录、按实例标识读取的完整快照、基线选中的任务、运行时区和当前时间。
[OUTPUT]: 运行人、来源实例、依赖图、各节点状态和日志。复用重跑预检。排队与执行共用轮询。切换任务保留实例，并按窗口高度为日志预留空间，结束后补读独立的历史日志。
[POS]: 运行中的主实例复用轮询。其他实例延迟补读。旧模拟记录仅显示实际保留的明细。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import Modal from '../../../components/base/FormDialog.vue'
import TaskLog from '../../../components/data/TaskLog.vue'
import TaskIcon from '../tasks/TaskIcon.vue'
import { getRun } from '../../../api/pdg'
import { operator } from '../../../store/pdgEnvironment'
import { releaseLocked } from '../workspace/leases'
import RecoveryDialog from './RecoveryDialog.vue'
import { project, describe, findCommitted } from '../workspace/session'
import { instanceRecord, labels, runBy, canRerun, triggerLabel } from './plan'
import { statusTone, taskLines, flowOwners } from './instance'
import { clock, timezone, mode, records } from './run'
import InstanceGraph from './InstanceGraph.vue'

const props = defineProps({ record: { type: Object, required: true }, focusNode: String })
const emit = defineEmits(['close', 'submitted'])
const recovering = ref(false)
function submitted() {
  emit('close')
  emit('submitted')
}
const workspace = project.value.id
const current = shallowRef(props.record)
const running = computed(() => current.value.snapshot?.status === 'running')
const error = ref('')
const loading = ref(false)
let timer, generation = 0
function schedule() {
  clearTimeout(timer)
  if (running.value && current.value.snapshot) timer = setTimeout(refresh, 1800)
}
async function refresh() {
  clearTimeout(timer)
  const seq = ++generation
  loading.value = true
  try {
    const fresh = await getRun(workspace, current.value.id)
    if (seq !== generation || fresh.id !== current.value.id || fresh.project !== workspace) return
    current.value = instanceRecord(fresh)
    error.value = ''
  } catch (e) {
    if (seq === generation) error.value = describe(e)
  } finally {
    if (seq === generation) {
      loading.value = false
      schedule()
    }
  }
}
watch(() => props.record, (record, previous) => {
  if (!record.snapshot) return
  if (previous && (!running.value || previous.snapshot === record.snapshot)) return
  if (record.snapshot.status === 'running') {
    generation++
    loading.value = false
    error.value = ''
    current.value = record
    schedule()
  } else {
    current.value = record
    refresh()
  }
}, { immediate: true })
onBeforeUnmount(() => { generation++; clearTimeout(timer) })

const graph = ref()
const view = ref(props.record.snapshot ? 'graph' : 'list')
const single = props.record.snapshot?.kind === 'task' ||
  (!props.record.snapshot?.kind && props.record.details?.length === 1 && props.record.details[0].id === props.record.target)
const selected = ref(single ? props.record.target : props.record.snapshot?.nodes[props.focusNode] ? props.focusNode : '')
const query = ref(''), filter = ref('')
const owners = computed(() => flowOwners(current.value.snapshot))
const nodes = computed(() => (current.value.details || []).map((n, index) =>
  n.id ? n : { ...n, id: 'legacy-' + index }
))
const chosen = computed(() => nodes.value.find((n) => n.id === selected.value))
const lines = computed(() => taskLines(current.value, chosen.value))
const ignored = computed(() => Object.values(current.value.snapshot?.ignored || {}))
const visible = computed(() => nodes.value.filter((n) =>
  (!filter.value || filter.value === n.status) &&
  [n.name, n.id, owners.value.get(n.id), n.taskId].join(' ').toLowerCase().includes(query.value.trim().toLowerCase())
))
const listing = computed(() => view.value === 'list' || !!query.value.trim() || !!filter.value)
function chart(id) {
  filter.value = query.value = ''
  view.value = 'graph'
  if (id) {
    selected.value = id
    graph.value?.locate(id)
  } else graph.value?.fit()
}
const date = (t) =>
  t ? new Date(t).toLocaleString('zh-CN', { hour12: false, timeZone: timezone.value || undefined }) : '—'
function elapsed(start, end) {
  if (!start || (!end && !running.value)) return '—'
  return (Math.max(0, (end || clock.value) - start) / 1000).toFixed(1) + ' s'
}
</script>
<template>
  <Modal title="运行详情" class="instance-modal" large dismiss ok="关闭" @close="$emit('close')" @submit="$emit('close')">
    <div class="dg-bar identity">
      <TaskIcon v-if="current.snapshot?.kind === 'workflow'" workflow />
      <TaskIcon v-else-if="current.snapshot?.nodes[current.target]?.type" :task="current.snapshot.nodes[current.target]" />
      <b class="truncate" :title="current.name">{{ current.name }}</b>
      <span class="dg-chip" :class="statusTone(current.status)">{{ current.status }}</span>
      <span class="hint">{{ triggerLabel(current.trigger) }} ·
        {{ current.mode === 'dlc' ? 'DLC' : current.mode ? '本地校验' : '旧版模拟' }}
        {{ current.draft ? ' · 草稿' : current.revision ? ' · v' + current.revision : '' }}{{ current.partial ? ' · 局部' : '' }}</span>
      <span class="hint truncate max-w-[16rem]" :title="runBy(current, true)">运行人 · {{ runBy(current) }}</span>
      <span v-if="current.counts" class="hint">成功 {{ current.counts.success }} / {{ current.counts.total }}</span>
      <span class="hint ml-auto started">{{ date(current.started) }} · {{ elapsed(current.started, current.finished) }}</span>
      <button v-if="current.snapshot" type="button" class="op-icon" aria-label="刷新实例详情" v-tip="'刷新实例详情'"
        :disabled="loading" @click="refresh"><i class="fa-solid fa-rotate"></i></button>
    </div>
    <p v-if="error" role="alert" class="text-rose-600">读取实例详情失败，{{ error }} <button class="dg-link" type="button" @click="refresh">重试</button></p>
    <p v-if="current.snapshot?.rerunOf" class="hint">重跑来源 <code>{{ current.snapshot.rerunOf }}</code></p>
    <details v-if="ignored.length" class="hint">
      <summary>跳过 {{ ignored.length }} 个空节点</summary>
      <p v-for="(reason, i) in ignored" :key="i">{{ reason }}</p>
    </details>
    <section v-if="nodes.length" class="instance-pane dg-stack">
      <div class="dg-bar tools">
        <button v-if="current.snapshot" type="button" class="minor" :aria-pressed="!listing" @click="chart()">依赖图</button>
        <button type="button" class="minor" :aria-pressed="listing" @click="view = 'list'">任务列表</button>
        <input v-model="query" class="ml-auto" type="search" placeholder="搜索任务、标识或子工作流" aria-label="搜索实例任务" @keydown.enter.prevent />
        <select v-choice v-model="filter" aria-label="任务状态">
          <option value="">全部状态</option>
          <option v-for="status in labels" :key="status">{{ status }}</option>
        </select>
      </div>
      <InstanceGraph v-if="current.snapshot" v-show="!listing" ref="graph" :snapshot="current.snapshot" :owners="owners" :selected="selected" @select="selected = $event" />
      <div v-show="listing" class="dg-table-wrap">
        <table class="semi-table dg-table">
          <thead><tr><th>任务</th><th>状态</th><th>开始时间 · {{ timezone }}</th><th>耗时</th><th>说明</th><th>操作</th></tr></thead>
          <tbody>
            <tr v-for="n in visible" :key="n.id" :class="{ picked: n.id === selected }" @click="selected = n.id">
              <td>
                <button type="button" class="dg-link"><TaskIcon v-if="n.type" :task="n" decorative /> {{ n.name }}</button>
                <div class="dg-desc">{{ owners.get(n.id) || n.id }}</div>
              </td>
              <td><span class="dg-chip" :class="statusTone(n.status)">{{ n.status }}</span></td>
              <td>{{ date(n.start) }}</td><td>{{ elapsed(n.start, n.end) }}</td>
              <td class="wrap">{{ n.error || '—' }}<small v-if="n.attempt > 1"> · 第 {{ n.attempt }} 次尝试</small></td>
              <td><div class="dg-actions">
                <button class="dg-link" type="button">日志</button>
                <button v-if="current.snapshot" class="dg-link" type="button" @click.stop="chart(n.id)">定位</button>
              </div></td>
            </tr>
          </tbody>
        </table>
        <EmptyState v-if="!visible.length" text="未找到匹配任务" />
      </div>
    </section>
    <div class="dg-bar log-selection">
      <button class="minor" type="button" :aria-pressed="!chosen" @click="selected = ''">实例日志</button>
      <template v-if="chosen">
        <b>{{ chosen.name }}</b>
        <span class="dg-chip" :class="statusTone(chosen.status)">{{ chosen.status }}</span>
        <code class="hint node-id">{{ chosen.id }}</code>
        <span v-if="chosen.start" class="hint log-time">{{ date(chosen.start) }} · {{ elapsed(chosen.start, chosen.end) }}</span>
        <span v-if="chosen.attempt > 1" class="hint">第 {{ chosen.attempt }} 次尝试</span>
        <code v-if="chosen.taskId">DLC 任务 {{ chosen.taskId }}</code>
        <code v-if="chosen.requestId">请求 {{ chosen.requestId }}</code>
        <span v-if="chosen.error" class="text-rose-600">{{ chosen.error }}</span>
      </template>
      <span v-else-if="nodes.length" class="hint">点击任务查看该任务的执行日志</span>
    </div>
    <TaskLog v-if="lines.length" :key="selected" class="instance-log" :name="chosen?.name || current.name" :lines="lines" embedded />
    <div v-else class="instance-log empty" role="status">
      {{ loading ? '正在读取日志…' : chosen?.status === '等待' ? '等待执行，暂未产生日志' :
         chosen ? '没有可单独识别的任务日志，请查看实例日志' : '当前实例没有日志' }}
    </div>
    <template #footer>
      <span class="hint mr-auto truncate">实例 {{ current.id }}<span v-if="current.planned"> · 逻辑时间 {{ current.planned }}</span></span>
      <button v-if="operator && canRerun(current.snapshot, mode, records)" type="button" class="minor"
        :disabled="releaseLocked(current.target) || !findCommitted(current.target)" @click="recovering = true">重跑</button>
    </template>
  </Modal>
  <RecoveryDialog v-if="recovering" :record="current" @close="recovering = false" @submitted="submitted" />
</template>
<style scoped>
.identity b { max-width: min(50vw, 32rem); font-size: 1.08em; }
.instance-pane {
  border: 1px solid var(--dg-line);
  border-radius: 8px;
  overflow: hidden;
  height: clamp(212px, 39dvh, 520px);
  min-height: clamp(160px, 24dvh, 225px);
}
.instance-modal.dg-modal.large :deep(.semi-modal-b > .instance-pane) { flex-shrink: 1; }
@media (max-height: 720px) {
  .instance-modal :deep(.semi-modal-h), .instance-modal :deep(.semi-modal-f) { padding-block: .6rem; }
  .instance-modal :deep(.dg-fields) { gap: .5rem; }
}
.tools { padding: .5rem .75rem; border-bottom: 1px solid var(--dg-line); }
.tools input { flex: 0 1 22rem; }
.tools :is(input, select) { height: 2.15rem; padding: 0 .65rem; }
.instance-pane tr { cursor: pointer; }
.picked td, button[aria-pressed=true] { background: #edefff; color: var(--dg-accent); }
.instance-log {
  height: clamp(126px, 22dvh, 340px);
  min-height: 0;
  box-shadow: none;
}
.instance-log.empty {
  display: grid;
  place-items: center;
  background: #1e1f24;
  color: #cbd5e1;
  text-align: center;
  border-radius: 8px;
}
.log-selection { overflow-wrap: anywhere; }
summary { cursor: pointer; }
details { max-height: 12dvh; overflow: auto; }
@media(max-width: 620px) {
  .instance-pane { height: clamp(180px, 32dvh, 260px); }
  .instance-modal :deep(.dg-fields) { gap: .55rem; }
  .instance-log { height: clamp(110px, 18dvh, 180px); }
  .log-selection .node-id, .log-selection .log-time { display: none; }
  .identity .started { order: 1; flex-basis: 100%; }
  .identity button { margin-left:auto; }
  .log-selection b { max-width: 45%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .tools { gap: .35rem; }
  .tools input { flex: 1 1 11rem; }
  .identity { gap: .35rem; }
  .identity .ml-auto { margin-left: 0; }
}
</style>
