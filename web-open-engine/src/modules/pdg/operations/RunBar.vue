<!--
[INPUT]: 公共 FormDialog 提供弹窗。run 的当前服务端实例、节点进度和阶段日志。TaskLog 展示逐行记录。
[OUTPUT]: 单列跳过的空节点数。进度条点击后打开实时日志。区分排队和执行，按环境授权显示停止入口。支持清除和定位运行对象。
[POS]: 数据开发常驻编辑区底部。运维仅在存在实例时展示。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref } from 'vue'
import { operator } from '../../../store/pdgEnvironment.js'
import { run, clock, clearRun, stop } from './run'
import { counts, labels, runPercent, runLabel } from './plan'
import Modal from '../../../components/base/FormDialog.vue'
import TaskLog from '../../../components/data/TaskLog.vue'

defineProps({ active: String, persistent: Boolean })
defineEmits(['open'])
const showLog = ref(false)
const stats = computed(() => run.value && counts(run.value))
const ignored = computed(() => Object.keys(run.value?.ignored || {}).length)
const percent = computed(() => runPercent(run.value))
const elapsed = computed(() => ((run.value.end || clock.value) - run.value.start) / 1000)
const summary = computed(() => {
  if (!run.value) return '暂无运行记录'
  const s = stats.value
  const parts = Object.keys(labels)
    .filter((key) => s[key])
    .map((key) => labels[key] + ' ' + s[key])
  if (ignored.value) parts.push('跳过空节点 ' + ignored.value)
  return parts.join(' · ')
})
</script>
<template>
  <div v-if="persistent || run" class="run-bar" :class="[run?.status, { persistent }]">
    <button
      class="run-main"
      :disabled="!run"
      :aria-label="run ? '查看运行日志' : '暂无运行记录'"
      @click="showLog = true"
      v-tip="run ? summary + ' · 点击查看运行日志' : ''"
    >
      <span class="run-status">{{
        run ? (run.mode === 'dlc' ? 'DLC · ' : '校验') + runLabel(run) : '未运行'
      }}</span>
      <b v-if="run" class="run-title truncate">{{ run.name }}</b>
      <template v-if="!run || stats.total">
        <progress :value="percent" max="100" aria-label="运行进度"></progress>
        <span class="run-percent">{{ percent }}%</span>
      </template>
      <span v-else class="hint flex-1">无可运行内容</span>
      <template v-if="run">
        <span v-if="ignored" class="run-count">跳过空节点 {{ ignored }}</span>
        <span v-if="stats.total" class="run-count"
          >{{ stats.finished - stats.stopped - stats.unknown }}/{{ stats.total }} · {{ elapsed.toFixed(1) }}s</span
        >
        <span class="dg-link"><i class="fa-solid fa-list-ul mr-1"></i>日志</span>
      </template>
    </button>
    <button v-if="run && active !== run.target" class="dg-link" @click="$emit('open', run.target)">定位</button>
    <button v-if="operator && run?.status === 'running' && !persistent" class="dg-link !text-rose-600" @click="stop()">
      停止
    </button>
    <button
      v-if="run && run.status !== 'running'"
      class="op-icon"
      @click="clearRun"
      aria-label="清除运行状态"
      v-tip="'清除运行状态'"
    >
      <i class="fa-solid fa-xmark"></i>
    </button>
  </div>
  <Modal
    v-if="showLog && run"
    title="运行日志"
    wide
    dismiss
    ok="关闭"
    @submit="showLog = false"
    @close="showLog = false"
  >
    <div class="dg-bar">
      <span class="dg-chip" :class="{ bad: run.status === 'failed', good: run.status === 'success' }"
        >{{ run.mode === 'dlc' ? 'DLC · ' : '校验' }}{{ runLabel(run) }}</span
      >
      <span>{{ summary }}</span
      ><b v-if="stats.total" class="ml-auto">{{ percent }}%</b>
    </div>
    <TaskLog class="run-log" :name="run.name" :lines="run.log" embedded />
    <template #footer
      ><button v-if="operator && run.status === 'running'" type="button" class="minor !text-rose-600" @click="stop()">
        停止运行
      </button></template
    >
  </Modal>
</template>
<style scoped>
.run-bar {
  --track: var(--dg-accent);
  display: flex;
  align-items: center;
  flex: none;
  gap: 0.7rem;
  padding: 0 0.9rem;
  min-height: 2.55rem;
  font-size: max(11px, 0.84rem);
  background: white;
  border-radius: 9px;
  border: 1px solid var(--dg-line);
  white-space: nowrap;
  container-type: inline-size;
}
.persistent {
  border: 0;
  border-radius: 0;
  border-top: 1px solid var(--dg-line);
}
.run-main {
  align-self: stretch;
  display: flex;
  align-items: center;
  gap: 0.75rem;
  flex: 1;
  min-width: 0;
}
.run-main:disabled {
  cursor: default;
  color: #8693a8;
}
.run-main:not(:disabled):hover .dg-link {
  text-decoration: underline;
}
.run-title {
  max-width: 26%;
}
.run-status {
  color: var(--track);
  font-weight: 600;
}
.run-main:disabled .run-status {
  color: inherit;
  font-weight: 400;
}
.run-percent {
  min-width: 4ch;
  text-align: right;
}
.success {
  --track: #11876c;
}
.failed {
  --track: #dc365b;
}
.stopped {
  --track: #b86b20;
}
progress {
  appearance: none;
  flex: 1;
  min-width: 1rem;
  height: 6px;
  background: #e8ebf3;
  border: none;
  overflow: hidden;
  border-radius: 4px;
}
progress::-webkit-progress-bar {
  background: #e8ebf3;
}
progress::-webkit-progress-value {
  background: var(--track);
  transition: width 0.12s linear;
}
progress::-moz-progress-bar {
  background: var(--track);
}
.run-log {
  height: min(52dvh, 32rem);
  min-height: 0;
}
@container (max-width:510px) {
  .run-count {
    display: none;
  }
}
@container (max-width:330px) {
  .run-title {
    display: none;
  }
  .run-main {
    gap: 0.4rem;
  }
}
</style>
