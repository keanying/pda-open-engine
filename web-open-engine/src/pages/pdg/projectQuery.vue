<!--
[INPUT]: ProjectFrame 直接加载工作区。
[OUTPUT]: 展示数据查询文件、结果和历史。
[POS]: PDA 路由 projectQuery 的入口，共用工作区快照。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import ProjectFrame from './studio/ProjectFrame.vue'
import ProjectQuery from './studio/ProjectQuery.vue'
</script>
<template>
  <ProjectFrame><ProjectQuery /></ProjectFrame>
</template>
