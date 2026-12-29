<!--
[INPUT]: 公共 FormDialog 提供弹窗。已冻结的上线快照、操作环境、账号与审批历史。
[OUTPUT]: 核对差异与操作记录。根据角色和环境提供审批、驳回、发布与撤回。
[POS]: 只向上线单接口写操作意见，不改变开发环境或修改任务。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, shallowRef } from 'vue'
import { identity } from '../../store/identity.js'
import { stageName } from '../../store/pdgEnvironment.js'
import { transitionRelease } from '../../api/pdg.js'
import { labels, actions, available, timeOf } from './tickets.js'
import ReleaseDiff from '../../components/release/ReleaseDiff.vue'
import Modal from '../../components/base/FormDialog.vue'
const props = defineProps({ detail: { type: Object, required: true }, stage: { type: String, required: true } })
const emit = defineEmits(['close', 'changed'])
const ticket = shallowRef(props.detail.ticket)
const manifest = props.detail.manifest
const allowed = computed(() => available(ticket.value, identity.user, props.stage))
const action = ref(''),
  comment = ref(''),
  error = ref(''),
  busy = ref(false)
const target = stageName[ticket.value.target]
function reset() {
  action.value = ''
  comment.value = ''
  error.value = ''
}
async function confirm() {
  if (busy.value) return
  if (!action.value) {
    emit('close')
    return
  }
  if (action.value === 'reject' && !comment.value.trim()) return
  busy.value = true
  try {
    ticket.value = await transitionRelease(props.stage, ticket.value.id, action.value, comment.value.trim())
    emit('changed', ticket.value)
    reset()
  } catch (e) {
    error.value = e.message
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <Modal
    :title="'上线单 · ' + ticket.id.slice(0, 10)"
    large
    dismiss
    :busy="busy"
    :error="error"
    :ok="action ? '确认' + actions[action] : '关闭'"
    :disabled="action === 'reject' && !comment.trim()"
    :danger="['reject', 'withdraw'].includes(action)"
    @submit="confirm"
    @close="emit('close')"
  >
    <div class="dg-bar">
      <span class="dg-chip">{{ stageName[ticket.source] }} v{{ manifest.revision }}</span>
      <i class="fa-solid fa-arrow-right text-slate-400"></i>
      <span class="dg-chip">{{ target }} · 基线 v{{ manifest.targetRevision }}</span>
      <span class="hint">{{ manifest.changed }} 个对象变更 · 操作环境为{{ stageName[stage] }}</span>
      <span class="ml-auto"><StatusTag :text="labels[ticket.status]" /></span>
    </div>
    <ReleaseDiff :target="target" :manifest="manifest" />
    <div class="events">
      <div v-for="event in ticket.events" :key="event.time + event.action">
        <time>{{ timeOf(event.time) }}</time>
        <strong>{{ event.name }} · {{ stageName[event.stage] }} · {{ actions[event.action] }}</strong>
        <span>{{ event.comment }}</span>
      </div>
    </div>
    <p v-if="ticket.status === 'pending'" class="hint">由其他审批人在{{ target }}环境审核。</p>
    <p v-else-if="ticket.status === 'approved'" class="hint">
      由独立发布人在{{ target }}环境发布。只替换清单所列对象，保留目标调度。
    </p>
    <p v-else-if="ticket.status === 'deployed'" class="text-emerald-700">
      已写入{{ target }} v{{ manifest.targetRevision + 1 }}。没有触发手工运行。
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
    <template #footer>
      <button type="button" class="minor mr-auto" :disabled="busy" @click="emit('close')">返回列表</button>
      <button v-if="action" type="button" class="minor" :disabled="busy" @click="reset">取消操作</button>
      <template v-else>
        <button v-if="allowed.withdraw" type="button" class="minor" @click="action = 'withdraw'">撤回</button>
        <button v-if="allowed.review" type="button" class="minor" @click="action = 'reject'">驳回</button>
        <button v-if="allowed.review" type="button" class="minor" @click="action = 'approve'">审批通过</button>
        <button v-if="allowed.publish" type="button" class="minor" @click="action = 'deploy'">
          发布到{{ target }}
        </button>
      </template>
    </template>
  </Modal>
</template>
<style scoped>
.events > div {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.5rem 1rem;
  padding: 6px 0;
  font-size: 12px;
  border-bottom: 1px solid var(--dg-line);
}
time {
  color: #6b7c93;
}
.events span {
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  min-width: 0;
}
</style>
