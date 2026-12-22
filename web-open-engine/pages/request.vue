<!--
[INPUT]: resources 提供请求头列与样例。
[OUTPUT]: 请求头检索与业务操作。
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
 <div class="panel flex flex-wrap gap-3 items-center"><i aria-hidden="true" class="fa-solid fa-plug rounded-2xl p-4 bg-brand-50 text-brand-600"></i><div class="mr-auto"><p class="text-xs text-slate-500">请求头 · 本地演示</p><h1 class="text-2xl font-semibold">门店销售汇总接口</h1></div></div>
<section id="method" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-6">
            <h2 class="font-semibold text-slate-900">请求方法与路径</h2>
            <div class="mt-4 grid grid-cols-2 gap-3">
              <button class="text-left p-4 rounded-2xl" @click.stop="ui.method='GET'" :class="ui.method==='GET'?'bg-brand-50 ring-2 ring-brand-500':'border border-slate-200'"><span class="text-[11px] font-bold font-mono px-2 py-1 rounded-lg bg-aqua-500 text-white">GET</span><div class="text-xs text-slate-500 mt-2">适合简单参数，通过 Query 传递</div></button>
              <button class="text-left p-4 rounded-2xl" @click.stop="ui.method='POST'" :class="ui.method==='POST'?'bg-brand-50 ring-2 ring-brand-500':'border border-slate-200'"><span class="text-[11px] font-bold font-mono px-2 py-1 rounded-lg bg-coral-500 text-white">POST</span><div class="text-xs text-slate-700 mt-2">门店列表为数组，需要对象和嵌套条件，选择 POST</div></button>
            </div>
            <div class="mt-4 flex items-center h-12 rounded-2xl bg-canvas/60 overflow-hidden font-mono text-sm">
              <span class="h-full px-4 flex items-center bg-canvas text-slate-500 text-xs">https://dataapi.intra.corp</span>
              <span class="px-3 text-slate-800">{{ui.path}}</span>
            </div>
            <div class="mt-4 grid grid-cols-1 md:grid-cols-2 gap-3 text-sm">
              <div class="p-4 rounded-2xl bg-emerald-50 flex items-center gap-3"><i aria-hidden="true" class="fa-solid fa-network-wired text-emerald-600"></i><div><div class="font-medium text-slate-900">内网服务</div><div class="text-[11px] text-slate-500">首版仅内网，调用方需可访问内网地址</div></div><span class="ml-auto w-10 h-6 rounded-full bg-emerald-500 relative"><span class="absolute right-1 top-1 w-4 h-4 rounded-full bg-white"></span></span></div>
              <div class="p-4 rounded-2xl bg-canvas/50 flex items-center gap-3 text-slate-400"><i aria-hidden="true" class="fa-solid fa-globe"></i><div><div class="font-medium">外部接入</div><div class="text-[11px]">外网链路开通后启用</div></div><span class="ml-auto w-10 h-6 rounded-full bg-slate-200 relative"><span class="absolute left-1 top-1 w-4 h-4 rounded-full bg-white"></span></span></div>
            </div>
          </section>
<aside id="sample" class="self-start space-y-5">
          <section class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
            <div class="flex items-center justify-between mb-3"><h2 class="font-semibold text-slate-900">Body 示例</h2><span class="text-[11px] text-slate-400">application/json</span></div>
<pre class="text-[12px] leading-relaxed font-mono bg-slate-900 text-slate-100 rounded-2xl p-4 overflow-x-auto">{
  <span class="text-brand-200">"storeIds"</span>: [<span class="text-amber-300">"SH001"</span>, <span class="text-amber-300">"HZ014"</span>],
  <span class="text-brand-200">"dateRange"</span>: {
    <span class="text-brand-200">"start"</span>: <span class="text-amber-300">"2025-05-19"</span>,
    <span class="text-brand-200">"end"</span>: <span class="text-amber-300">"2025-06-17"</span>
  },
  <span class="text-brand-200">"groupBy"</span>: <span class="text-amber-300">"store"</span>
}</pre>
          </section>
          <section class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
            <h2 class="font-semibold text-slate-900">请求示例</h2>
<pre class="mt-3 text-[11px] leading-relaxed font-mono bg-canvas/60 text-slate-700 rounded-2xl p-4 overflow-x-auto">curl -X {{ui.method}} \
  https://dataapi.intra.corp{{ui.path}} \
  -H "Authorization: Bearer $APP_TOKEN" \
  -H "Content-Type: application/json" \
  -d @body.json</pre>
          </section>
        </aside>

 <label class="block panel">接口路径<input class="field" v-model="ui.path"><button class="primary">保存草稿</button> <a href="#/api" class="minor">下一步 · 参数编排</a></label><DataList v-bind="resources.request"/>
</main>
</template>
