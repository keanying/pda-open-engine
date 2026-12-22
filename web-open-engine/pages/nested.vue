<!--
[INPUT]: resources 提供复杂参数列与样例。
[OUTPUT]: 复杂参数检索与业务操作。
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
 <div class="panel flex flex-wrap gap-3 items-center"><i aria-hidden="true" class="fa-solid fa-plug rounded-2xl p-4 bg-brand-50 text-brand-600"></i><div class="mr-auto"><p class="text-xs text-slate-500">复杂参数 · 本地演示</p><h1 class="text-2xl font-semibold">门店销售汇总接口 · 复杂参数</h1></div></div>
<section id="page-head" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] px-6 py-5">
        <div class="flex flex-col md:flex-row md:items-center gap-3 md:justify-between">
          <div>
            <div class="text-xs text-slate-400">PDD 数据服务 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 创建 API <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 参数编排</div>
            <div class="flex flex-wrap items-center gap-2 mt-0.5"><h1 class="text-xl font-semibold text-slate-900">门店销售汇总接口 · 复杂参数</h1><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100 text-slate-600">草稿 · v0.3</span></div>
          </div>
          <div class="flex p-1 rounded-2xl bg-canvas/70 text-sm"><a href="#/api" class="px-4 h-9 rounded-xl text-slate-500 flex items-center">基础参数</a><span class="px-4 h-9 rounded-xl bg-white shadow-sm font-semibold text-brand-600 flex items-center">复杂参数</span></div>
        </div>
      </section>

 <DataList v-bind="resources.nested"/>
</main>
</template>
