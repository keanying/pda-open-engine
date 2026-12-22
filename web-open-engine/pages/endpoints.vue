<!--
[INPUT]: resources 提供API列与样例。
[OUTPUT]: API检索与业务操作。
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
 <div class="panel flex flex-wrap gap-3 items-center"><i aria-hidden="true" class="fa-solid fa-plug rounded-2xl p-4 bg-brand-50 text-brand-600"></i><div class="mr-auto"><p class="text-xs text-slate-500">API · 本地演示</p><h1 class="text-2xl font-semibold">API 目录</h1><p class="text-sm text-slate-500 mt-1">把标签、模型、SQL 或查询方案发布为可订阅、可监控的 API。首版仅内网提供服务。</p></div></div>
<section id="create" class="grid grid-cols-2 xl:grid-cols-4 gap-4">
        <a href="#/request" class="rounded-[24px] bg-white p-5 shadow-sm hover:ring-2 hover:ring-brand-200 block"><span class="w-11 h-11 rounded-2xl bg-brand-500 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-tags"></i></span><div class="mt-3 font-semibold text-slate-900">基于标签创建</div><div class="text-xs text-slate-500 mt-1">选择口径兼容的指标、维度与筛选，保留标签版本</div></a>
        <a href="#/request" class="rounded-[24px] bg-white p-5 shadow-sm hover:ring-2 hover:ring-brand-200 block"><span class="w-11 h-11 rounded-2xl bg-aqua-400 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-table-cells"></i></span><div class="mt-3 font-semibold text-slate-900">基于数据模型</div><div class="text-xs text-slate-500 mt-1">选择输出字段、过滤条件和排序，明细或汇总</div></a>
        <a href="#/request" class="rounded-[24px] bg-white p-5 shadow-sm hover:ring-2 hover:ring-brand-200 block"><span class="w-11 h-11 rounded-2xl bg-slate-800 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-code"></i></span><div class="mt-3 font-semibold text-slate-900">基于自定义 SQL</div><div class="text-xs text-slate-500 mt-1">编写只读查询，标记参数槽位，确认返回列</div></a>
        <a href="#/reuse" class="rounded-[24px] bg-white p-5 shadow-sm hover:ring-2 hover:ring-brand-200 block"><span class="w-11 h-11 rounded-2xl bg-coral-500 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-regular fa-bookmark"></i></span><div class="mt-3 font-semibold text-slate-900">基于 PDQ 查询方案</div><div class="text-xs text-slate-500 mt-1">复制定义生成草稿，不复制结果与个人权限</div></a>
      </section>

 <DataList v-bind="resources.endpoints"/>
</main>
</template>
