<!--
[INPUT]: resources 提供调用记录列与样例。
[OUTPUT]: 调用记录检索与业务操作。
[POS]: PDD 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import DataList from "../DataList.vue"
import {resources} from "../resources"
import {ui} from "../workspace"
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <div class="panel flex flex-wrap gap-3 items-center"><i aria-hidden="true" class="fa-solid fa-plug rounded-2xl p-4 bg-brand-50 text-brand-600"></i><div class="mr-auto"><p class="text-xs text-slate-500">调用记录 · 本地演示</p><h1 class="text-2xl font-semibold">调用监控</h1></div></div>

<article class="panel"><h2 class="font-semibold">调用量与成功率</h2><div class="h-[270px]" id="chart-calls"></div></article><article class="panel"><h2 class="font-semibold">响应耗时</h2><div class="h-[270px]" id="chart-latency"></div></article>
 <DataList v-bind="resources.monitoring"/>
</main>
</template>
