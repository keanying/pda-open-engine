<!--
[INPUT]: 公共 FormDialog 提供弹窗。当前环境的运维授权和 PDS 申请入口、工作区运维记录、开发文档、服务端实例与调度表单。TaskIcon 区分调度对象。v-choice 选择运维与实例状态。
[OUTPUT]: 编辑周期任务，查看实例来源、节点状态和日志。基线监控复用 Baselines。
[POS]: 只修改运维版本，不替换用户未提交的开发草稿。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { operator, site } from '../../../store/pdgEnvironment.js'
import { can } from '../../../store/identity.js'
import { go, ui } from '../../../store/workspace.js'
import { computed, ref, shallowRef, watch } from 'vue'
import { project, findDoc, notify, describe } from '../workspace/session'
import Baselines from './Baselines.vue'
import { run, start, stop, records, mode, timezone, executionLabel, scheduler, updateOps, refreshOps } from './run'
import TaskLog from '../../../components/data/TaskLog.vue'
import { toDev } from '../workspace/tabs'
import { cycles } from './schedule'
import RunBar from './RunBar.vue'
import ScheduleDialog from './ScheduleDialog.vue'
import TaskIcon from '../tasks/TaskIcon.vue'
import Modal from '../../../components/base/FormDialog.vue'
const sections = { schedules: '周期任务', instances: '运行实例', baselines: '基线监控' }
const part = ref('schedules'),
  query = ref(''),
  filter = ref(''),
  page = ref(1),
  size = ref(10)
const busy = ref(false),
  modal = ref(''),
  error = ref(''),
  active = shallowRef()
const detailSearch = ref(''),
  detailState = ref('')
const rows = computed(() => (part.value === 'instances' ? records.value : project.value.ops[part.value]))
watch(records, (next) => {
  if (modal.value === 'detail') active.value = next.find((r) => r.id === active.value.id) || active.value
})
const needsReview = (r) => !!mode.value && (r.execution || 'preview') !== mode.value
const schedules = computed(() => part.value === 'schedules')
const instances = computed(() => part.value === 'instances')
const status = (r) => (instances.value ? r.status : needsReview(r) ? '待确认' : r.enabled ? '已启用' : '已暂停')
const tone = (s) =>
  ({
    成功: 'good',
    失败: 'bad',
    待核对: 'warn',
    待确认: 'warn',
    已启用: 'good',
    跳过: 'warn',
    已停止: 'gray',
    已暂停: 'gray'
  })[s] || 'gray'
const options = computed(() => [...new Set(rows.value.map(status))])
const filtered = computed(() =>
  rows.value.filter(
    (r) =>
      (!filter.value || status(r) === filter.value) &&
      [r.name, r.time, findDoc(r.target)?.name].join(' ').toLowerCase().includes(query.value.trim().toLowerCase())
  )
)
const visible = computed(() => filtered.value.slice((page.value - 1) * size.value, page.value * size.value))
const details = computed(() =>
  (active.value?.details || []).filter(
    (n) =>
      (!detailState.value || n.status === detailState.value) &&
      n.name.toLowerCase().includes(detailSearch.value.trim().toLowerCase())
  )
)
const date = (t) =>
  t ? new Date(t).toLocaleString('zh-CN', { hour12: false, timeZone: timezone.value || undefined }) : '—'
const elapsed = (n) => (n.start && n.end ? ((n.end - n.start) / 1000).toFixed(1) + ' s' : '—')
watch(part, () => {
  filter.value = ''
  query.value = ''
  page.value = 1
})
watch([query, filter, size], () => (page.value = 1))
watch(filtered, (r) => (page.value = Math.min(page.value, Math.max(1, Math.ceil(r.length / size.value)))))
function open(name, item) {
  modal.value = name
  active.value = item
  error.value = ''
  detailSearch.value = ''
  detailState.value = ''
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
function save() {
  if (modal.value === 'detail') {
    modal.value = ''
    return
  }
  return change(rows.value.filter((r) => r.id !== active.value.id))
}
const toggle = (item) => change(rows.value.map((r) => (r.id === item.id ? { ...r, enabled: !r.enabled } : r)))
</script>
<template>
  <header class="dg-bar">
    <h2>数据运维</h2>
    <span class="dg-chip" :class="scheduler ? 'good' : 'warn'"
      >{{ executionLabel }} · {{ scheduler ? '定时已开启' : '定时已关闭' }}</span
    >
    <button v-if="!operator && site.stage!==site.editor && can('requestOps')" class="minor"
      @click="ui.accessIntent={kind:'ops',asset:site.stage};go('apply')">申请运维权限</button>
    <button class="minor ml-auto" @click="toDev()"><i class="fa-solid fa-diagram-project"></i>数据开发</button>
    <button v-if="instances" class="primary" :disabled="busy" @click="refresh">
      <i class="fa-solid fa-rotate"></i>刷新实例
    </button>
    <button v-else-if="schedules" :disabled="!operator" class="primary" @click="open('schedule')">
      <i class="fa-solid fa-plus"></i>配置周期任务
    </button>
  </header>
  <RunBar @open="toDev" />
  <section class="panel dg-stack flex-1 !p-0 overflow-hidden">
    <nav class="dg-tabs px-4">
      <button v-for="(label, key) in sections" :key="key" :class="{ on: part === key }" @click="part = key">
        {{ label }} <small>{{ key === 'instances' ? records.length : project.ops[key].length }}</small>
      </button>
    </nav>
    <Baselines v-if="part === 'baselines'" embedded />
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
          ><input type="search" v-model="query" aria-label="搜索运维记录" placeholder="搜索名称或调度对象"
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
              <th>{{ schedules ? '周期与时间' : '开始时间 · ' + timezone }}</th>
              <th v-if="instances">成功 / 总数</th>
              <th v-if="schedules">重试 / 超时</th>
              <th>状态</th>
              <th class="text-right">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in visible" :key="r.id">
              <td>
                <b>{{ r.name }}</b>
                <div class="dg-desc" v-if="instances">
                  {{ r.trigger === 'schedule' ? '定时' : '手动' }} ·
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
              <td v-if="schedules">
                <span>{{ cycles[r.cycle] || r.cycle }}</span
                ><br /><code class="hint">{{ r.time }}</code>
              </td>
              <td v-else>{{ date(r.started) }}</td>
              <td v-if="instances">{{ r.counts?.success }} / {{ r.counts?.total }}</td>
              <td v-if="schedules">{{ r.retries }} 次 / {{ r.timeout }} 分钟</td>
              <td>
                <span class="dg-chip" :class="tone(status(r))">{{ status(r) }}</span>
              </td>
              <td>
                <div class="dg-actions">
                  <template v-if="instances">
                    <button class="dg-link" @click="open('detail', r)">详情</button>
                    <button
                      v-if="r.status === '运行中'"
                      :disabled="!operator"
                      class="dg-link !text-rose-600"
                      @click="stop(r.id)"
                    >
                      停止
                    </button>
                    <button class="dg-link" :disabled="!findDoc(r.target)" @click="toDev(r.target)">
                      查看任务
                    </button>
                  </template>
                  <template v-else>
                    <button class="dg-link" :disabled="!operator" @click="open('schedule', r)">设置</button>
                    <button
                      class="dg-link"
                      v-if="schedules"
                      :disabled="!operator || needsReview(r) || !findDoc(r.target) || run?.status === 'running'"
                      @click="start(findDoc(r.target), undefined, r.id)"
                    >
                      {{ mode === 'dlc' ? '运行 DLC' : '立即校验' }}
                    </button>
                    <button class="dg-link" :disabled="!operator || busy || needsReview(r)" @click="toggle(r)">
                      {{ r.enabled ? '暂停' : '启用' }}
                    </button>
                    <button
                      class="dg-link !text-rose-600"
                      :disabled="!operator || busy"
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
  <Modal
    v-else-if="modal"
    :title="modal === 'delete' ? '删除配置' : '运行详情'"
    :wide="modal === 'detail'"
    :dismiss="modal === 'detail'"
    :danger="modal === 'delete'"
    :busy="busy"
    :error="error"
    :ok="modal === 'delete' ? '删除' : '关闭'"
    @close="modal = ''"
    @submit="save"
  >
    <p v-if="modal === 'delete'">确认删除「{{ active.name }}」的配置？已保存的运行实例将保留。</p>
    <template v-else-if="modal === 'detail'">
      <div class="dg-bar">
        <b>{{ active.name }}</b
        ><span class="dg-chip" :class="tone(active.status)">{{ active.status }}</span
        ><span class="hint"
          >{{ date(active.started) }} · {{ elapsed({ start: active.started, end: active.finished }) }}</span
        >
      </div>
      <div class="dg-bar">
        <span v-if="active.planned" class="hint"
          >逻辑时间 {{ active.planned }} · {{ active.draft ? '草稿' : '版本 ' + active.revision }}</span
        >
        <input type="search" v-model="detailSearch" placeholder="搜索节点" />
        <select v-choice v-model="detailState">
          <option value="">全部状态</option>
          <option v-for="s in ['等待', '运行中', '成功', '失败', '跳过', '已停止', '待核对']" :key="s">
            {{ s }}
          </option></select
        ><span>共 {{ details.length }} 条</span>
      </div>
      <div class="dg-table-wrap max-h-[45vh]">
        <table class="semi-table dg-table">
          <thead>
            <tr>
              <th>任务</th>
              <th>状态</th>
              <th>开始时间 · {{ timezone }}</th>
              <th>耗时</th>
              <th>说明</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(n, i) in details" :key="i">
              <td>{{ n.name }}</td>
              <td>
                <span class="dg-chip" :class="tone(n.status)">{{ n.status }}</span>
              </td>
              <td>{{ date(n.start) }}</td>
              <td>{{ elapsed(n) }}</td>
              <td class="wrap">
                {{ n.error || '—' }}<small v-if="n.attempt > 1"> · 第 {{ n.attempt }} 次尝试</small
                ><code v-if="n.taskId" class="block">{{ n.taskId }}</code>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <TaskLog v-if="active.log?.length" class="mt-3 max-h-60" embedded :name="active.name" :lines="active.log" />
    </template>
  </Modal>
</template>
