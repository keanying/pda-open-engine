<!--
[INPUT]: resources 提供复杂参数列与样例。
[OUTPUT]: 复杂参数检索与业务操作。
[POS]: PDD 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import DataList from "../../components/business/DataList.vue"
import {resources} from "../../mock/resources"
import {ui} from "../../store/workspace"
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
<section id="page-head" class="page-head">
        <div class="flex flex-col md:flex-row md:items-center gap-3 md:justify-between">
          <div>
            <div class="flex flex-wrap items-center gap-2"><h1 class="text-xl font-semibold text-slate-900">门店销售汇总接口 · 复杂参数</h1><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100 text-slate-600">草稿 · v0.3</span></div>
          </div>
          <div class="flex p-1 rounded-2xl bg-white shadow-sm text-sm"><a href="#/api" class="px-4 h-9 rounded-xl text-slate-500 flex items-center">基础参数</a><span class="px-4 h-9 rounded-xl bg-white shadow-sm font-semibold text-brand-600 flex items-center">复杂参数</span></div>
        </div>
      </section>

 <DataList v-bind="resources.nested"/>
</main>
</template>
