<!--
[INPUT]: 开发端授权、ProjectFrame 直接加载工作区。
[OUTPUT]: 展示数据查询文件、结果和历史。
[POS]: PDA 路由 projectQuery 的入口，共用工作区快照。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { developer } from '../../store/pdgEnvironment.js'
import ProjectFrame from '../../modules/pdg/workspace/ProjectFrame.vue'
import ProjectQuery from '../../modules/pdg/query/ProjectQuery.vue'
</script>
<template>
  <ProjectFrame
    ><ProjectQuery v-if="developer" />
    <div v-else class="m-auto panel">
      数据查询仅供开发端的开发账号使用。<a href="#/development" class="dg-link">返回数据开发</a>
    </div></ProjectFrame
  >
</template>
