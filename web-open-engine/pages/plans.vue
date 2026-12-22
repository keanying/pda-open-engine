<!--
[INPUT]: resources 提供查询方案列与样例。
[OUTPUT]: 查询方案检索与业务操作。
[POS]: PDQ 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import DataList from "../DataList.vue"
import {resources} from "../resources"
import {ui} from "../workspace"
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <div class="panel flex flex-wrap gap-3 items-center"><i aria-hidden="true" class="fa-solid fa-chart-line rounded-2xl p-4 bg-brand-50 text-brand-600"></i><div class="mr-auto"><p class="text-xs text-slate-500">查询方案 · 本地演示</p><h1 class="text-2xl font-semibold">查询方案</h1><p class="text-sm text-slate-500 mt-1">保存、复制、收藏和共享查询定义。共享只分享定义，不分享结果。</p></div></div>

 <DataList v-bind="resources.plans"/>
</main>
</template>
