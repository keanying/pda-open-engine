<!--
[INPUT]: UX Pilot 的标签权限设计和工作区交互。
[OUTPUT]: 标签权限页面。
[POS]: PDS 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="px-1">
        <div class="text-xs text-slate-400">PDS 安全中心 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 数据权限</div>
        <h1 class="text-2xl font-semibold text-slate-900 mt-1">标签权限</h1>
        <p class="text-sm text-slate-500 mt-1">控制标签的查看、使用、组合与输出。标签等级按来源字段与依赖标签中较高者判断。</p>
      </div>
      <section id="tags" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden">
        <div class="overflow-x-auto">
          <table class="w-full text-sm min-w-[760px]">
            <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-b border-slate-100 whitespace-nowrap"><th class="font-medium px-6 py-3">标签</th><th class="font-medium px-3 py-3">来源等级</th><th class="font-medium px-3 py-3">查看</th><th class="font-medium px-3 py-3">使用</th><th class="font-medium px-3 py-3">组合</th><th class="font-medium px-3 py-3">输出</th><th class="font-medium px-6 py-3 text-right">操作</th></tr></thead>
            <tbody class="divide-y divide-slate-100 whitespace-nowrap">
              <tr class="bg-brand-50/60"><td class="px-6 py-3 border-l-4 border-brand-500"><div class="font-semibold">支付金额合计</div><div class="text-[11px] font-mono text-slate-400">v3 · 统计标签</div></td><td class="px-3 py-3"><span class="text-[11px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span></td><td class="px-3 py-3 text-xs">全部登录用户（定义）</td><td class="px-3 py-3 text-xs">38 主体</td><td class="px-3 py-3 text-xs">6 主体</td><td class="px-3 py-3 text-xs">4 主体</td><td class="px-6 py-3 text-right"><button class="text-xs text-brand-600 font-medium">配置</button></td></tr>
              <tr><td class="px-6 py-3"><div class="font-medium">会员首单支付金额</div><div class="text-[11px] font-mono text-slate-400">v1 · SQL 标签</div></td><td class="px-3 py-3"><span class="text-[11px] font-semibold px-1.5 py-0.5 rounded bg-amber-100 text-amber-700">F3</span></td><td class="px-3 py-3 text-xs">定义公开</td><td class="px-3 py-3 text-xs">9 主体</td><td class="px-3 py-3 text-xs">2 主体</td><td class="px-3 py-3 text-xs">0</td><td class="px-6 py-3 text-right"><button class="text-xs text-brand-600">配置</button></td></tr>
              <tr><td class="px-6 py-3"><div class="font-medium">会员信用分段</div><div class="text-[11px] font-mono text-slate-400">v2 · 规则标签</div></td><td class="px-3 py-3"><span class="text-[11px] font-semibold px-1.5 py-0.5 rounded bg-rose-100 text-rose-700">F4</span></td><td class="px-3 py-3 text-xs">定义公开</td><td class="px-3 py-3 text-xs">3 主体</td><td class="px-3 py-3 text-xs text-slate-400">禁止</td><td class="px-3 py-3 text-xs text-slate-400">禁止</td><td class="px-6 py-3 text-right"><button class="text-xs text-brand-600">配置</button></td></tr>
              <tr><td class="px-6 py-3"><div class="font-medium">门店数</div><div class="text-[11px] font-mono text-slate-400">v1 · 统计标签</div></td><td class="px-3 py-3"><span class="text-[11px] font-semibold px-1.5 py-0.5 rounded bg-emerald-100 text-emerald-700">F1</span></td><td class="px-3 py-3 text-xs">全部登录用户</td><td class="px-3 py-3 text-xs">全部</td><td class="px-3 py-3 text-xs">全部</td><td class="px-3 py-3 text-xs">导出需审批</td><td class="px-6 py-3 text-right"><button class="text-xs text-brand-600">配置</button></td></tr>
            </tbody>
          </table>
        </div>
      </section>
      <section id="tag-grants" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-6">
        <div class="flex flex-wrap items-center gap-3"><h2 class="font-semibold text-slate-900">支付金额合计 v3 · 授权明细</h2><span class="text-xs text-slate-500">依赖：订单明细.pay_amt F2</span><button class="ml-auto h-9 px-3 rounded-xl bg-brand-500 text-white text-xs font-medium"><i aria-hidden="true" class="fa-solid fa-plus mr-1"></i>新增授权</button></div>
        <div class="mt-4 grid grid-cols-1 lg:grid-cols-2 gap-3">
          <div class="p-4 rounded-2xl border border-slate-100">
            <div class="flex items-center gap-3"><span class="w-9 h-9 rounded-xl bg-brand-50 text-brand-600 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-user-tag text-xs"></i></span><div><div class="font-medium text-sm">角色：开发</div><div class="text-[11px] text-slate-400">长期 · 角色继承</div></div></div>
            <div class="mt-3 grid grid-cols-4 gap-2 text-[11px] text-center"><span class="py-1.5 rounded-lg bg-emerald-50 text-emerald-700">查看</span><span class="py-1.5 rounded-lg bg-emerald-50 text-emerald-700">使用</span><span class="py-1.5 rounded-lg bg-emerald-50 text-emerald-700">组合</span><span class="py-1.5 rounded-lg bg-emerald-50 text-emerald-700">输出 · API</span></div>
          </div>
          <div class="p-4 rounded-2xl border border-slate-100">
            <div class="flex items-center gap-3"><span class="w-9 h-9 rounded-xl bg-aqua-50 text-aqua-500 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-sitemap text-xs"></i></span><div><div class="font-medium text-sm">组织：华东运营部</div><div class="text-[11px] text-slate-400">1 年 · AP-0277 · 行级限华东</div></div></div>
            <div class="mt-3 grid grid-cols-4 gap-2 text-[11px] text-center"><span class="py-1.5 rounded-lg bg-emerald-50 text-emerald-700">查看</span><span class="py-1.5 rounded-lg bg-emerald-50 text-emerald-700">使用</span><span class="py-1.5 rounded-lg bg-canvas text-slate-400">组合</span><span class="py-1.5 rounded-lg bg-canvas text-slate-400">输出</span></div>
          </div>
          <div class="p-4 rounded-2xl border border-amber-200 bg-amber-50/40">
            <div class="flex items-center gap-3"><span class="w-9 h-9 rounded-full object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span><div><div class="font-medium text-sm">林晓</div><div class="text-[11px] text-amber-700">申请中 · 30 日 · 华东区门店</div></div></div>
            <div class="mt-3 grid grid-cols-4 gap-2 text-[11px] text-center"><span class="py-1.5 rounded-lg bg-emerald-50 text-emerald-700">查看</span><span class="py-1.5 rounded-lg bg-amber-100 text-amber-700">使用 · 审批中</span><span class="py-1.5 rounded-lg bg-canvas text-slate-400">组合</span><span class="py-1.5 rounded-lg bg-canvas text-slate-400">输出</span></div>
          </div>
          <div class="p-4 rounded-2xl border border-slate-100">
            <div class="flex items-center gap-3"><span class="w-9 h-9 rounded-xl bg-coral-50 text-coral-500 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-cube text-xs"></i></span><div><div class="font-medium text-sm">应用：运营看板</div><div class="text-[11px] text-slate-400">至 2026-06-01 · 用途：经营日报</div></div></div>
            <div class="mt-3 grid grid-cols-4 gap-2 text-[11px] text-center"><span class="py-1.5 rounded-lg bg-canvas text-slate-400">查看</span><span class="py-1.5 rounded-lg bg-canvas text-slate-400">使用</span><span class="py-1.5 rounded-lg bg-canvas text-slate-400">组合</span><span class="py-1.5 rounded-lg bg-emerald-50 text-emerald-700">输出 · API 调用</span></div>
          </div>
        </div>
      </section>
    </main>
</template>
