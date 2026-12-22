<!--
[INPUT]: resources 提供返回字段列与样例。
[OUTPUT]: 返回字段检索与业务操作。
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
 <div class="panel flex flex-wrap gap-3 items-center"><i aria-hidden="true" class="fa-solid fa-plug rounded-2xl p-4 bg-brand-50 text-brand-600"></i><div class="mr-auto"><p class="text-xs text-slate-500">返回字段 · 本地演示</p><h1 class="text-2xl font-semibold">门店销售汇总接口</h1></div></div>
<section id="page-head" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] px-6 py-5">
        <div class="flex flex-col md:flex-row md:items-center gap-3 md:justify-between">
          <div>
            <div class="text-xs text-slate-400">PDD 数据服务 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 创建 API</div>
            <div class="flex flex-wrap items-center gap-2 mt-0.5"><h1 class="text-xl font-semibold text-slate-900">门店销售汇总接口</h1><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100 text-slate-600">草稿 · v0.3</span></div>
          </div>
          <div class="flex gap-2"><button class="h-10 px-4 rounded-2xl bg-canvas/70 text-sm text-slate-700">保存草稿</button><a href="#/debug" class="h-10 px-4 rounded-2xl bg-brand-500 text-white text-sm font-medium flex items-center shadow-sm shadow-brand-500/30">下一步：接口调试<i aria-hidden="true" class="fa-solid fa-arrow-right ml-2"></i></a></div>
        </div>
        <ol class="mt-5 grid grid-cols-3 md:grid-cols-6 gap-2">
          <li class="flex items-center gap-2 p-2.5 rounded-2xl bg-emerald-50"><span class="w-7 h-7 rounded-full bg-emerald-500 text-white flex items-center justify-center text-xs shrink-0"><i aria-hidden="true" class="fa-solid fa-check"></i></span><span class="text-xs font-medium text-emerald-800 truncate">选择来源</span></li>
          <a href="#/request" class="flex items-center gap-2 p-2.5 rounded-2xl bg-emerald-50"><span class="w-7 h-7 rounded-full bg-emerald-500 text-white flex items-center justify-center text-xs shrink-0"><i aria-hidden="true" class="fa-solid fa-check"></i></span><span class="text-xs font-medium text-emerald-800 truncate">请求配置</span></a>
          <a href="#/api" class="flex items-center gap-2 p-2.5 rounded-2xl bg-emerald-50"><span class="w-7 h-7 rounded-full bg-emerald-500 text-white flex items-center justify-center text-xs shrink-0"><i aria-hidden="true" class="fa-solid fa-check"></i></span><span class="text-xs font-medium text-emerald-800 truncate">参数编排</span></a>
          <li class="flex items-center gap-2 p-2.5 rounded-2xl bg-brand-500 shadow-md shadow-brand-500/25"><span class="w-7 h-7 rounded-full bg-white text-brand-600 flex items-center justify-center text-xs font-bold shrink-0">4</span><span class="text-xs font-semibold text-white truncate">返回配置</span></li>
          <a href="#/debug" class="flex items-center gap-2 p-2.5 rounded-2xl bg-canvas/60"><span class="w-7 h-7 rounded-full bg-white text-slate-500 flex items-center justify-center text-xs font-semibold shrink-0">5</span><span class="text-xs text-slate-500 truncate">接口调试</span></a>
          <a href="#/release" class="flex items-center gap-2 p-2.5 rounded-2xl bg-canvas/60"><span class="w-7 h-7 rounded-full bg-white text-slate-500 flex items-center justify-center text-xs font-semibold shrink-0">6</span><span class="text-xs text-slate-500 truncate">发布</span></a>
        </ol>
      </section>

 <DataList v-bind="resources.response"/>
</main>
</template>
