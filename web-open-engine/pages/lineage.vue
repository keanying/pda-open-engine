<!--
[INPUT]: UX Pilot 的资产血缘设计和工作区交互。
[OUTPUT]: 资产血缘页面。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="px-1">
        <div class="text-xs text-slate-400">PDT 标签中心 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 治理</div>
        <h1 class="text-2xl font-semibold text-slate-900 mt-1">资产血缘</h1>
        <p class="text-sm text-slate-500 mt-1">向上追溯来源，向下查看影响。变更前通知下游负责人。</p>
      </div>
      <section id="focus-bar" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-4 flex flex-wrap items-center gap-3">
        <div class="h-11 px-4 rounded-2xl bg-canvas/70 flex items-center gap-2 text-sm min-w-[240px]"><i aria-hidden="true" class="fa-solid fa-crosshairs text-brand-500"></i>中心资产：<span class="font-semibold">支付金额合计 v3</span></div>
        <div class="flex p-1 rounded-2xl bg-canvas/70 text-sm"><button class="px-3 h-9 rounded-xl text-slate-500">上游</button><button class="px-3 h-9 rounded-xl text-slate-500">下游</button><button class="px-3 h-9 rounded-xl bg-white shadow-sm font-semibold">全部</button></div>
        <div class="h-11 px-4 rounded-2xl bg-canvas/70 flex items-center text-sm">层级 2 <i aria-hidden="true" class="fa-solid fa-chevron-down text-[10px] ml-2 text-slate-400"></i></div>
        <div class="ml-auto flex gap-2"><button aria-label="查看操作" class="w-11 h-11 rounded-2xl bg-canvas/70 text-slate-500"><i aria-hidden="true" class="fa-solid fa-minus"></i></button><button aria-label="添加" class="w-11 h-11 rounded-2xl bg-canvas/70 text-slate-500"><i aria-hidden="true" class="fa-solid fa-plus"></i></button><button aria-label="查看操作" class="w-11 h-11 rounded-2xl bg-canvas/70 text-slate-500"><i aria-hidden="true" class="fa-solid fa-expand"></i></button></div>
      </section>
      <div class="grid grid-cols-1 2xl:grid-cols-[minmax(0,1fr)_320px] gap-5">
        <section id="graph" class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-6 overflow-x-auto">
          <div class="relative min-w-[900px]">
            <div class="grid grid-cols-5 gap-10 text-[11px] text-slate-400 mb-3"><div>数据源</div><div>模型字段</div><div class="text-center">中心标签</div><div>下游标签</div><div>消费方</div></div>
            <div class="relative grid grid-cols-5 gap-10 h-[420px]">
              <svg class="absolute inset-0 w-full h-full pointer-events-none" viewBox="0 0 1000 420" preserveAspectRatio="none">
                <g fill="none" stroke="#C4C6FB" stroke-width="2" vector-effect="non-scaling-stroke">
                  <path vector-effect="non-scaling-stroke" d="M170 210 C 189 210, 189 70, 207 70"></path><path vector-effect="non-scaling-stroke" d="M170 210 L 207 210"></path><path vector-effect="non-scaling-stroke" d="M170 210 C 189 210, 189 350, 207 350"></path>
                  <path vector-effect="non-scaling-stroke" d="M378 70 C 397 70, 397 210, 415 210"></path><path vector-effect="non-scaling-stroke" d="M378 210 L 415 210"></path><path vector-effect="non-scaling-stroke" d="M378 350 C 397 350, 397 210, 415 210"></path>
                </g>
                <g fill="none" stroke="#5D5FEF" stroke-width="2.5">
                  <path vector-effect="non-scaling-stroke" d="M586 210 C 604 210, 604 129, 622 129"></path><path vector-effect="non-scaling-stroke" d="M586 210 C 604 210, 604 291, 622 291"></path>
                  <path vector-effect="non-scaling-stroke" d="M793 129 C 811 129, 811 81, 829 81"></path><path vector-effect="non-scaling-stroke" d="M586 210 L 829 210"></path><path vector-effect="non-scaling-stroke" d="M793 291 C 811 291, 811 339, 829 339"></path>
                </g>
              </svg>
              <div class="flex flex-col justify-center">
                <div class="p-3 rounded-2xl bg-amber-50 border border-amber-200"><i aria-hidden="true" class="fa-solid fa-database text-amber-500"></i><div class="text-sm font-semibold mt-1">订单数仓</div><div class="text-[10px] text-slate-500">Hive · dwd</div></div>
              </div>
              <div class="flex flex-col justify-around">
                <div class="p-3 rounded-2xl bg-aqua-50 border border-aqua-400/30"><div class="text-[10px] text-slate-500">订单明细模型</div><div class="text-sm font-mono font-semibold">pay_amt</div></div>
                <div class="p-3 rounded-2xl bg-aqua-50 border border-aqua-400/30"><div class="text-[10px] text-slate-500">订单明细模型</div><div class="text-sm font-mono font-semibold">pay_status</div></div>
                <div class="p-3 rounded-2xl bg-aqua-50 border border-aqua-400/30"><div class="text-[10px] text-slate-500">订单明细模型</div><div class="text-sm font-mono font-semibold">pay_time</div></div>
              </div>
              <div class="flex flex-col justify-center">
                <div class="p-4 rounded-[22px] bg-brand-500 text-white text-center shadow-xl shadow-brand-500/30 ring-4 ring-brand-100"><i aria-hidden="true" class="fa-solid fa-tag"></i><div class="font-semibold mt-1">支付金额合计</div><div class="text-[10px] text-white/75">v3 · F2 · 统计标签</div></div>
              </div>
              <div class="flex flex-col justify-around py-12">
                <div class="p-3 rounded-2xl bg-brand-50 border border-brand-200"><div class="text-[10px] text-slate-500">组合标签</div><div class="text-sm font-semibold">客单价 v1</div></div>
                <div class="p-3 rounded-2xl bg-brand-50 border border-brand-200"><div class="text-[10px] text-slate-500">组合标签</div><div class="text-sm font-semibold">支付金额环比</div></div>
              </div>
              <div class="flex flex-col justify-around py-4">
                <a href="#/analysis" class="p-3 rounded-2xl bg-sky-50 border border-sky-200 block"><div class="text-[10px] text-slate-500">PDQ 查询方案</div><div class="text-sm font-semibold">14 个方案</div></a>
                <a href="#/api" class="p-3 rounded-2xl bg-blue-50 border border-blue-200 block"><div class="text-[10px] text-slate-500">PDD API · 已发布</div><div class="text-sm font-semibold">门店支付金额日汇总</div></a>
                <a href="#/api" class="p-3 rounded-2xl bg-blue-50 border border-blue-200 block"><div class="text-[10px] text-slate-500">PDD API · 草稿</div><div class="text-sm font-semibold">门店销售汇总接口</div></a>
              </div>
            </div>
          </div>
        </section>
        <aside id="impact" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5 self-start space-y-4">
          <div><h2 class="font-semibold text-slate-900">变更影响分析</h2><p class="text-xs text-slate-500 mt-1">若发布 v4（剔除优惠券抵扣），以下资产受影响：</p></div>
          <ul class="space-y-2 text-sm">
            <li class="flex items-center gap-3 p-3 rounded-2xl border border-slate-100"><i aria-hidden="true" class="fa-solid fa-tag text-brand-500"></i><div class="min-w-0 flex-1"><div class="truncate">客单价</div><div class="text-[11px] text-slate-500">负责人 林晓</div></div><span class="text-[10px] px-1.5 py-0.5 rounded bg-amber-50 text-amber-700">需重算</span></li>
            <li class="flex items-center gap-3 p-3 rounded-2xl border border-slate-100"><i aria-hidden="true" class="fa-solid fa-plug text-[#5A8DF0]"></i><div class="min-w-0 flex-1"><div class="truncate">门店支付金额日汇总</div><div class="text-[11px] text-slate-500">何嘉豪 · 3 个订阅应用</div></div><span class="text-[10px] px-1.5 py-0.5 rounded bg-coral-50 text-coral-500">口径变化</span></li>
            <li class="flex items-center gap-3 p-3 rounded-2xl border border-slate-100"><i aria-hidden="true" class="fa-solid fa-magnifying-glass-chart text-aqua-500"></i><div class="min-w-0 flex-1"><div class="truncate">查询方案 ×14</div><div class="text-[11px] text-slate-500">9 位所有者</div></div><span class="text-[10px] px-1.5 py-0.5 rounded bg-slate-100 text-slate-600">提醒</span></li>
          </ul>
          <button class="w-full h-11 rounded-2xl bg-brand-500 text-white text-sm font-semibold shadow-sm shadow-brand-500/30"><i aria-hidden="true" class="fa-regular fa-paper-plane mr-2"></i>通知下游负责人</button>
          <p class="text-[11px] text-slate-400 leading-relaxed">PDQ 与 PDD 引用的是已发布版本；新版本发布后，下游需重新核验后切换。</p>
        </aside>
      </div>
    </main>
</template>
