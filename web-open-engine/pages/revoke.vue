<!--
[INPUT]: UX Pilot 的权限回收设计和工作区交互。
[OUTPUT]: 权限回收页面。
[POS]: PDS 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="px-1">
        <div class="text-xs text-slate-400">PDS 安全中心 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 授权流程</div>
        <h1 class="text-2xl font-semibold text-slate-900 mt-1">权限回收</h1>
        <p class="text-sm text-slate-500 mt-1">续期、主动撤销、到期或离职回收。回收后相应操作立即停止并展示失效原因。</p>
      </div>
      <section class="grid grid-cols-2 md:grid-cols-5 gap-4">
        <div class="rounded-[24px] bg-white p-4 shadow-sm"><div class="text-sm text-slate-500">未生效</div><div class="mt-2 text-2xl font-semibold">4</div></div>
        <div class="rounded-[24px] bg-white p-4 shadow-sm"><div class="text-sm text-slate-500">生效中</div><div class="mt-2 text-2xl font-semibold text-emerald-600">1,286</div></div>
        <div class="rounded-[24px] bg-amber-400 text-white p-4 shadow-lg shadow-amber-400/25"><div class="text-sm text-white/90">7 日内到期</div><div class="mt-2 text-2xl font-semibold">38</div></div>
        <div class="rounded-[24px] bg-white p-4 shadow-sm"><div class="text-sm text-slate-500">已到期</div><div class="mt-2 text-2xl font-semibold text-slate-400">212</div></div>
        <div class="rounded-[24px] bg-white p-4 shadow-sm"><div class="text-sm text-slate-500">已撤销</div><div class="mt-2 text-2xl font-semibold text-slate-400">57</div></div>
      </section>
      <div class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_320px] gap-5">
        <section id="grants" class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden self-start">
          <div class="px-6 pt-5 pb-4 flex flex-wrap gap-2 items-center"><h2 class="font-semibold text-slate-900 mr-2">授权记录</h2><span class="text-xs px-3 py-1.5 rounded-full bg-brand-500 text-white">全部</span><span class="text-xs px-3 py-1.5 rounded-full bg-canvas/70 text-slate-600">即将到期</span><span class="text-xs px-3 py-1.5 rounded-full bg-canvas/70 text-slate-600">离职回收</span></div>
          <div class="overflow-x-auto">
            <table class="w-full text-sm min-w-[780px]">
              <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100 whitespace-nowrap"><th class="font-medium px-6 py-2.5">主体</th><th class="font-medium px-3 py-2.5">资产 / 操作</th><th class="font-medium px-3 py-2.5">生效 → 到期</th><th class="font-medium px-3 py-2.5">状态</th><th class="font-medium px-6 py-2.5 text-right">操作</th></tr></thead>
              <tbody class="divide-y divide-slate-100 whitespace-nowrap">
                <tr class="bg-amber-50/40"><td class="px-6 py-3">林晓</td><td class="px-3 py-3"><div>会员手机号 <span class="text-[10px] font-semibold px-1 rounded bg-amber-100 text-amber-700">F3</span></div><div class="text-[11px] text-slate-400">查询 · 脱敏</div></td><td class="px-3 py-3 text-xs">05-22 → <span class="text-coral-500 font-medium">06-21</span></td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">生效中 · 3 日后到期</span></td><td class="px-6 py-3 text-right"><button class="text-xs text-brand-600">续期</button><span class="mx-1.5 text-slate-200">|</span><button class="text-xs text-coral-500">撤销</button></td></tr>
                <tr><td class="px-6 py-3">运营看板应用</td><td class="px-3 py-3"><div>门店支付金额日汇总</div><div class="text-[11px] text-slate-400">API 调用</div></td><td class="px-3 py-3 text-xs">2025-06-01 → 2026-06-01</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">生效中</span></td><td class="px-6 py-3 text-right"><button class="text-xs text-coral-500">撤销</button></td></tr>
                <tr><td class="px-6 py-3">周雨桐</td><td class="px-3 py-3"><div>会员档案模型 <span class="text-[10px] font-semibold px-1 rounded bg-amber-100 text-amber-700">F3</span></div><div class="text-[11px] text-slate-400">查询 + 导出</div></td><td class="px-3 py-3 text-xs">审批通过后起算 · 90 日</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100 text-slate-600">未生效 · 审批中</span></td><td class="px-6 py-3 text-right"><a href="#/review" class="text-xs text-brand-600">查看审批</a></td></tr>
                <tr class="text-slate-400"><td class="px-6 py-3">陈思远</td><td class="px-3 py-3"><div>会员信用分段 <span class="text-[10px] font-semibold px-1 rounded bg-rose-100 text-rose-700">F4</span></div><div class="text-[11px]">查看 + 查询</div></td><td class="px-3 py-3 text-xs">06-01 → 06-08</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100">已到期 · 自动回收</span></td><td class="px-6 py-3 text-right"><button class="text-xs">—</button></td></tr>
                <tr class="text-slate-400"><td class="px-6 py-3">ext_ops02</td><td class="px-3 py-3"><div>订单明细模型</div><div class="text-[11px]">查询</div></td><td class="px-3 py-3 text-xs">05-01 → 06-12</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100">已撤销 · 王振宇</span></td><td class="px-6 py-3 text-right"><button class="text-xs">—</button></td></tr>
              </tbody>
            </table>
          </div>
        </section>
        <aside class="space-y-5 self-start">
          <section class="rounded-[28px] bg-coral-500 text-white p-5 shadow-lg shadow-coral-500/25">
            <div class="flex items-center gap-3"><span class="w-10 h-10 rounded-full object-cover ring-2 ring-white/40 bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span><div><div class="font-semibold">离职回收 · 刘建国</div><div class="text-xs text-white/80">06-30 离职 · 9 项授权</div></div></div>
            <ul class="mt-3 text-xs text-white/85 space-y-1"><li>· 订单明细模型 查询</li><li>· 会员档案模型 查询（脱敏）</li><li>· 3 个查询方案共享</li></ul>
            <button class="mt-4 w-full h-10 rounded-2xl bg-white text-coral-500 text-sm font-semibold">立即全部回收</button>
          </section>
          <section class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
            <h2 class="font-semibold text-slate-900">自动回收规则</h2>
            <div class="mt-3 space-y-2 text-sm">
              <div class="flex items-center justify-between p-3 rounded-2xl bg-canvas/50">到期自动回收<span class="w-10 h-6 rounded-full bg-brand-500 relative"><span class="absolute right-1 top-1 w-4 h-4 rounded-full bg-white"></span></span></div>
              <div class="flex items-center justify-between p-3 rounded-2xl bg-canvas/50">离职 / 停用回收<span class="w-10 h-6 rounded-full bg-brand-500 relative"><span class="absolute right-1 top-1 w-4 h-4 rounded-full bg-white"></span></span></div>
              <div class="flex items-center justify-between p-3 rounded-2xl bg-canvas/50">到期前 7 日提醒<span class="w-10 h-6 rounded-full bg-brand-500 relative"><span class="absolute right-1 top-1 w-4 h-4 rounded-full bg-white"></span></span></div>
              <div class="flex items-center justify-between p-3 rounded-2xl bg-canvas/50">90 日未使用提醒<span class="w-10 h-6 rounded-full bg-slate-200 relative"><span class="absolute left-1 top-1 w-4 h-4 rounded-full bg-white"></span></span></div>
            </div>
          </section>
        </aside>
      </div>
    </main>
</template>
