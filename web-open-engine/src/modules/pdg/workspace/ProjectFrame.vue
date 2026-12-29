<!--
[INPUT]: useProject 恢复唯一工作区。EnvironmentBar 切换环境并发起打包。工作区由插槽提供。加载公共表单与工作区样式。
[OUTPUT]: 给开发、查询、基线与运维提供加载与重试。挂载时恢复运行状态。
[POS]: 使用主应用布局和 v-fill，草稿恢复完成后才挂载编辑组件。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import '../../../components/base/forms.css'
import '../shared/studio.css'
import EnvironmentBar from './EnvironmentBar.vue'
import Notice from '../shared/Notice.vue'
import { useProject, project } from './session'
import { useRuns } from '../operations/run'
const { error, ready, load } = useProject()
useRuns()
</script>
<template>
  <main id="main" class="pdg px-4 sm:px-6 pt-1">
    <Notice />
    <EnvironmentBar v-if="ready" />
    <section v-if="error" class="panel text-center m-auto">
      <p role="alert" class="mb-3">{{ error }}</p>
      <button class="primary" @click="load">重试</button>
    </section>
    <section v-else-if="!ready" class="panel m-auto" role="status">正在加载工作区…</section>
    <div v-else v-fill class="dg-frame" :key="project.id"><slot /></div>
  </main>
</template>
