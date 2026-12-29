<!--
[INPUT]: 环境与账号、当前工作区版本、打包清单和服务端上线单。
[OUTPUT]: 选择资源，展示逐项差异和完整审批轨迹。在正确环境执行审批、撤回或发布。
[POS]: 复用 PDG 的居中弹窗。发布后重新读取目标环境，开发草稿不进入上线包。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, shallowRef, onMounted } from 'vue'
import { identity, can } from '../../../store/identity'
import { site, stageName, nextStage, activeFile } from '../../../store/pdgEnvironment.js'
import { listReleases, releaseDetails, releasePreview, submitRelease, transitionRelease } from '../../../api/pdg'
import { state, project, doc, notify, reload } from '../workspace/session'
import { labels, actions, timeOf } from './packaging'
import Modal from '../shared/Modal.vue'
import ReleasePicker from './ReleasePicker.vue'
import ReleaseDiff from './ReleaseDiff.vue'

const props = defineProps({ create: Boolean })
const emit = defineEmits(['close'])
const canSubmit = computed(() => can('developer') && !!nextStage.value)
const step = ref('list'),
  busy = ref(false),
  error = ref('')
const list = shallowRef([]),
  ticket = shallowRef(),
  manifest = shallowRef()
const picking = ref(),
  form = ref(),
  filter = ref(''),
  keyword = ref('')
const action = ref(''),
  comment = ref('')
const rows = computed(() =>
  list.value.filter(
    (t) =>
      (!filter.value || t.status === filter.value) &&
      [t.name, t.id, t.reason].join(' ').toLowerCase().includes(keyword.value.trim().toLowerCase())
  )
)
const source = computed(() => (step.value === 'detail' ? ticket.value.source : site.stage))
const target = computed(() => (step.value === 'detail' ? ticket.value.target : nextStage.value))
const own = computed(() => ticket.value?.applicant === identity.user.id)
const review = computed(
  () => ticket.value?.target === site.stage && ticket.value.status === 'pending' && !own.value && can('reviewer')
)
const publish = computed(
  () =>
    ticket.value?.target === site.stage &&
    ticket.value.status === 'approved' &&
    !own.value &&
    can('publisher') &&
    ticket.value.events.at(-1)?.user !== identity.user.id
)
const withdraw = computed(
  () => ticket.value?.source === site.stage && own.value && ['approved', 'pending'].includes(ticket.value.status)
)
const title = computed(
  () =>
    ({
      list: '上线单',
      pick: '新建上线单',
      preview: '确认上线变更',
      detail: '上线单 · ' + (ticket.value?.id.slice(0, 10) || '')
    })[step.value]
)
const ok = computed(
  () =>
    ({
      list: '关闭',
      pick: '检查依赖与变更',
      preview: '提交审批',
      detail: action.value ? '确认' + actions[action.value] : '关闭'
    })[step.value]
)
const invalid = computed(
  () =>
    (step.value === 'preview' && (!manifest.value.changed || !form.value.reason.trim())) ||
    (step.value === 'pick' &&
      ((!form.value.flows.length && !form.value.tasks.length) || state.dirty || state.conflict)) ||
    (action.value === 'reject' && !comment.value.trim())
)

async function work(fn) {
  if (busy.value) return
  busy.value = true
  error.value = ''
  try {
    await fn()
  } catch (e) {
    error.value = e.message
  } finally {
    busy.value = false
  }
}
function reselect() {
  step.value = 'pick'
  error.value = ''
}
function resetAction() {
  comment.value = ''
  action.value = ''
  error.value = ''
}
function begin() {
  resetAction()
  const id = activeFile.id
  form.value = {
    source: site.stage,
    target: nextStage.value,
    revision: project.value.revision,
    flows: doc.value.flows.some((f) => f.id === id) ? [id] : [],
    tasks: doc.value.tasks.some((t) => t.id === id) ? [id] : [],
    exclude: [],
    reason: ''
  }
  step.value = 'pick'
}
function refresh() {
  resetAction()
  step.value = 'list'
  work(async () => {
    list.value = await listReleases()
  })
}
async function detail(id) {
  const res = await releaseDetails(id)
  ticket.value = res.ticket
  manifest.value = res.manifest
  step.value = 'detail'
  resetAction()
}
function confirm() {
  if (invalid.value || busy.value) return
  if (step.value === 'pick')
    return work(async () => {
      form.value.exclude = [...picking.value.keeping]
      manifest.value = await releasePreview(form.value)
      form.value.targetRevision = manifest.value.targetRevision
      step.value = 'preview'
    })
  if (step.value === 'preview')
    return work(async () => {
      const order = await submitRelease(form.value)
      ticket.value = order
      step.value = 'detail'
      notify('上线单已提交，请在' + stageName[order.target] + '环境审批')
    })
  if (step.value === 'detail' && action.value)
    return work(async () => {
      const command = action.value
      ticket.value = await transitionRelease(ticket.value.id, command, comment.value.trim())
      resetAction()
      if (command === 'deploy') await reload()
    })
  emit('close')
}
onMounted(() => {
  if (props.create && canSubmit.value) begin()
  else refresh()
})
</script>
<template>
  <Modal
    :title="title"
    :large="step !== 'list'"
    :wide="step === 'list'"
    :ok="ok"
    dismiss
    :busy="busy"
    :disabled="invalid"
    :danger="['reject', 'withdraw'].includes(action)"
    @submit="confirm"
    @close="emit('close')"
  >
    <p v-if="error" class="text-rose-600" role="alert">{{ error }}</p>
    <template v-if="step === 'list'">
      <div class="dg-bar flex-wrap">
        <span class="dg-chip">{{ stageName[site.stage] }}环境</span>
        <input type="search" v-model="keyword" placeholder="单号、提交人或变更说明" class="flex-1" />
        <select v-choice aria-label="上线状态" v-model="filter">
          <option value="">全部状态</option>
          <option v-for="(name, k) in labels" :key="k" :value="k">{{ name }}</option>
        </select>
        <button type="button" class="op-icon" aria-label="刷新上线单" @click="refresh">
          <i class="fa-solid fa-rotate-right"></i>
        </button>
        <button v-if="canSubmit" class="primary" type="button" @click="begin">
          <i class="fa-solid fa-plus"></i>新建上线单
        </button>
      </div>
      <section class="orders">
        <p v-if="!busy && !rows.length" class="text-center hint py-8">当前环境暂无匹配的上线单</p>
        <button type="button" v-for="t of rows" :key="t.id" @click="work(() => detail(t.id))">
          <span class="min-w-0 flex-1"
            ><b class="block truncate">{{ t.reason }}</b>
            <small>{{ t.id.slice(0, 10) }} · {{ t.name }} · {{ timeOf(t.created) }}</small>
          </span>
          <span>{{ stageName[t.source] }} → {{ stageName[t.target] }}</span>
          <span class="dg-chip" :class="{ good: t.status === 'deployed', bad: t.status === 'rejected' }">{{
            labels[t.status]
          }}</span>
          <i class="fa-solid fa-angle-right"></i>
        </button>
      </section>
    </template>
    <template v-else>
      <div class="dg-bar">
        <span class="dg-chip"
          >{{ stageName[source] }} v{{ step === 'pick' ? project.revision : manifest.revision }}</span
        >
        <i class="fa-solid fa-arrow-right text-slate-400"></i>
        <span class="dg-chip">{{ stageName[target] }}</span>
        <span v-if="step !== 'pick'" class="hint">{{ manifest.changed }} 个对象变更 · 已检查任务和工作流依赖</span>
        <strong v-if="step === 'detail'" class="ml-auto">{{ labels[ticket.status] }}</strong>
      </div>
      <template v-if="step === 'pick'">
        <p v-if="state.dirty || state.conflict" class="text-amber-700" role="alert">
          请先提交开发草稿。上线单只使用已提交版本。
        </p>
        <ReleasePicker ref="picking" v-model="form" />
      </template>
      <template v-else>
        <ReleaseDiff :manifest="manifest" :target="stageName[target]" />
        <div v-if="step === 'preview'">
          <label v-if="manifest.changed"
            >变更说明<textarea
              v-model="form.reason"
              rows="2"
              maxlength="500"
              required
              placeholder="说明本次上线的目的、影响和验证结果"
            ></textarea>
          </label>
          <p v-else class="hint">目标环境已经是该版本，无需上线。</p>
        </div>
        <template v-else>
          <div class="events">
            <div v-for="event in ticket.events" :key="event.time + event.action">
              <time>{{ timeOf(event.time) }}</time>
              <strong>{{ event.name }} · {{ stageName[event.stage] }} · {{ actions[event.action] }}</strong>
              <span>{{ event.comment }}</span>
            </div>
          </div>
          <p v-if="ticket.status === 'pending'" class="hint">下一步由审批人在{{ stageName[target] }}环境审核。</p>
          <p v-if="ticket.status === 'approved'" class="hint">
            下一步由独立发布人在{{ stageName[target] }}环境发布。只替换清单所列对象，保留目标调度。
          </p>
          <p v-if="ticket.status === 'deployed'" class="text-emerald-700">
            已写入{{ stageName[target] }} v{{ ticket.targetRevision + 1 }}。没有触发手工运行。
          </p>
          <label v-if="action"
            >{{ actions[action] }}意见
            <input
              v-model="comment"
              :required="action === 'reject'"
              maxlength="500"
              :placeholder="action === 'reject' ? '请填写驳回原因' : '可填写核对说明'"
            />
          </label>
        </template>
      </template>
    </template>
    <template #footer>
      <button
        type="button"
        v-if="step === 'preview'"
        class="minor mr-auto"
        :disabled="busy"
        @click="reselect"
      >
        重新选择
      </button>
      <button type="button" v-else-if="step !== 'list'" class="minor mr-auto" :disabled="busy" @click="refresh">
        返回列表
      </button>
      <template v-if="step === 'detail'">
        <button v-if="action" type="button" class="minor" :disabled="busy" @click="resetAction">取消操作</button>
        <template v-else>
          <button type="button" v-if="withdraw" class="minor" @click="action = 'withdraw'">撤回</button>
          <button type="button" v-if="review" class="minor" @click="action = 'reject'">驳回</button>
          <button type="button" v-if="review" class="minor" @click="action = 'approve'">审批通过</button>
          <button type="button" v-if="publish" class="minor" @click="action = 'deploy'">
            发布到{{ stageName[target] }}
          </button>
        </template>
      </template>
    </template>
  </Modal>
</template>
<style scoped>
.orders {
  overflow: auto;
  min-height: 9rem;
  max-height: 53dvh;
}
.orders button,
.events > div {
  display: flex;
  gap: 1rem;
  align-items: center;
  text-align: left;
  padding: 12px;
  border-bottom: 1px solid var(--dg-line);
  width: 100%;
}
.orders button:hover {
  background: #f7f8ff;
}
small,
time {
  color: #6b7c93;
}
.events > div {
  flex-wrap: wrap;
  padding: 6px 0;
  font-size: 12px;
}
.events span {
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
</style>
