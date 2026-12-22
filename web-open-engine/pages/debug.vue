<!--
[INPUT]: UX Pilot 的接口调试设计和工作区交互。
[OUTPUT]: 接口调试页面。
[POS]: PDD 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <section id="page-head" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] px-6 py-5">
        <div class="flex flex-col md:flex-row md:items-center gap-3 md:justify-between">
          <div>
            <div class="text-xs text-slate-400">PDD 数据服务 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 创建 API</div>
            <div class="flex flex-wrap items-center gap-2 mt-0.5"><h1 class="text-xl font-semibold text-slate-900">门店销售汇总接口 · 接口调试</h1><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100 text-slate-600">草稿 · v0.3</span></div>
          </div>
          <div class="flex gap-2"><button class="h-10 px-4 rounded-2xl bg-canvas/70 text-sm text-slate-700">保存草稿</button><a href="#/release" class="h-10 px-4 rounded-2xl bg-brand-500 text-white text-sm font-medium flex items-center shadow-sm shadow-brand-500/30">提交测试<i aria-hidden="true" class="fa-solid fa-arrow-right ml-2"></i></a></div>
        </div>
        <ol class="mt-5 grid grid-cols-3 md:grid-cols-6 gap-2">
          <li class="flex items-center gap-2 p-2.5 rounded-2xl bg-emerald-50"><span class="w-7 h-7 rounded-full bg-emerald-500 text-white flex items-center justify-center text-xs shrink-0"><i aria-hidden="true" class="fa-solid fa-check"></i></span><span class="text-xs font-medium text-emerald-800 truncate">选择来源</span></li>
          <a href="#/request" class="flex items-center gap-2 p-2.5 rounded-2xl bg-emerald-50"><span class="w-7 h-7 rounded-full bg-emerald-500 text-white flex items-center justify-center text-xs shrink-0"><i aria-hidden="true" class="fa-solid fa-check"></i></span><span class="text-xs font-medium text-emerald-800 truncate">请求配置</span></a>
          <a href="#/api" class="flex items-center gap-2 p-2.5 rounded-2xl bg-emerald-50"><span class="w-7 h-7 rounded-full bg-emerald-500 text-white flex items-center justify-center text-xs shrink-0"><i aria-hidden="true" class="fa-solid fa-check"></i></span><span class="text-xs font-medium text-emerald-800 truncate">参数编排</span></a>
          <a href="#/response" class="flex items-center gap-2 p-2.5 rounded-2xl bg-emerald-50"><span class="w-7 h-7 rounded-full bg-emerald-500 text-white flex items-center justify-center text-xs shrink-0"><i aria-hidden="true" class="fa-solid fa-check"></i></span><span class="text-xs font-medium text-emerald-800 truncate">返回配置</span></a>
          <li class="flex items-center gap-2 p-2.5 rounded-2xl bg-brand-500 shadow-md shadow-brand-500/25"><span class="w-7 h-7 rounded-full bg-white text-brand-600 flex items-center justify-center text-xs font-bold shrink-0">5</span><span class="text-xs font-semibold text-white truncate">接口调试</span></li>
          <a href="#/release" class="flex items-center gap-2 p-2.5 rounded-2xl bg-canvas/60"><span class="w-7 h-7 rounded-full bg-white text-slate-500 flex items-center justify-center text-xs font-semibold shrink-0">6</span><span class="text-xs text-slate-500 truncate">发布</span></a>
        </ol>
      </section>
      <section id="identity" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-4 flex flex-wrap items-center gap-3">
        <span class="text-xs text-slate-500 pl-2">调用身份</span>
        <div class="flex p-1 rounded-2xl bg-canvas/70 text-sm"><button class="px-4 h-9 rounded-xl text-slate-500"><i aria-hidden="true" class="fa-solid fa-user-gear mr-1.5"></i>开发者</button><button class="px-4 h-9 rounded-xl bg-white shadow-sm font-semibold text-brand-600"><i aria-hidden="true" class="fa-solid fa-cube mr-1.5"></i>模拟：运营看板应用</button></div>
        <span class="text-xs px-3 py-1.5 rounded-full bg-emerald-50 text-emerald-700"><i aria-hidden="true" class="fa-solid fa-flask mr-1"></i>测试环境 · 内网</span>
        <button class="ml-auto h-10 px-5 rounded-2xl bg-brand-500 text-white text-sm font-semibold shadow-sm shadow-brand-500/30"><i aria-hidden="true" class="fa-solid fa-paper-plane mr-2"></i>发送</button>
      </section>
      <div class="grid grid-cols-1 xl:grid-cols-2 gap-5">
        <section id="request" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
          <div class="flex items-center gap-2"><span class="text-[10px] font-bold font-mono px-2 py-1 rounded-lg bg-coral-500 text-white">POST</span><span class="font-mono text-sm text-slate-700 truncate">/api/v1/sales/store-summary</span></div>
          <div class="mt-4 grid grid-cols-2 gap-3 text-sm">
            <label class="block"><span class="text-xs text-slate-500">storeIds</span><div class="mt-1 h-10 px-3 rounded-xl bg-canvas/60 flex items-center font-mono text-xs">SH001, HZ014, NJ007</div></label>
            <label class="block"><span class="text-xs text-slate-500">dateRange</span><div class="mt-1 h-10 px-3 rounded-xl bg-canvas/60 flex items-center font-mono text-xs">05-19 ~ 06-17</div></label>
            <label class="block"><span class="text-xs text-slate-500">groupBy</span><div class="mt-1 h-10 px-3 rounded-xl bg-canvas/60 flex items-center font-mono text-xs">store</div></label>
            <label class="block"><span class="text-xs text-slate-500">pageSize</span><div class="mt-1 h-10 px-3 rounded-xl bg-canvas/60 flex items-center font-mono text-xs">100</div></label>
          </div>
<pre class="mt-4 text-[11.5px] leading-relaxed font-mono bg-slate-900 text-slate-100 rounded-2xl p-4 overflow-x-auto">{
  <span class="text-brand-200">"storeIds"</span>: [<span class="text-amber-300">"SH001"</span>, <span class="text-amber-300">"HZ014"</span>, <span class="text-amber-300">"NJ007"</span>],
  <span class="text-brand-200">"dateRange"</span>: { <span class="text-brand-200">"start"</span>: <span class="text-amber-300">"2025-05-19"</span>, <span class="text-brand-200">"end"</span>: <span class="text-amber-300">"2025-06-17"</span> },
  <span class="text-brand-200">"groupBy"</span>: <span class="text-amber-300">"store"</span>
}</pre>
        </section>
        <section id="response" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
          <div class="flex flex-wrap items-center gap-2">
            <div class="flex p-1 rounded-xl bg-canvas/70 text-xs"><button class="px-3 h-7 rounded-lg bg-white shadow-sm font-medium">响应体</button><button class="px-3 h-7 rounded-lg text-slate-500">响应头</button><button class="px-3 h-7 rounded-lg text-slate-500">耗时</button></div>
            <span class="ml-auto text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700 font-mono">200 OK</span><span class="text-[11px] font-mono text-slate-500">182 ms</span>
          </div>
<pre class="mt-4 text-[11.5px] leading-relaxed font-mono bg-canvas/60 text-slate-700 rounded-2xl p-4 overflow-x-auto">{
  <span class="text-brand-600">"total"</span>: 2,
  <span class="text-brand-600">"data"</span>: [
    { <span class="text-brand-600">"storeId"</span>: <span class="text-emerald-700">"SH001"</span>, <span class="text-brand-600">"payAmount"</span>: 3862140.50, <span class="text-brand-600">"payUsers"</span>: 61204 },
    { <span class="text-brand-600">"storeId"</span>: <span class="text-emerald-700">"HZ014"</span>, <span class="text-brand-600">"payAmount"</span>: 2511870.20, <span class="text-brand-600">"payUsers"</span>: 41633 }
  ],
  <span class="text-coral-500">"omitted"</span>: [<span class="text-coral-500">"NJ007"</span>]   <span class="text-slate-400">// 应用无该门店授权</span>
}</pre>
          <div class="mt-4 space-y-1.5 text-xs">
            <div class="flex items-center gap-2"><span class="w-16 text-slate-500">鉴权</span><div class="flex-1 h-2 rounded-full bg-slate-100"><div class="h-2 rounded-full bg-brand-500 w-[8%]"></div></div><span class="w-12 text-right font-mono">14ms</span></div>
            <div class="flex items-center gap-2"><span class="w-16 text-slate-500">参数校验</span><div class="flex-1 h-2 rounded-full bg-slate-100"><div class="h-2 rounded-full bg-aqua-400 w-[4%]"></div></div><span class="w-12 text-right font-mono">6ms</span></div>
            <div class="flex items-center gap-2"><span class="w-16 text-slate-500">查询</span><div class="flex-1 h-2 rounded-full bg-slate-100"><div class="h-2 rounded-full bg-[#5A8DF0] w-[82%]"></div></div><span class="w-12 text-right font-mono">150ms</span></div>
            <div class="flex items-center gap-2"><span class="w-16 text-slate-500">脱敏</span><div class="flex-1 h-2 rounded-full bg-slate-100"><div class="h-2 rounded-full bg-violet-400 w-[6%]"></div></div><span class="w-12 text-right font-mono">12ms</span></div>
          </div>
        </section>
      </div>
      <div class="grid grid-cols-1 xl:grid-cols-2 gap-5">
        <section class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
          <h2 class="font-semibold text-slate-900">权限与脱敏效果对比</h2>
          <table class="mt-4 w-full text-sm">
            <thead><tr class="text-left text-xs text-slate-500"><th class="font-medium py-2">字段 / 范围</th><th class="font-medium py-2">开发者</th><th class="font-medium py-2">运营看板应用</th></tr></thead>
            <tbody class="divide-y divide-slate-100 text-xs">
              <tr><td class="py-2.5 font-mono">payAmount</td><td class="py-2.5 text-emerald-600">可见</td><td class="py-2.5 text-emerald-600">可见</td></tr>
              <tr><td class="py-2.5 font-mono">managerMobile</td><td class="py-2.5 text-violet-600 font-mono">139****2218</td><td class="py-2.5 text-slate-400">不返回</td></tr>
              <tr><td class="py-2.5">门店 NJ007</td><td class="py-2.5 text-emerald-600">可见</td><td class="py-2.5 text-coral-500">无授权 · 剔除</td></tr>
            </tbody>
          </table>
        </section>
        <section class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
          <h2 class="font-semibold text-slate-900">校验与历史</h2>
          <ul class="mt-4 space-y-2 text-xs">
            <li class="flex gap-2 p-3 rounded-2xl bg-emerald-50"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500 mt-0.5"></i>与 PDQ 方案同快照、同指标版本、同筛选下门店汇总金额一致</li>
            <li class="flex gap-2 p-3 rounded-2xl bg-coral-50"><i aria-hidden="true" class="fa-solid fa-circle-xmark text-coral-500 mt-0.5"></i><span>09:12 · 400 RANGE_TOO_LONG：dateRange 跨度 120 天</span></li>
            <li class="flex gap-2 p-3 rounded-2xl bg-coral-50"><i aria-hidden="true" class="fa-solid fa-circle-xmark text-coral-500 mt-0.5"></i><span>09:08 · 403 NO_PERMISSION：模拟应用未订阅本接口</span></li>
          </ul>
        </section>
      </div>
    </main>
</template>
