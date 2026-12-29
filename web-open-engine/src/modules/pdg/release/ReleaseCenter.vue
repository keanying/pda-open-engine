<!--
[INPUT]: 公共 FormDialog 提供弹窗。当前工作区、已启用的下一环境和已提交的版本。
[OUTPUT]: 按首轮差异预选任务。发起环境对比、依赖预检和打包申请。
[POS]: PDG 只负责发起申请。上线单与审批入口归 PDS。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, shallowRef, onMounted } from 'vue'
import { site, stageName, nextStage, activeFile } from '../../../store/pdgEnvironment.js'
import { compareEnvironments, releasePreview, submitRelease } from '../../../api/pdg'
import { state, project, doc, notify, refreshBase } from '../workspace/session'
import Modal from '../../../components/base/FormDialog.vue'
import ReleasePicker from './ReleasePicker.vue'
import { taskChoices } from './packaging.js'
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
  flows: doc.value.flows.some((f) => f.id === id) ? [id] : [],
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
const invalid = computed(() => {
  if (step.value === 'compare') return false
  if (draft.value || !summary.value) return true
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
    if (!draft.value) await refreshBase()
    const data = form.value
    data.revision = project.value.revision
    data.flows = data.flows.filter((id) => doc.value.flows.some((row) => row.id === id))
    const snapshot = await compareEnvironments(versions())
    if (!last || last.revision !== snapshot.revision || last.targetRevision !== snapshot.targetRevision) {
      data.tasks = taskChoices(snapshot)
      data.exclude = []
    }
    data.targetRevision = snapshot.targetRevision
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
    const names = ticket.handlers?.map((u) => u.name).join('、')
    const pending = names ? `等待${names}在${target}审批` : '暂无可审批人，请联系平台管理员'
    notify(`已提交 · ${pending}。在 PDS「上线单」查看进度`)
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
        >本次打包 {{ manifest.changed }} 项变更 · 已检查任务和工作流依赖</span
      >
      <span v-else-if="manifest" class="hint">环境差异 {{ manifest.changed }} 项（含目录）</span>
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
