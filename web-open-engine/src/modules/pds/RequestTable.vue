<!--
[INPUT]: 本人通知状态、当前环境的会话申请列表、当前环境发起的 PDG 本人上线单、处理人、可执行操作与审批轨迹。列表范围由页面指定。
[OUTPUT]: 本人申请合并上线单，统一筛选和分页。上线时间使用来源时区。上线操作使用 ReleaseDetail。其他申请保留审批、确认和下载。
[POS]: PDA、PDS 与 PDQ 共用申请单。只渲染接口允许的操作，审批视图不读取导出内容。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, shallowRef, watch } from 'vue'
import { loadRequests, actOnRequest, downloadExport } from '../../api/pds.js'
import { listMyReleases, releaseDetails } from '../../api/pdg.js'
import ReleaseDetail from './ReleaseDetail.vue'
import { download } from '../../store/ledger.js'
import { syncInbox, markRead } from '../../store/inbox.js'
import { ui, go } from '../../store/workspace.js'
import { identity, roleLabels, mayApply, mayListMyReleases } from '../../store/identity.js'
import { actions, assetName, dateTime, exportFile, filterRequests, kinds, personalRequests, requestScope, requestStates } from './requests.js'
import FormDialog from '../../components/base/FormDialog.vue'
import VanishingInput from '../../components/base/VanishingInput.vue'

const props = defineProps({ box: { type:String, default:'mine' }, kind:String })
const rows = ref([]), term = ref(''), state = ref(''), kind = ref('')
const page = ref(1), size = ref(10), error = ref(''), notice = ref('')
const selected = ref(null), action = ref(''), comment = ref(''), dialogError = ref('')
const busy = ref(false), saving = ref(false)
const mine = computed(() => props.box === 'mine' && !props.kind && mayListMyReleases())
const tickets = shallowRef([]), detail = shallowRef(), detailError = ref('')
const states = computed(() => requestStates(mine.value, kind.value))
const records = computed(() => mine.value ? personalRequests(rows.value, tickets.value, identity.user.id, identity.environment) : rows.value)
const filtered = computed(() => filterRequests(records.value,term.value,state.value,props.kind || kind.value))
const visible = computed(() => filtered.value.slice((page.value-1)*size.value, page.value*size.value))
const choices = computed(() => Object.entries(kinds).filter(([id]) =>
  id === 'release' ? mine.value : props.box === 'ops' ? id === 'ops' : props.box !== 'review' || id !== 'ops'))
const required = computed(() => ['reject','revoke'].includes(action.value))
let request = 0
function clampPage() {
  page.value = Math.min(page.value, Math.ceil(filtered.value.length / size.value) || 1)
}
async function refresh() {
  const current = ++request
  busy.value = true
  error.value = detailError.value = ''
  try {
    const [access, releases] = await Promise.allSettled([loadRequests(props.box), mine.value ? listMyReleases() : []])
    if (current !== request) return
    rows.value = access.status === 'fulfilled' ? access.value : []
    tickets.value = releases.status === 'fulfilled' ? releases.value : []
    if (access.status === 'rejected') error.value = '读取申请失败，' + access.reason.message
    else if (props.box === 'mine') syncInbox(access.value)
    if (releases.status === 'rejected') error.value += ' 上线申请读取失败，' + releases.reason.message
    clampPage()
    if (ui.requestFocus && !props.kind) {
      const item = rows.value.find(r=>r.id === ui.requestFocus)
      ui.requestFocus = ''
      if (item) open(item)
      else notice.value = '该申请已不在当前列表中。'
    }
  } finally {
    if (current === request) busy.value = false
  }
}
function retry(row) {
  ui.accessIntent = { kind:row.kind, asset:row.asset }
  go('apply')
}
function reset() {
  term.value = state.value = kind.value = ''
}
watch(() => props.box, () => {
  reset()
  rows.value = []
  tickets.value = []
  detail.value = null
  selected.value = null
  notice.value = ''
  refresh()
}, { immediate:true })
watch([term,state,kind,size], () => { page.value = 1 })
watch(states, (choices) => {
  if (state.value && !Object.hasOwn(choices, state.value)) state.value = ''
})
function changed(ticket) {
  tickets.value = tickets.value.map(t => t.id === ticket.id ? ticket : t)
  clampPage()
}
async function openRelease(row) {
  if (busy.value || !mine.value) return
  const current = ++request
  busy.value = true
  detailError.value = notice.value = ''
  try {
    const result = await releaseDetails(row.source, row.id)
    if (current !== request) return
    detail.value = result
    changed(result.ticket)
  } catch(e) {
    if (current === request) detailError.value = e.message
  } finally {
    if (current === request) busy.value = false
  }
}
function open(row, act = '') {
  if (row.kind === 'release') return openRelease(row)
  if (props.box === 'mine' && !['pending','withdrawn'].includes(row.state)) markRead([row])
  selected.value = row
  action.value = act
  comment.value = dialogError.value = notice.value = ''
}
async function submit() {
  if (saving.value) return
  if (!action.value) { selected.value = null; return }
  const row = selected.value, act = action.value
  saving.value = true
  dialogError.value = ''
  try {
    if (act === 'download') {
      const table = await downloadExport(row.id)
      download(...exportFile(row, table))
    } else {
      await actOnRequest(row.id, act, comment.value.trim())
    }
    notice.value = assetName(row) + ' · ' + (act === 'download' ? '下载已开始' : '已' + actions[act])
    selected.value = null
    await refresh()
  } catch(e) {
    dialogError.value = e.message
    await refresh()
  } finally { saving.value = false }
}
defineExpose({ refresh })
</script>
<template>
  <section class="panel flex flex-col min-w-0" @click.stop :aria-busy="busy">
    <div class="flex flex-wrap items-center gap-3 mb-3">
      <h2 class="mr-auto font-semibold">{{ box === 'grants' ? '授权记录' : '申请记录' }} <small class="text-slate-500">{{ filtered.length }}</small></h2>
      <VanishingInput live label="搜索申请" :placeholders="['搜索名称、申请人、单号或用途']" v-model="term" class="w-[23rem] max-w-full" />
      <select v-if="!props.kind && choices.length > 1" v-choice v-model="kind" class="control" aria-label="申请类型">
        <option value="">全部类型</option><option v-for="[id,title] of choices" :key="id" :value="id">{{ title }}</option>
      </select>
      <select v-choice v-model="state" class="control" aria-label="申请状态">
        <option value="">全部状态</option>
        <option v-for="(title,id) in states" :key="id" :value="id">{{ title }}</option>
      </select>
      <button class="minor" :disabled="busy" @click="refresh"><i aria-hidden="true" class="fa-solid fa-arrows-rotate"></i>刷新</button>
    </div>
    <p v-if="error" role="alert" class="text-rose-600">{{ error }}</p>
    <p v-if="detailError" role="alert" class="text-rose-600">{{ detailError }}</p>
    <p v-else-if="notice" role="status" class="text-emerald-700">{{ notice }}</p>
    <div class="overflow-x-auto">
      <table class="semi-table">
        <thead><tr><th>申请对象</th><th>类型</th><th v-if="box!=='mine'">申请人</th><th>用途</th><th>提交时间</th><th>状态</th><th>当前处理人 / 到期时间</th><th>操作</th></tr></thead>
        <tbody>
          <tr v-for="r in visible" :key="r.kind + ':' + r.id">
            <td>
              <button class="op font-semibold" :disabled="busy" @click="open(r)">{{ assetName(r) }}</button>
              <small v-if="r.kind==='release'" class="block whitespace-nowrap font-mono select-all" v-tip="r.id">{{ r.id.slice(0,10) }} · {{ r.changed }} 项</small>
            </td>
            <td>{{ kinds[r.kind] }}</td>
            <td v-if="box!=='mine'">{{ r.name }} <small>{{ r.owner }}</small></td>
            <td><div class="max-w-[18rem] truncate" v-tip="r.reason">{{ r.reason }}</div></td>
            <td :title="r.timezone">{{ dateTime(r.created, r.timezone) }}</td><td><StatusTag :text="states[r.state]" /></td>
            <td>
              <span v-if="r.kind==='release' && ['pending','ready'].includes(r.state)">{{ r.handlers.join('、') || '暂无可处理人' }}</span>
              <span v-else-if="r.state==='pending'">{{ r.handlers.join('、') || '请联系超级管理员分配审批人' }}</span>
              <span v-else-if="r.until && ['approved','expired'].includes(r.state)">{{ dateTime(r.until) }}</span>
              <span v-else>—</span>
            </td>
            <td class="whitespace-nowrap">
              <button class="op" :disabled="busy" @click="open(r)">详情</button>
              <button v-if="box==='mine' && !props.kind && mayApply() && ['withdrawn','rejected','revoked','expired'].includes(r.state) && !['export','release'].includes(r.kind)"
                class="op ml-3" @click="retry(r)">重新申请</button>
              <button v-for="act in r.actions" :key="act" class="op ml-3" :disabled="busy || saving"
                :class="{'text-rose-600':act==='revoke' || act==='reject'}" @click="open(r,act)">{{ actions[act] }}</button>
            </td>
          </tr>
        </tbody>
      </table>
      <p v-if="busy" class="text-center p-4 text-slate-500" role="status">正在读取申请…</p>
      <EmptyState v-else-if="!error && !filtered.length" :text="term || state || kind ? '没有匹配的申请' : '暂无记录'">
        <button v-if="term || state || kind" class="minor" @click="reset">清空筛选</button>
      </EmptyState>
    </div>
    <Pager v-model:page="page" v-model:size="size" :total="filtered.length" />
    <ReleaseDetail v-if="detail" :detail="detail" :stage="detail.ticket.source" @changed="changed" @close="detail=null" />
    <FormDialog v-if="selected" :title="(actions[action] || '申请详情') + ' · ' + kinds[selected.kind]"
      :ok="action ? '确认' + actions[action] : '关闭'" :dismiss="!action" :danger="required"
      :busy="saving" :disabled="required && !comment.trim()" :error="dialogError" @close="selected=null" @submit="submit">
      <dl class="request-info">
        <dt>申请单号</dt><dd class="select-all font-mono">{{ selected.id }}</dd>
        <dt>申请人</dt><dd>{{ selected.name }}（{{ selected.owner }}） · {{ roleLabels[selected.role] }}</dd>
        <dt>申请对象</dt><dd>{{ assetName(selected) }} <code v-if="['model','tag'].includes(selected.kind)">{{ selected.asset }}</code></dd>
        <dt>申请范围</dt><dd>{{ requestScope(selected) }}</dd>
        <dt>使用用途</dt><dd>{{ selected.reason }}</dd>
        <dt>有效期</dt><dd>{{ selected.until ? '截至 ' + dateTime(selected.until) : '通过后 ' + selected.days + ' 天' }}</dd>
        <dt>当前状态</dt><dd>{{ states[selected.state] }}</dd>
      </dl>
      <h3 class="font-semibold">审批记录</h3>
      <ol class="space-y-3 pl-3 border-l border-slate-200">
        <li v-for="(step,i) in selected.trail" :key="i">
          <b>{{ step.name }} · {{ actions[step.action] }}</b> <small>{{ dateTime(step.time) }}</small>
          <p v-if="step.comment" class="break-words">{{ step.comment }}</p>
        </li>
        <li v-if="selected.state==='pending'" class="text-brand-600">待处理 · {{ selected.handlers.join('、') || '请联系超级管理员分配审批人' }}</li>
      </ol>
      <label v-if="action && action!=='download'">处理意见{{ required ? '（必填）' : '（选填）' }}
        <textarea v-model="comment" maxlength="500" rows="3" :required="required" aria-label="处理意见" :disabled="saving" />
      </label>
    </FormDialog>
  </section>
</template>
<style scoped>
.request-info { display: grid; grid-template-columns: 6em minmax(0,1fr); gap: .65rem; }
.request-info dt, small { color: #64748b; }
.request-info dd { overflow-wrap: anywhere; white-space: pre-wrap; }
</style>
