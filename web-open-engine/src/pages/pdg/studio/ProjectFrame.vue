<!--
[INPUT]: useProject 恢复项目会话。工作区由页面插槽提供。
[OUTPUT]: 给开发、运维和查询页提供统一的加载、重试和返回入口。
[POS]: 使用主应用布局和 v-fill，项目切换完成后才挂载编辑组件。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import Notice from './Notice.vue'
import { useProject, project } from './session'
const { error, ready, load } = useProject()
</script>
<template>
  <main id="main" class="pdg px-4 sm:px-6 pt-1">
    <Notice />
    <section v-if="error" class="panel text-center m-auto">
      <p role="alert" class="mb-3">{{ error }}</p>
      <a class="minor" href="#/projects">返回项目列表</a> <button class="primary" @click="load">重试</button>
    </section>
    <section v-else-if="!ready" class="panel m-auto" role="status">正在加载项目…</section>
    <div v-else v-fill class="dg-frame" :key="project.id"><slot /></div>
  </main>
</template>
