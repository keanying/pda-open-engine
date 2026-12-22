<!--
[INPUT]: UX Pilot 的结果分析设计和工作区交互。
[OUTPUT]: 结果分析页面。
[POS]: PDQ 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="flex flex-wrap items-end justify-between gap-3 px-1">
        <div>
          <div class="text-xs text-slate-400">PDQ 即席分析 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 分析</div>
          <h1 class="text-2xl font-semibold text-slate-900 mt-1">结果分析 · 门店支付人数趋势</h1>
          <div class="mt-2 flex flex-wrap gap-2 text-[11px]">
            <span class="px-2.5 py-1 rounded-full bg-white text-slate-600">1,284 行</span>
            <span class="px-2.5 py-1 rounded-full bg-white text-slate-600">数据截至 06-17</span>
            <span class="px-2.5 py-1 rounded-full bg-white text-slate-600">耗时 1.6s</span>
            <span class="px-2.5 py-1 rounded-full bg-violet-50 text-violet-700"><i aria-hidden="true" class="fa-solid fa-eye-slash mr-1"></i>店长手机号已脱敏</span>
          </div>
        </div>
        <div class="flex gap-2"><a href="#/plans" class="h-10 px-4 rounded-2xl bg-white text-sm text-slate-700 flex items-center"><i aria-hidden="true" class="fa-regular fa-bookmark mr-2 text-brand-500"></i>保存方案</a><a href="#/export" class="h-10 px-4 rounded-2xl bg-coral-500 text-white text-sm font-medium flex items-center shadow-sm shadow-coral-500/30"><i aria-hidden="true" class="fa-solid fa-file-export mr-2"></i>申请导出</a></div>
      </div>
      <section id="toolbar" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-4 flex flex-wrap items-center gap-3">
        <div class="flex p-1 rounded-2xl bg-canvas/70 text-sm"><button class="px-4 h-9 rounded-xl text-slate-500"><i aria-hidden="true" class="fa-solid fa-table mr-1.5"></i>表格</button><button class="px-4 h-9 rounded-xl bg-white shadow-sm font-semibold text-brand-600"><i aria-hidden="true" class="fa-solid fa-chart-line mr-1.5"></i>图表</button></div>
        <div class="flex gap-1.5 text-xs"><span class="px-3 py-1.5 rounded-full bg-brand-500 text-white">折线</span><span class="px-3 py-1.5 rounded-full bg-canvas/70 text-slate-600">柱状</span><span class="px-3 py-1.5 rounded-full bg-canvas/70 text-slate-600">面积</span></div>
        <div class="ml-auto flex gap-2"><button class="h-9 px-3 rounded-xl bg-canvas/70 text-xs text-slate-600"><i aria-hidden="true" class="fa-solid fa-filter mr-1"></i>门店：3 家</button><button class="h-9 px-3 rounded-xl bg-canvas/70 text-xs text-slate-600"><i aria-hidden="true" class="fa-solid fa-arrow-down-wide-short mr-1"></i>支付日期 升序</button></div>
      </section>
      <div class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_280px] gap-5">
        <div class="min-w-0 space-y-5">
          <section class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
            <div class="flex items-center justify-between"><h2 class="font-semibold text-slate-900">支付人数 · 按日</h2><div class="flex gap-3 text-xs text-slate-500"><span><span class="inline-block w-2.5 h-2.5 rounded-full bg-brand-500 mr-1"></span>南京西路旗舰店</span><span><span class="inline-block w-2.5 h-2.5 rounded-full bg-aqua-400 mr-1"></span>湖滨银泰店</span><span><span class="inline-block w-2.5 h-2.5 rounded-full bg-coral-500 mr-1"></span>新街口店</span></div></div>
            <div id="chart-res" class="h-[300px] mt-2"></div>
          </section>
          <section class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden">
            <div class="overflow-x-auto">
              <table class="w-full text-sm min-w-[600px]">
                <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-b border-slate-100 whitespace-nowrap"><th class="font-medium px-5 py-3">门店 <i aria-hidden="true" class="fa-solid fa-filter text-[9px] text-brand-500 ml-1"></i></th><th class="font-medium px-3 py-3">支付日期 <i aria-hidden="true" class="fa-solid fa-arrow-up text-[9px] text-brand-500 ml-1"></i></th><th class="font-medium px-3 py-3">店长手机号</th><th class="font-medium px-5 py-3 text-right">支付人数 <i aria-hidden="true" class="fa-solid fa-sort text-[9px] text-slate-300 ml-1"></i></th></tr></thead>
                <tbody class="divide-y divide-slate-100 text-[13px]">
                  <tr><td class="px-5 py-2.5">南京西路旗舰店</td><td class="px-3 py-2.5 font-mono text-slate-500">06-15</td><td class="px-3 py-2.5 font-mono text-violet-600">139****2218</td><td class="px-5 py-2.5 text-right font-mono">2,402</td></tr>
                  <tr><td class="px-5 py-2.5">湖滨银泰店</td><td class="px-3 py-2.5 font-mono text-slate-500">06-15</td><td class="px-3 py-2.5 font-mono text-violet-600">136****0571</td><td class="px-5 py-2.5 text-right font-mono">1,958</td></tr>
                  <tr><td class="px-5 py-2.5">新街口店</td><td class="px-3 py-2.5 font-mono text-slate-500">06-15</td><td class="px-3 py-2.5 font-mono text-violet-600">135****7781</td><td class="px-5 py-2.5 text-right font-mono">1,702</td></tr>
                  <tr><td class="px-5 py-2.5">南京西路旗舰店</td><td class="px-3 py-2.5 font-mono text-slate-500">06-16</td><td class="px-3 py-2.5 font-mono text-violet-600">139****2218</td><td class="px-5 py-2.5 text-right font-mono">2,388</td></tr>
                </tbody>
              </table>
            </div>
          </section>
        </div>
        <aside class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5 self-start">
          <h2 class="font-semibold text-slate-900">字段设置</h2>
          <ul class="mt-3 space-y-2 text-sm">
            <li class="flex items-center justify-between p-2.5 rounded-xl bg-canvas/50"><span>门店</span><i aria-hidden="true" class="fa-solid fa-eye text-brand-500 text-xs"></i></li>
            <li class="flex items-center justify-between p-2.5 rounded-xl bg-canvas/50"><span>支付日期</span><i aria-hidden="true" class="fa-solid fa-eye text-brand-500 text-xs"></i></li>
            <li class="flex items-center justify-between p-2.5 rounded-xl bg-violet-50"><span>店长手机号</span><span class="text-[10px] text-violet-700">脱敏</span></li>
            <li class="flex items-center justify-between p-2.5 rounded-xl bg-canvas/50"><span>支付人数</span><i aria-hidden="true" class="fa-solid fa-eye text-brand-500 text-xs"></i></li>
            <li class="flex items-center justify-between p-2.5 rounded-xl text-slate-400"><span>城市</span><i aria-hidden="true" class="fa-solid fa-eye-slash text-xs"></i></li>
          </ul>
          <p class="mt-4 text-[11px] text-slate-500 leading-relaxed">脱敏字段需在 PDS 单独申请明文权限；导出时同样保持脱敏。</p>
        </aside>
      </div>
    </main>
</template>
