<!--
[INPUT]: UX Pilot 的业务域与数据域设计和工作区交互。
[OUTPUT]: 业务域与数据域页面。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="flex flex-wrap items-end justify-between gap-3 px-1">
        <div>
          <div class="text-xs text-slate-400">PDT 标签中心 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 资产组织</div>
          <h1 class="text-2xl font-semibold text-slate-900 mt-1">业务域与数据域</h1>
          <p class="text-sm text-slate-500 mt-1">业务域下钻到数据域，数据域下归类模型和标签。无需独立管理数据主体。</p>
        </div>
        <div class="flex gap-2">
          <button class="h-10 px-4 rounded-2xl bg-white text-sm text-brand-600 font-medium"><i aria-hidden="true" class="fa-solid fa-plus mr-2"></i>新建业务域</button>
          <button class="h-10 px-4 rounded-2xl bg-brand-500 text-white text-sm font-medium shadow-sm shadow-brand-500/30"><i aria-hidden="true" class="fa-solid fa-folder-plus mr-2"></i>新建数据域</button>
        </div>
      </div>
      <div class="grid grid-cols-1 xl:grid-cols-[300px_minmax(0,1fr)] gap-5">
        <aside id="biz-list" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-4 self-start space-y-2">
          <div class="h-10 px-3 rounded-2xl bg-canvas/70 flex items-center gap-2 mb-3"><i aria-hidden="true" class="fa-solid fa-magnifying-glass text-xs text-slate-400"></i><span class="text-sm text-slate-400">搜索业务域</span></div>
          <div class="p-4 rounded-2xl bg-brand-500 text-white shadow-md shadow-brand-500/25">
            <div class="flex items-center gap-3"><span class="w-10 h-10 rounded-xl bg-white text-brand-500 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-briefcase"></i></span><div><div class="font-semibold">销售业务域</div><div class="text-[11px] text-white/70 font-mono">BD_SALES</div></div></div>
            <div class="mt-3 text-[11px] text-white/75">3 数据域 · 38 模型 · 159 标签</div>
          </div>
          <div class="p-4 rounded-2xl hover:bg-slate-50 border border-slate-100">
            <div class="flex items-center gap-3"><span class="w-10 h-10 rounded-xl bg-aqua-400 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-user-group"></i></span><div><div class="font-semibold text-slate-900">会员业务域</div><div class="text-[11px] text-slate-400 font-mono">BD_MEMBER</div></div></div>
            <div class="mt-3 text-[11px] text-slate-500">2 数据域 · 24 模型 · 122 标签</div>
          </div>
          <div class="p-4 rounded-2xl hover:bg-slate-50 border border-slate-100">
            <div class="flex items-center gap-3"><span class="w-10 h-10 rounded-xl bg-coral-500 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-box"></i></span><div><div class="font-semibold text-slate-900">商品业务域</div><div class="text-[11px] text-slate-400 font-mono">BD_GOODS</div></div></div>
            <div class="mt-3 text-[11px] text-slate-500">3 数据域 · 41 模型 · 96 标签</div>
          </div>
          <div class="p-4 rounded-2xl hover:bg-slate-50 border border-slate-100">
            <div class="flex items-center gap-3"><span class="w-10 h-10 rounded-xl bg-[#5A8DF0] text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-truck"></i></span><div><div class="font-semibold text-slate-900">供应链业务域</div><div class="text-[11px] text-slate-400 font-mono">BD_SCM</div></div></div>
            <div class="mt-3 text-[11px] text-slate-500">2 数据域 · 19 模型 · 47 标签</div>
          </div>
        </aside>
        <div class="min-w-0 space-y-5">
          <section id="biz-detail" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-6">
            <div class="flex flex-col md:flex-row md:items-start gap-4 md:justify-between">
              <div>
                <div class="flex items-center gap-2"><h2 class="text-xl font-semibold text-slate-900">销售业务域</h2><span class="text-[11px] font-mono px-2 py-0.5 rounded-full bg-canvas text-slate-600">BD_SALES</span></div>
                <p class="text-sm text-slate-600 mt-2 max-w-2xl">覆盖线上线下的下单、支付、门店经营等销售过程数据，是平台使用最活跃的业务域。</p>
              </div>
              <button class="h-9 px-3 rounded-xl bg-canvas/70 text-xs text-slate-700 shrink-0"><i aria-hidden="true" class="fa-regular fa-pen-to-square mr-1"></i>编辑</button>
            </div>
            <div class="mt-5 grid grid-cols-2 md:grid-cols-4 gap-3">
              <div class="p-4 rounded-2xl bg-canvas/50 flex items-center gap-3"><span class="w-9 h-9 rounded-full object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span><div><div class="text-[11px] text-slate-500">业务负责人</div><div class="text-sm font-semibold text-slate-900">赵敏华</div></div></div>
              <div class="p-4 rounded-2xl bg-canvas/50"><div class="text-[11px] text-slate-500">数据域</div><div class="text-xl font-semibold text-slate-900">3</div></div>
              <div class="p-4 rounded-2xl bg-canvas/50"><div class="text-[11px] text-slate-500">模型 / 标签</div><div class="text-xl font-semibold text-slate-900">38 / 159</div></div>
              <div class="p-4 rounded-2xl bg-canvas/50"><div class="text-[11px] text-slate-500">关联 API</div><div class="text-xl font-semibold text-slate-900">46</div></div>
            </div>
          </section>
          <section id="data-domains" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden">
            <div class="flex items-center justify-between px-6 pt-5 pb-4">
              <h2 class="font-semibold text-slate-900">下属数据域</h2>
              <span class="text-xs text-slate-400">数据域下直接归类模型和标签</span>
            </div>
            <div class="overflow-x-auto">
              <table class="w-full text-sm min-w-[720px]">
                <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100 whitespace-nowrap"><th class="font-medium px-6 py-2.5">数据域</th><th class="font-medium px-3 py-2.5">编码</th><th class="font-medium px-3 py-2.5">模型</th><th class="font-medium px-3 py-2.5">标签</th><th class="font-medium px-3 py-2.5">数据负责人</th><th class="font-medium px-3 py-2.5">更新</th><th class="font-medium px-6 py-2.5 text-right">操作</th></tr></thead>
                <tbody class="divide-y divide-slate-100">
                  <tr><td class="px-6 py-3.5"><div class="font-medium text-slate-900">订单数据域</div><div class="text-[11px] text-slate-400">下单、支付、履约明细</div></td><td class="px-3 py-3.5 font-mono text-xs text-slate-500">DD_ORDER</td><td class="px-3 py-3.5">12</td><td class="px-3 py-3.5">86</td><td class="px-3 py-3.5"><div class="flex items-center gap-2"><span class="w-6 h-6 rounded-full object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span><span class="text-xs">王振宇</span></div></td><td class="px-3 py-3.5 text-xs text-slate-500">06-12</td><td class="px-6 py-3.5 text-right whitespace-nowrap"><a href="#/tags" class="text-xs text-brand-600 font-medium">查看资产</a><span class="mx-1.5 text-slate-200">|</span><button class="text-xs text-slate-500">编辑</button></td></tr>
                  <tr><td class="px-6 py-3.5"><div class="font-medium text-slate-900">支付数据域</div><div class="text-[11px] text-slate-400">支付流水、退款、对账</div></td><td class="px-3 py-3.5 font-mono text-xs text-slate-500">DD_PAY</td><td class="px-3 py-3.5">14</td><td class="px-3 py-3.5">42</td><td class="px-3 py-3.5"><div class="flex items-center gap-2"><span class="w-6 h-6 rounded-full object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span><span class="text-xs">何嘉豪</span></div></td><td class="px-3 py-3.5 text-xs text-slate-500">06-08</td><td class="px-6 py-3.5 text-right whitespace-nowrap"><a href="#/tags" class="text-xs text-brand-600 font-medium">查看资产</a><span class="mx-1.5 text-slate-200">|</span><button class="text-xs text-slate-500">编辑</button></td></tr>
                  <tr><td class="px-6 py-3.5"><div class="font-medium text-slate-900">门店数据域</div><div class="text-[11px] text-slate-400">门店档案、经营、坪效</div></td><td class="px-3 py-3.5 font-mono text-xs text-slate-500">DD_STORE</td><td class="px-3 py-3.5">12</td><td class="px-3 py-3.5">31</td><td class="px-3 py-3.5"><div class="flex items-center gap-2"><span class="w-6 h-6 rounded-full object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span><span class="text-xs">林晓</span></div></td><td class="px-3 py-3.5 text-xs text-slate-500">05-30</td><td class="px-6 py-3.5 text-right whitespace-nowrap"><a href="#/tags" class="text-xs text-brand-600 font-medium">查看资产</a><span class="mx-1.5 text-slate-200">|</span><button class="text-xs text-slate-500">编辑</button></td></tr>
                </tbody>
              </table>
            </div>
          </section>
          <section id="org-rule" class="rounded-[28px] bg-brand-50 p-6 grid grid-cols-1 md:grid-cols-[auto_minmax(0,1fr)] gap-5 items-center">
            <div class="flex items-center gap-2 text-xs font-medium">
              <span class="px-3 py-2 rounded-xl bg-white text-brand-600 shadow-sm">业务域</span><i aria-hidden="true" class="fa-solid fa-arrow-right text-brand-200"></i>
              <span class="px-3 py-2 rounded-xl bg-white text-brand-600 shadow-sm">数据域</span><i aria-hidden="true" class="fa-solid fa-arrow-right text-brand-200"></i>
              <span class="px-3 py-2 rounded-xl bg-brand-500 text-white shadow-sm">模型 / 标签</span>
            </div>
            <p class="text-sm text-brand-700">示例：销售业务域 → 订单数据域 → 订单明细模型、支付金额合计。模型和标签均可直接用于 PDQ 查询与 PDD 发布。</p>
          </section>
        </div>
      </div>
    </main>
</template>
