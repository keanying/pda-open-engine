<!--
[INPUT]: UX Pilot 的历史与任务设计和工作区交互。
[OUTPUT]: 历史与任务页面。
[POS]: PDQ 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="px-1">
        <div class="text-xs text-slate-400">PDQ 即席分析 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 管理</div>
        <h1 class="text-2xl font-semibold text-slate-900 mt-1">历史与任务</h1>
        <p class="text-sm text-slate-500 mt-1">查看历史查询，重跑、取消或重试失败任务。</p>
      </div>
      <section id="running" class="grid grid-cols-1 md:grid-cols-3 gap-4">
        <div class="rounded-[24px] bg-brand-500 text-white p-5 shadow-lg shadow-brand-500/25">
          <div class="flex items-center justify-between text-xs text-white/75"><span>运行中</span><span>Q-1192</span></div>
          <div class="mt-2 font-semibold">会员月度活跃 · 模型查询</div>
          <div class="mt-3 h-2 rounded-full bg-white/20"><div class="h-2 rounded-full bg-white w-[56%]"></div></div>
          <div class="mt-2 flex items-center justify-between text-xs"><span class="text-white/75">56% · 预计 1 分钟</span><button class="text-white font-medium">取消</button></div>
        </div>
        <div class="rounded-[24px] bg-white p-5 shadow-sm">
          <div class="flex items-center justify-between text-xs text-slate-500"><span>排队中 · 第 2 位</span><span>Q-1193</span></div>
          <div class="mt-2 font-semibold">门店 × 品类 订单量</div>
          <div class="mt-3 h-2 rounded-full bg-slate-100"></div>
          <div class="mt-2 flex items-center justify-between text-xs"><span class="text-slate-400">等待资源</span><button class="text-slate-500">取消</button></div>
        </div>
        <div class="rounded-[24px] bg-white p-5 shadow-sm ring-2 ring-coral-400/40">
          <div class="flex items-center justify-between text-xs text-slate-500"><span class="text-coral-500">失败</span><span>Q-1187</span></div>
          <div class="mt-2 font-semibold">门店 × 品类 支付人数</div>
          <div class="mt-2 text-xs text-slate-600">关联一对多，可能重复统计</div>
          <div class="mt-3 flex gap-2"><a href="#/modelQuery" class="h-8 px-3 rounded-xl bg-brand-50 text-brand-600 text-xs font-medium flex items-center">修改查询</a><button class="h-8 px-3 rounded-xl bg-canvas/70 text-xs text-slate-600">重试</button></div>
        </div>
      </section>
      <section id="history" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden">
        <div class="flex flex-wrap items-center gap-2 px-5 pt-5 pb-4">
          <span class="text-xs px-3 py-1.5 rounded-full bg-brand-500 text-white">全部</span>
          <span class="text-xs px-3 py-1.5 rounded-full bg-canvas/70 text-slate-600">排队中 1</span>
          <span class="text-xs px-3 py-1.5 rounded-full bg-canvas/70 text-slate-600">运行中 1</span>
          <span class="text-xs px-3 py-1.5 rounded-full bg-canvas/70 text-slate-600">成功 46</span>
          <span class="text-xs px-3 py-1.5 rounded-full bg-canvas/70 text-slate-600">失败 2</span>
          <span class="text-xs px-3 py-1.5 rounded-full bg-canvas/70 text-slate-600">已取消 3</span>
          <div class="ml-auto h-9 px-3 rounded-xl bg-canvas/70 flex items-center gap-2 w-52"><i aria-hidden="true" class="fa-solid fa-magnifying-glass text-[11px] text-slate-400"></i><span class="text-xs text-slate-400">搜索 SQL 或方案</span></div>
        </div>
        <div class="overflow-x-auto">
          <table class="w-full text-sm min-w-[860px]">
            <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100 whitespace-nowrap"><th class="font-medium px-5 py-2.5">查询</th><th class="font-medium px-3 py-2.5">模式</th><th class="font-medium px-3 py-2.5">执行时间</th><th class="font-medium px-3 py-2.5">耗时</th><th class="font-medium px-3 py-2.5">行数</th><th class="font-medium px-3 py-2.5">状态</th><th class="font-medium px-5 py-2.5 text-right">操作</th></tr></thead>
            <tbody class="divide-y divide-slate-100 whitespace-nowrap">
              <tr><td class="px-5 py-3 max-w-[340px]"><div class="font-mono text-xs text-slate-700 truncate">SELECT o.store_id, COUNT(DISTINCT o.buyer_id) …</div></td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-800 text-white">SQL</span></td><td class="px-3 py-3 text-xs text-slate-500">今天 09:20</td><td class="px-3 py-3 text-xs">1.8s</td><td class="px-3 py-3 text-xs">1,284</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">成功</span></td><td class="px-5 py-3 text-right"><a href="#/sql" class="text-xs text-brand-600 font-medium">打开</a><span class="mx-1.5 text-slate-200">|</span><button class="text-xs text-slate-500">重跑</button></td></tr>
              <tr><td class="px-5 py-3"><div class="text-xs text-slate-700">门店支付金额 · 近 30 日</div></td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-brand-50 text-brand-600">标签</span></td><td class="px-3 py-3 text-xs text-slate-500">今天 09:05</td><td class="px-3 py-3 text-xs">1.6s</td><td class="px-3 py-3 text-xs">1,284</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-amber-50 text-amber-700">部分成功</span></td><td class="px-5 py-3 text-right"><a href="#/analysis" class="text-xs text-brand-600 font-medium">打开</a><span class="mx-1.5 text-slate-200">|</span><button class="text-xs text-slate-500">重跑</button></td></tr>
              <tr class="bg-coral-50/40"><td class="px-5 py-3"><div class="text-xs text-slate-700">门店 × 品类 支付人数</div></td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-aqua-50 text-aqua-500">模型</span></td><td class="px-3 py-3 text-xs text-slate-500">08:47</td><td class="px-3 py-3 text-xs">38s</td><td class="px-3 py-3 text-xs">—</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-coral-50 text-coral-500">失败</span></td><td class="px-5 py-3 text-right"><button class="text-xs text-coral-500 font-medium">重试</button></td></tr>
              <tr class="bg-coral-50/40"><td class="px-5 py-3"><div class="font-mono text-xs text-slate-700">SELECT store_id, SUM(pay_amt) FORM dwd_order…</div><div class="text-[11px] text-coral-500 mt-0.5 font-sans">第 1 行第 33 列：语法错误，是否应为 FROM？</div></td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-800 text-white">SQL</span></td><td class="px-3 py-3 text-xs text-slate-500">昨天 17:02</td><td class="px-3 py-3 text-xs">0.1s</td><td class="px-3 py-3 text-xs">—</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-coral-50 text-coral-500">失败</span></td><td class="px-5 py-3 text-right"><a href="#/sql" class="text-xs text-brand-600 font-medium">定位错误</a></td></tr>
              <tr class="text-slate-400"><td class="px-5 py-3"><div class="text-xs">客单价 × 城市 · 90 日</div></td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-brand-50 text-brand-600">标签</span></td><td class="px-3 py-3 text-xs">昨天 14:30</td><td class="px-3 py-3 text-xs">—</td><td class="px-3 py-3 text-xs">—</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100">已取消</span></td><td class="px-5 py-3 text-right"><button class="text-xs text-slate-500">重跑</button></td></tr>
            </tbody>
          </table>
        </div>
      </section>
    </main>
</template>
