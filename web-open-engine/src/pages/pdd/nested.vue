<!--
[INPUT]: resources 提供复杂参数列与样例。
[OUTPUT]: 创建流程第 3 步「参数编排 · 复杂参数」：对象与数组参数的子字段和校验。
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
 <ApiSteps current="nested" desc="为对象和数组参数定义子字段、必填与校验规则。"/>
 <div class="self-start inline-flex p-1 rounded-lg bg-slate-200/60 text-sm" role="tablist" aria-label="参数类型">
  <a href="#/api" role="tab" :aria-selected="'nested'==='api'" class="px-4 h-8 rounded-md flex items-center" :class="'nested'==='api'?'bg-white shadow-sm font-medium text-brand-600':'text-slate-500 hover:text-slate-800'">基础参数</a>
  <a href="#/nested" role="tab" :aria-selected="'nested'==='nested'" class="px-4 h-8 rounded-md flex items-center" :class="'nested'==='nested'?'bg-white shadow-sm font-medium text-brand-600':'text-slate-500 hover:text-slate-800'">复杂参数</a>
 </div>
 <DataList v-bind="resources.nested"/>
</main>
</template>
