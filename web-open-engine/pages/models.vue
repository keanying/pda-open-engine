<!--
[INPUT]: UX Pilot 的模型管理设计和工作区交互。
[OUTPUT]: 模型管理页面。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="px-1">
        <div class="text-xs text-slate-400">PDT 标签中心 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 资产组织</div>
        <h1 class="text-2xl font-semibold text-slate-900 mt-1">模型管理</h1>
      </div>
      <section id="create-types" class="grid grid-cols-1 md:grid-cols-3 gap-4">
        <button class="text-left rounded-[24px] bg-white p-5 shadow-sm shadow-slate-900/[0.04] hover:ring-2 hover:ring-brand-200 flex gap-4"><span class="w-11 h-11 rounded-2xl bg-aqua-400 text-white flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-table"></i></span><div><div class="font-semibold text-slate-900">新建物理表模型</div><div class="text-xs text-slate-500 mt-1">选择数据源和物理表，引入字段；明确主键与每行含义</div></div></button>
        <button class="text-left rounded-[24px] bg-white p-5 shadow-sm shadow-slate-900/[0.04] hover:ring-2 hover:ring-brand-200 flex gap-4"><span class="w-11 h-11 rounded-2xl bg-slate-800 text-white flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-code"></i></span><div><div class="font-semibold text-slate-900">新建 SQL 模型</div><div class="text-xs text-slate-500 mt-1">以只读 SQL 结果定义可复用数据集，声明数据粒度</div></div></button>
        <button class="text-left rounded-[24px] bg-white p-5 shadow-sm shadow-slate-900/[0.04] hover:ring-2 hover:ring-brand-200 flex gap-4"><span class="w-11 h-11 rounded-2xl bg-brand-500 text-white flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-diagram-project"></i></span><div><div class="font-semibold text-slate-900">新建关联模型</div><div class="text-xs text-slate-500 mt-1">选择多个模型，定义关联键与方式，提示重复统计风险</div></div></button>
      </section>
      <div class="grid grid-cols-1 xl:grid-cols-[280px_minmax(0,1fr)] gap-5">
        <aside id="model-list" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-4 self-start">
          <div class="flex flex-wrap gap-1.5 mb-3">
            <span class="text-[11px] px-2.5 py-1 rounded-full bg-brand-500 text-white">全部 12</span>
            <span class="text-[11px] px-2.5 py-1 rounded-full bg-canvas/70 text-slate-600">物理表 7</span>
            <span class="text-[11px] px-2.5 py-1 rounded-full bg-canvas/70 text-slate-600">SQL 3</span>
            <span class="text-[11px] px-2.5 py-1 rounded-full bg-canvas/70 text-slate-600">关联 2</span>
          </div>
          <ul class="space-y-1.5 text-sm">
            <li class="p-3 rounded-2xl bg-brand-50 ring-1 ring-brand-200"><div class="flex items-center justify-between"><span class="font-semibold text-slate-900">订单明细模型</span><span class="text-[10px] font-semibold px-1.5 rounded bg-sky-100 text-sky-700">F2</span></div><div class="text-[11px] text-slate-500 mt-0.5">物理表 · v5 · 48 字段</div></li>
            <li class="p-3 rounded-2xl hover:bg-slate-50"><div class="flex items-center justify-between"><span class="font-medium text-slate-800">订单收货人明细</span><span class="text-[10px] font-semibold px-1.5 rounded bg-amber-100 text-amber-700">F3</span></div><div class="text-[11px] text-slate-500 mt-0.5">物理表 · v2 · 14 字段</div></li>
            <li class="p-3 rounded-2xl hover:bg-slate-50"><div class="flex items-center justify-between"><span class="font-medium text-slate-800">日门店订单汇总</span><span class="text-[10px] font-semibold px-1.5 rounded bg-sky-100 text-sky-700">F2</span></div><div class="text-[11px] text-slate-500 mt-0.5">SQL · v3 · 粒度 门店×日</div></li>
            <li class="p-3 rounded-2xl hover:bg-slate-50"><div class="flex items-center justify-between"><span class="font-medium text-slate-800">订单 × 门店</span><span class="text-[10px] font-semibold px-1.5 rounded bg-sky-100 text-sky-700">F2</span></div><div class="text-[11px] text-slate-500 mt-0.5">关联 · v1 · 草稿</div></li>
            <li class="p-3 rounded-2xl hover:bg-slate-50"><div class="flex items-center justify-between"><span class="font-medium text-slate-800">订单退款明细</span><span class="text-[10px] font-semibold px-1.5 rounded bg-sky-100 text-sky-700">F2</span></div><div class="text-[11px] text-slate-500 mt-0.5">物理表 · v1 · 22 字段</div></li>
          </ul>
        </aside>
        <section id="model-detail" class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden self-start">
          <div class="p-6 pb-0">
            <div class="flex flex-col md:flex-row md:items-start gap-3 md:justify-between">
              <div>
                <div class="flex flex-wrap items-center gap-2"><h2 class="text-xl font-semibold text-slate-900">订单明细模型</h2><span class="text-[11px] px-2 py-0.5 rounded-full bg-aqua-50 text-aqua-500">物理表模型</span><span class="text-[11px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">v5 已发布</span></div>
                <div class="text-xs text-slate-500 mt-1.5 font-mono">dwd_order_detail · 订单数仓 · 订单数据域</div>
              </div>
              <div class="flex gap-2 shrink-0"><a href="#/analysis" class="h-9 px-3 rounded-xl bg-canvas/70 text-xs text-slate-700 flex items-center">预览样例</a><button class="h-9 px-3 rounded-xl bg-brand-500 text-white text-xs font-medium">编辑新版本</button></div>
            </div>
            <div class="mt-4 grid grid-cols-2 md:grid-cols-4 gap-3 text-xs">
              <div class="p-3 rounded-2xl bg-canvas/50"><div class="text-slate-500">每行表示</div><div class="font-semibold text-slate-900 mt-0.5">一笔订单</div></div>
              <div class="p-3 rounded-2xl bg-canvas/50"><div class="text-slate-500">主键</div><div class="font-semibold font-mono text-slate-900 mt-0.5">order_id</div></div>
              <div class="p-3 rounded-2xl bg-canvas/50"><div class="text-slate-500">更新频率</div><div class="font-semibold text-slate-900 mt-0.5">T+1 · 05:30</div></div>
              <div class="p-3 rounded-2xl bg-canvas/50"><div class="text-slate-500">负责人</div><div class="font-semibold text-slate-900 mt-0.5">王振宇</div></div>
            </div>
            <nav class="mt-5 flex gap-6 text-sm border-b border-slate-100">
              <a class="pb-3 text-brand-600 font-semibold border-b-2 border-brand-500">字段 48</a><a class="pb-3 text-slate-500">关系 2</a><a class="pb-3 text-slate-500">样例数据</a><a class="pb-3 text-slate-500">版本 5</a>
            </nav>
          </div>
          <div class="overflow-x-auto">
            <table class="w-full text-sm min-w-[760px]">
              <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-b border-slate-100 whitespace-nowrap"><th class="font-medium px-6 py-2.5">字段</th><th class="font-medium px-3 py-2.5">中文名</th><th class="font-medium px-3 py-2.5">类型</th><th class="font-medium px-3 py-2.5">业务含义</th><th class="font-medium px-3 py-2.5">键 / 枚举</th><th class="font-medium px-6 py-2.5">等级</th></tr></thead>
              <tbody class="divide-y divide-slate-100">
                <tr><td class="px-6 py-3 font-mono text-[13px] text-slate-800">order_id</td><td class="px-3 py-3">订单编号</td><td class="px-3 py-3 font-mono text-xs text-slate-500">STRING</td><td class="px-3 py-3 text-xs text-slate-600">全局唯一订单号</td><td class="px-3 py-3"><span class="text-[10px] px-1.5 py-0.5 rounded bg-brand-100 text-brand-700">主键</span></td><td class="px-6 py-3"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-emerald-100 text-emerald-700">F1</span></td></tr>
                <tr><td class="px-6 py-3 font-mono text-[13px] text-slate-800">store_id</td><td class="px-3 py-3">门店编号</td><td class="px-3 py-3 font-mono text-xs text-slate-500">STRING</td><td class="px-3 py-3 text-xs text-slate-600">下单门店</td><td class="px-3 py-3"><span class="text-[10px] px-1.5 py-0.5 rounded bg-aqua-50 text-aqua-500">关联键</span></td><td class="px-6 py-3"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-emerald-100 text-emerald-700">F1</span></td></tr>
                <tr><td class="px-6 py-3 font-mono text-[13px] text-slate-800">pay_amt</td><td class="px-3 py-3">实付金额</td><td class="px-3 py-3 font-mono text-xs text-slate-500">DECIMAL(18,2)</td><td class="px-3 py-3 text-xs text-slate-600">扣除优惠券与积分后的实付，元</td><td class="px-3 py-3 text-xs text-slate-400">—</td><td class="px-6 py-3"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span></td></tr>
                <tr><td class="px-6 py-3 font-mono text-[13px] text-slate-800">pay_status</td><td class="px-3 py-3">支付状态</td><td class="px-3 py-3 font-mono text-xs text-slate-500">STRING</td><td class="px-3 py-3 text-xs text-slate-600">订单支付结果</td><td class="px-3 py-3"><span class="text-[10px] font-mono px-1.5 py-0.5 rounded bg-canvas text-slate-600">SUCCESS / FAIL / REFUND</span></td><td class="px-6 py-3"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-emerald-100 text-emerald-700">F1</span></td></tr>
                <tr><td class="px-6 py-3 font-mono text-[13px] text-slate-800">pay_time</td><td class="px-3 py-3">支付时间</td><td class="px-3 py-3 font-mono text-xs text-slate-500">TIMESTAMP</td><td class="px-3 py-3 text-xs text-slate-600">默认时间口径</td><td class="px-3 py-3 text-xs text-slate-400">—</td><td class="px-6 py-3"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-emerald-100 text-emerald-700">F1</span></td></tr>
                <tr class="bg-emerald-50/40"><td class="px-6 py-3 font-mono text-[13px] text-slate-800">coupon_amt <span class="text-[10px] font-sans px-1 rounded bg-emerald-100 text-emerald-700">新</span></td><td class="px-3 py-3">优惠券抵扣</td><td class="px-3 py-3 font-mono text-xs text-slate-500">DECIMAL(18,2)</td><td class="px-3 py-3 text-xs text-slate-600">v5 新增</td><td class="px-3 py-3 text-xs text-slate-400">—</td><td class="px-6 py-3"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span></td></tr>
                <tr><td class="px-6 py-3 font-mono text-[13px] text-slate-800">buyer_mobile</td><td class="px-3 py-3">下单手机号</td><td class="px-3 py-3 font-mono text-xs text-slate-500">STRING</td><td class="px-3 py-3 text-xs text-slate-600">默认部分遮盖</td><td class="px-3 py-3 text-xs text-slate-400">—</td><td class="px-6 py-3"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-amber-100 text-amber-700">F3</span></td></tr>
              </tbody>
            </table>
          </div>
          <div class="m-6 p-4 rounded-2xl bg-amber-50 border border-amber-200 text-xs text-amber-800 flex gap-3"><i aria-hidden="true" class="fa-solid fa-triangle-exclamation mt-0.5"></i><span>关系：订单明细 ← store_id → 门店维表（一对多）。在关联模型中按品类统计人数时存在重复统计风险，建议使用已发布标签「支付人数」。</span></div>
        </section>
      </div>
    </main>
</template>
