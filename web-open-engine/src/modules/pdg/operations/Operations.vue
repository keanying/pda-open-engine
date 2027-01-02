<!--
[INPUT]: 公共 FormDialog 提供弹窗。上线锁、当前环境的运维授权和 PDS 申请入口、工作区运维记录、服务端实例、调度表单和消息中的实例、基线与节点标识。TaskIcon 区分调度对象。v-choice 选择运维与实例状态。
[OUTPUT]: 上线锁定期间禁改调度。显示本环境调度开关，切入列表时刷新实例。显示运行人并支持按姓名和账号搜索。从消息定位真实实例与对应节点。归档后定位基线。按实例打开只读依赖图、任务列表和日志。展示上次调度结果。排队期间可停止。补数和重跑共用预检。提交后清除旧实例定位。
[POS]: 只修改运维版本，不替换用户未提交的开发草稿。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { operator, site, stageName } from '../../../store/pdgEnvironment.js'
import { can } from '../../../store/identity.js'
import { go, ui } from '../../../store/workspace.js'
import { computed, ref, shallowRef, watch } from 'vue'
import { project, findCommitted as findDoc, notify, describe } from '../workspace/session'
import Baselines from './Baselines.vue'
import {
  run, start, stop, records, mode, timezone, executionLabel, scheduler, updateOps, refreshOps, refreshInstanceList
} from './run'
import InstanceDialog from './InstanceDialog.vue'
import { statusTone as tone } from './instance.js'
import RecoveryDialog from './RecoveryDialog.vue'
import { runBy, triggerLabel, canRerun } from './plan'
import { releaseLocked, lockTip } from '../workspace/leases'
import { toDev } from '../workspace/tabs'
import { cycles } from './schedule'
import RunBar from './RunBar.vue'
import ScheduleDialog from './ScheduleDialog.vue'
import TaskIcon from '../tasks/TaskIcon.vue'
import Modal from '../../../components/base/FormDialog.vue'
const sections = { schedules: '周期任务', instances: '运行实例', baselines: '基线监控' }
const params = new URLSearchParams(location.hash.split('?')[1])
const fromNotice = ref(params.get('baseline') || '')
const runId = params.get('run')
const target = params.get('target') || ''
const linkHint = ref('')
const part = ref(runId ? 'instances' : fromNotice.value ? 'baselines' : 'schedules'),
  query = ref(''),
  filter = ref(''),
  page = ref(1),
  size = ref(10)
const busy = ref(false),
  modal = ref(''),
  error = ref(''),
  active = shallowRef()
const rows = computed(() => (part.value === 'instances' ? records.value : project.value.ops[part.value]))
watch(records, (next) => {
  if (modal.value === 'detail') active.value = next.find((r) => r.id === active.value.id) || active.value
})
const latest = computed(() => {
  const entries = new Map()
  for (const item of records.value) {
    const key = item.snapshot?.schedule
    if (key && item.mode === mode.value && item.trigger === 'schedule' && !entries.has(key)) entries.set(key, item)
  }
  return entries
})
const needsReview = (r) => !!mode.value && (r.execution || 'preview') !== mode.value
const schedules = computed(() => part.value === 'schedules')
const instances = computed(() => part.value === 'instances')
const status = (r) => (instances.value ? r.status : needsReview(r) ? '待确认' : r.enabled ? '已启用' : '已暂停')
const options = computed(() => [...new Set(rows.value.map(status))])
const filtered = computed(() =>
  rows.value.filter(
    (r) =>
      (!filter.value || status(r) === filter.value) &&
      [r.name, r.time, findDoc(r.target)?.name, ...(instances.value
        ? [r.id, r.snapshot?.rerunOf, r.planned, triggerLabel(r.trigger), runBy(r, true)]
        : [r.cron, r.timezone])]
        .join(' ').toLowerCase().includes(query.value.trim().toLowerCase())
  )
)
const visible = computed(() => filtered.value.slice((page.value - 1) * size.value, page.value * size.value))
const date = (t) =>
  t ? new Date(t).toLocaleString('zh-CN', { hour12: false, timeZone: timezone.value || undefined }) : '—'
watch(part, () => {
  if (instances.value) refreshInstanceList()
  filter.value = ''
  query.value = ''
  page.value = 1
})
watch([query, filter, size], () => (page.value = 1))
watch(filtered, (r) => (page.value = Math.min(page.value, Math.max(1, Math.ceil(r.length / size.value)))))
function submitted() {
  clearNotice()
  modal.value = ''
  part.value = 'instances'
  query.value = filter.value = ''
  page.value = 1
}
let openedVersion
function open(name, item) {
  openedVersion = project.value.opsRevision
  modal.value = name
  active.value = item
  error.value = ''
}
function clearNotice() {
  if (!fromNotice.value && !linkHint.value) return
  fromNotice.value = linkHint.value = ''
  history.replaceState(history.state, '', '#/operations')
}
watch(part, (next, previous) => {
  if (previous === 'baselines' || next === 'schedules') clearNotice()
})
if (runId) {
  // 首次列表返回后只定位一次。后续轮询不能重新打开已关闭的弹窗。
  let located = false
  watch(mode, (ready) => {
    if (!ready || located || part.value !== 'instances') return
    located = true
    const record = records.value.find(row => row.id === runId && row.snapshot?.project === project.value.id)
    if (record) {
      open('detail', record)
    } else {
      linkHint.value = '原实例已归档或不可见，无法打开该次日志。'
      if (fromNotice.value) part.value = 'baselines'
    }
  }, { immediate: true })
}
function closeDetail() {
  modal.value = ''
  clearNotice()
}
async function refresh() {
  busy.value = true
  try {
    await refreshOps()
    notify('运维记录已刷新')
  } catch (e) {
    notify(describe(e), true)
  } finally {
    busy.value = false
  }
}
async function change(items) {
  busy.value = true
  try {
    if (modal.value === 'delete' && openedVersion !== project.value.opsRevision)
      throw Error('运维配置已变化，请重新核对后删除')
    await updateOps({ ...project.value.ops, [part.value]: items })
    notify('运维配置已保存')
    modal.value = ''
  } catch (e) {
    if (modal.value) error.value = describe(e)
    else notify(describe(e), true)
  } finally {
    busy.value = false
  }
}
const toggle = (item) => change(rows.value.map((r) => (r.id === item.id ? { ...r, enabled: !r.enabled } : r)))
</script>
<template>
  <header class="dg-bar">
    <h2>数据运维</h2>
    <span class="dg-chip" :class="scheduler ? 'good' : 'warn'"
      >{{ stageName[site.stage] }}环境 · {{ executionLabel }} · {{ scheduler ? '调度器已开启' : '调度器已关闭' }}</span
    >
    <button v-if="!operator && site.stage!==site.editor && can('requestOps')" class="minor"
      @click="ui.accessIntent={kind:'ops',asset:site.stage};go('apply')">申请运维权限</button>
    <button class="minor ml-auto" @click="toDev()"><i class="fa-solid fa-diagram-project"></i>数据开发</button>
    <button v-if="instances" class="primary" aria-label="刷新实例" :disabled="busy" @click="refresh">
      <i class="fa-solid fa-rotate"></i>刷新实例
    </button>
    <button v-else-if="schedules" :disabled="!operator" class="primary" @click="open('schedule')">
      <i class="fa-solid fa-plus"></i>配置周期任务
    </button>
  </header>
  <p v-if="linkHint" role="status" class="text-amber-700">{{ linkHint }}</p>
  <RunBar @open="toDev" />
  <section class="panel dg-stack flex-1 !p-0 overflow-hidden">
    <nav class="dg-tabs px-4">
      <button v-for="(label, key) in sections" :key="key" :class="{ on: part === key }" @click="part = key">
        {{ label }} <small>{{ key === 'instances' ? records.length : project.ops[key].length }}</small>
      </button>
    </nav>
    <Baselines v-if="part === 'baselines'" embedded :baseline="fromNotice" :target="target" @clear-focus="clearNotice" />
    <template v-else>
      <div class="dg-bar px-4 py-3">
        <span class="hint">{{
          instances
            ? '最多保留 60 条，运行中优先。详情包含节点耗时与日志。'
            : mode === 'dlc'
              ? 'DLC 使用已提交的 SQL，切换模式后需重新保存调度。'
              : '按调度时区校验最新提交的任务和依赖，不执行脚本。'
        }}</span>
        <label class="dg-search ml-auto"
          ><i class="fa-solid fa-magnifying-glass"></i
          ><input type="search" v-model="query" aria-label="搜索运维记录"
            :placeholder="instances ? '名称、运行人、实例或触发方式' : '搜索名称或调度对象'"
        /></label>
        <select v-choice class="dg-input" v-model="filter" aria-label="运维状态">
          <option value="">全部状态</option>
          <option v-for="s in options" :key="s">{{ s }}</option>
        </select>
        <button class="op-icon" v-tip="'刷新运维数据'" aria-label="刷新运维数据" :disabled="busy" @click="refresh">
          <i class="fa-solid fa-rotate-right"></i>
        </button>
      </div>
      <div class="dg-table-wrap">
        <table class="semi-table dg-table">
          <thead>
            <tr>
              <th>名称</th>
              <th v-if="schedules">调度对象</th>
              <th v-else>运行人</th>
              <th>{{ schedules ? '周期与时间' : '开始时间 · ' + timezone }}</th>
              <th v-if="instances">成功 / 总数</th>
              <th v-if="schedules">重试 / 超时</th>
              <th v-if="schedules">最近定时实例</th>
              <th>状态</th>
              <th class="text-right">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in visible" :key="r.id" :class="{ 'cursor-pointer': instances }"
              @click="instances && !$event.target.closest('button') && open('detail', r)">
              <td>
                <button v-if="instances" class="dg-link font-semibold text-left" @click="open('detail', r)">{{ r.name }}</button>
                <b v-else>{{ r.name }}
                  <i v-if="releaseLocked(r.target)" class="fa-solid fa-lock ml-1 text-amber-700" v-tip="lockTip(r.target)" aria-label="上线锁定中"></i>
                </b>
                <div class="dg-desc" v-if="instances">
                  {{ triggerLabel(r.trigger) }} ·
                  {{ r.mode === 'dlc' ? 'DLC' : r.mode ? '本地校验' : '旧版模拟' }}{{ r.draft ? ' · 草稿' : ''
                  }}{{ r.partial ? ' · 局部' : '' }}
                </div>
                <div v-if="r.sla" class="dg-desc">{{ r.sla }}</div>
              </td>
              <td v-if="schedules">
                <button class="dg-link" v-if="findDoc(r.target)" @click="toDev(r.target)">
                  <TaskIcon :task="findDoc(r.target)" class="mr-1.5" />{{ findDoc(r.target).name }}</button
                ><span v-else class="text-rose-600">已移除</span>
              </td>
              <td v-else>
                <span class="block max-w-[10rem] truncate" :title="runBy(r, true)">{{ runBy(r) }}</span>
              </td>
              <td v-if="schedules">
                <span>{{ cycles[r.cycle] || r.cycle }}</span
                ><br /><code class="hint">{{ r.time || r.cron + ' · ' + (r.timezone || 'Asia/Shanghai') }}</code>
              </td>
              <td v-else>
                {{ date(r.started) }}
                <div v-if="r.snapshot?.rerunOf || r.snapshot?.historical" class="dg-desc">逻辑时间 {{ r.planned }}</div>
              </td>
              <td v-if="instances">{{ r.counts?.success }} / {{ r.counts?.total }}</td>
              <td v-if="schedules">{{ r.retries }} 次 / {{ r.timeout }} 分钟</td>
              <td v-if="schedules">
                <button v-if="latest.has(r.id)" class="dg-link text-left" @click="open('detail', latest.get(r.id))">
                  <span class="dg-chip" :class="tone(latest.get(r.id).status)">{{ latest.get(r.id).status }}</span>
                  <span class="dg-desc block">{{ date(latest.get(r.id).started) }}</span>
                </button>
                <span v-else class="hint">暂无记录</span>
              </td>
              <td>
                <span class="dg-chip" :class="tone(status(r))">{{ status(r) }}</span>
              </td>
              <td>
                <div class="dg-actions">
                  <template v-if="instances">
                    <button class="dg-link" @click="open('detail', r)">详情</button>
                    <button
                      v-if="r.snapshot?.status === 'running'"
                      :disabled="!operator"
                      class="dg-link !text-rose-600"
                      @click="stop(r.id)"
                    >
                      停止
                    </button>
                    <button v-if="operator && canRerun(r.snapshot, mode, records)" class="dg-link"
                      :disabled="busy || releaseLocked(r.target) || !findDoc(r.target)" @click="open('rerun', r)">重跑</button>
                    <button class="dg-link" :disabled="!findDoc(r.target)" @click="toDev(r.target)">
                      查看任务
                    </button>
                  </template>
                  <template v-else>
                    <button class="dg-link" :disabled="!operator || releaseLocked(r.target)" @click="open('schedule', r)">设置</button>
                    <button
                      class="dg-link"
                      v-if="schedules"
                      :disabled="!operator || releaseLocked(r.target) || needsReview(r) || !findDoc(r.target) || run?.status === 'running'"
                      @click="start(findDoc(r.target), undefined, r.id)"
                    >
                      {{ mode === 'dlc' ? '运行 DLC' : '立即校验' }}
                    </button>
                    <button class="dg-link" v-if="operator" @click="open('backfill', r)"
                      :disabled="busy || !mode || needsReview(r) || releaseLocked(r.target) || !findDoc(r.target)">补数</button>
                    <button class="dg-link" :disabled="!operator || busy || releaseLocked(r.target) || needsReview(r)" @click="toggle(r)">
                      {{ r.enabled ? '暂停' : '启用' }}
                    </button>
                    <button
                      class="dg-link !text-rose-600"
                      :disabled="!operator || busy || releaseLocked(r.target)"
                      @click="open('delete', r)"
                    >
                      删除
                    </button>
                  </template>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
        <EmptyState v-if="!filtered.length" :text="rows.length ? '未找到匹配记录' : '暂无' + sections[part]" />
      </div>
      <div class="px-4 pb-3"><Pager v-model:page="page" v-model:size="size" :total="filtered.length" /></div>
    </template>
  </section>
  <ScheduleDialog v-if="modal === 'schedule'" :item="active" @close="modal = ''" />
  <InstanceDialog v-else-if="modal === 'detail'" :key="active.id" :record="active"
    :focus-node="active.id === runId ? target : ''" @close="closeDetail" @submitted="submitted" />
  <RecoveryDialog v-else-if="modal === 'backfill' || modal === 'rerun'"
    :record="modal === 'rerun' ? active : undefined" :schedule="modal === 'backfill' ? active : undefined"
    @close="modal = ''" @submitted="submitted" />
  <Modal v-else-if="modal === 'delete'" title="删除配置" danger :busy="busy" :error="error" ok="删除"
    @close="modal = ''" @submit="change(rows.filter((r) => r.id !== active.id))">
    <p>确认删除「{{ active.name }}」的配置？已保存的运行实例将保留。</p>
  </Modal>
</template>
