<!--
[INPUT]: resources 提供访问日志列与样例。
[OUTPUT]: 访问日志检索与业务操作。
[POS]: PDS 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import DataList from "../DataList.vue"
import {resources} from "../resources"
import {ui} from "../workspace"
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <div class="panel flex flex-wrap gap-3 items-center"><i aria-hidden="true" class="fa-solid fa-shield-halved rounded-2xl p-4 bg-brand-50 text-brand-600"></i><div class="mr-auto"><p class="text-xs text-slate-500">访问日志 · 本地演示</p><h1 class="text-2xl font-semibold">访问审计</h1><p class="text-sm text-slate-500 mt-1">按用户、应用、资源和时间追溯登录、查询、导出、调用与授权变更。审计记录保留授权依据和结果，不记录敏感原文。</p></div></div>

 <DataList v-bind="resources.audit"/>
</main>
</template>
