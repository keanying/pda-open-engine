<!--
[INPUT]: 当前项目的模拟运行和活动文档。
[OUTPUT]: 展示进度、各状态计数和耗时，允许返回运行对象或停止。
[POS]: 项目开发和运维页面共用。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed } from 'vue'
import { run, clock, clearRun, stop } from './run'
import { counts, labels } from './plan'
defineProps({ active: String })
defineEmits(['open'])
const stats = computed(() => run.value && counts(run.value))
</script>
<template>
  <div v-if="run" class="dg-bar run-bar" role="status">
    <span class="dg-chip" :class="{ bad: run.status === 'failed', good: run.status === 'success' }"
      >模拟{{ labels[run.status] }}</span
    >
    <b class="max-w-[18rem] truncate">{{ run.name }}</b>
    <progress :value="stats.finished" :max="stats.total"></progress>
    <span>{{ stats.finished }} / {{ stats.total }}</span>
    <span
      >成功 {{ stats.success }} · 失败 {{ stats.failed }} · 跳过 {{ stats.skipped
      }}<template v-if="stats.stopped"> · 已停止 {{ stats.stopped }}</template
      ><template v-if="stats.running"> · 运行中 {{ stats.running }} · 等待 {{ stats.waiting }}</template></span
    >
    <span>{{ ((run.end || clock) - run.start > 0 ? ((run.end || clock) - run.start) / 1000 : 0).toFixed(1) }}s</span>
    <button v-if="active !== run.target" class="dg-link" @click="$emit('open', run.target)">查看</button>
    <button v-if="run.status === 'running'" class="dg-link !text-rose-600 ml-auto" @click="stop">停止</button>
    <button v-else class="op-icon ml-auto" @click="clearRun" aria-label="清除运行状态" v-tip="'清除运行状态'">
      <i class="fa-solid fa-xmark"></i>
    </button>
  </div>
</template>
<style scoped>
.run-bar {
  background: white;
  border: 1px solid #e2e6ee;
  padding: 0.5rem 0.9rem;
  border-radius: 9px;
  font-size: max(11px, 0.85rem);
}
progress {
  width: clamp(4rem, 9vw, 14rem);
  height: 6px;
  accent-color: #5d5fef;
}
</style>
