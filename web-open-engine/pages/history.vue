<!--
[INPUT]: resources 提供执行记录列与样例。
[OUTPUT]: 执行记录检索与业务操作。
[POS]: PDQ 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import DataList from "../DataList.vue"
import {resources} from "../resources"
import {ui} from "../workspace"
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-5">
 <div class="panel flex flex-wrap gap-3 items-center"><i aria-hidden="true" class="fa-solid fa-chart-line rounded-2xl p-4 bg-brand-50 text-brand-600"></i><div class="mr-auto"><p class="text-xs text-slate-500">执行记录 · 本地演示</p><h1 class="text-2xl font-semibold">历史与任务</h1><p class="text-sm text-slate-500 mt-1">查看历史查询，重跑、取消或重试失败任务。</p></div></div>

 <DataList v-bind="resources.history"/>
</main>
</template>
