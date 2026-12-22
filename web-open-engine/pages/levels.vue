<!--
[INPUT]: resources 提供资产分级列与样例。
[OUTPUT]: 资产分级检索与业务操作。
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
 <div class="panel flex flex-wrap gap-3 items-center"><i aria-hidden="true" class="fa-solid fa-shield-halved rounded-2xl p-4 bg-brand-50 text-brand-600"></i><div class="mr-auto"><p class="text-xs text-slate-500">资产分级 · 本地演示</p><h1 class="text-2xl font-semibold">数据分级</h1><p class="text-sm text-slate-500 mt-1">维护模型和字段的 F1～F4 等级，审查衍生指标。模型等级为下限，字段和衍生标签按适用的更高等级判断。</p></div></div>
<section id="levels" class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-4 gap-4">
        <div class="rounded-[28px] bg-white p-5 shadow-sm border-t-4 border-emerald-400"><div class="flex items-center justify-between"><span class="text-xl font-bold text-emerald-600">F1</span><span class="text-xs text-slate-500">公共 · 412 项</span></div><ul class="mt-3 space-y-1.5 text-xs text-slate-600"><li><i aria-hidden="true" class="fa-regular fa-eye w-4 text-slate-400"></i>全部登录用户跨组织可查看</li><li><i aria-hidden="true" class="fa-regular fa-clock w-4 text-slate-400"></i>公共查看免申请</li><li><i aria-hidden="true" class="fa-solid fa-file-export w-4 text-slate-400"></i>导出须审批</li></ul></div>
        <div class="rounded-[28px] bg-white p-5 shadow-sm border-t-4 border-sky-400"><div class="flex items-center justify-between"><span class="text-xl font-bold text-sky-600">F2</span><span class="text-xs text-slate-500">受限 · 638 项</span></div><ul class="mt-3 space-y-1.5 text-xs text-slate-600"><li><i aria-hidden="true" class="fa-regular fa-eye w-4 text-slate-400"></i>申请获批后按授权范围查看</li><li><i aria-hidden="true" class="fa-regular fa-clock w-4 text-slate-400"></i>7 日 / 30 日 / 90 日 / N 年</li><li><i aria-hidden="true" class="fa-solid fa-file-export w-4 text-slate-400"></i>导出须审批</li></ul></div>
        <div class="rounded-[28px] bg-white p-5 shadow-sm border-t-4 border-amber-400"><div class="flex items-center justify-between"><span class="text-xl font-bold text-amber-600">F3</span><span class="text-xs text-slate-500">敏感 · 174 项</span></div><ul class="mt-3 space-y-1.5 text-xs text-slate-600"><li><i aria-hidden="true" class="fa-regular fa-eye w-4 text-slate-400"></i>授权范围 + 脱敏策略查看</li><li><i aria-hidden="true" class="fa-regular fa-clock w-4 text-slate-400"></i>7 日 / 30 日 / 90 日 / N 年</li><li><i aria-hidden="true" class="fa-solid fa-file-export w-4 text-slate-400"></i>导出须审批</li></ul></div>
        <div class="rounded-[28px] bg-white p-5 shadow-sm border-t-4 border-rose-400"><div class="flex items-center justify-between"><span class="text-xl font-bold text-rose-600">F4</span><span class="text-xs text-slate-500">高敏 · 39 项</span></div><ul class="mt-3 space-y-1.5 text-xs text-slate-600"><li><i aria-hidden="true" class="fa-regular fa-eye w-4 text-slate-400"></i>最高等级，授权 + 脱敏查看</li><li><i aria-hidden="true" class="fa-regular fa-clock w-4 text-slate-400"></i>7 日 / 30 日 / 90 日 / N 年</li><li><i aria-hidden="true" class="fa-solid fa-file-export w-4 text-slate-400"></i>导出须审批</li></ul></div>
      </section>

 <DataList v-bind="resources.levels"/>
</main>
</template>
