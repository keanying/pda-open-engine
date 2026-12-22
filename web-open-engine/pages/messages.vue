<!--
[INPUT]: resources 提供消息列与样例。
[OUTPUT]: 消息检索与业务操作。
[POS]: PDA 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import DataList from "../DataList.vue"
import {resources} from "../resources"
import {ui} from "../workspace"
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-5">
 <div class="panel flex flex-wrap gap-3 items-center"><i aria-hidden="true" class="fa-solid fa-inbox rounded-2xl p-4 bg-brand-50 text-brand-600"></i><div class="mr-auto"><p class="text-xs text-slate-500">消息 · 本地演示</p><h1 class="text-2xl font-semibold">消息中心</h1><p class="text-sm text-slate-500 mt-1">审批结果、权限到期、资产变更和异常通知，点击可跳转到原对象。</p></div></div>

 <DataList v-bind="resources.messages"/>
</main>
</template>
