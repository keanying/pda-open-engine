<!--
[INPUT]: UX Pilot 的模型权限设计和工作区交互。
[OUTPUT]: 模型权限页面。
[POS]: PDS 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="px-1">
        <div class="text-xs text-slate-400">PDS 安全中心 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 数据权限</div>
        <h1 class="text-2xl font-semibold text-slate-900 mt-1">模型权限</h1>
        <p class="text-sm text-slate-500 mt-1">控制模型的可见、查询、使用与导出范围。</p>
      </div>
      <div class="grid grid-cols-1 xl:grid-cols-[260px_minmax(0,1fr)] gap-5">
        <aside id="models" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-3 self-start space-y-1 text-sm">
          <div class="h-10 px-3 mb-2 rounded-2xl bg-canvas/70 flex items-center gap-2"><i aria-hidden="true" class="fa-solid fa-magnifying-glass text-xs text-slate-400"></i><span class="text-slate-400">搜索模型</span></div>
          <div class="flex items-center justify-between p-3 rounded-2xl bg-brand-500 text-white"><span class="font-semibold">订单明细模型</span><span class="text-[10px] font-semibold px-1.5 rounded bg-white/20">F2</span></div>
          <div class="flex items-center justify-between p-3 rounded-2xl hover:bg-slate-50"><span>会员档案模型</span><span class="text-[10px] font-semibold px-1.5 rounded bg-amber-100 text-amber-700">F3</span></div>
          <div class="flex items-center justify-between p-3 rounded-2xl hover:bg-slate-50"><span>订单收货人明细</span><span class="text-[10px] font-semibold px-1.5 rounded bg-amber-100 text-amber-700">F3</span></div>
          <div class="flex items-center justify-between p-3 rounded-2xl hover:bg-slate-50"><span>会员信用评估</span><span class="text-[10px] font-semibold px-1.5 rounded bg-rose-100 text-rose-700">F4</span></div>
          <div class="flex items-center justify-between p-3 rounded-2xl hover:bg-slate-50"><span>门店档案</span><span class="text-[10px] font-semibold px-1.5 rounded bg-emerald-100 text-emerald-700">F1</span></div>
        </aside>
        <section id="grants" class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden self-start">
          <div class="flex flex-wrap items-center gap-3 px-6 pt-5 pb-4">
            <div><div class="flex items-center gap-2"><h2 class="text-lg font-semibold text-slate-900">订单明细模型</h2><span class="text-[11px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span></div><div class="text-xs text-slate-500">dwd_order_detail · 负责人 王振宇 · 42 个授权主体</div></div>
            <button class="ml-auto h-9 px-3 rounded-xl bg-brand-500 text-white text-xs font-medium"><i aria-hidden="true" class="fa-solid fa-plus mr-1"></i>新增授权</button>
          </div>
          <div class="overflow-x-auto">
            <table class="w-full text-sm min-w-[820px]">
              <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100 whitespace-nowrap"><th class="font-medium px-6 py-2.5">授权主体</th><th class="font-medium px-3 py-2.5">可见</th><th class="font-medium px-3 py-2.5">查询</th><th class="font-medium px-3 py-2.5">使用</th><th class="font-medium px-3 py-2.5">导出</th><th class="font-medium px-3 py-2.5">期限</th><th class="font-medium px-3 py-2.5">来源</th><th class="font-medium px-6 py-2.5 text-right">操作</th></tr></thead>
              <tbody class="divide-y divide-slate-100 whitespace-nowrap">
                <tr><td class="px-6 py-3"><div class="flex items-center gap-2"><span class="w-8 h-8 rounded-xl bg-brand-50 text-brand-600 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-user-tag text-xs"></i></span><div><div class="font-medium">角色：开发</div><div class="text-[11px] text-slate-400">94 人</div></div></div></td><td class="px-3 py-3"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500"></i></td><td class="px-3 py-3"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500"></i></td><td class="px-3 py-3"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500"></i></td><td class="px-3 py-3"><span class="text-[10px] px-1.5 py-0.5 rounded bg-amber-50 text-amber-700">逐次审批</span></td><td class="px-3 py-3 text-xs">长期</td><td class="px-3 py-3 text-xs text-slate-500">角色继承</td><td class="px-6 py-3 text-right"><button class="text-xs text-brand-600">编辑</button></td></tr>
                <tr><td class="px-6 py-3"><div class="flex items-center gap-2"><span class="w-8 h-8 rounded-full object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span><div><div class="font-medium">林晓</div><div class="text-[11px] text-slate-400">开发 · 销售数据组</div></div></div></td><td class="px-3 py-3"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500"></i></td><td class="px-3 py-3"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500"></i></td><td class="px-3 py-3"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500"></i></td><td class="px-3 py-3"><span class="text-[10px] px-1.5 py-0.5 rounded bg-amber-50 text-amber-700">逐次审批</span></td><td class="px-3 py-3 text-xs">至 08-30</td><td class="px-3 py-3 text-xs"><a class="text-brand-600 font-mono">AP-0412</a></td><td class="px-6 py-3 text-right"><button class="text-xs text-coral-500">撤销</button></td></tr>
                <tr><td class="px-6 py-3"><div class="flex items-center gap-2"><span class="w-8 h-8 rounded-xl bg-aqua-50 text-aqua-500 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-sitemap text-xs"></i></span><div><div class="font-medium">组织：华东运营部</div><div class="text-[11px] text-slate-400">420 人 · 行级限华东</div></div></div></td><td class="px-3 py-3"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500"></i></td><td class="px-3 py-3"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500"></i></td><td class="px-3 py-3"><i aria-hidden="true" class="fa-regular fa-circle text-slate-300"></i></td><td class="px-3 py-3"><span class="text-[10px] px-1.5 py-0.5 rounded bg-amber-50 text-amber-700">逐次审批</span></td><td class="px-3 py-3 text-xs">1 年</td><td class="px-3 py-3 text-xs"><a class="text-brand-600 font-mono">AP-0277</a></td><td class="px-6 py-3 text-right"><button class="text-xs text-brand-600">编辑</button></td></tr>
                <tr><td class="px-6 py-3"><div class="flex items-center gap-2"><span class="w-8 h-8 rounded-xl bg-coral-50 text-coral-500 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-cube text-xs"></i></span><div><div class="font-medium">应用：运营看板</div><div class="text-[11px] text-slate-400">app_ops_board</div></div></div></td><td class="px-3 py-3"><i aria-hidden="true" class="fa-regular fa-circle text-slate-300"></i></td><td class="px-3 py-3"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500"></i></td><td class="px-3 py-3"><i aria-hidden="true" class="fa-regular fa-circle text-slate-300"></i></td><td class="px-3 py-3"><i aria-hidden="true" class="fa-regular fa-circle text-slate-300"></i></td><td class="px-3 py-3 text-xs">至 2026-06-01</td><td class="px-3 py-3 text-xs"><a class="text-brand-600 font-mono">AC-0007</a></td><td class="px-6 py-3 text-right"><button class="text-xs text-brand-600">编辑</button></td></tr>
                <tr class="text-slate-400"><td class="px-6 py-3"><div class="flex items-center gap-2"><span class="w-8 h-8 rounded-full object-cover opacity-60 bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span><div><div class="font-medium">刘建国</div><div class="text-[11px]">离职中</div></div></div></td><td class="px-3 py-3"><i aria-hidden="true" class="fa-solid fa-circle-check"></i></td><td class="px-3 py-3"><i aria-hidden="true" class="fa-solid fa-circle-check"></i></td><td class="px-3 py-3"><i aria-hidden="true" class="fa-regular fa-circle"></i></td><td class="px-3 py-3"><i aria-hidden="true" class="fa-regular fa-circle"></i></td><td class="px-3 py-3 text-xs">06-30 回收</td><td class="px-3 py-3 text-xs">离职回收</td><td class="px-6 py-3 text-right"><a href="#/revoke" class="text-xs text-coral-500">立即回收</a></td></tr>
              </tbody>
            </table>
          </div>
          <div class="px-6 py-4 text-xs text-slate-500 border-t border-slate-100"><i aria-hidden="true" class="fa-solid fa-circle-info mr-1"></i>「使用」指基于模型建标签或发布 API；导出在任何等级下均需逐次审批。</div>
        </section>
      </div>
    </main>
</template>
