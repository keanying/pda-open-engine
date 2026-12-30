<!--
[INPUT]: 任务或工作流、开发权限、窗口编辑锁、上线锁与工作区同步入口。
[OUTPUT]: 上线锁提示仅显示提交人和「上线锁定中」。拦截抢锁时说明原因。本窗口持普通锁时隐藏图标。其他窗口显示闭合锁。普通锁提示持锁人和锁定时间。
[POS]: 目录和页签共用抢锁确认入口。区分抢锁和提交的影响。待删除草稿没有页签，另允许从提示栏领取空闲锁。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, shallowRef } from 'vue'
import { developer } from '../../../store/pdgEnvironment.js'
import { state, notify, refreshBase } from '../workspace/session'
import { claiming, leases, startEditing, showLock, lockTip, lockReason, since } from '../workspace/leases'
import Modal from '../../../components/base/FormDialog.vue'

const props = defineProps({ target: { type: Object, required: true }, recovery: Boolean })
const emit = defineEmits(['open'])
const id = computed(() => props.target.id)
const row = computed(() => leases.get(id.value))
const busy = ref(false), error = ref(''), previous = shallowRef()
const pending = computed(() => busy.value || claiming(id.value))
const tip = computed(() => pending.value ? '正在同步编辑锁' : lockTip(id.value))
const changed = computed(() => previous.value && !busy.value &&
  (!!row.value?.releaseId || row.value?.owner !== previous.value.owner || row.value?.since !== previous.value.since))

function click() {
  if (pending.value || state.submitting || row.value?.mine || row.value?.releaseId) return
  error.value = ''
  if (row.value) previous.value = row.value
  else if (props.recovery) run()
}
async function run() {
  if (!developer.value || state.submitting || pending.value || changed.value) return
  const file = id.value
  busy.value = true
  error.value = ''
  try {
    const ready = await startEditing(file, refreshBase, { explicit: true, previous: previous.value })
    if (!ready) throw Error('未取得编辑锁，请重新占锁')
    emit('open', file)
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
  <template v-if="showLock(id) || (recovery && !row)">
    <button v-if="developer && !row?.releaseId" type="button" class="op-icon file-lock"
      :disabled="pending || state.submitting"
      :aria-label="(row ? '抢锁 ' : '占锁 ') + target.name" v-tip="tip" @click.stop="click">
      <i class="fa-solid" :class="pending ? 'fa-spinner fa-spin' : 'fa-lock'" aria-hidden="true"></i>
    </button>
    <span v-else class="file-lock op-icon" :class="{ 'release-lock': row?.releaseId }" role="img" tabindex="0" :aria-label="tip" v-tip="tip">
      <i class="fa-solid fa-lock" aria-hidden="true"></i>
    </span>
  </template>
  <Modal v-if="previous" title="确认抢锁" danger ok="抢锁" class="whitespace-normal" :busy="busy" :disabled="changed || state.submitting"
    :error="error" @submit="run" @close="previous = null">
    <p v-if="row?.releaseId" role="alert">{{ lockReason(id) }}</p>
    <p v-else-if="changed" role="alert">「{{ target.name }}」的编辑锁已变化，请关闭后重新确认。{{ lockTip(id) }}</p>
    <p v-else>「{{ target.name }}」由{{ previous.name || previous.owner }}于 {{ since(previous.since) }} 加锁。抢锁后，对方只能查看。你提交修改后，其他窗口将同步云端版本，丢弃该文件未提交的修改。</p>
  </Modal>
</template>
<style scoped>
.file-lock { font-size: .8rem; flex: none; color: #7886a2; }
.file-lock.release-lock { color: #b45309; cursor: help; }
button.file-lock:hover { color: var(--dg-accent); }
</style>
