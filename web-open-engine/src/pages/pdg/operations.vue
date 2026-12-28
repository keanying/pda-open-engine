<!--
[INPUT]: ProjectFrame 加载所选项目。
[OUTPUT]: 展示周期任务、运行实例与基线监控。
[POS]: PDA 路由 operations 的入口，切换项目后重建页面。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import ProjectFrame from './studio/ProjectFrame.vue'
import Operations from './studio/Operations.vue'
</script>
<template>
  <ProjectFrame><Operations /></ProjectFrame>
</template>
