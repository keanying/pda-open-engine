<!--
[INPUT]: 任务或工作流、开发权限、窗口编辑锁与工作区同步入口。
[OUTPUT]: 空闲文件显示占锁入口。悬停或聚焦显示持锁人和时间。接管前确认原持有人，成功后打开文件。
[POS]: 目录和页签共用编辑锁。当前页签可释放锁。无编辑权限只显示提示。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, shallowRef } from 'vue'
import { developer } from '../../../store/pdgEnvironment.js'
import { state, notify, refreshBase, flush } from '../workspace/session'
import { claiming, leases, startEditing, release, owns, lockTip, since } from '../workspace/leases'
import Modal from '../../../components/base/FormDialog.vue'

const props = defineProps({ target: { type: Object, required: true }, compact: Boolean })
const emit = defineEmits(['open'])
const id = computed(() => props.target.id)
const row = computed(() => leases.get(id.value))
const mine = computed(() => owns(id.value))
const busy = ref(false), error = ref(''), previous = shallowRef()
const pending = computed(() => busy.value || claiming(id.value))
const action = computed(() => mine.value ? '释放编辑锁' : '占锁')
const tip = computed(() => {
  if (pending.value) return '正在同步编辑锁'
  const text = lockTip(id.value)
  if (!developer.value || row.value && !mine.value) return text
  return text + (mine.value ? ' · 点击释放' : ' · 点击占锁')
})
const changed = computed(() => previous.value && !busy.value &&
  (row.value?.owner !== previous.value.owner || row.value?.since !== previous.value.since))

function click() {
  if (pending.value || state.submitting) return
  error.value = ''
  if (!mine.value && row.value) previous.value = row.value
  else run()
}
async function run() {
  if (!developer.value || state.submitting || pending.value || changed.value) return
  const file = id.value
  busy.value = true
  error.value = ''
  try {
    if (!previous.value && mine.value) {
      await flush()
      await release([file])
    } else {
      const ready = await startEditing(file, refreshBase, { explicit: true, previous: previous.value })
      if (!ready) throw Error('未取得编辑锁，请重新占锁')
      emit('open', file)
    }
    previous.value = null
  } catch (e) {
    if (previous.value) error.value = e.message
    else notify(e.message, true)
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <template v-if="!compact || !mine">
    <button v-if="developer" type="button" class="op-icon file-lock"
      :class="{ claim: !compact && !mine && !pending, idle: compact && !row && !pending }" :disabled="pending || state.submitting"
      :aria-label="compact ? action + ' ' + target.name : action" v-tip="tip" @click.stop="click">
      <i class="fa-solid" :class="pending ? 'fa-spinner fa-spin' : mine ? 'fa-lock-open' : 'fa-lock'" aria-hidden="true"></i>
      <span v-if="!compact && !mine && !pending">占锁</span>
    </button>
    <span v-else class="file-lock op-icon" role="img" tabindex="0" :aria-label="tip" v-tip="tip">
      <i class="fa-solid fa-lock" aria-hidden="true"></i>
    </span>
  </template>
  <Modal v-if="previous" title="确认占锁" danger ok="占锁" class="whitespace-normal" :busy="busy" :disabled="changed || state.submitting"
    :error="error" @submit="run" @close="previous = null">
    <p v-if="changed" role="alert">「{{ target.name }}」的编辑锁已变化，请关闭后重新确认。{{ lockTip(id) }}</p>
    <p v-else>「{{ target.name }}」由{{ previous.name || previous.owner }}于 {{ since(previous.since) }} 加锁。占锁后，对方将转为只读，未提交的草稿保留在原窗口。</p>
  </Modal>
</template>
<style scoped>
.file-lock { font-size: .8rem; flex: none; color: #7886a2; }
.file-lock.idle { opacity: 0; }
:is(.tree-row, .file-tab):is(:hover, :focus-within) .file-lock.idle,
.file-lock.idle:focus-visible { opacity: 1; }
button.file-lock:hover { color: var(--dg-accent); }
.file-lock.claim {
  display: inline-flex;
  align-items: center;
  gap: .3rem;
  width: auto;
  padding: 0 .5rem;
  color: var(--dg-accent);
  background: #e9eaff;
  white-space: nowrap;
}
.file-lock.claim:hover { background: #dfe1ff; }
</style>
