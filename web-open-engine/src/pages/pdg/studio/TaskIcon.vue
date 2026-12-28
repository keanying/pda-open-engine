<!--
[INPUT]: tasks 提供符号编号与类型名称。task-icons.svg 提供七个彩色图标。
[OUTPUT]: 通过同源 SVG 引用显示任务图标。相邻文字已说明类型时可隐藏无障碍名称。
[POS]: 任务选择、开发目录、页签和画布共用。图标不依赖外部字体。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import icons from './task-icons.svg?no-inline'
import { taskIcon, taskLabel } from './tasks'
defineProps({ task: { type: Object, required: true }, decorative: Boolean })
</script>
<template>
  <svg
    class="task-icon"
    viewBox="0 0 1024 1024"
    focusable="false"
    :role="decorative ? undefined : 'img'"
    :aria-hidden="decorative || undefined"
    :aria-label="decorative ? undefined : taskLabel(task)"
  >
    <use :href="icons + '#' + taskIcon(task)" />
  </svg>
</template>
<style scoped>
.task-icon {
  width: var(--task-icon-size, max(16px, 1.35em));
  height: var(--task-icon-size, max(16px, 1.35em));
  flex: none;
  display: inline-block;
  vertical-align: middle;
}
</style>
