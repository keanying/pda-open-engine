<!--
[INPUT]: Studio 提供当前页签的只读状态、自检结果与草稿快照。leases 提供上线锁和远端版本。
[OUTPUT]: 定位工作流或空内容。允许修复未上线锁定的共享工作流。用户确认后一次写入可撤销的草稿修复。
[POS]: 仅在开发环境且锁和版本均有效时写入。提交和运行仍由用户发起。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref } from 'vue'
import Modal from '../../../components/base/FormDialog.vue'
import { developer } from '../../../store/pdgEnvironment.js'
import { doc, state, project, notify, update, put, refreshBase } from '../workspace/session'
import { canEditFlow, remoteVersion } from '../workspace/leases'
import { checkReferences } from '../workflow/references'

const props = defineProps({ readonly: Boolean, report: { type: Object, required: true } })
const emit = defineEmits(['open', 'close'])
const busy = ref(false)
const error = ref('')
const candidates = props.report.issues.filter((issue) => issue.fixed)
const checked = ref(candidates.map(({ flow }) => flow.id).filter(canEditFlow))
const editable = computed(() => !props.readonly && developer.value && candidates.some(({ flow }) => canEditFlow(flow.id)))
const stale = computed(() => props.report.snapshot !== doc.value || state.conflict || state.submitting)
function locate(id) {
  emit('close')
  emit('open', id)
}
async function repair() {
  if (!editable.value) return emit('close')
  if (busy.value || stale.value || !checked.value.length) return
  busy.value = true
  error.value = ''
  try {
    const selected = new Set(checked.value)
    const fixes = new Map(
      candidates.filter(({ flow }) => selected.has(flow.id)).map(({ fixed }) => [fixed.id, fixed])
    )
    const next = { ...doc.value, flows: doc.value.flows.map((f) => fixes.get(f.id) || f) }
    for (const flow of fixes.values()) checkReferences(next, flow)
    if (![...fixes.keys()].every(canEditFlow)) throw Error('工作流已上线锁定，请重新自检')
    if (remoteVersion.value > project.value.revision) await refreshBase()
    if (!editable.value || stale.value) return
    update([...fixes.values()].map((flow) => put('flows', flow)))
    notify('已修复 ' + fixes.size + ' 个工作流的草稿，可按 Ctrl+Z 撤销')
    emit('close')
  } catch (e) {
    error.value = e.message
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <Modal
    title="工作流自检"
    :ok="editable ? '修复草稿' : '关闭'"
    :dismiss="!editable"
    :busy="busy"
    :disabled="editable && (!checked.length || stale)"
    :error="stale ? '工作区已变化，请关闭后重新自检' : error"
    @submit="repair"
    @close="emit('close')"
  >
    <div class="dg-bar">
      <span class="dg-chip" :class="report.issues.length ? 'bad' : 'good'">
        {{ report.issues.length ? report.issues.length + ' 个工作流引用异常' : '未发现节点引用异常' }}
      </span>
      <span class="hint">{{ report.mode === 'run' ? '当前运行目标及依赖' : '全部工作流和任务' }}</span>
    </div>
    <section v-for="{ flow, notes, fixed } in report.issues" :key="flow.id" class="finding">
      <div class="flex items-center gap-2">
        <label class="inline">
          <input v-if="editable && fixed" v-model="checked" :value="flow.id" :disabled="busy || !canEditFlow(flow.id)" type="checkbox" />
          <b class="truncate">{{ flow.name }}</b>
          <span v-if="fixed && developer && !canEditFlow(flow.id)" class="hint">上线锁定中</span>
        </label>
        <button type="button" class="dg-link ml-auto shrink-0" :disabled="busy" @click="locate(flow.id)">打开工作流</button>
      </div>
      <ul class="list-disc pl-5 mt-1">
        <li v-for="(note, i) in notes" :key="i">{{ note }}</li>
      </ul>
    </section>
    <p v-if="editable" class="hint">仅修改勾选的草稿，可按 Ctrl+Z 撤销。请核对连线后再提交或运行。</p>
    <section v-if="report.empty.length">
      <b>空内容 · {{ report.empty.length }} 个</b>
      <p class="hint">运行时自动跳过，保留前后依赖，无需删除。</p>
      <div class="flex flex-wrap gap-2 mt-2">
        <button
          v-for="item in report.empty"
          :key="item.id"
          class="minor truncate max-w-full"
          type="button"
          :disabled="busy"
          @click="locate(item.id)"
        >
          {{ item.nodes ? '工作流' : '任务' }} · {{ item.name }}
        </button>
      </div>
    </section>
  </Modal>
</template>
<style scoped>
.finding {
  border: 1px solid var(--dg-line);
  border-radius: 8px;
  padding: 0.75rem;
  overflow-wrap: anywhere;
  line-height: 1.7;
}
</style>
