<!--
[INPUT]: resources 提供应用列与样例。
[OUTPUT]: 应用检索与业务操作。
[POS]: PDD 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import DataList from "../DataList.vue"
import {resources} from "../resources"
import {ui} from "../workspace"
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-5">
 <div class="panel flex flex-wrap gap-3 items-center"><i aria-hidden="true" class="fa-solid fa-plug rounded-2xl p-4 bg-brand-50 text-brand-600"></i><div class="mr-auto"><p class="text-xs text-slate-500">应用 · 本地演示</p><h1 class="text-2xl font-semibold">应用与订阅</h1><p class="text-sm text-slate-500 mt-1">登记应用用途，订阅接口，申请调用权限，分配额度。应用身份与调用许可由 PDS 认证。</p></div></div>

 <DataList v-bind="resources.subscriptions"/>
</main>
</template>
