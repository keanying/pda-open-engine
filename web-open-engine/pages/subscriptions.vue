<!--
[INPUT]: UX Pilot 的应用与订阅设计和工作区交互。
[OUTPUT]: 应用与订阅页面。
[POS]: PDD 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="flex flex-wrap items-end justify-between gap-3 px-1">
        <div>
          <div class="text-xs text-slate-400">PDD 数据服务 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 运行与治理</div>
          <h1 class="text-2xl font-semibold text-slate-900 mt-1">应用与订阅</h1>
          <p class="text-sm text-slate-500 mt-1">登记应用用途，订阅接口，申请调用权限，分配额度。应用身份与调用许可由 PDS 认证。</p>
        </div>
        <button class="h-10 px-4 rounded-2xl bg-brand-500 text-white text-sm font-medium shadow-sm shadow-brand-500/30"><i aria-hidden="true" class="fa-solid fa-plus mr-2"></i>登记应用</button>
      </div>
      <section id="apps" class="grid grid-cols-1 md:grid-cols-3 gap-4">
        <article class="relative overflow-hidden rounded-[28px] bg-brand-500 text-white p-5 shadow-lg shadow-brand-500/25">
          <div class="pointer-events-none absolute -right-8 -bottom-10 w-32 h-32 rounded-full border-[18px] border-white/10"></div>
          <div class="flex items-center gap-3"><span class="w-11 h-11 rounded-2xl bg-white text-brand-500 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-chart-pie"></i></span><div><div class="font-semibold">运营看板应用</div><div class="text-[11px] text-white/70 font-mono">app_ops_board</div></div></div>
          <div class="mt-4 text-xs text-white/80">负责人 何嘉豪 · 经营日报看板</div>
          <div class="mt-3 flex gap-2 text-[11px]"><span class="px-2 py-0.5 rounded-full bg-white/15">凭证有效</span><span class="px-2 py-0.5 rounded-full bg-white/15">订阅 4</span></div>
        </article>
        <article class="rounded-[28px] bg-white p-5 shadow-sm">
          <div class="flex items-center gap-3"><span class="w-11 h-11 rounded-2xl bg-aqua-400 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-mobile-screen"></i></span><div><div class="font-semibold text-slate-900">会员小程序后台</div><div class="text-[11px] text-slate-400 font-mono">app_member_mp</div></div></div>
          <div class="mt-4 text-xs text-slate-500">负责人 周雨桐 · 会员权益展示</div>
          <div class="mt-3 flex gap-2 text-[11px]"><span class="px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">凭证有效</span><span class="px-2 py-0.5 rounded-full bg-canvas text-slate-600">订阅 2</span></div>
        </article>
        <article class="rounded-[28px] bg-white p-5 shadow-sm">
          <div class="flex items-center gap-3"><span class="w-11 h-11 rounded-2xl bg-coral-500 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-bullhorn"></i></span><div><div class="font-semibold text-slate-900">营销触达平台</div><div class="text-[11px] text-slate-400 font-mono">app_mkt_reach</div></div></div>
          <div class="mt-4 text-xs text-slate-500">负责人 赵敏华 · 人群圈选</div>
          <div class="mt-3 flex gap-2 text-[11px]"><span class="px-2 py-0.5 rounded-full bg-amber-50 text-amber-700">凭证 7 日后到期</span><span class="px-2 py-0.5 rounded-full bg-canvas text-slate-600">订阅 3</span></div>
        </article>
      </section>
      <section id="subs" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden">
        <div class="flex flex-wrap items-center gap-3 px-6 pt-5 pb-4">
          <h2 class="font-semibold text-slate-900">运营看板应用 · 订阅接口</h2>
          <div class="ml-auto flex gap-2"><button class="h-9 px-3 rounded-xl bg-canvas/70 text-xs text-slate-700"><i aria-hidden="true" class="fa-solid fa-plus mr-1"></i>订阅接口</button><a href="#/review" class="h-9 px-3 rounded-xl bg-coral-500 text-white text-xs font-medium flex items-center"><i aria-hidden="true" class="fa-solid fa-key mr-1"></i>申请调用权限</a></div>
        </div>
        <div class="overflow-x-auto">
          <table class="w-full text-sm min-w-[820px]">
            <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100 whitespace-nowrap"><th class="font-medium px-6 py-2.5">接口</th><th class="font-medium px-3 py-2.5">版本</th><th class="font-medium px-3 py-2.5">调用授权（PDS）</th><th class="font-medium px-3 py-2.5">授权期限</th><th class="font-medium px-3 py-2.5 w-56">今日额度</th><th class="font-medium px-6 py-2.5 text-right">操作</th></tr></thead>
            <tbody class="divide-y divide-slate-100 whitespace-nowrap">
              <tr><td class="px-6 py-3.5"><div class="font-medium">门店支付金额日汇总</div><div class="text-[11px] font-mono text-slate-400">/sales/store-daily</div></td><td class="px-3 py-3.5 font-mono text-xs">v2</td><td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">已授权 · 华东门店</span></td><td class="px-3 py-3.5 text-xs">至 2026-06-01</td><td class="px-3 py-3.5"><div class="flex items-center gap-2"><div class="flex-1 h-2 rounded-full bg-slate-100"><div class="h-2 rounded-full bg-brand-500 w-[62%]"></div></div><span class="text-[11px] font-mono text-slate-500">62万/100万</span></div></td><td class="px-6 py-3.5 text-right"><button class="text-xs text-brand-600">调整额度</button></td></tr>
              <tr><td class="px-6 py-3.5"><div class="font-medium">订单状态查询</div><div class="text-[11px] font-mono text-slate-400">/order/status</div></td><td class="px-3 py-3.5 font-mono text-xs">v4</td><td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">已授权</span></td><td class="px-3 py-3.5 text-xs">至 2025-12-31</td><td class="px-3 py-3.5"><div class="flex items-center gap-2"><div class="flex-1 h-2 rounded-full bg-slate-100"><div class="h-2 rounded-full bg-coral-500 w-[91%]"></div></div><span class="text-[11px] font-mono text-coral-500">91万/100万</span></div></td><td class="px-6 py-3.5 text-right"><button class="text-xs text-brand-600">调整额度</button></td></tr>
              <tr class="bg-amber-50/40"><td class="px-6 py-3.5"><div class="font-medium">门店销售汇总接口</div><div class="text-[11px] font-mono text-slate-400">/sales/store-summary</div></td><td class="px-3 py-3.5 font-mono text-xs">待发布</td><td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-amber-50 text-amber-700">审批中 · F2</span></td><td class="px-3 py-3.5 text-xs text-slate-400">申请 1 年</td><td class="px-3 py-3.5 text-xs text-slate-400">—</td><td class="px-6 py-3.5 text-right"><a href="#/review" class="text-xs text-brand-600">查看审批</a></td></tr>
              <tr><td class="px-6 py-3.5"><div class="font-medium">会员标签画像</div><div class="text-[11px] font-mono text-slate-400">/member/profile-tags</div></td><td class="px-3 py-3.5 font-mono text-xs">v3</td><td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100 text-slate-500">未申请</span></td><td class="px-3 py-3.5 text-xs text-slate-400">—</td><td class="px-3 py-3.5 text-xs text-slate-400">—</td><td class="px-6 py-3.5 text-right"><a href="#/review" class="text-xs text-coral-500 font-medium">申请调用</a></td></tr>
            </tbody>
          </table>
        </div>
        <div class="px-6 py-4 text-xs text-slate-500 border-t border-slate-100"><i aria-hidden="true" class="fa-solid fa-circle-info mr-1"></i>PDD 负责订阅、额度与运行质量；PDS 提供应用认证及授权结论。仅持有接口地址无法获取数据。</div>
      </section>
    </main>
</template>
