<!--
[INPUT]: resources 提供计算任务列与样例。
[OUTPUT]: 计算任务检索与业务操作。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import DataList from "../DataList.vue"
import {resources} from "../resources"
import {ui} from "../workspace"
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-5">
 <div class="panel flex flex-wrap gap-3 items-center"><i aria-hidden="true" class="fa-solid fa-layer-group rounded-2xl p-4 bg-brand-50 text-brand-600"></i><div class="mr-auto"><p class="text-xs text-slate-500">计算任务 · 本地演示</p><h1 class="text-2xl font-semibold">标签计算</h1><p class="text-sm text-slate-500 mt-1">设置计算规则、更新周期、全量或增量计算，查看执行结果。进度同步到 PDA 任务中心。</p></div></div>

 <DataList v-bind="resources.calculation"/>
</main>
</template>
