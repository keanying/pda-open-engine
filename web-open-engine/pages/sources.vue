<!--
[INPUT]: UX Pilot 的数据源管理设计和工作区交互。
[OUTPUT]: 数据源管理页面。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="flex flex-wrap items-end justify-between gap-3 px-1">
        <div>
          <div class="text-xs text-slate-400">PDT 标签中心 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 资产组织</div>
          <h1 class="text-2xl font-semibold text-slate-900 mt-1">数据源管理</h1>
          <p class="text-sm text-slate-500 mt-1">登记来源、测试连接、采集元数据、核对结构变化。</p>
        </div>
        <button class="h-10 px-4 rounded-2xl bg-brand-500 text-white text-sm font-medium shadow-sm shadow-brand-500/30"><i aria-hidden="true" class="fa-solid fa-plus mr-2"></i>登记数据源</button>
      </div>
      <section id="stats" class="grid grid-cols-2 md:grid-cols-4 gap-4">
        <div class="rounded-[24px] bg-white p-5 shadow-sm shadow-slate-900/[0.04]"><div class="text-sm text-slate-500">数据源</div><div class="mt-2 text-2xl font-semibold text-slate-900">12</div></div>
        <div class="rounded-[24px] bg-white p-5 shadow-sm shadow-slate-900/[0.04]"><div class="text-sm text-slate-500">连接正常</div><div class="mt-2 text-2xl font-semibold text-emerald-600">11</div></div>
        <div class="rounded-[24px] bg-coral-500 text-white p-5 shadow-lg shadow-coral-500/25"><div class="text-sm text-white/85">连接异常</div><div class="mt-2 text-2xl font-semibold">1</div></div>
        <div class="rounded-[24px] bg-white p-5 shadow-sm shadow-slate-900/[0.04]"><div class="text-sm text-slate-500">今日采集表</div><div class="mt-2 text-2xl font-semibold text-slate-900">1,284</div></div>
      </section>
      <div class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_340px] gap-5">
        <section id="source-table" class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden self-start">
          <div class="flex flex-wrap items-center gap-2 px-5 pt-5 pb-4">
            <span class="text-xs px-3 py-1.5 rounded-full bg-brand-500 text-white">全部</span>
            <span class="text-xs px-3 py-1.5 rounded-full bg-canvas/70 text-slate-600">Hive</span>
            <span class="text-xs px-3 py-1.5 rounded-full bg-canvas/70 text-slate-600">MySQL</span>
            <span class="text-xs px-3 py-1.5 rounded-full bg-canvas/70 text-slate-600">ClickHouse</span>
            <span class="text-xs px-3 py-1.5 rounded-full bg-canvas/70 text-slate-600">Oracle</span>
          </div>
          <div class="overflow-x-auto">
            <table class="w-full text-sm min-w-[700px]">
              <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100 whitespace-nowrap"><th class="font-medium px-5 py-2.5">数据源</th><th class="font-medium px-3 py-2.5">类型</th><th class="font-medium px-3 py-2.5">连接</th><th class="font-medium px-3 py-2.5">最近采集</th><th class="font-medium px-3 py-2.5">结构变化</th><th class="font-medium px-5 py-2.5 text-right">操作</th></tr></thead>
              <tbody class="divide-y divide-slate-100">
                <tr class="bg-brand-50/60"><td class="px-5 py-3.5 border-l-4 border-brand-500"><div class="font-semibold text-slate-900">订单数仓</div><div class="text-[11px] font-mono text-slate-400 whitespace-nowrap">hive://dw-prod:10000/dwd</div></td><td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-amber-50 text-amber-700">Hive</span></td><td class="px-3 py-3.5"><span class="text-[11px] text-emerald-600 whitespace-nowrap"><i aria-hidden="true" class="fa-solid fa-circle text-[7px] mr-1"></i>正常 · 42ms</span></td><td class="px-3 py-3.5 text-xs text-slate-500 whitespace-nowrap">今天 05:30</td><td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-brand-100 text-brand-700 whitespace-nowrap">3 处待核对</span></td><td class="px-5 py-3.5 text-right whitespace-nowrap"><button class="text-xs text-brand-600 font-medium">采集</button></td></tr>
                <tr><td class="px-5 py-3.5"><div class="font-medium text-slate-900">会员中心库</div><div class="text-[11px] font-mono text-slate-400 whitespace-nowrap">mysql://member-ro:3306</div></td><td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-sky-50 text-sky-700">MySQL</span></td><td class="px-3 py-3.5"><span class="text-[11px] text-emerald-600 whitespace-nowrap"><i aria-hidden="true" class="fa-solid fa-circle text-[7px] mr-1"></i>正常 · 18ms</span></td><td class="px-3 py-3.5 text-xs text-slate-500 whitespace-nowrap">今天 05:10</td><td class="px-3 py-3.5 text-xs text-slate-400">无变化</td><td class="px-5 py-3.5 text-right whitespace-nowrap"><button class="text-xs text-brand-600 font-medium">采集</button></td></tr>
                <tr><td class="px-5 py-3.5"><div class="font-medium text-slate-900">实时分析库</div><div class="text-[11px] font-mono text-slate-400 whitespace-nowrap">ch://olap-01:8123</div></td><td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-violet-50 text-violet-700">ClickHouse</span></td><td class="px-3 py-3.5"><span class="text-[11px] text-emerald-600 whitespace-nowrap"><i aria-hidden="true" class="fa-solid fa-circle text-[7px] mr-1"></i>正常 · 9ms</span></td><td class="px-3 py-3.5 text-xs text-slate-500 whitespace-nowrap">今天 04:50</td><td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-brand-100 text-brand-700 whitespace-nowrap">1 处待核对</span></td><td class="px-5 py-3.5 text-right whitespace-nowrap"><button class="text-xs text-brand-600 font-medium">采集</button></td></tr>
                <tr class="bg-coral-50/40"><td class="px-5 py-3.5"><div class="font-medium text-slate-900">供应链 ERP</div><div class="text-[11px] font-mono text-slate-400 whitespace-nowrap">oracle://erp-scm:1521</div></td><td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-rose-50 text-rose-600">Oracle</span></td><td class="px-3 py-3.5"><span class="text-[11px] text-coral-500 whitespace-nowrap"><i aria-hidden="true" class="fa-solid fa-circle text-[7px] mr-1"></i>超时</span></td><td class="px-3 py-3.5 text-xs text-slate-500 whitespace-nowrap">昨天 05:00</td><td class="px-3 py-3.5 text-xs text-slate-400">—</td><td class="px-5 py-3.5 text-right whitespace-nowrap"><button class="text-xs text-coral-500 font-medium">重新测试</button></td></tr>
                <tr><td class="px-5 py-3.5"><div class="font-medium text-slate-900">门店 POS 库</div><div class="text-[11px] font-mono text-slate-400 whitespace-nowrap">mysql://pos-ro:3306</div></td><td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-sky-50 text-sky-700">MySQL</span></td><td class="px-3 py-3.5"><span class="text-[11px] text-emerald-600 whitespace-nowrap"><i aria-hidden="true" class="fa-solid fa-circle text-[7px] mr-1"></i>正常 · 26ms</span></td><td class="px-3 py-3.5 text-xs text-slate-500 whitespace-nowrap">今天 05:20</td><td class="px-3 py-3.5 text-xs text-slate-400">无变化</td><td class="px-5 py-3.5 text-right whitespace-nowrap"><button class="text-xs text-brand-600 font-medium">采集</button></td></tr>
              </tbody>
            </table>
          </div>
        </section>
        <aside id="source-detail" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5 self-start space-y-4">
          <div class="flex items-center gap-3"><span class="w-11 h-11 rounded-2xl bg-amber-400 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-database"></i></span><div><div class="font-semibold text-slate-900">订单数仓</div><div class="text-[11px] text-slate-500">Hive · 只读账号 dw_reader</div></div></div>
          <div class="grid grid-cols-2 gap-2 text-xs">
            <div class="p-3 rounded-2xl bg-canvas/50"><div class="text-slate-500">库 / 表</div><div class="font-semibold text-slate-900 mt-0.5">3 / 214</div></div>
            <div class="p-3 rounded-2xl bg-canvas/50"><div class="text-slate-500">采集周期</div><div class="font-semibold text-slate-900 mt-0.5">每日 05:30</div></div>
          </div>
          <div class="grid grid-cols-2 gap-2">
            <button class="h-10 rounded-2xl bg-brand-50 text-brand-600 text-sm font-medium"><i aria-hidden="true" class="fa-solid fa-plug-circle-check mr-1.5"></i>测试连接</button>
            <button class="h-10 rounded-2xl bg-brand-500 text-white text-sm font-medium"><i aria-hidden="true" class="fa-solid fa-arrows-rotate mr-1.5"></i>采集元数据</button>
          </div>
          <div>
            <div class="text-xs font-medium text-slate-500 mb-2">结构变化 · 待核对</div>
            <ul class="space-y-2">
              <li class="p-3 rounded-2xl border border-slate-100"><div class="flex items-center gap-2 text-sm"><span class="text-[10px] px-1.5 py-0.5 rounded bg-emerald-50 text-emerald-700">新增</span><span class="font-mono text-slate-800">coupon_amt</span></div><div class="text-[11px] text-slate-500 mt-1">dwd_order_detail · DECIMAL(18,2)</div></li>
              <li class="p-3 rounded-2xl border border-slate-100"><div class="flex items-center gap-2 text-sm"><span class="text-[10px] px-1.5 py-0.5 rounded bg-amber-50 text-amber-700">变更</span><span class="font-mono text-slate-800">store_code</span></div><div class="text-[11px] text-slate-500 mt-1">VARCHAR(16) → VARCHAR(32)</div></li>
              <li class="p-3 rounded-2xl border border-slate-100"><div class="flex items-center gap-2 text-sm"><span class="text-[10px] px-1.5 py-0.5 rounded bg-rose-50 text-rose-600">删除</span><span class="font-mono text-slate-800">old_pay_flag</span></div><div class="text-[11px] text-coral-500 mt-1">被 1 个标签引用，需先处理</div></li>
            </ul>
          </div>
          <a href="#/models" class="block text-center h-10 leading-10 rounded-2xl bg-canvas/70 text-sm text-slate-700">同步到模型字段</a>
        </aside>
      </div>
    </main>
</template>
