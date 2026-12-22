<!--
[INPUT]: resources 提供安全告警列与样例。
[OUTPUT]: 安全告警检索与业务操作。
[POS]: PDS 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import DataList from "../DataList.vue"
import {resources} from "../resources"
import {ui} from "../workspace"
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-5">
 <div class="panel flex flex-wrap gap-3 items-center"><i aria-hidden="true" class="fa-solid fa-shield-halved rounded-2xl p-4 bg-brand-50 text-brand-600"></i><div class="mr-auto"><p class="text-xs text-slate-500">安全告警 · 本地演示</p><h1 class="text-2xl font-semibold">安全告警</h1><p class="text-sm text-slate-500 mt-1">识别异常访问、大批量导出和高频调用，记录处理结果。</p></div></div>

<article class="panel"><h2 class="font-semibold">近 7 日告警分布</h2><div class="h-[270px]" id="chart-alerts"></div></article>
 <DataList v-bind="resources.alerts"/>
</main>
</template>
