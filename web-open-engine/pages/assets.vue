<!--
[INPUT]: UX Pilot 的我的资产设计和工作区交互。
[OUTPUT]: 我的资产页面。
[POS]: PDA 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="px-1">
        <h1 class="text-2xl font-semibold text-slate-900">我的资产</h1>
        <p class="text-sm text-slate-500 mt-1">我创建、负责、已获权和收藏的模型、标签与 API，集中查看版本、发布状态与权限到期。</p>
      </div>
      <section id="asset-tabs" class="grid grid-cols-2 xl:grid-cols-4 gap-4">
        <button class="text-left rounded-[28px] bg-white p-5 shadow-sm shadow-slate-900/[0.04] hover:ring-2 hover:ring-brand-200">
          <div class="flex items-center justify-between"><span class="text-sm text-slate-500">我创建的</span><span class="w-10 h-10 rounded-2xl bg-aqua-400 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-pen-nib"></i></span></div>
          <div class="mt-3 text-[28px] font-semibold text-slate-900">14</div>
          <div class="text-xs text-slate-500">草稿 3 · 审核中 2 · 已发布 9</div>
        </button>
        <button class="text-left rounded-[28px] bg-white p-5 shadow-sm shadow-slate-900/[0.04] hover:ring-2 hover:ring-brand-200">
          <div class="flex items-center justify-between"><span class="text-sm text-slate-500">我负责的</span><span class="w-10 h-10 rounded-2xl bg-[#5A8DF0] text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-user-shield"></i></span></div>
          <div class="mt-3 text-[28px] font-semibold text-slate-900">9</div>
          <div class="text-xs text-slate-500">质量异常 <span class="text-coral-500 font-medium">1</span> · 闲置 2</div>
        </button>
        <button class="relative overflow-hidden text-left rounded-[28px] bg-brand-500 text-white p-5 shadow-lg shadow-brand-500/25">
          <div class="pointer-events-none absolute -right-8 -bottom-10 w-32 h-32 rounded-full border-[18px] border-white/10"></div>
          <div class="flex items-center justify-between"><span class="text-sm text-white/80">已获权</span><span class="w-10 h-10 rounded-2xl bg-white text-brand-500 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-key"></i></span></div>
          <div class="mt-3 text-[28px] font-semibold">23</div>
          <div class="text-xs text-white/75">7 日内到期 2 · 审批中 1</div>
        </button>
        <button class="text-left rounded-[28px] bg-white p-5 shadow-sm shadow-slate-900/[0.04] hover:ring-2 hover:ring-brand-200">
          <div class="flex items-center justify-between"><span class="text-sm text-slate-500">已收藏</span><span class="w-10 h-10 rounded-2xl bg-coral-500 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-star"></i></span></div>
          <div class="mt-3 text-[28px] font-semibold text-slate-900">11</div>
          <div class="text-xs text-slate-500">有更新 3</div>
        </button>
      </section>
      <div id="layout" class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_320px] gap-5">
        <section id="granted" class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden">
          <div class="flex flex-wrap items-center gap-3 px-5 pt-5 pb-4">
            <h2 class="font-semibold text-slate-900 mr-2">已获权资产</h2>
            <div class="flex flex-wrap gap-1.5">
              <span class="text-xs px-3 py-1.5 rounded-full bg-brand-500 text-white">全部</span>
              <span class="text-xs px-3 py-1.5 rounded-full bg-canvas/70 text-slate-600">模型</span>
              <span class="text-xs px-3 py-1.5 rounded-full bg-canvas/70 text-slate-600">标签</span>
              <span class="text-xs px-3 py-1.5 rounded-full bg-canvas/70 text-slate-600">字段</span>
              <span class="text-xs px-3 py-1.5 rounded-full bg-canvas/70 text-slate-600">API</span>
            </div>
            <div class="ml-auto h-9 px-3 rounded-xl bg-canvas/70 flex items-center gap-2 w-48"><i aria-hidden="true" class="fa-solid fa-magnifying-glass text-[11px] text-slate-400"></i><input class="bg-transparent outline-none text-xs w-full placeholder:text-slate-400" placeholder="搜索资产"></div>
          </div>
          <div class="overflow-x-auto">
            <table class="w-full text-sm min-w-[720px]">
              <thead>
                <tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100 whitespace-nowrap">
                  <th class="font-medium px-5 py-2.5">资产</th>
                  <th class="font-medium px-3 py-2.5">等级</th>
                  <th class="font-medium px-3 py-2.5">我的权限</th>
                  <th class="font-medium px-3 py-2.5">授权范围</th>
                  <th class="font-medium px-3 py-2.5">到期</th>
                  <th class="font-medium px-5 py-2.5 text-right">操作</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-slate-100">
                <tr>
                  <td class="px-5 py-3.5"><div class="flex items-center gap-3"><span class="w-9 h-9 rounded-xl bg-slate-100 text-slate-600 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-font text-xs"></i></span><div><div class="font-medium text-slate-800">会员手机号</div><div class="text-[11px] font-mono text-slate-400 whitespace-nowrap">member.mobile · 字段</div></div></div></td>
                  <td class="px-3 py-3.5"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-amber-100 text-amber-700">F3</span></td>
                  <td class="px-3 py-3.5"><div class="flex flex-wrap gap-1 text-[10px]"><span class="px-1.5 py-0.5 rounded bg-emerald-50 text-emerald-700">查看</span><span class="px-1.5 py-0.5 rounded bg-emerald-50 text-emerald-700">查询·脱敏</span><span class="px-1.5 py-0.5 rounded bg-slate-100 text-slate-400 line-through">明文</span><span class="px-1.5 py-0.5 rounded bg-slate-100 text-slate-400 line-through">导出</span></div></td>
                  <td class="px-3 py-3.5 text-xs text-slate-600 whitespace-nowrap">华东区</td>
                  <td class="px-3 py-3.5 whitespace-nowrap"><div class="text-xs font-medium text-coral-500">06-21</div><div class="text-[10px] text-coral-500">3 日后</div></td>
                  <td class="px-5 py-3.5 text-right whitespace-nowrap"><a href="#/apply" class="h-8 px-3 rounded-xl bg-coral-500 text-white text-xs font-medium inline-flex items-center">续期</a></td>
                </tr>
                <tr>
                  <td class="px-5 py-3.5"><div class="flex items-center gap-3"><span class="w-9 h-9 rounded-xl bg-aqua-50 text-aqua-500 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-table-cells text-xs"></i></span><div><div class="font-medium text-slate-800">会员档案模型</div><div class="text-[11px] font-mono text-slate-400 whitespace-nowrap">dim_member · 物理表模型 · v7</div></div></div></td>
                  <td class="px-3 py-3.5"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-amber-100 text-amber-700">F3</span></td>
                  <td class="px-3 py-3.5"><div class="flex flex-wrap gap-1 text-[10px]"><span class="px-1.5 py-0.5 rounded bg-emerald-50 text-emerald-700">查看</span><span class="px-1.5 py-0.5 rounded bg-emerald-50 text-emerald-700">查询</span><span class="px-1.5 py-0.5 rounded bg-slate-100 text-slate-400 line-through">导出</span></div></td>
                  <td class="px-3 py-3.5 text-xs text-slate-600 whitespace-nowrap">销售数据组</td>
                  <td class="px-3 py-3.5 whitespace-nowrap"><div class="text-xs font-medium text-amber-600">06-24</div><div class="text-[10px] text-amber-600">6 日后</div></td>
                  <td class="px-5 py-3.5 text-right whitespace-nowrap"><a href="#/apply" class="h-8 px-3 rounded-xl bg-brand-50 text-brand-600 text-xs font-medium inline-flex items-center">续期</a></td>
                </tr>
                <tr>
                  <td class="px-5 py-3.5"><div class="flex items-center gap-3"><span class="w-9 h-9 rounded-xl bg-aqua-50 text-aqua-500 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-table-cells text-xs"></i></span><div><div class="font-medium text-slate-800">订单明细模型</div><div class="text-[11px] font-mono text-slate-400 whitespace-nowrap">dwd_order_detail · v5</div></div></div></td>
                  <td class="px-3 py-3.5"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span></td>
                  <td class="px-3 py-3.5"><div class="flex flex-wrap gap-1 text-[10px]"><span class="px-1.5 py-0.5 rounded bg-emerald-50 text-emerald-700">查看</span><span class="px-1.5 py-0.5 rounded bg-emerald-50 text-emerald-700">查询</span><span class="px-1.5 py-0.5 rounded bg-emerald-50 text-emerald-700">API 发布</span></div></td>
                  <td class="px-3 py-3.5 text-xs text-slate-600 whitespace-nowrap">全部门店</td>
                  <td class="px-3 py-3.5 whitespace-nowrap"><div class="text-xs text-slate-700">08-30</div><div class="text-[10px] text-slate-400">73 日后</div></td>
                  <td class="px-5 py-3.5 text-right whitespace-nowrap"><a href="#/analysis" class="h-8 px-3 rounded-xl bg-canvas/70 text-slate-700 text-xs inline-flex items-center">查询</a></td>
                </tr>
                <tr class="bg-amber-50/40">
                  <td class="px-5 py-3.5"><div class="flex items-center gap-3"><span class="w-9 h-9 rounded-xl bg-brand-50 text-brand-600 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-tag text-xs"></i></span><div><div class="font-medium text-slate-800">支付金额合计</div><div class="text-[11px] font-mono text-slate-400 whitespace-nowrap">TAG_PAY_AMT_SUM · v3</div></div></div></td>
                  <td class="px-3 py-3.5"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span></td>
                  <td class="px-3 py-3.5"><div class="flex flex-wrap gap-1 text-[10px]"><span class="px-1.5 py-0.5 rounded bg-emerald-50 text-emerald-700">查看</span><span class="px-1.5 py-0.5 rounded bg-amber-100 text-amber-700">查询 · 审批中</span></div></td>
                  <td class="px-3 py-3.5 text-xs text-slate-600 whitespace-nowrap">华东区门店</td>
                  <td class="px-3 py-3.5 text-xs text-slate-400">申请 30 日</td>
                  <td class="px-5 py-3.5 text-right whitespace-nowrap"><a href="#/approvals" class="h-8 px-3 rounded-xl bg-canvas/70 text-slate-700 text-xs inline-flex items-center">查看申请</a></td>
                </tr>
                <tr>
                  <td class="px-5 py-3.5"><div class="flex items-center gap-3"><span class="w-9 h-9 rounded-xl bg-blue-50 text-blue-500 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-plug text-xs"></i></span><div><div class="font-medium text-slate-800">会员标签画像接口</div><div class="text-[11px] font-mono text-slate-400 whitespace-nowrap">/member/profile-tags · v3</div></div></div></td>
                  <td class="px-3 py-3.5"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span></td>
                  <td class="px-3 py-3.5"><div class="flex flex-wrap gap-1 text-[10px]"><span class="px-1.5 py-0.5 rounded bg-emerald-50 text-emerald-700">API 调用 · 测试应用</span></div></td>
                  <td class="px-3 py-3.5 text-xs text-slate-600 whitespace-nowrap">额度 1万/日</td>
                  <td class="px-3 py-3.5 whitespace-nowrap"><div class="text-xs text-slate-700">2026-06-01</div><div class="text-[10px] text-slate-400">1 年期</div></td>
                  <td class="px-5 py-3.5 text-right whitespace-nowrap"><a href="#/api" class="h-8 px-3 rounded-xl bg-canvas/70 text-slate-700 text-xs inline-flex items-center">接口文档</a></td>
                </tr>
                <tr>
                  <td class="px-5 py-3.5"><div class="flex items-center gap-3"><span class="w-9 h-9 rounded-xl bg-brand-50 text-brand-600 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-tag text-xs"></i></span><div><div class="font-medium text-slate-800">门店数</div><div class="text-[11px] font-mono text-slate-400 whitespace-nowrap">TAG_STORE_CNT · v1</div></div></div></td>
                  <td class="px-3 py-3.5"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-emerald-100 text-emerald-700">F1</span></td>
                  <td class="px-3 py-3.5"><div class="flex flex-wrap gap-1 text-[10px]"><span class="px-1.5 py-0.5 rounded bg-emerald-50 text-emerald-700">查看</span><span class="px-1.5 py-0.5 rounded bg-emerald-50 text-emerald-700">查询</span></div></td>
                  <td class="px-3 py-3.5 text-xs text-slate-600 whitespace-nowrap">公共</td>
                  <td class="px-3 py-3.5 text-xs text-slate-400">长期</td>
                  <td class="px-5 py-3.5 text-right whitespace-nowrap"><a href="#/analysis" class="h-8 px-3 rounded-xl bg-canvas/70 text-slate-700 text-xs inline-flex items-center">分析</a></td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>
        <aside class="space-y-5">
          <section id="expiry" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
            <h2 class="font-semibold text-slate-900">到期提醒</h2>
            <div class="mt-4 space-y-3">
              <div class="p-4 rounded-2xl bg-coral-50">
                <div class="flex items-center justify-between"><span class="text-sm font-medium text-slate-800">会员手机号</span><span class="text-xs font-semibold text-coral-500">3 日</span></div>
                <div class="mt-2 h-1.5 rounded-full bg-white"><div class="h-1.5 rounded-full bg-coral-500 w-[10%]"></div></div>
                <div class="mt-2 text-[11px] text-slate-500">到期后脱敏查询将停止，已保存的查询方案保留。</div>
              </div>
              <div class="p-4 rounded-2xl bg-amber-50">
                <div class="flex items-center justify-between"><span class="text-sm font-medium text-slate-800">会员档案模型</span><span class="text-xs font-semibold text-amber-600">6 日</span></div>
                <div class="mt-2 h-1.5 rounded-full bg-white"><div class="h-1.5 rounded-full bg-amber-500 w-[20%]"></div></div>
              </div>
            </div>
            <a href="#/review" class="mt-4 w-full h-10 rounded-2xl bg-brand-500 text-white text-sm font-medium flex items-center justify-center shadow-sm shadow-brand-500/30">批量申请续期</a>
          </section>
          <section id="perm-note" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
            <h2 class="font-semibold text-slate-900">授权说明</h2>
            <p class="mt-2 text-xs text-slate-500 leading-relaxed">查看、查询、明文、导出、API 发布、API 调用六项权限分别判断。能查询脱敏手机号，不代表可明文导出或发布为 API。</p>
            <div class="mt-3 grid grid-cols-3 gap-2 text-center text-[11px]">
              <div class="py-2 rounded-xl bg-canvas/50 text-slate-600"><i aria-hidden="true" class="fa-regular fa-eye block mb-1 text-brand-500"></i>查看</div>
              <div class="py-2 rounded-xl bg-canvas/50 text-slate-600"><i aria-hidden="true" class="fa-solid fa-magnifying-glass block mb-1 text-brand-500"></i>查询</div>
              <div class="py-2 rounded-xl bg-canvas/50 text-slate-600"><i aria-hidden="true" class="fa-solid fa-unlock block mb-1 text-brand-500"></i>明文</div>
              <div class="py-2 rounded-xl bg-canvas/50 text-slate-600"><i aria-hidden="true" class="fa-solid fa-file-export block mb-1 text-brand-500"></i>导出</div>
              <div class="py-2 rounded-xl bg-canvas/50 text-slate-600"><i aria-hidden="true" class="fa-solid fa-upload block mb-1 text-brand-500"></i>API 发布</div>
              <div class="py-2 rounded-xl bg-canvas/50 text-slate-600"><i aria-hidden="true" class="fa-solid fa-plug block mb-1 text-brand-500"></i>API 调用</div>
            </div>
          </section>
        </aside>
      </div>
    </main>
</template>
