<!--
[INPUT]: tasks 提供任务语言、SQL 引擎与本地字体图标。
[OUTPUT]: 用图形和颜色区分引擎。无障碍名称给出任务类型。
[POS]: 开发目录、标签页与画布使用相同标识。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { taskIcon, taskLabel } from './tasks'
defineProps({ task: { type: Object, required: true } })
</script>
<template>
  <i class="task-icon" :class="taskIcon(task)" role="img" :aria-label="taskLabel(task)"></i>
</template>
<style scoped>
.task-icon {
  display: inline-grid;
  place-items: center;
  width: 1.25em;
  flex: none;
  color: #4075c1;
}
.task-icon.fa-hive {
  color: #b47802;
}
.task-icon:is(.fa-star, .fa-cube) {
  color: #df601d;
}
.task-icon:is(.fa-water, .fa-cubes) {
  color: #cc3472;
}
.task-icon.fa-python {
  color: #167b9f;
}
.task-icon.fa-terminal {
  color: #13836c;
}
.task-icon.fa-gem {
  color: #7354c8;
}
.task-icon.fa-bolt {
  color: #bf6825;
}
</style>
