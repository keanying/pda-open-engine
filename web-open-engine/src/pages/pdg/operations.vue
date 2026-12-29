<!--
[INPUT]: ProjectFrame 直接加载工作区。
[OUTPUT]: 展示周期任务、运行实例与基线监控。
[POS]: PDA 路由 operations 的入口，共用工作区快照。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import ProjectFrame from '../../modules/pdg/workspace/ProjectFrame.vue'
import Operations from '../../modules/pdg/operations/Operations.vue'
</script>
<template>
  <ProjectFrame><Operations /></ProjectFrame>
</template>
