<!--
[INPUT]: 公共 FormDialog、冻结快照、旧单补验结果和操作人资格。
[OUTPUT]: 审批后单击发布，不再采集发布意见。只写单据目标环境。撤回保留源环境。说明上线锁生效范围、驳回自动解锁和阻断原因。操作冲突时重新读取审批链路。
[POS]: 只向上线单接口写操作意见，不改变开发环境或修改任务。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, nextTick, ref, shallowRef } from 'vue'
import { identity } from '../../store/identity.js'
import { stageName } from '../../store/pdgEnvironment.js'
import { releaseDetails, transitionRelease } from '../../api/pdg.js'
import { labels, actions, releaseDecision } from './tickets.js'
import { settingsSummary } from '../../components/release/difference.js'
import ReleaseDiff from '../../components/release/ReleaseDiff.vue'
import RunVerification from '../../components/release/RunVerification.vue'
import ApprovalChain from './ApprovalChain.vue'
import Modal from '../../components/base/FormDialog.vue'
const props = defineProps({ detail: { type: Object, required: true }, stage: { type: String, required: true } })
const emit = defineEmits(['close', 'changed'])
const detail = shallowRef(props.detail)
const ticket = computed(() => detail.value.ticket)
const decision = computed(() => releaseDecision(ticket.value, detail.value, identity.user, props.stage))
const action = ref(''),
  comment = ref(''),
  error = ref(''),
  busy = ref(false)
const target = stageName[ticket.value.target]
const overview = ref()
const opinion = ref()
const disabled = computed(() => {
  if (action.value === 'reject') return !comment.value.trim()
  if (action.value === 'withdraw') return !decision.value.withdraw
  return !!(decision.value.primary && decision.value.reason)
})
function reset() {
  action.value = ''
  comment.value = ''
  error.value = ''
}
async function begin(next) {
  error.value = ''
  action.value = next
  await nextTick()
  opinion.value?.focus()
}
async function confirm() {
  if (busy.value || disabled.value) return
  const operation = action.value || decision.value.primary
  if (!operation) return emit('close')
  if (!action.value && operation !== 'deploy') return begin(operation)
  busy.value = true
  error.value = ''
  try {
    const deploy = operation === 'deploy'
    const updated = await transitionRelease(deploy ? ticket.value.target : props.stage, ticket.value.id,
      operation, deploy ? '' : comment.value.trim())
    detail.value = { ticket: updated, manifest: detail.value.manifest }
  } catch (e) {
    error.value = e.message
    if (e.status !== 409) return
    // 另一位审批人可能已经处理。只刷新详情，不重放上一次操作。
    try {
      detail.value = await releaseDetails(props.stage, ticket.value.id)
    } catch {
      error.value += ' 请关闭后重新打开上线单。'
      return
    }
  } finally {
    busy.value = false
  }
  emit('changed', ticket.value)
  action.value = ''
  comment.value = ''
  await nextTick()
  overview.value?.scrollIntoView({ block: 'nearest' })
}
</script>
<template>
  <Modal
    :title="'上线单 · ' + ticket.id.slice(0, 10)"
    large
    dismiss
    :busy="busy"
    :error="action ? error : ''"
    :ok="action ? '确认' + actions[action] : decision.label"
    :disabled="disabled"
    :danger="['reject', 'withdraw'].includes(action)"
    @submit="confirm"
    @close="emit('close')"
  >
    <div ref="overview" class="dg-bar">
      <span class="dg-chip">{{ stageName[ticket.source] }} v{{ detail.manifest.revision }}</span>
      <i class="fa-solid fa-arrow-right text-slate-400"></i>
      <span class="dg-chip">{{ target }} · 原版本 v{{ detail.manifest.targetRevision }}</span>
      <span class="hint">{{ detail.manifest.changed }} 个对象变更 · {{ action ? '操作' : '查看' }}环境为{{ stageName[stage] }}</span>
      <span v-if="settingsSummary(detail.manifest)" class="hint">{{ settingsSummary(detail.manifest) }}</span>
      <span class="ml-auto"><StatusTag :text="labels[ticket.status]" /></span>
    </div>
    <p v-if="error && !action" role="alert" class="text-rose-600">{{ error }}</p>
    <ApprovalChain :ticket="ticket" />
    <p v-if="ticket.developmentLocked" class="text-amber-700 text-xs" role="status">
      <i class="fa-solid fa-lock mr-1" aria-hidden="true"></i>上线锁定中 ·
      {{ stageName[ticket.source] }}环境的主流程和任务将在发布成功、审批驳回或提交人撤回后解锁。
    </p>
    <p v-else-if="ticket.status === 'rejected'" class="hint" role="status">
      本单已驳回，上线锁已自动解除。可根据审批意见修改后重新提交。
    </p>
    <RunVerification v-if="decision.proof" :check="decision.proof" :rechecked="decision.rechecked" />
    <ReleaseDiff :target="target" :manifest="detail.manifest" />
    <p v-if="ticket.status === 'approved'" class="hint">发布时一次写入{{ target }}环境，包含清单中的代码、参数、调度和数据基线。</p>
    <p v-else-if="ticket.status === 'deployed'" class="text-emerald-700">
      已写入{{ target }} v{{ detail.manifest.targetRevision + 1 }}。没有触发手工运行。
    </p>
    <label v-if="action">
      {{ actions[action] }}意见{{ action === 'reject' ? '（必填）' : '（选填）' }}
      <input
        ref="opinion"
        v-model="comment"
        :disabled="busy"
        :required="action === 'reject'"
        maxlength="500"
        :placeholder="action === 'reject' ? '请填写驳回原因' : '可填写核对说明'"
      />
    </label>
    <template #footer>
      <button v-if="decision.primary || action" type="button" class="minor mr-auto" :disabled="busy" @click="emit('close')">返回列表</button>
      <span v-if="decision.reason && !action" class="blocked" role="status">
        <i class="fa-solid fa-circle-exclamation" aria-hidden="true"></i>
        {{ decision.reason }}
      </span>
      <button v-if="action" type="button" class="minor" :disabled="busy" @click="reset">取消操作</button>
      <template v-else>
        <button v-if="decision.withdraw" type="button" class="minor" :disabled="busy" @click="begin('withdraw')">撤回</button>
        <button v-if="decision.review" type="button" class="minor" :disabled="busy" @click="begin('reject')">驳回</button>
      </template>
    </template>
  </Modal>
</template>
<style scoped>
.blocked {
  flex: 1 1 16rem;
  color: #92400e;
  overflow-wrap: anywhere;
  line-height: 1.6;
  font-size: 12px;
}
@media (max-width: 630px) {
  .blocked {
    order: -1;
    flex-basis: 100%;
    max-height: 18dvh;
    overflow: auto;
  }
}
</style>
