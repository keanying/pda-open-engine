<!--
[INPUT]: 当前页签、开发权限、服务端租约与持有人时间。
[OUTPUT]: 以锁图标提示查看状态。允许开发者领取、主动释放和确认抢锁。
[POS]: 数据开发的对象锁入口。只读用户没有写操作。抢锁后同步服务端草稿基线。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, shallowRef } from 'vue'
import { developer } from '../../../store/pdgEnvironment.js'
import { state, notify, refreshBase, flush } from '../workspace/session'
import { acquire, leases, take, release, owns, lockTip, since } from '../workspace/leases'
import Modal from '../../../components/base/FormDialog.vue'

const props = defineProps({ target: { type: Object, required: true } })
const row = computed(() => leases.get(props.target.id))
const mine = computed(() => owns(props.target.id))
const busy = ref(false), error = ref(''), previous = shallowRef()
const action = computed(() => mine.value ? '释放编辑锁' : row.value ? '抢锁编辑' : '获取编辑锁')
const tip = computed(() => [lockTip(props.target.id), developer.value && action.value].filter(Boolean).join(' · '))

function click() {
  if (!mine.value && row.value) {
    error.value = ''
    previous.value = row.value
  } else run()
}
async function run() {
  if (!developer.value || state.submitting || busy.value) return
  const id = props.target.id
  busy.value = true
  error.value = ''
  try {
    if (!previous.value && mine.value) {
      await flush()
      await release([id], false, { keepReadOnly: true })
    } else {
      if (previous.value) await take(previous.value)
      else await acquire([id], true)
      try {
        await refreshBase()
      } catch (e) {
        await release([id])
        throw e
      }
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
  <button v-if="developer" type="button" class="op-icon file-lock" :disabled="busy || state.submitting"
    :aria-label="action" v-tip="tip" @click.stop="click">
    <i class="fa-solid" :class="mine ? 'fa-lock-open' : 'fa-lock'" aria-hidden="true"></i>
  </button>
  <i v-else class="fa-solid fa-lock file-lock" role="img" aria-label="只读" v-tip="tip"></i>
  <Modal v-if="previous" title="确认抢锁" danger ok="抢锁编辑" :busy="busy" :error="error"
    @submit="run" @close="previous = null">
    <p>「{{ target.name }}」由{{ previous.name }}于 {{ since(previous.since) }} 占用。抢锁后，对方将转为只读，未提交的草稿保留在原窗口。</p>
  </Modal>
</template>
<style scoped>
.file-lock { font-size: .8rem; flex-shrink: 0; color: #7886a2; }
button.file-lock:hover { color: var(--dg-accent); }
</style>
