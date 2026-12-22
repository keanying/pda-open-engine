<!--
[INPUT]: resources 提供标签授权列与样例。
[OUTPUT]: 标签授权检索与业务操作。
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
 <div class="panel flex flex-wrap gap-3 items-center"><i aria-hidden="true" class="fa-solid fa-shield-halved rounded-2xl p-4 bg-brand-50 text-brand-600"></i><div class="mr-auto"><p class="text-xs text-slate-500">标签授权 · 本地演示</p><h1 class="text-2xl font-semibold">标签权限</h1><p class="text-sm text-slate-500 mt-1">控制标签的查看、使用、组合与输出。标签等级按来源字段与依赖标签中较高者判断。</p></div></div>

 <DataList v-bind="resources.tagAccess"/>
</main>
</template>
