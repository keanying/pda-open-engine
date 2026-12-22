<!--
[INPUT]: resources 提供脱敏策略列与样例。
[OUTPUT]: 脱敏策略检索与业务操作。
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
 <div class="panel flex flex-wrap gap-3 items-center"><i aria-hidden="true" class="fa-solid fa-shield-halved rounded-2xl p-4 bg-brand-50 text-brand-600"></i><div class="mr-auto"><p class="text-xs text-slate-500">脱敏策略 · 本地演示</p><h1 class="text-2xl font-semibold">字段脱敏</h1><p class="text-sm text-slate-500 mt-1">配置固定遮盖、部分遮盖、替换和按权限动态脱敏。预览、查询、导出、调用均执行策略；批准导出不自动解除脱敏。</p></div></div>

 <DataList v-bind="resources.masking"/>
</main>
</template>
