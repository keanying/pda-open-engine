<!--
[INPUT]: UX Pilot 的标签计算设计和工作区交互。
[OUTPUT]: 标签计算页面。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="px-1">
        <div class="text-xs text-slate-400">PDT 标签中心 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 标签（指标）</div>
        <h1 class="text-2xl font-semibold text-slate-900 mt-1">标签计算</h1>
        <p class="text-sm text-slate-500 mt-1">设置计算规则、更新周期、全量或增量计算，查看执行结果。进度同步到 PDA 任务中心。</p>
      </div>
      <section id="stats" class="grid grid-cols-2 md:grid-cols-4 gap-4">
        <div class="rounded-[24px] bg-white p-5 shadow-sm shadow-slate-900/[0.04]"><div class="text-sm text-slate-500">计算任务</div><div class="mt-2 text-2xl font-semibold text-slate-900">86</div></div>
        <div class="rounded-[24px] bg-white p-5 shadow-sm shadow-slate-900/[0.04]"><div class="text-sm text-slate-500">今日成功</div><div class="mt-2 text-2xl font-semibold text-emerald-600">79</div></div>
        <div class="rounded-[24px] bg-brand-500 text-white p-5 shadow-lg shadow-brand-500/25"><div class="text-sm text-white/80">运行中</div><div class="mt-2 text-2xl font-semibold">5</div></div>
        <div class="rounded-[24px] bg-white p-5 shadow-sm shadow-slate-900/[0.04] ring-2 ring-coral-400/40"><div class="text-sm text-slate-500">失败</div><div class="mt-2 text-2xl font-semibold text-coral-500">2</div></div>
      </section>
      <div class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_340px] gap-5">
        <section id="jobs" class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden self-start">
          <div class="overflow-x-auto">
            <table class="w-full text-sm min-w-[720px]">
              <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-b border-slate-100 whitespace-nowrap"><th class="font-medium px-5 py-3">标签</th><th class="font-medium px-3 py-3">方式</th><th class="font-medium px-3 py-3">更新周期</th><th class="font-medium px-3 py-3">最近成功</th><th class="font-medium px-3 py-3">数据截至</th><th class="font-medium px-3 py-3">状态</th><th class="font-medium px-5 py-3 text-right">操作</th></tr></thead>
              <tbody class="divide-y divide-slate-100 whitespace-nowrap">
                <tr class="bg-brand-50/60"><td class="px-5 py-3.5 border-l-4 border-brand-500"><div class="font-semibold text-slate-900">支付金额合计</div><div class="text-[11px] font-mono text-slate-400">v3 · 统计标签</div></td><td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-aqua-50 text-aqua-500">增量</span></td><td class="px-3 py-3.5 text-xs text-slate-600">每日 06:00</td><td class="px-3 py-3.5 text-xs text-slate-600">06-17 06:04</td><td class="px-3 py-3.5 text-xs text-slate-600">06-16</td><td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-sky-50 text-sky-700">运行中 68%</span></td><td class="px-5 py-3.5 text-right"><button class="text-xs text-slate-500">取消</button></td></tr>
                <tr><td class="px-5 py-3.5"><div class="font-medium text-slate-900">支付人数</div><div class="text-[11px] font-mono text-slate-400">v2 · 统计标签</div></td><td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-aqua-50 text-aqua-500">增量</span></td><td class="px-3 py-3.5 text-xs text-slate-600">每日 06:00</td><td class="px-3 py-3.5 text-xs text-slate-600">06-18 06:02</td><td class="px-3 py-3.5 text-xs text-slate-600">06-17</td><td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">成功</span></td><td class="px-5 py-3.5 text-right"><button class="text-xs text-brand-600 font-medium">立即运行</button></td></tr>
                <tr><td class="px-5 py-3.5"><div class="font-medium text-slate-900">客单价</div><div class="text-[11px] font-mono text-slate-400">v1 · 组合标签</div></td><td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-brand-100 text-brand-700">依赖触发</span></td><td class="px-3 py-3.5 text-xs text-slate-600">上游完成后</td><td class="px-3 py-3.5 text-xs text-slate-600">06-17 06:10</td><td class="px-3 py-3.5 text-xs text-slate-600">06-16</td><td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100 text-slate-600">等待上游</span></td><td class="px-5 py-3.5 text-right"><button class="text-xs text-slate-400">—</button></td></tr>
                <tr class="bg-coral-50/40"><td class="px-5 py-3.5"><div class="font-medium text-slate-900">首付后 30 日复购人数</div><div class="text-[11px] font-mono text-slate-400">v2 · SQL 标签</div></td><td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-violet-50 text-violet-700">全量</span></td><td class="px-3 py-3.5 text-xs text-slate-600">每周一 03:00</td><td class="px-3 py-3.5 text-xs text-slate-600">06-09 03:41</td><td class="px-3 py-3.5 text-xs text-slate-600">06-08</td><td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-coral-50 text-coral-500">失败 · 超时</span></td><td class="px-5 py-3.5 text-right"><button class="text-xs text-coral-500 font-medium">重试</button></td></tr>
                <tr><td class="px-5 py-3.5"><div class="font-medium text-slate-900">大额订单数</div><div class="text-[11px] font-mono text-slate-400">v1 · 规则标签</div></td><td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-aqua-50 text-aqua-500">增量</span></td><td class="px-3 py-3.5 text-xs text-slate-600">每小时</td><td class="px-3 py-3.5 text-xs text-slate-600">今天 09:00</td><td class="px-3 py-3.5 text-xs text-slate-600">今天 08:00</td><td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">成功</span></td><td class="px-5 py-3.5 text-right"><button class="text-xs text-brand-600 font-medium">立即运行</button></td></tr>
              </tbody>
            </table>
          </div>
        </section>
        <aside id="job-detail" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5 self-start space-y-4">
          <div><div class="text-xs text-slate-400">计算配置</div><h2 class="text-lg font-semibold text-slate-900 mt-0.5">支付金额合计 v3</h2></div>
          <div class="space-y-2 text-xs">
            <div class="flex justify-between p-3 rounded-2xl bg-canvas/50"><span class="text-slate-500">调度</span><span class="font-mono text-slate-800">0 6 * * *</span></div>
            <div class="flex justify-between p-3 rounded-2xl bg-canvas/50"><span class="text-slate-500">增量窗口</span><span class="text-slate-800">T-1 支付时间</span></div>
            <div class="flex justify-between p-3 rounded-2xl bg-canvas/50"><span class="text-slate-500">上游依赖</span><span class="text-slate-800">订单明细 05:30 采集</span></div>
            <div class="flex justify-between p-3 rounded-2xl bg-canvas/50"><span class="text-slate-500">超时</span><span class="text-slate-800">30 分钟 · 失败告警</span></div>
          </div>
          <div>
            <div class="text-xs font-medium text-slate-500 mb-3">执行记录</div>
            <ol class="space-y-3 text-xs">
              <li class="flex gap-3"><span class="w-2.5 h-2.5 mt-1 rounded-full bg-sky-500 ring-4 ring-sky-100 shrink-0"></span><div><div class="font-medium text-slate-800">06-18 06:00 · 运行中</div><div class="text-slate-500">已处理 8.7M / 12.8M 行</div></div></li>
              <li class="flex gap-3"><span class="w-2.5 h-2.5 mt-1 rounded-full bg-emerald-500 shrink-0"></span><div><div class="font-medium text-slate-800">06-17 06:04 · 成功</div><div class="text-slate-500">耗时 4m · 结果 1,284 行</div></div></li>
              <li class="flex gap-3"><span class="w-2.5 h-2.5 mt-1 rounded-full bg-coral-500 shrink-0"></span><div><div class="font-medium text-slate-800">06-16 06:00 · 失败</div><div class="text-slate-500">上游采集延迟 · 06:42 自动重试成功</div></div></li>
              <li class="flex gap-3"><span class="w-2.5 h-2.5 mt-1 rounded-full bg-emerald-500 shrink-0"></span><div><div class="font-medium text-slate-800">06-15 06:03 · 成功</div><div class="text-slate-500">耗时 3m</div></div></li>
            </ol>
          </div>
          <div class="grid grid-cols-2 gap-2">
            <button class="h-10 rounded-2xl bg-brand-50 text-brand-600 text-sm font-medium">增量运行</button>
            <button class="h-10 rounded-2xl bg-brand-500 text-white text-sm font-medium">全量重算</button>
          </div>
          <a href="#/tasks" class="block text-center text-xs text-brand-600">在 PDA 任务中心查看 →</a>
        </aside>
      </div>
    </main>
</template>
