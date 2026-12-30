<!--
[INPUT]: 公共 FormDialog 提供弹窗。身份权限决定 PDS 上线单入口。当前工作区、已启用的下一环境和已提交的版本。
[OUTPUT]: 核对两侧开发与运维版本。按首轮差异预选未锁任务。预览期间发现其他上线单锁定同一对象时禁止提交。提交后同步上线锁，提示在「我的申请」或「上线单」查看进度。发起环境对比、依赖预检和打包申请。
[POS]: PDG 只负责发起申请。上线单与审批入口归 PDS。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, shallowRef, onMounted } from 'vue'
import { site, stageName, nextStage, activeFile } from '../../../store/pdgEnvironment.js'
import { mayRelease } from '../../../store/identity.js'
import { compareEnvironments, releasePreview, submitRelease } from '../../../api/pdg'
import { state, project, doc, notify, refreshBase } from '../workspace/session'
import Modal from '../../../components/base/FormDialog.vue'
import ReleasePicker from './ReleasePicker.vue'
import { applyReleaseLock, pollLocks, releaseLocked } from '../workspace/leases'
import { taskChoices } from './packaging.js'
import { settingsSummary } from '../../../components/release/difference.js'
import ReleaseDiff from '../../../components/release/ReleaseDiff.vue'
import RunVerification from '../../../components/release/RunVerification.vue'

const emit = defineEmits(['close'])
const step = ref('pick'),
  busy = ref(false),
  error = ref(''),
  search = ref(''),
  initialKey = ref('')
const summary = shallowRef(),
  preview = shallowRef(),
  picking = ref()
const id = activeFile.id
const form = ref({
  source: site.stage,
  target: nextStage.value,
  revision: project.value.revision,
  flows: !releaseLocked(id) && doc.value.flows.some((f) => f.id === id) ? [id] : [],
  tasks: [],
  exclude: [],
  reason: ''
})
const source = stageName[form.value.source],
  target = stageName[form.value.target]
const manifest = computed(() => (step.value === 'preview' ? preview.value : summary.value))
const draft = computed(() => state.dirty || state.conflict || state.submitting)
const title = { pick: '新建上线单', compare: '环境对比', preview: '确认上线变更' }
const ok = { pick: '检查依赖与变更', compare: '返回选择', preview: '提交审批' }
const selectionLocked = computed(() => form.value.flows.some(releaseLocked) || form.value.tasks.some(releaseLocked))
const invalid = computed(() => {
  if (step.value === 'compare') return false
  if (draft.value || !summary.value || selectionLocked.value) return true
  if (step.value === 'preview') return !preview.value.changed || !form.value.reason.trim()
  return (!form.value.flows.length && !form.value.tasks.length) || !!picking.value?.missing.length
})
async function work(fn) {
  if (busy.value) return
  busy.value = true
  error.value = ''
  try {
    await fn()
  } catch (e) {
    error.value = e.message
    if (e.status === 423) await pollLocks().catch(() => {})
  } finally {
    busy.value = false
  }
}
function versions() {
  const { source, target, revision } = form.value
  return { source, target, revision }
}
function refresh() {
  return work(async () => {
    const last = summary.value
    summary.value = undefined
    if (!draft.value) await Promise.all([refreshBase(), pollLocks()])
    const data = form.value
    data.revision = project.value.revision
    data.flows = data.flows.filter((id) => !releaseLocked(id) && doc.value.flows.some((row) => row.id === id))
    data.tasks = data.tasks.filter((id) => !releaseLocked(id))
    const snapshot = await compareEnvironments(versions())
    const revisions = ['revision', 'targetRevision', 'opsRevision', 'targetOpsRevision']
    if (!last || revisions.some((key) => last[key] !== snapshot[key])) {
      data.tasks = taskChoices(snapshot, releaseLocked)
      data.exclude = []
    }
    for (const key of revisions) data[key] = snapshot[key]
    summary.value = snapshot
  })
}
function compare(key = '') {
  if (!summary.value || busy.value) return
  initialKey.value = key
  step.value = 'compare'
  error.value = ''
}
async function loadItem({ kind, id }) {
  const result = await compareEnvironments({
    ...versions(),
    targetRevision: summary.value.targetRevision,
    opsRevision: summary.value.opsRevision,
    targetOpsRevision: summary.value.targetOpsRevision,
    kind,
    id
  })
  return result.items[0]
}
function reselect() {
  step.value = 'pick'
  error.value = ''
}
function confirm() {
  if (invalid.value || busy.value) return
  if (step.value === 'compare') return reselect()
  if (step.value === 'pick')
    return work(async () => {
      form.value.exclude = [...picking.value.keeping]
      preview.value = await releasePreview(form.value)
      step.value = 'preview'
    })
  return work(async () => {
    const ticket = await submitRelease(form.value)
    await applyReleaseLock(ticket)
    const names = ticket.handlers?.map((u) => u.name).join('、')
    const pending = names ? `等待${names}在${target}审批` : '暂无可审批人，请联系平台管理员'
    const entry = mayRelease() ? '上线单' : '我的申请'
    notify(`提交成功，已上线锁定 · ${pending}。在 PDS「${entry}」查看进度`)
    emit('close')
  })
}
onMounted(refresh)
</script>
<template>
  <Modal
    :title="title[step]"
    large
    :ok="ok[step]"
    :dismiss="step !== 'pick'"
    :busy="busy"
    :disabled="invalid"
    @submit="confirm"
    @close="emit('close')"
  >
    <div class="dg-bar">
      <span class="dg-chip">{{ source }} v{{ form.revision }}</span
      ><i class="fa-solid fa-arrow-right text-slate-400"></i>
      <span class="dg-chip"
        >{{ target }}<template v-if="manifest"> v{{ manifest.targetRevision }}</template></span
      >
      <span v-if="step === 'preview'" class="hint"
        >本次打包 {{ manifest.changed }} 项变更 · 已检查依赖<template v-if="settingsSummary(manifest)"> · {{ settingsSummary(manifest) }}</template></span
      >
      <span v-else-if="manifest" class="hint">环境差异 {{ manifest.changed }} 项（含目录与配置）</span>
      <template v-if="step === 'pick'">
        <button type="button" class="minor ml-auto" :disabled="!summary || busy" @click="compare()">
          <i class="fa-solid fa-code-compare"></i>环境对比
        </button>
        <button
          type="button"
          class="op-icon"
          aria-label="刷新对比"
          v-tip="'刷新对比'"
          :disabled="busy"
          @click="refresh"
        >
          <i class="fa-solid fa-rotate-right"></i>
        </button>
      </template>
    </div>
    <p v-if="error" class="text-rose-600" role="alert">{{ error }}</p>
    <p v-else-if="step !== 'compare' && selectionLocked" class="text-amber-700" role="alert">
      所选内容已被其他上线单锁定。{{ step === 'preview' ? '请重新选择后再提交。' : '请刷新对比或取消勾选已锁定项。' }}
    </p>
    <p v-if="draft" class="text-amber-700" role="alert">
      环境对比只包含已提交版本。请先提交开发草稿，再打包上线。
    </p>
    <p v-if="step === 'pick' && busy && !summary" class="hint">正在对比环境差异…</p>
    <ReleasePicker
      v-if="step === 'pick' && summary && !draft"
      ref="picking"
      v-model="form"
      v-model:search="search"
      :summary="summary"
      :busy="busy"
      @compare="compare"
    />
    <ReleaseDiff
      v-else-if="step === 'compare'"
      :source="source"
      :target="target"
      :manifest="summary"
      :initial-key="initialKey"
      :load-item="loadItem"
    />
    <template v-else-if="step === 'preview'">
      <RunVerification v-if="preview.verification" :check="preview.verification" />
      <ReleaseDiff :target="target" :manifest="preview" />
      <p v-if="preview.changed" class="hint"><i class="fa-solid fa-lock mr-1 text-amber-700" aria-hidden="true"></i>提交后，所属主流程、子工作流和任务将只读，发布成功、审批驳回或撤回后解锁。</p>
      <label v-if="preview.changed"
        >变更说明<textarea
          v-model="form.reason"
          rows="2"
          maxlength="500"
          required
          placeholder="说明本次上线的目的、影响和验证结果"
        ></textarea>
      </label>
      <p v-else class="hint">目标环境已经是该版本，无需上线。</p>
    </template>
    <template #footer>
      <button v-if="step === 'preview'" type="button" class="minor mr-auto" :disabled="busy" @click="reselect">
        重新选择
      </button>
    </template>
  </Modal>
</template>
