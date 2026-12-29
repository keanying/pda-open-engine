<!--
[INPUT]: ProjectFrame 恢复开发工作区的运维记录。
[OUTPUT]: 展示基线及告警配置和当前告警。
[POS]: PDA 路由 baselines 的入口，与数据运维共用基线表。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import ProjectFrame from '../../modules/pdg/workspace/ProjectFrame.vue'
import Baselines from '../../modules/pdg/operations/Baselines.vue'
</script>
<template>
  <ProjectFrame><Baselines /></ProjectFrame>
</template>
