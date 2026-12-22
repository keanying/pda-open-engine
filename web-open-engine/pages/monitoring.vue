<!--
[INPUT]: UX Pilot 的调用监控设计和工作区交互。
[OUTPUT]: 调用监控页面。
[POS]: PDD 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="flex flex-wrap items-end justify-between gap-3 px-1">
        <div>
          <div class="text-xs text-slate-400">PDD 数据服务 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 运行与治理</div>
          <h1 class="text-2xl font-semibold text-slate-900 mt-1">调用监控</h1>
        </div>
        <div class="flex flex-wrap gap-2 text-xs">
          <span class="h-10 px-3 rounded-2xl bg-white flex items-center">接口：门店支付金额日汇总 <i aria-hidden="true" class="fa-solid fa-chevron-down text-[9px] ml-2 text-slate-400"></i></span>
          <span class="h-10 px-3 rounded-2xl bg-white flex items-center">版本：v2</span>
          <span class="h-10 px-3 rounded-2xl bg-white flex items-center">应用：全部</span>
          <div class="flex p-1 rounded-2xl bg-white"><button class="px-3 h-8 rounded-xl bg-brand-500 text-white font-semibold">24 小时</button><button class="px-3 h-8 rounded-xl text-slate-500">7 日</button></div>
        </div>
      </div>
      <section class="grid grid-cols-2 xl:grid-cols-4 gap-4">
        <div class="rounded-[24px] bg-white p-5 shadow-sm"><div class="text-sm text-slate-500">调用量</div><div class="mt-2 text-2xl font-semibold text-slate-900">2.41M</div><div class="text-xs text-emerald-600 mt-0.5">↑ 6.2%</div></div>
        <div class="rounded-[24px] bg-white p-5 shadow-sm"><div class="text-sm text-slate-500">成功率</div><div class="mt-2 text-2xl font-semibold text-slate-900">99.92%</div><div class="text-xs text-slate-500 mt-0.5">SLA 99.9%</div></div>
        <div class="rounded-[24px] bg-coral-500 text-white p-5 shadow-lg shadow-coral-500/25"><div class="text-sm text-white/85">P95 耗时</div><div class="mt-2 text-2xl font-semibold">860 ms</div><div class="text-xs text-white/80 mt-0.5">07:00 起升高 · 阈值 500ms</div></div>
        <div class="rounded-[24px] bg-white p-5 shadow-sm"><div class="text-sm text-slate-500">异常请求</div><div class="mt-2 text-2xl font-semibold text-slate-900">1,928</div><div class="text-xs text-slate-500 mt-0.5">403 占 61%</div></div>
      </section>
      <section class="grid grid-cols-1 xl:grid-cols-2 gap-5">
        <div class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5"><div class="flex items-center justify-between"><h2 class="font-semibold text-slate-900">调用量与成功率</h2><div class="flex gap-3 text-xs text-slate-500"><span><span class="inline-block w-2.5 h-2.5 rounded-sm bg-brand-500 mr-1"></span>调用量</span><span><span class="inline-block w-2.5 h-2.5 rounded-full bg-emerald-500 mr-1"></span>成功率</span></div></div><div id="chart-calls" class="h-[260px] mt-2"></div></div>
        <div class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5"><div class="flex items-center justify-between"><h2 class="font-semibold text-slate-900">响应耗时</h2><div class="flex gap-3 text-xs text-slate-500"><span><span class="inline-block w-2.5 h-2.5 rounded-full bg-aqua-400 mr-1"></span>P50</span><span><span class="inline-block w-2.5 h-2.5 rounded-full bg-coral-500 mr-1"></span>P95</span></div></div><div id="chart-latency" class="h-[260px] mt-2"></div></div>
      </section>
      <div class="grid grid-cols-1 xl:grid-cols-[300px_minmax(0,1fr)] gap-5">
        <section class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5 self-start">
          <h2 class="font-semibold text-slate-900">按应用</h2>
          <div class="mt-4 space-y-3 text-sm">
            <div><div class="flex justify-between"><span>运营看板应用</span><span class="font-mono text-slate-500">1.52M</span></div><div class="mt-1 h-2 rounded-full bg-slate-100"><div class="h-2 rounded-full bg-brand-500 w-[63%]"></div></div></div>
            <div><div class="flex justify-between"><span>营销触达平台</span><span class="font-mono text-slate-500">0.61M</span></div><div class="mt-1 h-2 rounded-full bg-slate-100"><div class="h-2 rounded-full bg-aqua-400 w-[25%]"></div></div></div>
            <div><div class="flex justify-between"><span>BI 报表</span><span class="font-mono text-slate-500">0.28M</span></div><div class="mt-1 h-2 rounded-full bg-slate-100"><div class="h-2 rounded-full bg-coral-400 w-[12%]"></div></div></div>
          </div>
        </section>
        <section class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden">
          <div class="px-6 pt-5 pb-4 flex items-center justify-between"><h2 class="font-semibold text-slate-900">异常记录</h2><span class="text-xs text-slate-400">可按请求编号在 PDS 追溯授权与访问</span></div>
          <div class="overflow-x-auto">
            <table class="w-full text-sm min-w-[680px]">
              <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100 whitespace-nowrap"><th class="font-medium px-6 py-2.5">时间</th><th class="font-medium px-3 py-2.5">请求编号</th><th class="font-medium px-3 py-2.5">应用</th><th class="font-medium px-3 py-2.5">状态</th><th class="font-medium px-6 py-2.5">原因</th></tr></thead>
              <tbody class="divide-y divide-slate-100 whitespace-nowrap text-xs">
                <tr><td class="px-6 py-3 text-slate-500">09:41:07</td><td class="px-3 py-3"><a href="#/audit" class="font-mono text-brand-600 hover:underline">req-a19c0e72</a></td><td class="px-3 py-3">营销触达平台</td><td class="px-3 py-3 font-mono text-coral-500">429</td><td class="px-6 py-3 text-slate-600">超出限流 200 QPS</td></tr>
                <tr><td class="px-6 py-3 text-slate-500">09:12:55</td><td class="px-3 py-3"><a href="#/audit" class="font-mono text-brand-600 hover:underline">req-55e01b9d</a></td><td class="px-3 py-3">BI 报表</td><td class="px-3 py-3 font-mono text-coral-500">403</td><td class="px-6 py-3 text-slate-600">请求门店 NJ007 不在授权范围</td></tr>
                <tr><td class="px-6 py-3 text-slate-500">07:22:31</td><td class="px-3 py-3"><a href="#/audit" class="font-mono text-brand-600 hover:underline">req-3c7d2a10</a></td><td class="px-3 py-3">运营看板应用</td><td class="px-3 py-3 font-mono text-coral-500">504</td><td class="px-6 py-3 text-slate-600">查询超时 3s（上游慢查询）</td></tr>
              </tbody>
            </table>
          </div>
        </section>
      </div>
    </main>
</template>
