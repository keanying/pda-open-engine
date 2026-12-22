<!--
[INPUT]: UX Pilot 的模型查询设计和工作区交互。
[OUTPUT]: 模型查询页面。
[POS]: PDQ 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="flex flex-wrap items-end justify-between gap-3 px-1">
        <div>
          <div class="text-xs text-slate-400">PDQ 即席分析 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 模型模式 · 面向数据分析人员</div>
          <h1 class="text-2xl font-semibold text-slate-900 mt-1">模型查询</h1>
        </div>
        <div class="flex gap-2"><button class="h-10 px-4 rounded-2xl bg-white text-sm text-slate-700"><i aria-hidden="true" class="fa-regular fa-bookmark mr-2 text-brand-500"></i>保存方案</button><button class="h-10 px-5 rounded-2xl bg-brand-500 text-white text-sm font-semibold shadow-sm shadow-brand-500/30"><i aria-hidden="true" class="fa-solid fa-play mr-2"></i>运行</button></div>
      </div>
      <section id="steps" class="grid grid-cols-2 md:grid-cols-4 gap-3">
        <div class="p-4 rounded-[22px] bg-white shadow-sm flex items-center gap-3"><span class="w-8 h-8 rounded-full bg-emerald-500 text-white text-xs flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-check"></i></span><div><div class="text-[11px] text-slate-500">选择模型</div><div class="text-sm font-semibold">订单明细模型</div></div></div>
        <div class="p-4 rounded-[22px] bg-white shadow-sm flex items-center gap-3"><span class="w-8 h-8 rounded-full bg-emerald-500 text-white text-xs flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-check"></i></span><div><div class="text-[11px] text-slate-500">选择字段</div><div class="text-sm font-semibold">5 个字段</div></div></div>
        <div class="p-4 rounded-[22px] bg-brand-500 text-white shadow-lg shadow-brand-500/25 flex items-center gap-3"><span class="w-8 h-8 rounded-full bg-white text-brand-600 text-xs font-bold flex items-center justify-center">3</span><div><div class="text-[11px] text-white/75">关联</div><div class="text-sm font-semibold">门店维表</div></div></div>
        <div class="p-4 rounded-[22px] bg-white shadow-sm flex items-center gap-3"><span class="w-8 h-8 rounded-full bg-canvas text-slate-500 text-xs font-bold flex items-center justify-center">4</span><div><div class="text-[11px] text-slate-500">筛选与排序</div><div class="text-sm font-semibold">2 个条件</div></div></div>
      </section>
      <div class="grid grid-cols-1 xl:grid-cols-[280px_minmax(0,1fr)] gap-5">
        <aside id="fields" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-4 self-start text-sm">
          <div class="flex items-center justify-between px-1"><span class="font-semibold text-slate-900">订单明细模型</span><span class="text-[10px] font-semibold px-1.5 rounded bg-sky-100 text-sky-700">F2</span></div>
          <ul class="mt-3 space-y-1">
            <li class="flex items-center gap-2.5 px-2 py-2 rounded-xl bg-brand-50"><span class="w-4 h-4 rounded-md bg-brand-500 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-check text-[9px]"></i></span><span class="flex-1">订单编号</span><span class="font-mono text-[10px] text-slate-400">order_id</span></li>
            <li class="flex items-center gap-2.5 px-2 py-2 rounded-xl bg-brand-50"><span class="w-4 h-4 rounded-md bg-brand-500 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-check text-[9px]"></i></span><span class="flex-1">门店编号</span><span class="font-mono text-[10px] text-slate-400">store_id</span></li>
            <li class="flex items-center gap-2.5 px-2 py-2 rounded-xl bg-brand-50"><span class="w-4 h-4 rounded-md bg-brand-500 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-check text-[9px]"></i></span><span class="flex-1">实付金额</span><span class="font-mono text-[10px] text-slate-400">pay_amt</span></li>
            <li class="flex items-center gap-2.5 px-2 py-2 rounded-xl bg-brand-50"><span class="w-4 h-4 rounded-md bg-brand-500 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-check text-[9px]"></i></span><span class="flex-1">支付时间</span><span class="font-mono text-[10px] text-slate-400">pay_time</span></li>
            <li class="flex items-center gap-2.5 px-2 py-2 rounded-xl hover:bg-slate-50"><span class="w-4 h-4 rounded-md border border-slate-300"></span><span class="flex-1 text-slate-600">支付状态</span><span class="font-mono text-[10px] text-slate-400">pay_status</span></li>
            <li class="flex items-center gap-2.5 px-2 py-2 rounded-xl hover:bg-slate-50"><span class="w-4 h-4 rounded-md border border-slate-300"></span><span class="flex-1 text-slate-600">优惠券抵扣</span><span class="font-mono text-[10px] text-slate-400">coupon_amt</span></li>
            <li class="flex items-center gap-2.5 px-2 py-2 rounded-xl text-violet-600"><span class="w-4 h-4 rounded-md border border-violet-300"></span><span class="flex-1">下单手机号</span><span class="text-[10px]">脱敏 F3</span></li>
          </ul>
          <div class="mt-4 px-1 text-xs font-semibold text-slate-700">门店维表 · 关联字段</div>
          <ul class="mt-2 space-y-1">
            <li class="flex items-center gap-2.5 px-2 py-2 rounded-xl bg-aqua-50"><span class="w-4 h-4 rounded-md bg-aqua-500 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-check text-[9px]"></i></span><span class="flex-1">门店名称</span></li>
            <li class="flex items-center gap-2.5 px-2 py-2 rounded-xl hover:bg-slate-50"><span class="w-4 h-4 rounded-md border border-slate-300"></span><span class="flex-1 text-slate-600">城市</span></li>
          </ul>
        </aside>
        <div class="min-w-0 space-y-5">
          <section id="join" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-6">
            <h2 class="font-semibold text-slate-900">关联配置</h2>
            <div class="mt-4 flex flex-col md:flex-row items-stretch md:items-center gap-3">
              <div class="flex-1 p-4 rounded-2xl bg-brand-50 border border-brand-200"><div class="text-[11px] text-slate-500">主模型</div><div class="font-semibold">订单明细模型</div><div class="text-[11px] font-mono text-slate-500 mt-1">store_id</div></div>
              <div class="flex md:flex-col items-center justify-center gap-1 text-xs"><span class="px-3 py-1.5 rounded-xl bg-slate-900 text-white font-mono">LEFT JOIN</span><span class="text-coral-500 font-medium">N : 1</span></div>
              <div class="flex-1 p-4 rounded-2xl bg-aqua-50 border border-aqua-400/30"><div class="text-[11px] text-slate-500">关联模型</div><div class="font-semibold">门店维表</div><div class="text-[11px] font-mono text-slate-500 mt-1">store_id</div></div>
            </div>
            <div class="mt-4 p-3.5 rounded-2xl bg-emerald-50 text-xs text-emerald-800"><i aria-hidden="true" class="fa-solid fa-circle-check mr-1"></i>多对一关联，不会产生重复行。若改为关联「门店品类表」（一对多），聚合时可能重复统计。</div>
          </section>
          <section id="filters" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-6 space-y-4">
            <div class="flex items-center justify-between"><h2 class="font-semibold text-slate-900">筛选与排序</h2><button class="text-xs text-brand-600"><i aria-hidden="true" class="fa-solid fa-plus mr-1"></i>添加条件</button></div>
            <div class="flex flex-wrap gap-2 text-xs">
              <span class="h-9 px-3 rounded-xl bg-canvas/70 flex items-center gap-1.5">支付时间 <span class="font-mono text-slate-400">BETWEEN</span> 05-19 ~ 06-17 <i aria-hidden="true" class="fa-solid fa-xmark text-slate-400 ml-1"></i></span>
              <span class="h-9 px-3 rounded-xl bg-canvas/70 flex items-center gap-1.5">支付状态 <span class="font-mono text-slate-400">=</span> SUCCESS <i aria-hidden="true" class="fa-solid fa-xmark text-slate-400 ml-1"></i></span>
              <span class="h-9 px-3 rounded-xl bg-aqua-50 flex items-center gap-1.5"><i aria-hidden="true" class="fa-solid fa-arrow-down-wide-short text-aqua-500"></i>实付金额 降序</span>
            </div>
          </section>
          <section id="preview" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden">
            <div class="flex flex-wrap items-center gap-3 px-5 pt-5 pb-4"><h2 class="font-semibold text-slate-900">结果预览</h2><span class="text-xs text-slate-500">前 100 行 · 共 482,106 行</span><a href="#/results" class="ml-auto text-xs text-brand-600 font-medium">在结果分析中打开 →</a></div>
            <div class="overflow-x-auto">
              <table class="w-full text-sm min-w-[640px]">
                <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100 whitespace-nowrap"><th class="font-medium px-5 py-2.5">订单编号</th><th class="font-medium px-3 py-2.5">门店名称</th><th class="font-medium px-3 py-2.5">支付时间</th><th class="font-medium px-5 py-2.5 text-right">实付金额</th></tr></thead>
                <tbody class="divide-y divide-slate-100 font-mono text-[13px]">
                  <tr><td class="px-5 py-2.5">O2506170001842</td><td class="px-3 py-2.5 font-sans">南京西路旗舰店</td><td class="px-3 py-2.5 text-slate-500">06-17 20:41</td><td class="px-5 py-2.5 text-right">12,860.00</td></tr>
                  <tr><td class="px-5 py-2.5">O2506160009377</td><td class="px-3 py-2.5 font-sans">湖滨银泰店</td><td class="px-3 py-2.5 text-slate-500">06-16 15:02</td><td class="px-5 py-2.5 text-right">9,420.50</td></tr>
                  <tr><td class="px-5 py-2.5">O2506150004410</td><td class="px-3 py-2.5 font-sans">新街口店</td><td class="px-3 py-2.5 text-slate-500">06-15 11:28</td><td class="px-5 py-2.5 text-right">8,115.00</td></tr>
                </tbody>
              </table>
            </div>
          </section>
        </div>
      </div>
    </main>
</template>
