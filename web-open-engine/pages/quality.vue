<!--
[INPUT]: UX Pilot 的质量管理设计和工作区交互。
[OUTPUT]: 质量管理页面。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="flex flex-wrap items-end justify-between gap-3 px-1">
        <div>
          <div class="text-xs text-slate-400">PDT 标签中心 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 治理</div>
          <h1 class="text-2xl font-semibold text-slate-900 mt-1">质量管理</h1>
          <p class="text-sm text-slate-500 mt-1">查看空值、重复、异常波动与新鲜度，跟进异常直至处理完成。</p>
        </div>
        <button class="h-10 px-4 rounded-2xl bg-brand-500 text-white text-sm font-medium shadow-sm shadow-brand-500/30"><i aria-hidden="true" class="fa-solid fa-plus mr-2"></i>新建检查规则</button>
      </div>
      <section class="grid grid-cols-2 md:grid-cols-4 gap-4">
        <div class="rounded-[24px] bg-white p-5 shadow-sm shadow-slate-900/[0.04]"><div class="text-sm text-slate-500">检查规则</div><div class="mt-2 text-2xl font-semibold text-slate-900">214</div></div>
        <div class="rounded-[24px] bg-white p-5 shadow-sm shadow-slate-900/[0.04]"><div class="text-sm text-slate-500">今日通过率</div><div class="mt-2 text-2xl font-semibold text-emerald-600">98.6%</div></div>
        <div class="rounded-[24px] bg-coral-500 text-white p-5 shadow-lg shadow-coral-500/25"><div class="text-sm text-white/85">异常待处理</div><div class="mt-2 text-2xl font-semibold">3</div></div>
        <div class="rounded-[24px] bg-white p-5 shadow-sm shadow-slate-900/[0.04]"><div class="text-sm text-slate-500">新鲜度达标</div><div class="mt-2 text-2xl font-semibold text-slate-900">96.3%</div></div>
      </section>
      <section class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
        <div class="flex flex-wrap items-center justify-between gap-2"><div><h2 class="font-semibold text-slate-900">支付金额合计 · 日环比波动</h2><p class="text-xs text-slate-500 mt-0.5">阈值 ±15%，超出即生成异常记录</p></div><span class="text-[11px] px-2 py-0.5 rounded-full bg-coral-50 text-coral-500">06-17 +18.4%</span></div>
        <div id="chart-fluct" class="h-[260px] mt-2"></div>
      </section>
      <div class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_360px] gap-5">
        <section id="rules" class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden self-start">
          <div class="px-5 pt-5 pb-4"><h2 class="font-semibold text-slate-900">检查规则</h2></div>
          <div class="overflow-x-auto">
            <table class="w-full text-sm min-w-[640px]">
              <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100 whitespace-nowrap"><th class="font-medium px-5 py-2.5">对象</th><th class="font-medium px-3 py-2.5">类型</th><th class="font-medium px-3 py-2.5">阈值</th><th class="font-medium px-3 py-2.5">最近结果</th><th class="font-medium px-5 py-2.5">状态</th></tr></thead>
              <tbody class="divide-y divide-slate-100 whitespace-nowrap">
                <tr><td class="px-5 py-3">支付金额合计</td><td class="px-3 py-3 text-xs">异常波动</td><td class="px-3 py-3 text-xs font-mono">±15%</td><td class="px-3 py-3 text-xs font-mono text-coral-500">+18.4%</td><td class="px-5 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-coral-50 text-coral-500">异常</span></td></tr>
                <tr><td class="px-5 py-3">订单明细 · order_id</td><td class="px-3 py-3 text-xs">重复率</td><td class="px-3 py-3 text-xs font-mono">= 0</td><td class="px-3 py-3 text-xs font-mono">0</td><td class="px-5 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">通过</span></td></tr>
                <tr><td class="px-5 py-3">订单明细 · pay_amt</td><td class="px-3 py-3 text-xs">空值率</td><td class="px-3 py-3 text-xs font-mono">&lt; 0.1%</td><td class="px-3 py-3 text-xs font-mono">0.00%</td><td class="px-5 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">通过</span></td></tr>
                <tr><td class="px-5 py-3">首付后 30 日复购人数</td><td class="px-3 py-3 text-xs">新鲜度</td><td class="px-3 py-3 text-xs font-mono">≤ T+7</td><td class="px-3 py-3 text-xs font-mono text-amber-600">T+9</td><td class="px-5 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-amber-50 text-amber-700">延迟</span></td></tr>
                <tr><td class="px-5 py-3">会员档案 · mobile</td><td class="px-3 py-3 text-xs">空值率</td><td class="px-3 py-3 text-xs font-mono">&lt; 2%</td><td class="px-3 py-3 text-xs font-mono text-coral-500">3.1%</td><td class="px-5 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-coral-50 text-coral-500">异常</span></td></tr>
              </tbody>
            </table>
          </div>
        </section>
        <aside id="anomalies" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5 self-start space-y-3">
          <h2 class="font-semibold text-slate-900">异常记录</h2>
          <div class="p-4 rounded-2xl bg-coral-50">
            <div class="flex items-center justify-between"><span class="text-sm font-semibold text-slate-900">支付金额合计 +18.4%</span><span class="text-[10px] text-slate-500">06-18</span></div>
            <div class="text-xs text-slate-600 mt-1">责任人 王振宇 · 待处理</div>
            <div class="mt-3 grid grid-cols-2 gap-2"><button class="h-9 rounded-xl bg-white text-xs text-slate-700">确认为业务波动</button><button class="h-9 rounded-xl bg-coral-500 text-white text-xs font-medium">创建工单</button></div>
          </div>
          <div class="p-4 rounded-2xl border border-slate-100">
            <div class="flex items-center justify-between"><span class="text-sm font-semibold text-slate-900">mobile 空值率 3.1%</span><span class="text-[10px] text-slate-500">06-17</span></div>
            <div class="text-xs text-slate-600 mt-1">责任人 周雨桐 · 处理中：上游补录</div>
          </div>
          <div class="p-4 rounded-2xl border border-slate-100">
            <div class="flex items-center justify-between"><span class="text-sm font-semibold text-slate-900">复购人数产出延迟</span><span class="text-[10px] text-slate-500">06-16</span></div>
            <div class="text-xs text-slate-600 mt-1">责任人 何嘉豪 · 已关闭：计算超时已扩容</div>
          </div>
        </aside>
      </div>
    </main>
</template>
