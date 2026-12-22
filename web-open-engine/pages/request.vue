<!--
[INPUT]: UX Pilot 的请求配置设计和工作区交互。
[OUTPUT]: 请求配置页面。
[POS]: PDD 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ui} from '../workspace'
</script>
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <section id="page-head" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] px-6 py-5">
        <div class="flex flex-col md:flex-row md:items-center gap-3 md:justify-between">
          <div>
            <div class="text-xs text-slate-400">PDD 数据服务 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 创建 API</div>
            <div class="flex flex-wrap items-center gap-2 mt-0.5"><h1 class="text-xl font-semibold text-slate-900">门店销售汇总接口</h1><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100 text-slate-600">草稿 · v0.3</span><span class="text-[11px] px-2 py-0.5 rounded-full bg-aqua-50 text-aqua-500"><i aria-hidden="true" class="fa-solid fa-link mr-1"></i>来源：PDQ 查询方案</span></div>
          </div>
          <div class="flex gap-2"><button class="h-10 px-4 rounded-2xl bg-canvas/70 text-sm text-slate-700">保存草稿</button><a href="#/api" class="h-10 px-4 rounded-2xl bg-brand-500 text-white text-sm font-medium flex items-center shadow-sm shadow-brand-500/30">下一步：参数编排<i aria-hidden="true" class="fa-solid fa-arrow-right ml-2"></i></a></div>
        </div>
        <ol class="mt-5 grid grid-cols-3 md:grid-cols-6 gap-2">
          <li class="flex items-center gap-2 p-2.5 rounded-2xl bg-emerald-50"><span class="w-7 h-7 rounded-full bg-emerald-500 text-white flex items-center justify-center text-xs shrink-0"><i aria-hidden="true" class="fa-solid fa-check"></i></span><span class="text-xs font-medium text-emerald-800 truncate">选择来源</span></li>
          <li class="flex items-center gap-2 p-2.5 rounded-2xl bg-brand-500 shadow-md shadow-brand-500/25"><span class="w-7 h-7 rounded-full bg-white text-brand-600 flex items-center justify-center text-xs font-bold shrink-0">2</span><span class="text-xs font-semibold text-white truncate">请求配置</span></li>
          <a href="#/api" class="flex items-center gap-2 p-2.5 rounded-2xl bg-canvas/60"><span class="w-7 h-7 rounded-full bg-white text-slate-500 flex items-center justify-center text-xs font-semibold shrink-0">3</span><span class="text-xs text-slate-500 truncate">参数编排</span></a>
          <a href="#/response" class="flex items-center gap-2 p-2.5 rounded-2xl bg-canvas/60"><span class="w-7 h-7 rounded-full bg-white text-slate-500 flex items-center justify-center text-xs font-semibold shrink-0">4</span><span class="text-xs text-slate-500 truncate">返回配置</span></a>
          <a href="#/debug" class="flex items-center gap-2 p-2.5 rounded-2xl bg-canvas/60"><span class="w-7 h-7 rounded-full bg-white text-slate-500 flex items-center justify-center text-xs font-semibold shrink-0">5</span><span class="text-xs text-slate-500 truncate">接口调试</span></a>
          <a href="#/release" class="flex items-center gap-2 p-2.5 rounded-2xl bg-canvas/60"><span class="w-7 h-7 rounded-full bg-white text-slate-500 flex items-center justify-center text-xs font-semibold shrink-0">6</span><span class="text-xs text-slate-500 truncate">发布</span></a>
        </ol>
      </section>
      <div class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_360px] gap-5">
        <div class="min-w-0 space-y-5">
          <section id="method" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-6">
            <h2 class="font-semibold text-slate-900">请求方法与路径</h2>
            <div class="mt-4 grid grid-cols-2 gap-3">
              <button class="text-left p-4 rounded-2xl" @click.stop="ui.method='GET'" :class="ui.method==='GET'?'bg-brand-50 ring-2 ring-brand-500':'border border-slate-200'"><span class="text-[11px] font-bold font-mono px-2 py-1 rounded-lg bg-aqua-500 text-white">GET</span><div class="text-xs text-slate-500 mt-2">适合简单参数，通过 Query 传递</div></button>
              <button class="text-left p-4 rounded-2xl" @click.stop="ui.method='POST'" :class="ui.method==='POST'?'bg-brand-50 ring-2 ring-brand-500':'border border-slate-200'"><span class="text-[11px] font-bold font-mono px-2 py-1 rounded-lg bg-coral-500 text-white">POST</span><div class="text-xs text-slate-700 mt-2">门店列表为数组，需要对象和嵌套条件，选择 POST</div></button>
            </div>
            <div class="mt-4 flex items-center h-12 rounded-2xl bg-canvas/60 overflow-hidden font-mono text-sm">
              <span class="h-full px-4 flex items-center bg-canvas text-slate-500 text-xs">https://dataapi.intra.corp/api/v1</span>
              <span class="px-3 text-slate-800">/sales/store-summary</span>
            </div>
            <div class="mt-4 grid grid-cols-1 md:grid-cols-2 gap-3 text-sm">
              <div class="p-4 rounded-2xl bg-emerald-50 flex items-center gap-3"><i aria-hidden="true" class="fa-solid fa-network-wired text-emerald-600"></i><div><div class="font-medium text-slate-900">内网服务</div><div class="text-[11px] text-slate-500">首版仅内网，调用方需可访问内网地址</div></div><span class="ml-auto w-10 h-6 rounded-full bg-emerald-500 relative"><span class="absolute right-1 top-1 w-4 h-4 rounded-full bg-white"></span></span></div>
              <div class="p-4 rounded-2xl bg-canvas/50 flex items-center gap-3 text-slate-400"><i aria-hidden="true" class="fa-solid fa-globe"></i><div><div class="font-medium">外部接入</div><div class="text-[11px]">外网链路开通后启用</div></div><span class="ml-auto w-10 h-6 rounded-full bg-slate-200 relative"><span class="absolute left-1 top-1 w-4 h-4 rounded-full bg-white"></span></span></div>
            </div>
          </section>
          <section id="headers" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden">
            <div class="flex items-center justify-between px-6 pt-5 pb-4"><h2 class="font-semibold text-slate-900">请求头</h2><button class="text-xs text-brand-600"><i aria-hidden="true" class="fa-solid fa-plus mr-1"></i>添加</button></div>
            <table class="w-full text-sm">
              <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100"><th class="font-medium px-6 py-2.5">名称</th><th class="font-medium px-3 py-2.5">必填</th><th class="font-medium px-6 py-2.5">说明</th></tr></thead>
              <tbody class="divide-y divide-slate-100">
                <tr><td class="px-6 py-3 font-mono text-[13px]">Authorization</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-coral-50 text-coral-500">必填</span></td><td class="px-6 py-3 text-xs text-slate-600">应用凭证（PDS 签发），<span class="font-mono">Bearer &lt;app_token&gt;</span></td></tr>
                <tr><td class="px-6 py-3 font-mono text-[13px]">Content-Type</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-coral-50 text-coral-500">必填</span></td><td class="px-6 py-3 text-xs text-slate-600 font-mono">application/json</td></tr>
                <tr><td class="px-6 py-3 font-mono text-[13px]">X-Request-Id</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100 text-slate-500">选填</span></td><td class="px-6 py-3 text-xs text-slate-600">调用方请求编号，用于关联调用监控与访问审计</td></tr>
              </tbody>
            </table>
          </section>
          <section id="query" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden">
            <div class="flex items-center justify-between px-6 pt-5 pb-4"><h2 class="font-semibold text-slate-900">Query 参数</h2><a href="#/api" class="text-xs text-brand-600">在参数编排中映射 →</a></div>
            <table class="w-full text-sm">
              <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100"><th class="font-medium px-6 py-2.5">参数</th><th class="font-medium px-3 py-2.5">类型</th><th class="font-medium px-6 py-2.5">默认</th></tr></thead>
              <tbody class="divide-y divide-slate-100">
                <tr><td class="px-6 py-3 font-mono text-[13px]">pageNo</td><td class="px-3 py-3 font-mono text-xs text-violet-700">int</td><td class="px-6 py-3 font-mono text-xs">1</td></tr>
                <tr><td class="px-6 py-3 font-mono text-[13px]">pageSize</td><td class="px-3 py-3 font-mono text-xs text-violet-700">int</td><td class="px-6 py-3 font-mono text-xs">100 · ≤ 500</td></tr>
              </tbody>
            </table>
          </section>
        </div>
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
  https://dataapi.intra.corp/api/v1/sales/store-summary \
  -H "Authorization: Bearer $APP_TOKEN" \
  -H "Content-Type: application/json" \
  -d @body.json</pre>
          </section>
        </aside>
      </div>
    </main>
</template>
