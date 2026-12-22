<!--
[INPUT]: resources 提供参数列与样例。
[OUTPUT]: 参数检索与业务操作。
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
 <div class="panel flex flex-wrap gap-3 items-center"><i aria-hidden="true" class="fa-solid fa-plug rounded-2xl p-4 bg-brand-50 text-brand-600"></i><div class="mr-auto"><p class="text-xs text-slate-500">参数编排 · 本地演示</p><h1 class="text-2xl font-semibold">门店销售汇总接口</h1><p class="text-xs text-slate-500 mt-0.5">把外部参数映射到指标筛选项与模型条件；固定口径不可由调用方修改</p></div></div>
<div id="stepper" class="mt-5 grid grid-cols-3 md:grid-cols-6 gap-2">
 <a v-for="(text,key,index) in {endpoints:'选择来源',request:'请求配置',api:'参数编排',response:'返回配置',debug:'接口调试',release:'发布'}" :key="key" :href="'#/'+key" class="px-3 py-2 text-sm rounded-xl text-center" :class="key==='api'?'bg-brand-500 text-white':'bg-canvas/60 hover:bg-brand-50'">{{index+1}}　{{text}}</a>
</div>
<section id="request-summary" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
            <div class="flex flex-wrap items-center gap-3">
              <span class="h-9 px-3 rounded-xl bg-coral-500 text-white text-xs font-bold font-mono flex items-center">{{ui.method}}</span>
              <div class="flex-1 min-w-[220px] h-9 px-3 rounded-xl bg-canvas/60 font-mono text-sm text-slate-700 flex items-center truncate">{{ui.path}}</div>
              <span class="text-[11px] px-2.5 py-1 rounded-full bg-emerald-50 text-emerald-700"><i aria-hidden="true" class="fa-solid fa-network-wired mr-1"></i>内网服务</span>
              <span class="text-[11px] px-2.5 py-1 rounded-full bg-slate-100 text-slate-600">application/json</span>
              <span class="text-[11px] px-2.5 py-1 rounded-full bg-rose-50 text-rose-600"><i aria-hidden="true" class="fa-solid fa-key mr-1"></i>应用凭证认证</span>
            </div>
          </section>
<div class="panel"><a href="#/debug" class="minor">生成示例并调试</a></div>

 <button class="primary">保存草稿</button> <a class="minor" href="#/nested">复杂参数</a> <a class="minor" href="#/response">返回配置</a><DataList v-bind="resources.api"/>
</main>
</template>
