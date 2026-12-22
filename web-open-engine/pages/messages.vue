<!--
[INPUT]: UX Pilot 的消息中心设计和工作区交互。
[OUTPUT]: 消息中心页面。
[POS]: PDA 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="flex flex-wrap items-end justify-between gap-3 px-1">
        <div>
          <h1 class="text-2xl font-semibold text-slate-900">消息中心</h1>
          <p class="text-sm text-slate-500 mt-1">审批结果、权限到期、资产变更和异常通知，点击可跳转到原对象。</p>
        </div>
        <button class="h-10 px-4 rounded-2xl bg-white text-sm text-slate-700"><i aria-hidden="true" class="fa-solid fa-check-double mr-2 text-brand-500"></i>全部标为已读</button>
      </div>
      <div id="layout" class="grid grid-cols-1 lg:grid-cols-[200px_minmax(0,1fr)] xl:grid-cols-[200px_minmax(0,1fr)_380px] gap-5">
        <aside id="categories" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-3 self-start text-sm space-y-1">
          <a class="flex items-center gap-3 px-3 py-2.5 rounded-2xl bg-brand-500 text-white font-semibold"><i aria-hidden="true" class="fa-solid fa-inbox w-4"></i>全部<span class="ml-auto text-[11px] px-1.5 rounded-full bg-white/20">5</span></a>
          <a class="flex items-center gap-3 px-3 py-2.5 rounded-2xl hover:bg-slate-50 text-slate-600"><i aria-hidden="true" class="fa-solid fa-stamp w-4 text-emerald-500"></i>审批结果<span class="ml-auto text-[11px] px-1.5 rounded-full bg-coral-500 text-white">1</span></a>
          <a class="flex items-center gap-3 px-3 py-2.5 rounded-2xl hover:bg-slate-50 text-slate-600"><i aria-hidden="true" class="fa-regular fa-clock w-4 text-amber-500"></i>权限到期<span class="ml-auto text-[11px] px-1.5 rounded-full bg-coral-500 text-white">1</span></a>
          <a class="flex items-center gap-3 px-3 py-2.5 rounded-2xl hover:bg-slate-50 text-slate-600"><i aria-hidden="true" class="fa-solid fa-code-branch w-4 text-brand-500"></i>资产变更<span class="ml-auto text-[11px] px-1.5 rounded-full bg-coral-500 text-white">2</span></a>
          <a class="flex items-center gap-3 px-3 py-2.5 rounded-2xl hover:bg-slate-50 text-slate-600"><i aria-hidden="true" class="fa-solid fa-triangle-exclamation w-4 text-coral-500"></i>异常通知<span class="ml-auto text-[11px] px-1.5 rounded-full bg-coral-500 text-white">1</span></a>
          <div class="border-t border-slate-100 my-2"></div>
          <a class="flex items-center gap-3 px-3 py-2.5 rounded-2xl hover:bg-slate-50 text-slate-500"><i aria-hidden="true" class="fa-solid fa-sliders w-4"></i>通知设置</a>
        </aside>
        <section id="message-list" class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-3">
          <div class="flex items-center gap-2 px-3 pt-2 pb-3">
            <div class="flex p-1 rounded-xl bg-canvas/70 text-xs"><button class="px-3 h-7 rounded-lg bg-white shadow-sm font-medium">全部</button><button class="px-3 h-7 rounded-lg text-slate-500">未读</button></div>
          </div>
          <div class="px-3 py-1 text-[11px] font-medium text-slate-400">今天</div>
          <ul class="space-y-1">
            <li class="flex gap-3 p-3 rounded-2xl hover:bg-slate-50">
              <span class="w-10 h-10 rounded-2xl bg-emerald-50 text-emerald-600 flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-check"></i></span>
              <div class="min-w-0 flex-1"><div class="flex items-center gap-2"><span class="text-sm font-semibold text-slate-900 truncate">导出审批已通过</span><span class="w-2 h-2 rounded-full bg-brand-500 shrink-0"></span><span class="ml-auto text-[11px] text-slate-400 shrink-0">08:29</span></div><div class="text-xs text-slate-500 mt-0.5 truncate">华东门店日销售.xlsx 已获批，正在生成文件，可在任务中心查看进度</div></div>
            </li>
            <li class="flex gap-3 p-3 rounded-2xl bg-brand-50 ring-1 ring-brand-200">
              <span class="w-10 h-10 rounded-2xl bg-brand-500 text-white flex items-center justify-center shrink-0 shadow-md shadow-brand-500/30"><i aria-hidden="true" class="fa-solid fa-code-branch"></i></span>
              <div class="min-w-0 flex-1"><div class="flex items-center gap-2"><span class="text-sm font-semibold text-slate-900 truncate">资产变更 · 订单明细模型 v5</span><span class="w-2 h-2 rounded-full bg-brand-500 shrink-0"></span><span class="ml-auto text-[11px] text-slate-400 shrink-0">07:55</span></div><div class="text-xs text-slate-500 mt-0.5 truncate">新增字段 coupon_amt，影响 3 个标签、2 个 API</div></div>
            </li>
            <li class="flex gap-3 p-3 rounded-2xl hover:bg-slate-50">
              <span class="w-10 h-10 rounded-2xl bg-coral-50 text-coral-500 flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-triangle-exclamation"></i></span>
              <div class="min-w-0 flex-1"><div class="flex items-center gap-2"><span class="text-sm font-semibold text-slate-900 truncate">异常通知 · 门店销售 API 耗时升高</span><span class="w-2 h-2 rounded-full bg-brand-500 shrink-0"></span><span class="ml-auto text-[11px] text-slate-400 shrink-0">07:20</span></div><div class="text-xs text-slate-500 mt-0.5 truncate">P95 响应耗时升至 860ms，超过阈值 500ms</div></div>
            </li>
            <li class="flex gap-3 p-3 rounded-2xl hover:bg-slate-50">
              <span class="w-10 h-10 rounded-2xl bg-violet-50 text-violet-600 flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-chart-line"></i></span>
              <div class="min-w-0 flex-1"><div class="flex items-center gap-2"><span class="text-sm font-semibold text-slate-900 truncate">质量告警 · 支付金额合计 日环比 +18.4%</span><span class="w-2 h-2 rounded-full bg-brand-500 shrink-0"></span><span class="ml-auto text-[11px] text-slate-400 shrink-0">06:10</span></div><div class="text-xs text-slate-500 mt-0.5 truncate">超出波动阈值 15%，请确认是否为业务大促影响</div></div>
            </li>
          </ul>
          <div class="px-3 pt-3 pb-1 text-[11px] font-medium text-slate-400">昨天</div>
          <ul class="space-y-1">
            <li class="flex gap-3 p-3 rounded-2xl hover:bg-slate-50">
              <span class="w-10 h-10 rounded-2xl bg-amber-50 text-amber-600 flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-regular fa-clock"></i></span>
              <div class="min-w-0 flex-1"><div class="flex items-center gap-2"><span class="text-sm font-semibold text-slate-900 truncate">权限到期 · 会员手机号脱敏查询</span><span class="w-2 h-2 rounded-full bg-brand-500 shrink-0"></span><span class="ml-auto text-[11px] text-slate-400 shrink-0">18:00</span></div><div class="text-xs text-slate-500 mt-0.5 truncate">将于 06-21 到期，到期后相关查询将停止</div></div>
            </li>
            <li class="flex gap-3 p-3 rounded-2xl hover:bg-slate-50 opacity-70">
              <span class="w-10 h-10 rounded-2xl bg-rose-50 text-rose-500 flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-xmark"></i></span>
              <div class="min-w-0 flex-1"><div class="flex items-center gap-2"><span class="text-sm font-medium text-slate-700 truncate">导出申请被驳回 · 门店订单明细.csv</span><span class="ml-auto text-[11px] text-slate-400 shrink-0">16:52</span></div><div class="text-xs text-slate-500 mt-0.5 truncate">王振宇：请移除手机号字段，或单独申请明文导出</div></div>
            </li>
            <li class="flex gap-3 p-3 rounded-2xl hover:bg-slate-50 opacity-70">
              <span class="w-10 h-10 rounded-2xl bg-brand-50 text-brand-600 flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-rotate-left"></i></span>
              <div class="min-w-0 flex-1"><div class="flex items-center gap-2"><span class="text-sm font-medium text-slate-700 truncate">标签审核退回 · 大额订单</span><span class="ml-auto text-[11px] text-slate-400 shrink-0">11:30</span></div><div class="text-xs text-slate-500 mt-0.5 truncate">需补充实付金额 ≥ 1000 元的币种口径</div></div>
            </li>
          </ul>
        </section>
        <section id="message-detail" class="lg:col-span-2 xl:col-span-1 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-6 self-start">
          <div class="flex items-center gap-2">
            <span class="text-[11px] px-2 py-0.5 rounded-full bg-brand-50 text-brand-600">资产变更</span>
            <span class="text-[11px] text-slate-400">今天 07:55 · 来自 PDT 标签中心</span>
          </div>
          <h2 class="mt-3 text-lg font-semibold text-slate-900">订单明细模型 v5 新增字段</h2>
          <p class="mt-2 text-sm text-slate-600 leading-relaxed">数据负责人王振宇发布了订单明细模型 v5。你负责或引用的资产可能受影响，请在 7 日内核对。</p>
          <div class="mt-4 rounded-2xl bg-canvas/50 p-4 font-mono text-xs space-y-1.5">
            <div class="text-slate-400">dwd_order_detail  v4 → v5</div>
            <div class="text-emerald-700 bg-emerald-50 rounded px-2 py-1">+ coupon_amt  DECIMAL(18,2)  优惠券抵扣金额</div>
            <div class="text-amber-700 bg-amber-50 rounded px-2 py-1">~ pay_amt     说明更新：已扣除优惠券</div>
          </div>
          <div class="mt-5 text-xs font-medium text-slate-500 mb-2">影响范围</div>
          <ul class="space-y-2 text-sm">
            <li class="flex items-center gap-3 p-3 rounded-2xl border border-slate-100"><i aria-hidden="true" class="fa-solid fa-tag text-brand-500"></i><span class="flex-1 truncate">支付金额合计 v3</span><span class="text-[11px] text-slate-400">标签</span></li>
            <li class="flex items-center gap-3 p-3 rounded-2xl border border-slate-100"><i aria-hidden="true" class="fa-solid fa-tag text-brand-500"></i><span class="flex-1 truncate">客单价 v1 · 我创建</span><span class="text-[11px] text-slate-400">标签</span></li>
            <li class="flex items-center gap-3 p-3 rounded-2xl border border-slate-100"><i aria-hidden="true" class="fa-solid fa-plug text-[#5A8DF0]"></i><span class="flex-1 truncate">门店销售汇总接口 · 草稿</span><span class="text-[11px] text-slate-400">API</span></li>
            <li class="flex items-center gap-3 p-3 rounded-2xl border border-slate-100"><i aria-hidden="true" class="fa-solid fa-magnifying-glass-chart text-aqua-500"></i><span class="flex-1 truncate">门店支付金额 · 近 30 日</span><span class="text-[11px] text-slate-400">查询方案</span></li>
          </ul>
          <div class="mt-5 flex flex-wrap gap-2">
            <a href="#/tags" class="h-10 px-4 rounded-2xl bg-brand-500 text-white text-sm font-medium flex items-center shadow-sm shadow-brand-500/30">查看原对象 <i aria-hidden="true" class="fa-solid fa-arrow-right ml-2 text-xs"></i></a>
            <a href="#/tags" class="h-10 px-4 rounded-2xl bg-brand-50 text-brand-600 text-sm font-medium flex items-center">查看血缘</a>
            <button class="h-10 px-4 rounded-2xl bg-canvas/70 text-slate-600 text-sm">标为已读</button>
          </div>
        </section>
      </div>
    </main>
</template>
