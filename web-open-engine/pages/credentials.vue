<!--
[INPUT]: UX Pilot 的应用认证设计和工作区交互。
[OUTPUT]: 应用认证页面。
[POS]: PDS 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="px-1">
        <div class="text-xs text-slate-400">PDS 安全中心 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 安全防护</div>
        <h1 class="text-2xl font-semibold text-slate-900 mt-1">应用认证</h1>
        <p class="text-sm text-slate-500 mt-1">核验应用身份，管理凭证、API 调用许可和数据范围。外部应用接入后沿用同一调用授权。</p>
      </div>
      <div class="grid grid-cols-1 xl:grid-cols-[280px_minmax(0,1fr)] gap-5">
        <aside id="apps" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-3 self-start space-y-1.5">
          <div class="p-3.5 rounded-2xl bg-brand-500 text-white shadow-md shadow-brand-500/25"><div class="flex items-center justify-between"><span class="font-semibold">运营看板应用</span><i aria-hidden="true" class="fa-solid fa-circle-check text-white/80"></i></div><div class="text-[11px] text-white/75 mt-0.5">凭证有效 · 4 个接口</div></div>
          <div class="p-3.5 rounded-2xl hover:bg-slate-50"><div class="flex items-center justify-between"><span class="font-medium">会员小程序后台</span><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500"></i></div><div class="text-[11px] text-slate-500 mt-0.5">凭证有效 · 2 个接口</div></div>
          <div class="p-3.5 rounded-2xl hover:bg-slate-50"><div class="flex items-center justify-between"><span class="font-medium">营销触达平台</span><i aria-hidden="true" class="fa-solid fa-clock text-amber-500"></i></div><div class="text-[11px] text-amber-600 mt-0.5">凭证 7 日后到期</div></div>
          <div class="p-3.5 rounded-2xl hover:bg-slate-50"><div class="flex items-center justify-between"><span class="font-medium">BI 报表</span><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500"></i></div><div class="text-[11px] text-slate-500 mt-0.5">凭证有效 · 6 个接口</div></div>
          <div class="p-3.5 rounded-2xl hover:bg-slate-50 text-slate-400"><div class="flex items-center justify-between"><span class="font-medium">旧版数据门户</span><i aria-hidden="true" class="fa-solid fa-ban"></i></div><div class="text-[11px] mt-0.5">已吊销</div></div>
        </aside>
        <div class="min-w-0 space-y-5">
          <section id="identity" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-6">
            <div class="flex flex-wrap items-center gap-3"><span class="w-12 h-12 rounded-2xl bg-brand-500 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-chart-pie"></i></span><div><h2 class="text-lg font-semibold text-slate-900">运营看板应用</h2><div class="text-xs text-slate-500 font-mono">app_ops_board</div></div><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700"><i aria-hidden="true" class="fa-solid fa-shield-halved mr-1"></i>身份已核验</span><div class="ml-auto flex gap-2"><button class="h-9 px-3 rounded-xl bg-canvas/70 text-xs text-slate-700">轮换凭证</button><button class="h-9 px-3 rounded-xl bg-brand-500 text-white text-xs font-medium">签发新凭证</button></div></div>
            <div class="mt-5 grid grid-cols-2 md:grid-cols-4 gap-3 text-xs">
              <div class="p-3 rounded-2xl bg-canvas/50"><div class="text-slate-500">负责人</div><div class="font-semibold mt-0.5">何嘉豪</div></div>
              <div class="p-3 rounded-2xl bg-canvas/50"><div class="text-slate-500">归属部门</div><div class="font-semibold mt-0.5">华东运营部</div></div>
              <div class="p-3 rounded-2xl bg-canvas/50"><div class="text-slate-500">用途</div><div class="font-semibold mt-0.5">经营日报看板</div></div>
              <div class="p-3 rounded-2xl bg-canvas/50"><div class="text-slate-500">网络</div><div class="font-semibold mt-0.5">内网 · 10.40.0.0/16</div></div>
            </div>
          </section>
          <section id="creds" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden">
            <div class="px-6 pt-5 pb-4"><h2 class="font-semibold text-slate-900">访问凭证</h2></div>
            <table class="w-full text-sm">
              <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100"><th class="font-medium px-6 py-2.5">Key ID</th><th class="font-medium px-3 py-2.5">签发 / 到期</th><th class="font-medium px-3 py-2.5">最近使用</th><th class="font-medium px-3 py-2.5">状态</th><th class="font-medium px-6 py-2.5 text-right">操作</th></tr></thead>
              <tbody class="divide-y divide-slate-100">
                <tr><td class="px-6 py-3 font-mono text-xs">ak_ops_••••••3f9a</td><td class="px-3 py-3 text-xs">2025-06-01 → 2026-06-01</td><td class="px-3 py-3 text-xs text-slate-500">2 分钟前</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">有效</span></td><td class="px-6 py-3 text-right"><button class="text-xs text-coral-500">吊销</button></td></tr>
                <tr class="text-slate-400"><td class="px-6 py-3 font-mono text-xs">ak_ops_••••••91c0</td><td class="px-3 py-3 text-xs">2024-06-01 → 2025-06-01</td><td class="px-3 py-3 text-xs">05-31</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100">已轮换</span></td><td class="px-6 py-3 text-right text-xs">—</td></tr>
              </tbody>
            </table>
          </section>
          <section id="granted-apis" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-6">
            <div class="flex items-center justify-between"><h2 class="font-semibold text-slate-900">获权接口与数据范围</h2><a href="#/subscriptions" class="text-xs text-brand-600">在 PDD 查看订阅与额度 →</a></div>
            <div class="mt-4 grid grid-cols-1 md:grid-cols-2 gap-3 text-sm">
              <div class="p-4 rounded-2xl border border-slate-100"><div class="flex items-center justify-between"><span class="font-medium">门店支付金额日汇总</span><span class="text-[10px] font-semibold px-1.5 rounded bg-sky-100 text-sky-700">F2</span></div><div class="text-xs text-slate-500 mt-1">范围：华东门店 · 至 2026-06-01</div></div>
              <div class="p-4 rounded-2xl border border-slate-100"><div class="flex items-center justify-between"><span class="font-medium">订单状态查询</span><span class="text-[10px] font-semibold px-1.5 rounded bg-sky-100 text-sky-700">F2</span></div><div class="text-xs text-slate-500 mt-1">范围：全部 · 至 2025-12-31</div></div>
              <div class="p-4 rounded-2xl border border-amber-200 bg-amber-50/40"><div class="flex items-center justify-between"><span class="font-medium">门店销售汇总接口</span><span class="text-[10px] px-1.5 rounded bg-amber-100 text-amber-700">审批中</span></div><div class="text-xs text-slate-500 mt-1">申请 1 年 · 华东门店</div></div>
              <div class="p-4 rounded-2xl border border-slate-100"><div class="flex items-center justify-between"><span class="font-medium">商品动销率</span><span class="text-[10px] font-semibold px-1.5 rounded bg-emerald-100 text-emerald-700">F1</span></div><div class="text-xs text-slate-500 mt-1">范围：全部 · 长期</div></div>
            </div>
          </section>
        </div>
      </div>
    </main>
</template>
