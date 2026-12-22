<!--
[INPUT]: resources 提供检查规则列与样例。
[OUTPUT]: 检查规则检索与业务操作。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import DataList from "../DataList.vue"
import {resources} from "../resources"
import {ui} from "../workspace"
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <div class="panel flex flex-wrap gap-3 items-center"><i aria-hidden="true" class="fa-solid fa-layer-group rounded-2xl p-4 bg-brand-50 text-brand-600"></i><div class="mr-auto"><p class="text-xs text-slate-500">检查规则 · 本地演示</p><h1 class="text-2xl font-semibold">质量管理</h1><p class="text-sm text-slate-500 mt-1">查看空值、重复、异常波动与新鲜度，跟进异常直至处理完成。</p></div></div>

<article class="panel"><h2 class="font-semibold">支付金额合计 · 日环比波动</h2><div class="h-[270px]" id="chart-fluct"></div></article>
 <DataList v-bind="resources.quality"/>
</main>
</template>
