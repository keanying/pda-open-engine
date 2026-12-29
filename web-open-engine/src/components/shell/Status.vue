<!--
[INPUT]: health.js 的服务检查结果和工作区加载错误，PopupPanel 提供浮层。
[OUTPUT]: 顶栏心跳图标展示检查中、正常或异常。悬停和键盘聚焦显示各服务详情。
[POS]: App 常驻入口。页面可见时每 30 秒检查一次。恢复可见或网络切换时立即重查。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import PopupPanel from '../base/PopupPanel.vue'
import { checkHealth, summarizeHealth, workspaceError } from '../../store/health'

const trigger = ref()
const refreshButton = ref()
const open = ref(false)
const busy = ref(false)
const rows = ref([])
const failure = ref('')
const checked = ref(0)
const health = computed(() => summarizeHealth(rows.value, failure.value, workspaceError.value))
const labels = { ok: '正常', error: '异常', pending: '检查中' }
const lastCheck = computed(() =>
  checked.value ? new Date(checked.value).toLocaleTimeString('zh-CN', { hour12: false }) : ''
)
const period = 30000
let timer
let leaveTimer

async function refresh() {
  if (busy.value || document.hidden) return
  busy.value = true
  try {
    rows.value = await checkHealth()
    failure.value = ''
  } catch (error) {
    rows.value = []
    failure.value = error.message
  } finally {
    checked.value = Date.now()
    busy.value = false
  }
}
function polling() {
  clearInterval(timer)
  if (document.hidden) return hide()
  refresh()
  timer = setInterval(refresh, period)
}
function hold() {
  clearTimeout(leaveTimer)
}
function show() {
  hold()
  if (!open.value && Date.now() - checked.value > 5000) refresh()
  open.value = true
}
function leave() {
  hold()
  leaveTimer = setTimeout(hide, 140)
}
function hide(escape) {
  hold()
  if (escape && document.activeElement !== trigger.value) trigger.value?.focus({ preventScroll: true })
  open.value = false
}
function tab(event) {
  if (open.value && !event.shiftKey && refreshButton.value && !busy.value) {
    event.preventDefault()
    refreshButton.value.focus({ preventScroll: true })
  }
}
onMounted(() => {
  polling()
  document.addEventListener('visibilitychange', polling)
  window.addEventListener('online', refresh)
  window.addEventListener('offline', refresh)
})
onBeforeUnmount(() => {
  hold()
  clearInterval(timer)
  document.removeEventListener('visibilitychange', polling)
  window.removeEventListener('online', refresh)
  window.removeEventListener('offline', refresh)
})
</script>

<template>
  <button
    ref="trigger"
    type="button"
    class="health-trigger w-9 h-9 grid place-items-center rounded-lg hover:bg-white"
    :data-health="health.state"
    :aria-label="'系统健康 · ' + labels[health.state]"
    :aria-expanded="open"
    aria-haspopup="dialog"
    :aria-controls="open ? 'system-health' : undefined"
    @pointerenter="show"
    @pointerleave="leave"
    @focus="show"
    @click.stop="show"
    @keydown.tab="tab"
  >
    <i aria-hidden="true" class="fa-solid fa-heart-pulse"></i>
  </button>
  <PopupPanel
    v-if="open"
    id="system-health"
    :anchor="trigger"
    placement="bottom-end"
    class="health-panel"
    role="dialog"
    aria-label="系统健康"
    @pointerenter="hold"
    @pointerleave="leave"
    @close="hide"
  >
    <div class="flex items-center justify-between">
      <strong class="text-slate-900 text-sm">系统健康</strong>
      <span :data-health="health.state" role="status">{{
        health.failed ? health.failed + ' 项异常' : labels[health.state]
      }}</span>
    </div>
    <p v-if="failure" class="my-3 text-rose-600">{{ failure }}</p>
    <p v-else-if="!health.services.length" class="my-3 text-slate-500">正在检查服务…</p>
    <ul v-else class="my-2">
      <li v-for="row in health.services" :key="row.id" class="flex items-center gap-2 py-1.5">
        <span class="text-slate-500 text-xs font-mono">{{ row.id.toUpperCase() }}</span>
        <span>{{ row.name }}</span>
        <span class="ml-auto flex items-center gap-1.5" :data-health="row.issue ? 'error' : 'ok'">
          <i class="health-dot" aria-hidden="true"></i>{{ row.issue || '正常' }}
        </span>
      </li>
    </ul>
    <p v-if="workspaceError && !failure" class="mb-3 text-rose-600">请在数据开发页面重试加载工作区。</p>
    <div class="border-t pt-2 flex justify-between items-center text-xs text-slate-500">
      <span>{{ busy ? '正在检查…' : '上次检查 ' + lastCheck }}</span>
      <button
        ref="refreshButton"
        type="button"
        class="flex items-center gap-1.5 text-brand-600 py-1"
        :disabled="busy"
        @click="refresh"
        @keydown.shift.tab.prevent="trigger.focus()"
      >
        <i aria-hidden="true" class="fa-solid fa-rotate-right" :class="{ 'fa-spin': busy }"></i>刷新
      </button>
    </div>
  </PopupPanel>
</template>

<style scoped>
[data-health='pending'] {
  color: #8493a8;
}
[data-health='ok'] {
  color: #00875f;
}
[data-health='error'] {
  color: #d92e4f;
}
.health-trigger {
  position: relative;
  flex: none;
}
.health-trigger[data-health='ok'] {
  color: #09a574;
}
.health-trigger[data-health='error'] {
  color: #ec3555;
}
.health-trigger[aria-expanded='true'] {
  background-color: #fff;
}
.health-trigger i {
  font-size: 1.1rem;
}
:global(.health-panel) {
  width: 21rem;
  padding: 1rem 1.15rem 0.75rem;
}
.health-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
}
@media (prefers-reduced-motion: no-preference) {
  .health-trigger:not([data-health='pending']) i {
    animation: pulse 1.85s ease-in-out infinite;
  }
  .health-trigger[data-health='error'] i {
    animation-duration: 1.05s;
  }
}
@keyframes pulse {
  0%,
  36%,
  100% {
    transform: scale(1);
  }
  10% {
    transform: scale(1.2);
  }
  19% {
    transform: scale(0.98);
  }
  26% {
    transform: scale(1.12);
  }
}
</style>
