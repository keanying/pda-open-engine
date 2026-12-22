<!--
[INPUT]: UX Pilot 的API目录设计和工作区交互。
[OUTPUT]: API目录页面。
[POS]: PDD 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="flex flex-wrap items-end justify-between gap-3 px-1">
        <div>
          <div class="text-xs text-slate-400">PDD 数据服务 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 服务目录</div>
          <h1 class="text-2xl font-semibold text-slate-900 mt-1">API 目录</h1>
          <p class="text-sm text-slate-500 mt-1">把标签、模型、SQL 或查询方案发布为可订阅、可监控的 API。首版仅内网提供服务。</p>
        </div>
      </div>
      <section id="create" class="grid grid-cols-2 xl:grid-cols-4 gap-4">
        <a href="#/request" class="rounded-[24px] bg-white p-5 shadow-sm hover:ring-2 hover:ring-brand-200 block"><span class="w-11 h-11 rounded-2xl bg-brand-500 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-tags"></i></span><div class="mt-3 font-semibold text-slate-900">基于标签创建</div><div class="text-xs text-slate-500 mt-1">选择口径兼容的指标、维度与筛选，保留标签版本</div></a>
        <a href="#/request" class="rounded-[24px] bg-white p-5 shadow-sm hover:ring-2 hover:ring-brand-200 block"><span class="w-11 h-11 rounded-2xl bg-aqua-400 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-table-cells"></i></span><div class="mt-3 font-semibold text-slate-900">基于数据模型</div><div class="text-xs text-slate-500 mt-1">选择输出字段、过滤条件和排序，明细或汇总</div></a>
        <a href="#/request" class="rounded-[24px] bg-white p-5 shadow-sm hover:ring-2 hover:ring-brand-200 block"><span class="w-11 h-11 rounded-2xl bg-slate-800 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-code"></i></span><div class="mt-3 font-semibold text-slate-900">基于自定义 SQL</div><div class="text-xs text-slate-500 mt-1">编写只读查询，标记参数槽位，确认返回列</div></a>
        <a href="#/reuse" class="rounded-[24px] bg-white p-5 shadow-sm hover:ring-2 hover:ring-brand-200 block"><span class="w-11 h-11 rounded-2xl bg-coral-500 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-regular fa-bookmark"></i></span><div class="mt-3 font-semibold text-slate-900">基于 PDQ 查询方案</div><div class="text-xs text-slate-500 mt-1">复制定义生成草稿，不复制结果与个人权限</div></a>
      </section>
      <div class="grid grid-cols-1 xl:grid-cols-[220px_minmax(0,1fr)] gap-5">
        <aside id="groups" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-3 self-start text-sm space-y-1">
          <a class="flex items-center gap-3 px-3 py-2.5 rounded-2xl bg-brand-500 text-white font-semibold"><i aria-hidden="true" class="fa-solid fa-layer-group w-4"></i>全部<span class="ml-auto text-[11px]">158</span></a>
          <a class="flex items-center gap-3 px-3 py-2.5 rounded-2xl hover:bg-slate-50"><i aria-hidden="true" class="fa-solid fa-star w-4 text-amber-400"></i>我的收藏<span class="ml-auto text-[11px] text-slate-400">6</span></a>
          <div class="border-t border-slate-100 my-2"></div>
          <a class="flex items-center gap-3 px-3 py-2.5 rounded-2xl hover:bg-slate-50"><i aria-hidden="true" class="fa-regular fa-folder w-4 text-slate-400"></i>销售<span class="ml-auto text-[11px] text-slate-400">46</span></a>
          <a class="flex items-center gap-3 px-3 py-2.5 rounded-2xl hover:bg-slate-50"><i aria-hidden="true" class="fa-regular fa-folder w-4 text-slate-400"></i>会员<span class="ml-auto text-[11px] text-slate-400">31</span></a>
          <a class="flex items-center gap-3 px-3 py-2.5 rounded-2xl hover:bg-slate-50"><i aria-hidden="true" class="fa-regular fa-folder w-4 text-slate-400"></i>商品<span class="ml-auto text-[11px] text-slate-400">22</span></a>
          <a class="flex items-center gap-3 px-3 py-2.5 rounded-2xl hover:bg-slate-50"><i aria-hidden="true" class="fa-regular fa-folder w-4 text-slate-400"></i>供应链<span class="ml-auto text-[11px] text-slate-400">9</span></a>
          <a class="flex items-center gap-3 px-3 py-2.5 rounded-2xl hover:bg-slate-50"><i aria-hidden="true" class="fa-regular fa-folder w-4 text-slate-400"></i>未分组<span class="ml-auto text-[11px] text-slate-400">50</span></a>
        </aside>
        <section id="api-table" class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden self-start">
          <div class="flex flex-wrap items-center gap-2 px-5 pt-5 pb-4">
            <span class="text-xs px-3 py-1.5 rounded-full bg-brand-500 text-white">全部</span>
            <span class="text-xs px-3 py-1.5 rounded-full bg-canvas/70 text-slate-600">草稿</span>
            <span class="text-xs px-3 py-1.5 rounded-full bg-canvas/70 text-slate-600">测试中</span>
            <span class="text-xs px-3 py-1.5 rounded-full bg-canvas/70 text-slate-600">已发布</span>
            <span class="text-xs px-3 py-1.5 rounded-full bg-canvas/70 text-slate-600">已下线</span>
            <div class="ml-auto h-9 px-3 rounded-xl bg-canvas/70 flex items-center gap-2 w-56"><i aria-hidden="true" class="fa-solid fa-magnifying-glass text-[11px] text-slate-400"></i><span class="text-xs text-slate-400">名称、编码、路径</span></div>
          </div>
          <div class="overflow-x-auto">
            <table class="w-full text-sm min-w-[800px]">
              <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100 whitespace-nowrap"><th class="font-medium px-5 py-2.5 w-8"></th><th class="font-medium px-2 py-2.5">接口</th><th class="font-medium px-3 py-2.5">路径</th><th class="font-medium px-3 py-2.5">版本</th><th class="font-medium px-3 py-2.5">状态</th><th class="font-medium px-3 py-2.5">订阅应用</th><th class="font-medium px-5 py-2.5">负责人</th></tr></thead>
              <tbody class="divide-y divide-slate-100 whitespace-nowrap">
                <tr><td class="px-5 py-3"><i aria-hidden="true" class="fa-solid fa-star text-amber-400"></i></td><td class="px-2 py-3"><a href="#/documentation" class="font-medium text-slate-900 hover:text-brand-600">门店支付金额日汇总</a><div class="text-[11px] text-slate-400">基于标签 · 销售</div></td><td class="px-3 py-3"><span class="text-[10px] font-bold font-mono px-1.5 py-0.5 rounded bg-coral-500 text-white mr-1">POST</span><span class="font-mono text-xs">/sales/store-daily</span></td><td class="px-3 py-3 font-mono text-xs">v2</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">已发布</span></td><td class="px-3 py-3 text-xs">3</td><td class="px-5 py-3 text-xs">何嘉豪</td></tr>
                <tr class="bg-brand-50/50"><td class="px-5 py-3"><i aria-hidden="true" class="fa-regular fa-star text-slate-300"></i></td><td class="px-2 py-3"><a href="#/api" class="font-medium text-slate-900 hover:text-brand-600">门店销售汇总接口</a><div class="text-[11px] text-slate-400">基于查询方案 · 销售</div></td><td class="px-3 py-3"><span class="text-[10px] font-bold font-mono px-1.5 py-0.5 rounded bg-coral-500 text-white mr-1">POST</span><span class="font-mono text-xs">/sales/store-summary</span></td><td class="px-3 py-3 font-mono text-xs">v0.3</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100 text-slate-600">草稿</span></td><td class="px-3 py-3 text-xs">—</td><td class="px-5 py-3 text-xs">林晓</td></tr>
                <tr><td class="px-5 py-3"><i aria-hidden="true" class="fa-solid fa-star text-amber-400"></i></td><td class="px-2 py-3"><a href="#/documentation" class="font-medium text-slate-900 hover:text-brand-600">会员标签画像</a><div class="text-[11px] text-slate-400">基于标签 · 会员</div></td><td class="px-3 py-3"><span class="text-[10px] font-bold font-mono px-1.5 py-0.5 rounded bg-coral-500 text-white mr-1">POST</span><span class="font-mono text-xs">/member/profile-tags</span></td><td class="px-3 py-3 font-mono text-xs">v3</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-sky-50 text-sky-700">v4 测试中</span></td><td class="px-3 py-3 text-xs">5</td><td class="px-5 py-3 text-xs">周雨桐</td></tr>
                <tr><td class="px-5 py-3"><i aria-hidden="true" class="fa-regular fa-star text-slate-300"></i></td><td class="px-2 py-3"><a href="#/documentation" class="font-medium text-slate-900 hover:text-brand-600">订单状态查询</a><div class="text-[11px] text-slate-400">基于模型 · 销售</div></td><td class="px-3 py-3"><span class="text-[10px] font-bold font-mono px-1.5 py-0.5 rounded bg-aqua-500 text-white mr-1">GET</span><span class="font-mono text-xs">/order/status</span></td><td class="px-3 py-3 font-mono text-xs">v4</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">已发布</span></td><td class="px-3 py-3 text-xs">8</td><td class="px-5 py-3 text-xs">何嘉豪</td></tr>
                <tr><td class="px-5 py-3"><i aria-hidden="true" class="fa-regular fa-star text-slate-300"></i></td><td class="px-2 py-3"><a href="#/documentation" class="font-medium text-slate-900 hover:text-brand-600">商品动销率</a><div class="text-[11px] text-slate-400">基于 SQL · 商品</div></td><td class="px-3 py-3"><span class="text-[10px] font-bold font-mono px-1.5 py-0.5 rounded bg-aqua-500 text-white mr-1">GET</span><span class="font-mono text-xs">/goods/sell-through</span></td><td class="px-3 py-3 font-mono text-xs">v1</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">已发布</span></td><td class="px-3 py-3 text-xs">2</td><td class="px-5 py-3 text-xs">林晓</td></tr>
                <tr class="text-slate-400"><td class="px-5 py-3"><i aria-hidden="true" class="fa-regular fa-star"></i></td><td class="px-2 py-3"><div class="font-medium">会员积分流水</div><div class="text-[11px]">基于模型 · 会员</div></td><td class="px-3 py-3"><span class="text-[10px] font-bold font-mono px-1.5 py-0.5 rounded bg-slate-300 text-white mr-1">GET</span><span class="font-mono text-xs">/member/points-log</span></td><td class="px-3 py-3 font-mono text-xs">v1</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100">已下线</span></td><td class="px-3 py-3 text-xs">0</td><td class="px-5 py-3 text-xs">周雨桐</td></tr>
              </tbody>
            </table>
          </div>
        </section>
      </div>
    </main>
</template>
