<!--
[INPUT]: resources 提供应用凭证列与样例。
[OUTPUT]: 应用凭证检索与业务操作。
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
 <div class="panel flex flex-wrap gap-3 items-center"><i aria-hidden="true" class="fa-solid fa-shield-halved rounded-2xl p-4 bg-brand-50 text-brand-600"></i><div class="mr-auto"><p class="text-xs text-slate-500">应用凭证 · 本地演示</p><h1 class="text-2xl font-semibold">应用认证</h1><p class="text-sm text-slate-500 mt-1">核验应用身份，管理凭证、API 调用许可和数据范围。外部应用接入后沿用同一调用授权。</p></div></div>

 <DataList v-bind="resources.credentials"/>
</main>
</template>
