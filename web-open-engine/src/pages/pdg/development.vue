<!--
[INPUT]: ProjectFrame 加载所选项目。
[OUTPUT]: 展示开发目录、工作流与任务编辑器。
[POS]: PDA 路由 development 的入口，切换项目后重建页面。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import ProjectFrame from './studio/ProjectFrame.vue'
import Studio from './studio/Studio.vue'
</script>
<template>
  <ProjectFrame><Studio /></ProjectFrame>
</template>
