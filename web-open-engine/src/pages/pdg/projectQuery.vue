<!--
[INPUT]: ProjectFrame 加载所选项目。
[OUTPUT]: 展示项目查询文件、结果和历史。
[POS]: PDA 路由 projectQuery 的入口，切换项目后重建页面。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import ProjectFrame from './studio/ProjectFrame.vue'
import ProjectQuery from './studio/ProjectQuery.vue'
</script>
<template>
  <ProjectFrame><ProjectQuery /></ProjectFrame>
</template>
