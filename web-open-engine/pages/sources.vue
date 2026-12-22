<!--
[INPUT]: resources 提供数据源列与样例。
[OUTPUT]: 数据源检索与业务操作。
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
 <div class="panel flex flex-wrap gap-3 items-center"><i aria-hidden="true" class="fa-solid fa-layer-group rounded-2xl p-4 bg-brand-50 text-brand-600"></i><div class="mr-auto"><p class="text-xs text-slate-500">数据源 · 本地演示</p><h1 class="text-2xl font-semibold">数据源管理</h1><p class="text-sm text-slate-500 mt-1">登记来源、测试连接、采集元数据、核对结构变化。</p></div></div>

 <DataList v-bind="resources.sources"/>
</main>
</template>
