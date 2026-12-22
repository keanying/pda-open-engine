<!--
[INPUT]: resources 提供字段权限列与样例。
[OUTPUT]: 字段权限检索与业务操作。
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
 <div class="panel flex flex-wrap gap-3 items-center"><i aria-hidden="true" class="fa-solid fa-shield-halved rounded-2xl p-4 bg-brand-50 text-brand-600"></i><div class="mr-auto"><p class="text-xs text-slate-500">字段权限 · 本地演示</p><h1 class="text-2xl font-semibold">字段权限</h1><p class="text-sm text-slate-500 mt-1">分开控制可见、查询、明文、脱敏和导出。能查询脱敏手机号，不代表可明文导出或发布为 API。</p></div></div>

 <DataList v-bind="resources.fieldAccess"/>
</main>
</template>
