<!--
[INPUT]: UX Pilot 的数据资产目录设计和工作区交互。
[OUTPUT]: 数据资产目录页面。
[POS]: PDA 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="flex flex-wrap items-end justify-between gap-3 px-1">
        <div>
          <h1 class="text-2xl font-semibold text-slate-900">数据资产目录</h1>
          <p class="text-sm text-slate-500 mt-1">从业务域下钻到数据域，浏览模型、标签及关联 API。编辑请前往 PDT 标签中心。</p>
        </div>
        <a href="#/tags" class="h-10 px-4 rounded-2xl bg-white text-sm text-brand-600 font-medium flex items-center"><i aria-hidden="true" class="fa-solid fa-arrow-up-right-from-square mr-2 text-xs"></i>在标签中心管理</a>
      </div>
      <section id="biz-domains" class="grid grid-cols-2 xl:grid-cols-4 gap-4">
        <div class="relative overflow-hidden rounded-[28px] bg-brand-500 text-white p-5 shadow-lg shadow-brand-500/25">
          <div class="pointer-events-none absolute -right-8 -bottom-10 w-32 h-32 rounded-full border-[18px] border-white/10"></div>
          <div class="flex items-center justify-between"><span class="w-11 h-11 rounded-2xl bg-white text-brand-500 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-briefcase"></i></span><i aria-hidden="true" class="fa-solid fa-circle-check text-white/80"></i></div>
          <div class="mt-4 text-lg font-semibold">销售业务域</div>
          <div class="mt-1 text-xs text-white/75">3 数据域 · 38 模型 · 159 标签 · 46 API</div>
        </div>
        <div class="rounded-[28px] bg-white p-5 shadow-sm shadow-slate-900/[0.04] hover:ring-2 hover:ring-brand-200 cursor-pointer">
          <span class="w-11 h-11 rounded-2xl bg-aqua-400 text-white flex items-center justify-center shadow-md shadow-aqua-400/30"><i aria-hidden="true" class="fa-solid fa-user-group"></i></span>
          <div class="mt-4 text-lg font-semibold text-slate-900">会员业务域</div>
          <div class="mt-1 text-xs text-slate-500">2 数据域 · 24 模型 · 122 标签 · 31 API</div>
        </div>
        <div class="rounded-[28px] bg-white p-5 shadow-sm shadow-slate-900/[0.04] hover:ring-2 hover:ring-brand-200 cursor-pointer">
          <span class="w-11 h-11 rounded-2xl bg-coral-500 text-white flex items-center justify-center shadow-md shadow-coral-500/30"><i aria-hidden="true" class="fa-solid fa-box"></i></span>
          <div class="mt-4 text-lg font-semibold text-slate-900">商品业务域</div>
          <div class="mt-1 text-xs text-slate-500">3 数据域 · 41 模型 · 96 标签 · 22 API</div>
        </div>
        <div class="rounded-[28px] bg-white p-5 shadow-sm shadow-slate-900/[0.04] hover:ring-2 hover:ring-brand-200 cursor-pointer">
          <span class="w-11 h-11 rounded-2xl bg-[#5A8DF0] text-white flex items-center justify-center shadow-md shadow-blue-400/30"><i aria-hidden="true" class="fa-solid fa-truck"></i></span>
          <div class="mt-4 text-lg font-semibold text-slate-900">供应链业务域</div>
          <div class="mt-1 text-xs text-slate-500">2 数据域 · 19 模型 · 47 标签 · 9 API</div>
        </div>
      </section>
      <section id="data-domain" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-6">
        <div class="flex flex-col xl:flex-row xl:items-center gap-4 xl:justify-between">
          <div>
            <div class="text-xs text-slate-400">销售业务域 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 数据域</div>
            <div id="domain-chips" class="mt-2 flex flex-wrap gap-2">
              <button class="dchip h-10 px-4 rounded-2xl bg-brand-500 text-white text-sm font-semibold"><i aria-hidden="true" class="fa-regular fa-folder-open mr-2"></i>订单数据域</button>
              <button class="dchip h-10 px-4 rounded-2xl bg-canvas/70 text-slate-600 text-sm"><i aria-hidden="true" class="fa-regular fa-folder mr-2"></i>支付数据域</button>
              <button class="dchip h-10 px-4 rounded-2xl bg-canvas/70 text-slate-600 text-sm"><i aria-hidden="true" class="fa-regular fa-folder mr-2"></i>门店数据域</button>
            </div>
          </div>
          <div class="grid grid-cols-2 sm:grid-cols-4 gap-2">
            <div class="px-4 py-2.5 rounded-2xl bg-canvas/50"><div class="text-[11px] text-slate-500">模型</div><div class="text-lg font-semibold text-slate-900">12</div></div>
            <div class="px-4 py-2.5 rounded-2xl bg-canvas/50"><div class="text-[11px] text-slate-500">标签</div><div class="text-lg font-semibold text-slate-900">86</div></div>
            <div class="px-4 py-2.5 rounded-2xl bg-canvas/50"><div class="text-[11px] text-slate-500">关联 API</div><div class="text-lg font-semibold text-slate-900">18</div></div>
            <div class="px-4 py-2.5 rounded-2xl bg-canvas/50 flex items-center gap-2">
              <span class="w-8 h-8 rounded-full object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span>
              <div><div class="text-[11px] text-slate-500">数据负责人</div><div class="text-sm font-semibold text-slate-900">王振宇</div></div>
            </div>
          </div>
        </div>
        <p class="mt-4 text-sm text-slate-600 p-4 rounded-2xl bg-canvas/40">订单数据域收录线上线下订单的下单、支付、履约明细，以支付时间为默认时间口径，T+1 更新。</p>
        <div class="mt-5 flex flex-wrap items-center gap-3">
          <div class="flex p-1 rounded-2xl bg-canvas/70 text-sm">
            <button class="px-4 h-9 rounded-xl bg-white shadow-sm font-semibold text-slate-800">全部</button>
            <button class="px-4 h-9 rounded-xl text-slate-500">模型 12</button>
            <button class="px-4 h-9 rounded-xl text-slate-500">标签 86</button>
            <button class="px-4 h-9 rounded-xl text-slate-500">关联 API 18</button>
          </div>
          <div class="ml-auto flex gap-2">
            <button class="h-9 px-3 rounded-xl bg-canvas/70 text-xs text-slate-600">最近更新 <i aria-hidden="true" class="fa-solid fa-chevron-down text-[9px] ml-1"></i></button>
            <div class="flex p-1 rounded-xl bg-canvas/70"><button aria-label="查看操作" class="w-8 h-7 rounded-lg bg-white shadow-sm text-brand-600 text-xs"><i aria-hidden="true" class="fa-solid fa-grip"></i></button><button aria-label="查看操作" class="w-8 h-7 rounded-lg text-slate-400 text-xs"><i aria-hidden="true" class="fa-solid fa-list"></i></button></div>
          </div>
        </div>
        <div id="asset-grid" class="mt-5 grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
          <article class="rounded-[24px] border border-slate-100 p-5 hover:shadow-md hover:shadow-slate-900/5 transition">
            <div class="flex items-start justify-between">
              <span class="w-10 h-10 rounded-2xl bg-aqua-50 text-aqua-500 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-table-cells"></i></span>
              <span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span>
            </div>
            <div class="mt-3 font-semibold text-slate-900">订单明细模型</div>
            <div class="text-[11px] text-slate-400 font-mono">dwd_order_detail · 物理表模型 · v5</div>
            <p class="mt-2 text-xs text-slate-600 leading-relaxed">每行表示一笔订单，主键 order_id，48 个字段。</p>
            <div class="mt-4 flex items-center justify-between">
              <span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">已获权 · 至 08-30</span>
              <a href="#/analysis" class="text-xs text-brand-600 font-medium">模型查询 →</a>
            </div>
          </article>
          <article class="rounded-[24px] border border-slate-100 p-5 hover:shadow-md hover:shadow-slate-900/5 transition">
            <div class="flex items-start justify-between">
              <span class="w-10 h-10 rounded-2xl bg-brand-50 text-brand-600 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-tag"></i></span>
              <span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span>
            </div>
            <div class="mt-3 font-semibold text-slate-900">支付金额合计</div>
            <div class="text-[11px] text-slate-400 font-mono">TAG_PAY_AMT_SUM · 统计标签 · v3</div>
            <p class="mt-2 text-xs text-slate-600 leading-relaxed">支付成功订单的实付金额合计，不含退款冲减。</p>
            <div class="mt-4 flex items-center justify-between">
              <span class="text-[11px] px-2 py-0.5 rounded-full bg-amber-50 text-amber-700">审批中</span>
              <a href="#/analysis" class="text-xs text-brand-600 font-medium">用标签分析 →</a>
            </div>
          </article>
          <article class="rounded-[24px] border border-slate-100 p-5 hover:shadow-md hover:shadow-slate-900/5 transition">
            <div class="flex items-start justify-between">
              <span class="w-10 h-10 rounded-2xl bg-brand-50 text-brand-600 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-tag"></i></span>
              <span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-emerald-100 text-emerald-700">F1</span>
            </div>
            <div class="mt-3 font-semibold text-slate-900">订单数</div>
            <div class="text-[11px] text-slate-400 font-mono">TAG_ORDER_CNT · 统计标签 · v2</div>
            <p class="mt-2 text-xs text-slate-600 leading-relaxed">下单成功的订单去重计数，含未支付订单。</p>
            <div class="mt-4 flex items-center justify-between">
              <span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100 text-slate-600">公共可查看</span>
              <a href="#/analysis" class="text-xs text-brand-600 font-medium">用标签分析 →</a>
            </div>
          </article>
          <article class="rounded-[24px] border border-slate-100 p-5 hover:shadow-md hover:shadow-slate-900/5 transition">
            <div class="flex items-start justify-between">
              <span class="w-10 h-10 rounded-2xl bg-aqua-50 text-aqua-500 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-diagram-project"></i></span>
              <span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span>
            </div>
            <div class="mt-3 font-semibold text-slate-900">订单 × 门店 关联模型</div>
            <div class="text-[11px] text-slate-400 font-mono">rel_order_store · 关联模型 · v1</div>
            <p class="mt-2 text-xs text-slate-600 leading-relaxed">主模型订单明细，关联键 store_id，一对多需注意重复统计。</p>
            <div class="mt-4 flex items-center justify-between">
              <span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">已获权</span>
              <a href="#/analysis" class="text-xs text-brand-600 font-medium">模型查询 →</a>
            </div>
          </article>
          <article class="rounded-[24px] border border-slate-100 p-5 hover:shadow-md hover:shadow-slate-900/5 transition">
            <div class="flex items-start justify-between">
              <span class="w-10 h-10 rounded-2xl bg-brand-50 text-brand-600 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-divide"></i></span>
              <span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span>
            </div>
            <div class="mt-3 font-semibold text-slate-900">客单价</div>
            <div class="text-[11px] text-slate-400 font-mono">TAG_AVG_ORDER_AMT · 组合标签 · v1</div>
            <p class="mt-2 text-xs text-slate-600 leading-relaxed font-mono">支付金额合计 ÷ 支付人数</p>
            <div class="mt-4 flex items-center justify-between">
              <span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100 text-slate-500">审核中 · 未发布</span>
              <a href="#/tags" class="text-xs text-brand-600 font-medium">查看详情 →</a>
            </div>
          </article>
          <article class="rounded-[24px] border border-dashed border-amber-200 p-5">
            <div class="flex items-start justify-between">
              <span class="w-10 h-10 rounded-2xl bg-amber-50 text-amber-600 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-lock"></i></span>
              <span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-amber-100 text-amber-700">F3</span>
            </div>
            <div class="mt-3 font-semibold text-slate-900">订单收货人明细</div>
            <div class="text-[11px] text-slate-400 font-mono">dwd_order_receiver · 物理表模型</div>
            <p class="mt-2 text-xs text-slate-600 leading-relaxed">公开描述：订单收货信息。字段清单需授权后查看。</p>
            <div class="mt-4 flex items-center justify-between">
              <span class="text-[11px] px-2 py-0.5 rounded-full bg-rose-50 text-rose-600">需申请</span>
              <a href="#/apply" class="text-xs text-coral-500 font-semibold">申请权限 →</a>
            </div>
          </article>
        </div>
      </section>
      <section id="related-apis" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-6">
        <div class="flex items-center justify-between mb-4">
          <h2 class="font-semibold text-slate-900">关联 API</h2>
          <a href="#/api" class="text-xs text-brand-600 hover:underline">前往 PDD 服务目录</a>
        </div>
        <div class="grid grid-cols-1 lg:grid-cols-3 gap-3">
          <a href="#/api" class="flex items-center gap-3 p-4 rounded-2xl bg-canvas/50 hover:bg-brand-50">
            <span class="text-[10px] font-bold font-mono px-2 py-1 rounded-lg bg-coral-500 text-white">POST</span>
            <div class="min-w-0"><div class="text-sm font-medium text-slate-800 truncate">门店支付金额日汇总</div><div class="text-[11px] font-mono text-slate-400 truncate">/sales/store-daily · v2</div></div>
            <span class="ml-auto text-[11px] text-emerald-600 shrink-0">已发布</span>
          </a>
          <a href="#/api" class="flex items-center gap-3 p-4 rounded-2xl bg-canvas/50 hover:bg-brand-50">
            <span class="text-[10px] font-bold font-mono px-2 py-1 rounded-lg bg-aqua-500 text-white">GET</span>
            <div class="min-w-0"><div class="text-sm font-medium text-slate-800 truncate">订单状态查询</div><div class="text-[11px] font-mono text-slate-400 truncate">/order/status · v4</div></div>
            <span class="ml-auto text-[11px] text-emerald-600 shrink-0">已发布</span>
          </a>
          <a href="#/api" class="flex items-center gap-3 p-4 rounded-2xl bg-canvas/50 hover:bg-brand-50">
            <span class="text-[10px] font-bold font-mono px-2 py-1 rounded-lg bg-coral-500 text-white">POST</span>
            <div class="min-w-0"><div class="text-sm font-medium text-slate-800 truncate">门店销售汇总接口</div><div class="text-[11px] font-mono text-slate-400 truncate">/sales/store-summary · v0.3</div></div>
            <span class="ml-auto text-[11px] text-slate-500 shrink-0">草稿</span>
          </a>
        </div>
      </section>
    </main>
</template>
