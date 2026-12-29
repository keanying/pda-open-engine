<!--
[INPUT]: ProjectFrame 直接加载工作区。
[OUTPUT]: 展示开发目录、工作流与任务编辑器。
[POS]: PDA 路由 development 的入口，共用工作区快照。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import ProjectFrame from '../../modules/pdg/workspace/ProjectFrame.vue'
import Studio from '../../modules/pdg/development/Studio.vue'
</script>
<template>
  <ProjectFrame><Studio /></ProjectFrame>
</template>
