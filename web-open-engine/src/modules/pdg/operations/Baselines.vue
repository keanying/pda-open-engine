<!--
[INPUT]: 公共 FormDialog 提供弹窗。上线锁、当前环境的运维授权和 PDS 申请入口、运维基线、含依赖节点的完整提交实例、服务时区和时钟。TaskIcon 区分保障对象。v-choice 选择基线状态。
[OUTPUT]: 展示负责人账号和基线来源，从消息定位指定基线、触发实例与任务日志，确认本环境告警，旧告警启用前补绑负责人，启停、编辑和删除配置。上线锁定期间只允许确认告警。
[POS]: 数据基线与运维监控共用。告警确认按日期、触发条件与失败实例隔离。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { operator, site, stageName } from '../../../store/pdgEnvironment.js'
import { can } from '../../../store/identity.js'
import { go, ui } from '../../../store/workspace.js'
import { computed, ref, shallowRef, watch, onMounted, onBeforeUnmount } from 'vue'
import { project, findCommitted, describe, notify } from '../workspace/session'
import { updateOps, refreshOps, records, baselineRuns, executionLabel, timezone, serverTime, mode } from './run'
import { releaseLocked, lockTip } from '../workspace/leases'
import { toDev } from '../workspace/tabs'
import { evaluateBaseline, events } from './baseline'
import InstanceDialog from './InstanceDialog.vue'
import BaselineDialog from './BaselineDialog.vue'
import TaskIcon from '../tasks/TaskIcon.vue'
import Modal from '../../../components/base/FormDialog.vue'
const props = defineProps({ embedded: Boolean, baseline: String, target: String })
const emit = defineEmits(['clear-focus'])
const focused = ref(!!props.baseline)
function showAll() {
  focused.value = false
  query.value = filter.value = ''
  emit('clear-focus')
}
const matches = (b) => b.id === props.baseline && (!props.target || b.target === props.target)
const now = ref(serverTime())
let timer
onMounted(() => {
  timer = setInterval(() => (now.value = serverTime()), 15000)
})
onBeforeUnmount(() => clearInterval(timer))
const busy = ref(false)
const error = ref('')
const modal = ref('')
const active = shallowRef()
const query = ref('')
const filter = ref('')
const page = ref(1)
const size = ref(10)
watch(
  () => baselineRuns.value,
  () => (now.value = serverTime())
)
const list = computed(() => project.value.ops.baselines)
const byId = computed(() => new Map(records.value.map((item) => [item.id, item])))
const rows = computed(() =>
  list.value.map((b) => ({
    b,
    target: findCommitted(b.target),
    ...(timezone.value
      ? evaluateBaseline(b, baselineRuns.value, now.value, timezone.value, mode.value)
      : { status: '待连接', tone: 'gray' })
  }))
)
const origin = (b) => !b.originStage ? '历史配置' : b.originStage === site.stage ? '本环境创建' : stageName[b.originStage] + '环境发布'
const ruleSummary = (b) => b.events?.map((key) =>
  key === 'warning' ? '提前 ' + b.lead + ' 分钟预警' : events[key]
).join(' · ')
const alarm = (r) => r.key && !r.acknowledged
const count = computed(() => rows.value.filter(alarm).length)
const filtered = computed(() =>
  rows.value.filter((r) => {
    if (focused.value && !matches(r.b)) return false
    if (filter.value === 'alerts' && !alarm(r)) return false
    if (filter.value === 'enabled' && !r.b.enabled) return false
    if (filter.value === 'paused' && r.b.enabled) return false
    return [r.b.name, r.b.owner, r.b.ownerId, origin(r.b), r.target?.name, r.target?.table, r.status]
      .join(' ')
      .toLowerCase()
      .includes(query.value.trim().toLowerCase())
  })
)
const visible = computed(() => filtered.value.slice((page.value - 1) * size.value, page.value * size.value))
watch([query, filter, size], () => (page.value = 1))
watch(filtered, (v) => (page.value = Math.min(page.value, Math.max(1, Math.ceil(v.length / size.value)))))
let openedVersion
function open(kind, row) {
  openedVersion = project.value.opsRevision
  active.value = row
  error.value = ''
  modal.value = kind
}
async function apply(action, row, key) {
  if (busy.value) return
  if (action === 'toggle' && !row.enabled && row.events?.length && !row.ownerId) {
    open('edit', { ...row, enabled: true, ack: '' })
    return
  }
  busy.value = true
  try {
    if (action === 'refresh') await refreshOps()
    else {
      if (action === 'delete' && openedVersion !== project.value.opsRevision)
        throw Error('运维配置已变化，请重新核对后删除')
      const baselines =
        action === 'delete'
          ? list.value.filter((b) => b.id !== row.id)
          : list.value.map((b) =>
              b.id !== row.id ? b : action === 'ack' ? { ...b, ack: key } : { ...b, enabled: !b.enabled, ack: '' }
            )
      await updateOps({ ...project.value.ops, baselines })
      modal.value = ''
    }
    now.value = serverTime()
    notify(
      { refresh: '基线已刷新', ack: '当前告警已确认', delete: '基线已删除', toggle: '基线状态已更新' }[action]
    )
  } catch (e) {
    if (modal.value) error.value = describe(e)
    else notify(describe(e), true)
  } finally {
    busy.value = false
  }
}
function saved(changed) {
  modal.value = ''
  if (changed) query.value = filter.value = ''
  now.value = serverTime()
}
</script>
<template>
  <header class="dg-bar" :class="embedded && 'px-4 pt-3'">
    <h2>
      {{ embedded ? '基线监控' : '数据基线' }} <small>{{ list.length }}</small>
    </h2>
    <span class="dg-chip gray">{{ stageName[site.stage] }}环境</span>
    <button
      class="dg-chip"
      :class="count ? 'bad' : 'gray'"
      :aria-pressed="filter === 'alerts'"
      @click="filter = filter === 'alerts' ? '' : 'alerts'"
    >
      <i class="fa-regular fa-bell"></i>待确认告警 {{ count }}
    </button>
    <button v-if="!embedded && !operator && site.stage!==site.editor && can('requestOps')" class="minor"
      @click="ui.accessIntent={kind:'ops',asset:site.stage};go('apply')">申请运维权限</button>
    <button class="primary ml-auto" aria-label="新建基线" @click="open('edit')" :disabled="!operator || busy">
      <i class="fa-solid fa-plus"></i>新建基线
    </button>
  </header>
  <section class="dg-stack flex-1 overflow-hidden !p-0" :class="{ panel: !embedded }">
    <div class="dg-bar px-4 py-3">
      <template v-if="focused">
        <span class="hint">{{ list.some(matches) ? '来自基线消息 · 今日状态' : '原基线已删除或保障对象已变更' }}</span>
        <button class="dg-link" @click="showAll">查看全部基线</button>
      </template>
      <span v-else class="hint"
        >{{ executionLabel }} · {{ timezone || '正在获取时区' }} · 按今日完整实例和节点结果判断，排除历史补数。</span
      >
      <label class="dg-search ml-auto"
        ><i class="fa-solid fa-magnifying-glass"></i>
        <input type="search" v-model="query" aria-label="搜索基线" placeholder="基线、保障对象或负责人" />
      </label>
      <select v-choice class="dg-input" v-model="filter" aria-label="基线状态">
        <option value="">全部状态</option>
        <option value="alerts">待确认告警</option>
        <option value="enabled">已启用</option>
        <option value="paused">已暂停</option>
      </select>
      <button class="op-icon" aria-label="刷新基线" v-tip="'刷新基线'" :disabled="busy" @click="apply('refresh')">
        <i class="fa-solid fa-rotate-right"></i>
      </button>
    </div>
    <div class="dg-table-wrap">
      <table class="semi-table dg-table">
        <thead>
          <tr>
            <th>基线名称</th>
            <th>保障对象</th>
            <th>每日保障时间</th>
            <th>负责人</th>
            <th>今日状态</th>
            <th>告警</th>
            <th class="text-right">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in visible" :key="r.b.id">
            <td>
              <b>{{ r.b.name }}</b>
              <div class="hint">{{ origin(r.b) }}</div>
              <i v-if="releaseLocked(r.b.target)" class="fa-solid fa-lock ml-1 text-amber-700" v-tip="lockTip(r.b.target)" aria-label="上线锁定中"></i>
            </td>
            <td>
              <button class="dg-link" v-if="r.target" @click="toDev(r.b.target)">
                <TaskIcon :task="r.target" class="mr-1.5" />{{ r.target.name }}</button
              ><span v-else>待设置</span>
            </td>
            <td>{{ r.b.time }}</td>
            <td>
              <span :title="r.b.ownerId">{{ r.b.owner || r.b.ownerId || '—' }}</span>
              <div v-if="r.b.events?.length && !r.b.ownerId" class="text-amber-700 text-xs">未绑定账号</div>
            </td>
            <td>
              <span class="dg-chip" :class="r.tone">{{ r.status }}</span>
              <button v-if="byId.has(r.runId)" class="dg-link ml-2" @click="open('detail', r)">查看实例</button>
              <span v-else-if="r.runId" class="hint ml-1">已归档</span>
            </td>
            <td>
              <span v-if="r.key" :class="alarm(r) ? 'text-rose-600' : 'hint'">{{ r.alert }}</span>
              <span class="hint" v-else>{{ r.b.events?.length ? '暂无告警' : '未设置' }}</span>
              <button
                v-if="alarm(r)"
                class="dg-link ml-2"
                @click="apply('ack', r.b, r.key)"
                :disabled="!operator || busy"
              >
                确认告警
              </button>
              <span v-else-if="r.acknowledged" class="dg-chip gray ml-2">已确认</span>
              <i v-if="r.b.events?.length" class="fa-solid fa-circle-info ml-2 hint" tabindex="0"
                :aria-label="'告警规则 · ' + ruleSummary(r.b)" v-tip="ruleSummary(r.b)"></i>
            </td>
            <td>
              <div class="dg-actions">
                <button class="dg-link" :disabled="!operator || busy || releaseLocked(r.b.target)" @click="open('edit', r.b)">设置</button>
                <button class="dg-link" :disabled="!operator || busy || releaseLocked(r.b.target)" @click="apply('toggle', r.b)">
                  {{ r.b.enabled ? '暂停' : '启用' }}
                </button>
                <button class="dg-link !text-rose-600" :disabled="!operator || busy || releaseLocked(r.b.target)" @click="open('delete', r.b)">
                  删除
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
      <EmptyState
        v-if="!filtered.length"
        :text="list.length ? '没有匹配的基线' : operator ? '暂无基线，点击「新建基线」设置保障时间和告警' : '当前环境暂无基线'"
      />
    </div>
    <div class="px-4 pb-3"><Pager v-model:page="page" v-model:size="size" :total="filtered.length" /></div>
  </section>
  <InstanceDialog v-if="modal === 'detail' && byId.has(active.runId)" :record="byId.get(active.runId)"
    :focus-node="active.b.target" @close="modal = ''" />
  <BaselineDialog v-if="modal === 'edit'" :item="active" @close="saved" />
  <Modal
    v-if="modal === 'delete'"
    title="删除基线"
    danger
    ok="删除"
    :error="error"
    :busy="busy"
    @close="modal = ''"
    @submit="apply('delete', active)"
  >
    删除{{ stageName[site.stage] }}环境的「{{ active.name }}」及告警规则？运行实例不会删除。
  </Modal>
</template>
