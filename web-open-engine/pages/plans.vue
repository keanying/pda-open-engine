<!--
[INPUT]: UX Pilot 的查询方案设计和工作区交互。
[OUTPUT]: 查询方案页面。
[POS]: PDQ 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="flex flex-wrap items-end justify-between gap-3 px-1">
        <div>
          <div class="text-xs text-slate-400">PDQ 即席分析 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 管理</div>
          <h1 class="text-2xl font-semibold text-slate-900 mt-1">查询方案</h1>
          <p class="text-sm text-slate-500 mt-1">保存、复制、收藏和共享查询定义。共享只分享定义，不分享结果。</p>
        </div>
        <div class="flex p-1 rounded-2xl bg-white text-sm"><button class="px-4 h-9 rounded-xl bg-brand-500 text-white font-semibold">我的方案 12</button><button class="px-4 h-9 rounded-xl text-slate-500">共享给我 5</button><button class="px-4 h-9 rounded-xl text-slate-500">收藏 4</button></div>
      </div>
      <div class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_340px] gap-5">
        <section id="plans" class="grid grid-cols-1 md:grid-cols-2 gap-4 self-start">
          <article class="rounded-[24px] bg-white p-5 shadow-sm ring-2 ring-brand-500">
            <div class="flex items-start justify-between"><span class="text-[11px] px-2 py-0.5 rounded-full bg-brand-50 text-brand-600"><i aria-hidden="true" class="fa-solid fa-tags mr-1"></i>标签模式</span><i aria-hidden="true" class="fa-solid fa-star text-amber-400"></i></div>
            <h3 class="mt-3 font-semibold text-slate-900">门店支付金额 · 近 30 日</h3>
            <div class="mt-1 text-xs text-slate-500">来源：支付金额合计 v3、支付人数 v2</div>
            <div class="mt-3 flex flex-wrap gap-1.5 text-[11px]"><span class="px-2 py-0.5 rounded-full bg-canvas text-slate-600">共享：销售数据组</span><span class="px-2 py-0.5 rounded-full bg-amber-50 text-amber-700">部分待授权</span></div>
            <div class="mt-4 flex items-center justify-between text-xs"><span class="text-slate-400">10 分钟前修改</span><div class="flex gap-3"><a href="#/analysis" class="text-brand-600 font-medium">打开</a><button class="text-slate-500">复制</button><button class="text-slate-500">共享</button></div></div>
          </article>
          <article class="rounded-[24px] bg-white p-5 shadow-sm">
            <div class="flex items-start justify-between"><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-800 text-white"><i aria-hidden="true" class="fa-solid fa-terminal mr-1"></i>SQL 模式</span><i aria-hidden="true" class="fa-regular fa-star text-slate-300"></i></div>
            <h3 class="mt-3 font-semibold text-slate-900">首付后 30 日复购校验</h3>
            <div class="mt-1 text-xs text-slate-500">来源：订单明细模型 v5</div>
            <div class="mt-3 flex flex-wrap gap-1.5 text-[11px]"><span class="px-2 py-0.5 rounded-full bg-canvas text-slate-600">仅自己</span></div>
            <div class="mt-4 flex items-center justify-between text-xs"><span class="text-slate-400">昨天 15:10</span><div class="flex gap-3"><a href="#/sql" class="text-brand-600 font-medium">打开</a><button class="text-slate-500">复制</button><button class="text-slate-500">共享</button></div></div>
          </article>
          <article class="rounded-[24px] bg-white p-5 shadow-sm">
            <div class="flex items-start justify-between"><span class="text-[11px] px-2 py-0.5 rounded-full bg-aqua-50 text-aqua-500"><i aria-hidden="true" class="fa-solid fa-table-cells mr-1"></i>模型模式</span><i aria-hidden="true" class="fa-solid fa-star text-amber-400"></i></div>
            <h3 class="mt-3 font-semibold text-slate-900">高客单订单明细</h3>
            <div class="mt-1 text-xs text-slate-500">来源：订单明细 v5 × 门店维表 v2</div>
            <div class="mt-3 flex flex-wrap gap-1.5 text-[11px]"><span class="px-2 py-0.5 rounded-full bg-canvas text-slate-600">共享：3 人</span><span class="px-2 py-0.5 rounded-full bg-coral-50 text-coral-500">来源版本已更新</span></div>
            <div class="mt-4 flex items-center justify-between text-xs"><span class="text-slate-400">06-14</span><div class="flex gap-3"><a href="#/modelQuery" class="text-brand-600 font-medium">打开</a><button class="text-slate-500">复制</button><button class="text-slate-500">共享</button></div></div>
          </article>
          <article class="rounded-[24px] bg-white p-5 shadow-sm">
            <div class="flex items-start justify-between"><span class="text-[11px] px-2 py-0.5 rounded-full bg-brand-50 text-brand-600"><i aria-hidden="true" class="fa-solid fa-tags mr-1"></i>标签模式</span><i aria-hidden="true" class="fa-regular fa-star text-slate-300"></i></div>
            <h3 class="mt-3 font-semibold text-slate-900">华东会员复购分析</h3>
            <div class="mt-1 text-xs text-slate-500">来源：会员活跃天数 v2</div>
            <div class="mt-3 flex flex-wrap gap-1.5 text-[11px]"><span class="px-2 py-0.5 rounded-full bg-canvas text-slate-600">所有者 周雨桐</span><span class="px-2 py-0.5 rounded-full bg-aqua-50 text-aqua-500">共享给我</span></div>
            <div class="mt-4 flex items-center justify-between text-xs"><span class="text-slate-400">06-12</span><div class="flex gap-3"><a href="#/analysis" class="text-brand-600 font-medium">按我的权限运行</a></div></div>
          </article>
        </section>
        <aside id="share" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5 self-start space-y-4">
          <div><div class="text-xs text-slate-400">共享设置</div><h2 class="font-semibold text-slate-900 mt-0.5">门店支付金额 · 近 30 日</h2></div>
          <div class="space-y-2 text-sm">
            <label class="flex items-center gap-3 p-3 rounded-2xl border border-slate-100"><span class="w-4 h-4 rounded-full border border-slate-300"></span>仅自己</label>
            <label class="flex items-center gap-3 p-3 rounded-2xl border border-slate-100"><span class="w-4 h-4 rounded-full border border-slate-300"></span>指定人员</label>
            <label class="flex items-center gap-3 p-3 rounded-2xl bg-brand-50 ring-1 ring-brand-200"><span class="w-4 h-4 rounded-full border-[5px] border-brand-500"></span>销售数据组（14 人）</label>
          </div>
          <div class="flex -space-x-2">
            <span class="w-9 h-9 rounded-full ring-2 ring-white object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span>
            <span class="w-9 h-9 rounded-full ring-2 ring-white object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span>
            <span class="w-9 h-9 rounded-full ring-2 ring-white object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span>
            <span class="w-9 h-9 rounded-full ring-2 ring-white bg-canvas text-xs text-slate-600 flex items-center justify-center">+11</span>
          </div>
          <div class="p-4 rounded-2xl bg-amber-50 text-xs text-amber-800 leading-relaxed"><i aria-hidden="true" class="fa-solid fa-circle-info mr-1"></i>接收人按自己的权限重跑；无权字段显示为待授权，导出时单独校验范围。</div>
          <button class="w-full h-11 rounded-2xl bg-brand-500 text-white text-sm font-semibold shadow-sm shadow-brand-500/30">保存共享设置</button>
        </aside>
      </div>
    </main>
</template>
