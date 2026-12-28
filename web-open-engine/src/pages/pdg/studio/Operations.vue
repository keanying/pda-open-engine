<!--
[INPUT]: 项目运维记录、开发文档、模拟运行器与调度表单。
[OUTPUT]: 编辑周期任务与就绪基线，查看模拟运行的节点明细。
[POS]: 只修改运维版本，不替换用户未提交的开发草稿。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, shallowRef, watch } from 'vue'
import { project, doc, uid, findDoc, notify, describe } from './session'
import { loadProject } from './client'
import { run, start, updateOps } from './run'
import { toDev } from './tabs'
import { cycles } from './schedule'
import RunBar from './RunBar.vue'
import ScheduleDialog from './ScheduleDialog.vue'
import Modal from './Modal.vue'
const sections = { schedules: '周期任务', instances: '运行实例', baselines: '基线监控' }
const part = ref('schedules'),
  query = ref(''),
  filter = ref(''),
  page = ref(1),
  size = ref(10)
const busy = ref(false),
  modal = ref(''),
  error = ref(''),
  active = shallowRef(),
  draft = ref({})
const detailSearch = ref(''),
  detailState = ref('')
const rows = computed(() => project.value.ops[part.value])
const schedules = computed(() => part.value === 'schedules')
const instances = computed(() => part.value === 'instances')
const status = (r) => (instances.value ? r.status : r.enabled ? '已启用' : '已暂停')
const tone = (s) =>
  ({ 成功: 'good', 失败: 'bad', 已启用: 'good', 跳过: 'warn', 已停止: 'gray', 已暂停: 'gray' })[s] || 'gray'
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
const date = (t) => (t ? new Date(t).toLocaleString('zh-CN', { hour12: false }) : '—')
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
  if (name === 'baseline') draft.value = { name: '', time: '08:00', enabled: true, ...item }
}
async function refresh() {
  const id = project.value.id
  busy.value = true
  try {
    const p = await loadProject(id)
    if (project.value?.id !== id) return
    if (p.opsRevision >= project.value.opsRevision)
      project.value = { ...project.value, ops: p.ops, opsRevision: p.opsRevision }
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
  if (modal.value === 'delete') return change(rows.value.filter((r) => r.id !== active.value.id))
  const item = { ...draft.value, id: draft.value.id || uid(), name: draft.value.name.trim() }
  if (!item.name) {
    error.value = '请填写基线名称'
    return
  }
  if (rows.value.some((r) => r.id !== item.id && r.name === item.name)) {
    error.value = '基线名称重复'
    return
  }
  change(active.value ? rows.value.map((r) => (r.id === item.id ? item : r)) : [item, ...rows.value])
}
const toggle = (item) => change(rows.value.map((r) => (r.id === item.id ? { ...r, enabled: !r.enabled } : r)))
</script>
<template>
  <header class="dg-bar">
    <a class="dg-link truncate max-w-[25vw]" href="#/projects"
      ><i class="fa-solid fa-angle-left"></i> {{ project.name }}</a
    >
    <span class="text-slate-300">/</span>
    <h2>数据运维</h2>
    <span class="dg-chip warn" v-tip="'仅保存配置和模拟运行记录，未接入执行引擎'">调度未接入</span>
    <button class="minor ml-auto" @click="toDev()"><i class="fa-solid fa-diagram-project"></i>项目开发</button>
    <button v-if="instances" class="primary" :disabled="busy" @click="refresh">
      <i class="fa-solid fa-rotate"></i>刷新实例
    </button>
    <button v-else class="primary" @click="open(schedules ? 'schedule' : 'baseline')">
      <i class="fa-solid fa-plus"></i>{{ schedules ? '配置周期任务' : '新建基线' }}
    </button>
  </header>
  <RunBar @open="toDev" />
  <section class="panel dg-stack flex-1 !p-0 overflow-hidden">
    <nav class="dg-tabs px-4">
      <button v-for="(label, key) in sections" :key="key" :class="{ on: part === key }" @click="part = key">
        {{ label }} <small>{{ project.ops[key].length }}</small>
      </button>
    </nav>
    <div class="dg-bar px-4 py-3">
      <span class="hint">{{
        instances
          ? '最近 60 次手动模拟运行，点击详情查看节点耗时和失败原因。'
          : schedules
            ? '配置仅保存到项目，启用后仍需手动模拟运行。'
            : '记录每日预期就绪时间，当前不发送告警。'
      }}</span>
      <label class="dg-search ml-auto"
        ><i class="fa-solid fa-magnifying-glass"></i
        ><input type="search" v-model="query" aria-label="搜索运维记录" placeholder="搜索名称或调度对象"
      /></label>
      <select class="dg-input" v-model="filter" aria-label="运维状态">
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
            <th>{{ schedules ? '周期与时间' : instances ? '开始时间' : '保障时间' }}</th>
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
              <div v-if="r.sla" class="dg-desc">{{ r.sla }}</div>
            </td>
            <td v-if="schedules">
              <button class="dg-link" v-if="findDoc(r.target)" @click="toDev(r.target)">
                {{ findDoc(r.target).name }}</button
              ><span v-else class="text-rose-600">已移除</span>
            </td>
            <td v-if="schedules">
              <span>{{ cycles[r.cycle] || r.cycle }}</span
              ><br /><code class="hint">{{ r.time }}</code>
            </td>
            <td v-else>{{ instances ? date(r.started) : r.time }}</td>
            <td v-if="instances">{{ r.counts?.success }} / {{ r.counts?.total }}</td>
            <td v-if="schedules">{{ r.retries }} 次 / {{ r.timeout }} 分钟</td>
            <td>
              <span class="dg-chip" :class="tone(status(r))">{{ status(r) }}</span>
            </td>
            <td>
              <div class="dg-actions">
                <template v-if="instances">
                  <button class="dg-link" @click="open('detail', r)">详情</button>
                  <button class="dg-link" :disabled="!findDoc(r.target)" @click="toDev(r.target)">查看任务</button>
                </template>
                <template v-else>
                  <button class="dg-link" @click="open(schedules ? 'schedule' : 'baseline', r)">设置</button>
                  <button
                    class="dg-link"
                    v-if="schedules"
                    :disabled="!findDoc(r.target) || run?.status === 'running'"
                    @click="start(findDoc(r.target))"
                  >
                    模拟运行
                  </button>
                  <button class="dg-link" :disabled="busy" @click="toggle(r)">
                    {{ r.enabled ? '暂停' : '启用' }}
                  </button>
                  <button class="dg-link !text-rose-600" :disabled="busy" @click="open('delete', r)">删除</button>
                </template>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
      <EmptyState v-if="!filtered.length" :text="rows.length ? '未找到匹配记录' : '暂无' + sections[part]" />
    </div>
    <div class="px-4 pb-3"><Pager v-model:page="page" v-model:size="size" :total="filtered.length" /></div>
  </section>
  <ScheduleDialog v-if="modal === 'schedule'" :item="active" @close="modal = ''" />
  <Modal
    v-else-if="modal"
    :title="modal === 'delete' ? '删除配置' : modal === 'detail' ? '模拟运行详情' : active ? '编辑基线' : '新建基线'"
    :wide="modal === 'detail'"
    :dismiss="modal === 'detail'"
    :danger="modal === 'delete'"
    :busy="busy"
    :error="error"
    :ok="modal === 'delete' ? '删除' : modal === 'detail' ? '关闭' : '保存'"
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
        <input type="search" v-model="detailSearch" placeholder="搜索节点" />
        <select v-model="detailState">
          <option value="">全部状态</option>
          <option v-for="s in ['成功', '失败', '跳过', '已停止']" :key="s">{{ s }}</option></select
        ><span>共 {{ details.length }} 条</span>
      </div>
      <div class="dg-table-wrap max-h-[45vh]">
        <table class="semi-table dg-table">
          <thead>
            <tr>
              <th>任务</th>
              <th>状态</th>
              <th>开始时间</th>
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
              <td class="wrap">{{ n.error || '—' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>
    <template v-else>
      <label
        >基线名称<input v-model.trim="draft.name" autofocus maxlength="100" required placeholder="如 门店日报"
      /></label>
      <label>每日保障时间<input type="time" v-model="draft.time" required /></label>
      <label class="inline"><input type="checkbox" v-model="draft.enabled" />启用基线</label>
    </template>
  </Modal>
</template>
