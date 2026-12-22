<!--
[INPUT]: UX Pilot 的行级权限设计和工作区交互。
[OUTPUT]: 行级权限页面。
[POS]: PDS 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="flex flex-wrap items-end justify-between gap-3 px-1">
        <div>
          <div class="text-xs text-slate-400">PDS 安全中心 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 数据权限</div>
          <h1 class="text-2xl font-semibold text-slate-900 mt-1">行级权限</h1>
          <p class="text-sm text-slate-500 mt-1">按组织、区域或用户限定可访问记录。查询、导出、API 调用统一执行。</p>
        </div>
        <button class="h-10 px-4 rounded-2xl bg-brand-500 text-white text-sm font-medium shadow-sm shadow-brand-500/30"><i aria-hidden="true" class="fa-solid fa-plus mr-2"></i>新建规则</button>
      </div>
      <section id="rules" class="grid grid-cols-1 lg:grid-cols-3 gap-4">
        <article class="rounded-[28px] bg-white p-5 shadow-sm ring-2 ring-brand-500">
          <div class="flex items-center justify-between"><span class="text-[11px] px-2 py-0.5 rounded-full bg-brand-50 text-brand-600"><i aria-hidden="true" class="fa-solid fa-map-location-dot mr-1"></i>按区域</span><span class="text-[11px] text-emerald-600">生效中</span></div>
          <h3 class="mt-3 font-semibold text-slate-900">区域经营数据隔离</h3>
          <div class="mt-2 text-[12px] font-mono px-3 py-2 rounded-xl bg-slate-900 text-slate-100">region IN ${user.regions}</div>
          <div class="mt-3 text-xs text-slate-500">订单明细 · 门店档案 · 3 个标签 · 适用 华东/华南运营部</div>
        </article>
        <article class="rounded-[28px] bg-white p-5 shadow-sm">
          <div class="flex items-center justify-between"><span class="text-[11px] px-2 py-0.5 rounded-full bg-aqua-50 text-aqua-500"><i aria-hidden="true" class="fa-solid fa-sitemap mr-1"></i>按组织</span><span class="text-[11px] text-emerald-600">生效中</span></div>
          <h3 class="mt-3 font-semibold text-slate-900">会员归属部门</h3>
          <div class="mt-2 text-[12px] font-mono px-3 py-2 rounded-xl bg-slate-900 text-slate-100">owner_org = ${user.org}</div>
          <div class="mt-3 text-xs text-slate-500">会员档案 · 适用 会员运营部</div>
        </article>
        <article class="rounded-[28px] bg-white p-5 shadow-sm">
          <div class="flex items-center justify-between"><span class="text-[11px] px-2 py-0.5 rounded-full bg-coral-50 text-coral-500"><i aria-hidden="true" class="fa-solid fa-cube mr-1"></i>按应用</span><span class="text-[11px] text-emerald-600">生效中</span></div>
          <h3 class="mt-3 font-semibold text-slate-900">应用授权门店</h3>
          <div class="mt-2 text-[12px] font-mono px-3 py-2 rounded-xl bg-slate-900 text-slate-100">store_id IN ${app.stores}</div>
          <div class="mt-3 text-xs text-slate-500">PDD 接口调用 · 适用 订阅应用</div>
        </article>
      </section>
      <div class="grid grid-cols-1 xl:grid-cols-[360px_minmax(0,1fr)] gap-5">
        <section id="editor" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5 self-start space-y-3 text-sm">
          <h2 class="font-semibold text-slate-900">规则配置 · 区域经营数据隔离</h2>
          <label class="block"><span class="text-xs text-slate-500">限制维度</span><div class="mt-1 h-10 px-3 rounded-xl bg-canvas/60 flex items-center">区域 <span class="font-mono text-xs text-slate-400 ml-2">region</span></div></label>
          <label class="block"><span class="text-xs text-slate-500">取值来源</span><div class="mt-1 flex p-1 rounded-xl bg-canvas/60 text-xs"><span class="flex-1 h-8 rounded-lg bg-white shadow-sm font-medium flex items-center justify-center">用户属性</span><span class="flex-1 h-8 rounded-lg text-slate-500 flex items-center justify-center">固定值</span><span class="flex-1 h-8 rounded-lg text-slate-500 flex items-center justify-center">授权单</span></div></label>
          <label class="block"><span class="text-xs text-slate-500">适用模型</span><div class="mt-1 flex flex-wrap gap-1.5"><span class="text-xs px-2.5 py-1 rounded-full bg-brand-50 text-brand-600">订单明细模型</span><span class="text-xs px-2.5 py-1 rounded-full bg-brand-50 text-brand-600">门店档案</span></div></label>
          <label class="block"><span class="text-xs text-slate-500">适用对象</span><div class="mt-1 flex flex-wrap gap-1.5"><span class="text-xs px-2.5 py-1 rounded-full bg-aqua-50 text-aqua-500">华东运营部</span><span class="text-xs px-2.5 py-1 rounded-full bg-aqua-50 text-aqua-500">华南运营部</span></div></label>
          <label class="block"><span class="text-xs text-slate-500">期限</span><div class="mt-1 h-10 px-3 rounded-xl bg-canvas/60 flex items-center">长期 · 随组织调整自动更新</div></label>
          <button class="w-full h-10 rounded-2xl bg-brand-500 text-white font-medium">保存规则</button>
        </section>
        <section id="preview" class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5 self-start">
          <h2 class="font-semibold text-slate-900">效果预览 · 同一查询，不同用户</h2>
          <p class="text-xs text-slate-500 mt-1 font-mono">SELECT region, SUM(pay_amt) FROM 订单明细 GROUP BY region</p>
          <div class="mt-4 grid grid-cols-1 md:grid-cols-2 gap-4">
            <div class="rounded-2xl border border-slate-100 overflow-hidden">
              <div class="px-4 py-3 bg-canvas/40 flex items-center gap-2 text-sm"><span class="w-6 h-6 rounded-full object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span>周雨桐 · 华东</div>
              <table class="w-full text-sm"><tbody class="divide-y divide-slate-100 font-mono text-[13px]"><tr><td class="px-4 py-2.5 font-sans">华东</td><td class="px-4 py-2.5 text-right">¥ 8,214 万</td></tr><tr class="text-slate-300"><td class="px-4 py-2.5 font-sans">华南</td><td class="px-4 py-2.5 text-right font-sans text-xs">无权访问 · 已过滤</td></tr><tr class="text-slate-300"><td class="px-4 py-2.5 font-sans">华北</td><td class="px-4 py-2.5 text-right font-sans text-xs">无权访问 · 已过滤</td></tr></tbody></table>
            </div>
            <div class="rounded-2xl border border-slate-100 overflow-hidden">
              <div class="px-4 py-3 bg-canvas/40 flex items-center gap-2 text-sm"><span class="w-6 h-6 rounded-full object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span>赵敏华 · 华东 + 华南</div>
              <table class="w-full text-sm"><tbody class="divide-y divide-slate-100 font-mono text-[13px]"><tr><td class="px-4 py-2.5 font-sans">华东</td><td class="px-4 py-2.5 text-right">¥ 8,214 万</td></tr><tr><td class="px-4 py-2.5 font-sans">华南</td><td class="px-4 py-2.5 text-right">¥ 5,902 万</td></tr><tr class="text-slate-300"><td class="px-4 py-2.5 font-sans">华北</td><td class="px-4 py-2.5 text-right font-sans text-xs">无权访问 · 已过滤</td></tr></tbody></table>
            </div>
          </div>
        </section>
      </div>
    </main>
</template>
