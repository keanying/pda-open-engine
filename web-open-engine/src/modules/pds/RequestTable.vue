<!--
[INPUT]: 本人通知状态、会话申请列表、处理人、可执行操作与审批轨迹。列表范围由页面指定。
[OUTPUT]: 筛选分页、审批详情、确认操作和本人授权下载。写入后重新读取服务端状态。
[POS]: PDA、PDS 与 PDQ 共用申请单。只渲染接口允许的操作，审批视图不读取导出内容。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, watch } from 'vue'
import { loadRequests, actOnRequest, downloadExport } from '../../api/pds.js'
import { download } from '../../store/ledger.js'
import { syncInbox, markRead } from '../../store/inbox.js'
import { ui, go } from '../../store/workspace.js'
import { roleLabels, mayApply } from '../../store/identity.js'
import { actions, assetName, dateTime, exportFile, filterRequests, kinds, requestScope, states } from './requests.js'
import FormDialog from '../../components/base/FormDialog.vue'
import VanishingInput from '../../components/base/VanishingInput.vue'

const props = defineProps({ box: { type:String, default:'mine' }, kind:String })
const rows = ref([]), term = ref(''), state = ref(''), kind = ref('')
const page = ref(1), size = ref(10), error = ref(''), notice = ref('')
const selected = ref(null), action = ref(''), comment = ref(''), dialogError = ref('')
const busy = ref(false), saving = ref(false)
const filtered = computed(() => filterRequests(rows.value,term.value,state.value,props.kind || kind.value))
const visible = computed(() => filtered.value.slice((page.value-1)*size.value, page.value*size.value))
const choices = computed(() => Object.entries(kinds).filter(([id]) =>
  props.box === 'ops' ? id === 'ops' : props.box !== 'review' || id !== 'ops'))
const required = computed(() => ['reject','revoke'].includes(action.value))
let request = 0
async function refresh() {
  const current = ++request
  busy.value = true
  error.value = ''
  try {
    const result = await loadRequests(props.box)
    if (current !== request) return
    if (props.box === 'mine') syncInbox(result)
    rows.value = result
    page.value = Math.min(page.value, Math.ceil(filtered.value.length / size.value) || 1)
    if (ui.requestFocus && !props.kind) {
      const item = result.find(r=>r.id === ui.requestFocus)
      ui.requestFocus = ''
      if (item) open(item)
      else notice.value = '该申请已不在当前列表中。'
    }
  } catch(e) {
    if (current !== request) return
    error.value = e.message
    rows.value = []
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
  selected.value = null
  notice.value = ''
  refresh()
}, { immediate:true })
watch([term,state,kind,size], () => { page.value = 1 })
function open(row, act = '') {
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
      <button class="minor" :disabled="busy" @click="refresh"><i class="fa-solid fa-arrows-rotate"></i>刷新</button>
    </div>
    <p v-if="error" role="alert" class="text-rose-600">{{ error }}</p>
    <p v-else-if="notice" role="status" class="text-emerald-700">{{ notice }}</p>
    <div class="overflow-x-auto">
      <table class="semi-table">
        <thead><tr><th>申请对象</th><th>类型</th><th v-if="box!=='mine'">申请人</th><th>用途</th><th>提交时间</th><th>状态</th><th>当前处理人 / 到期时间</th><th>操作</th></tr></thead>
        <tbody>
          <tr v-for="r in visible" :key="r.id">
            <td><button class="op font-semibold" @click="open(r)">{{ assetName(r) }}</button></td>
            <td>{{ kinds[r.kind] }}</td>
            <td v-if="box!=='mine'">{{ r.name }} <small>{{ r.owner }}</small></td>
            <td><div class="max-w-[18rem] truncate" v-tip="r.reason">{{ r.reason }}</div></td>
            <td>{{ dateTime(r.created) }}</td><td><StatusTag :text="states[r.state]" /></td>
            <td>
              <span v-if="r.state==='pending'">{{ r.handlers.join('、') || '请联系超级管理员分配审批人' }}</span>
              <span v-else-if="r.until && ['approved','expired'].includes(r.state)">{{ dateTime(r.until) }}</span>
              <span v-else>—</span>
            </td>
            <td class="whitespace-nowrap">
              <button class="op" @click="open(r)">详情</button>
              <button v-if="box==='mine' && !props.kind && mayApply() && ['withdrawn','rejected','revoked','expired'].includes(r.state) && r.kind!=='export'"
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
