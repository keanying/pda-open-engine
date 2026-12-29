<!--
[INPUT]: design 按条目类型选择工作流或任务标识。task-icons.svg 提供原始图形。
[OUTPUT]: 按条目显示图标和无障碍名称。新建入口用 workflow 指定工作流。
[POS]: 开发目录、编辑区、调度依赖、基线和运维共用同一份 SVG。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed } from 'vue'
import icons from './task-icons.svg?no-inline'
import { entryIcon, WORKFLOW_ICON } from '../development/design'
const props = defineProps({ task: Object, workflow: Boolean, decorative: Boolean })
const icon = computed(() => (props.workflow ? WORKFLOW_ICON : entryIcon(props.task)))
</script>
<template>
  <svg
    class="task-icon"
    viewBox="0 0 1024 1024"
    focusable="false"
    :role="decorative ? undefined : 'img'"
    :aria-hidden="decorative || undefined"
    :aria-label="decorative ? undefined : icon.label"
  >
    <use :href="icons + '#' + icon.id" />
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
