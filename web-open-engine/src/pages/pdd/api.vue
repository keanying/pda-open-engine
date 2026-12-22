<!--
[INPUT]: resources 提供参数列与样例。
[OUTPUT]: 创建流程第 3 步「参数编排 · 基础参数」：请求概要与参数列表，可切换到复杂参数。
[POS]: PDD 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import DataList from "../../components/business/DataList.vue"
import ApiSteps from "../../components/business/ApiSteps.vue"
import {resources} from "../../mock/resources"
import {ui} from "../../store/workspace"
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <ApiSteps current="api" desc="把外部参数映射到指标筛选项与模型条件；固定口径不可由调用方修改。"/>
 <div class="self-start inline-flex p-1 rounded-lg bg-slate-200/60 text-sm" role="tablist" aria-label="参数类型">
  <a href="#/api" role="tab" :aria-selected="'api'==='api'" class="px-4 h-8 rounded-md flex items-center" :class="'api'==='api'?'bg-white shadow-sm font-medium text-brand-600':'text-slate-500 hover:text-slate-800'">基础参数</a>
  <a href="#/nested" role="tab" :aria-selected="'api'==='nested'" class="px-4 h-8 rounded-md flex items-center" :class="'api'==='nested'?'bg-white shadow-sm font-medium text-brand-600':'text-slate-500 hover:text-slate-800'">复杂参数</a>
 </div>
 <section id="request-summary" class="panel !py-3 flex flex-wrap items-center gap-3">
  <span class="h-8 px-3 rounded-lg text-white text-xs font-bold font-mono flex items-center" :class="ui.method==='GET'?'bg-aqua-500':'bg-coral-500'">{{ui.method}}</span>
  <div class="flex-1 min-w-[220px] h-8 px-3 rounded-lg bg-slate-50 font-mono text-sm text-slate-700 flex items-center truncate">{{ui.path}}</div>
  <span class="text-11 px-2.5 py-1 rounded-full bg-emerald-50 text-emerald-700"><i aria-hidden="true" class="fa-solid fa-network-wired mr-1"></i>内网服务</span>
  <span class="text-11 px-2.5 py-1 rounded-full bg-slate-100 text-slate-600">application/json</span>
  <span class="text-11 px-2.5 py-1 rounded-full bg-rose-50 text-rose-600"><i aria-hidden="true" class="fa-solid fa-key mr-1"></i>应用凭证认证</span>
 </section>
 <DataList v-bind="resources.api"/>
</main>
</template>
