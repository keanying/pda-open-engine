<!--
[INPUT]: UX Pilot 的服务治理设计和工作区交互。
[OUTPUT]: 服务治理页面。
[POS]: PDD 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="flex flex-wrap items-end justify-between gap-3 px-1">
        <div>
          <div class="text-xs text-slate-400">PDD 数据服务 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 运行与治理</div>
          <h1 class="text-2xl font-semibold text-slate-900 mt-1">服务治理</h1>
          <p class="text-sm text-slate-500 mt-1">配置限流、超时、缓存、熔断和异常提醒，可作用于接口或应用。</p>
        </div>
        <button class="h-10 px-4 rounded-2xl bg-brand-500 text-white text-sm font-medium shadow-sm shadow-brand-500/30"><i aria-hidden="true" class="fa-solid fa-plus mr-2"></i>新建策略</button>
      </div>
      <section id="policy-cards" class="grid grid-cols-2 xl:grid-cols-4 gap-4">
        <div class="rounded-[24px] bg-white p-5 shadow-sm"><div class="flex items-center justify-between"><span class="w-10 h-10 rounded-2xl bg-brand-500 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-gauge-high"></i></span><span class="w-10 h-6 rounded-full bg-brand-500 relative"><span class="absolute right-1 top-1 w-4 h-4 rounded-full bg-white"></span></span></div><div class="mt-3 text-sm text-slate-500">限流</div><div class="text-xl font-semibold text-slate-900">200 QPS</div><div class="text-[11px] text-slate-400 mt-0.5">每应用 · 每接口</div></div>
        <div class="rounded-[24px] bg-white p-5 shadow-sm"><div class="flex items-center justify-between"><span class="w-10 h-10 rounded-2xl bg-aqua-400 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-stopwatch"></i></span><span class="w-10 h-6 rounded-full bg-brand-500 relative"><span class="absolute right-1 top-1 w-4 h-4 rounded-full bg-white"></span></span></div><div class="mt-3 text-sm text-slate-500">超时</div><div class="text-xl font-semibold text-slate-900">3 s</div><div class="text-[11px] text-slate-400 mt-0.5">超时返回 504</div></div>
        <div class="rounded-[24px] bg-white p-5 shadow-sm"><div class="flex items-center justify-between"><span class="w-10 h-10 rounded-2xl bg-[#5A8DF0] text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-database"></i></span><span class="w-10 h-6 rounded-full bg-brand-500 relative"><span class="absolute right-1 top-1 w-4 h-4 rounded-full bg-white"></span></span></div><div class="mt-3 text-sm text-slate-500">缓存</div><div class="text-xl font-semibold text-slate-900">10 min</div><div class="text-[11px] text-slate-400 mt-0.5">按参数 + 授权范围</div></div>
        <div class="rounded-[24px] bg-coral-500 text-white p-5 shadow-lg shadow-coral-500/25"><div class="flex items-center justify-between"><span class="w-10 h-10 rounded-2xl bg-white text-coral-500 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-bolt"></i></span><span class="w-10 h-6 rounded-full bg-white/30 relative"><span class="absolute right-1 top-1 w-4 h-4 rounded-full bg-white"></span></span></div><div class="mt-3 text-sm text-white/85">熔断</div><div class="text-xl font-semibold">错误率 &gt; 20%</div><div class="text-[11px] text-white/75 mt-0.5">1 个接口熔断中</div></div>
      </section>
      <div class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_340px] gap-5">
        <section id="policies" class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden self-start">
          <div class="px-6 pt-5 pb-4"><h2 class="font-semibold text-slate-900">策略列表</h2></div>
          <div class="overflow-x-auto">
            <table class="w-full text-sm min-w-[700px]">
              <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100 whitespace-nowrap"><th class="font-medium px-6 py-2.5">策略</th><th class="font-medium px-3 py-2.5">作用范围</th><th class="font-medium px-3 py-2.5">规则</th><th class="font-medium px-3 py-2.5">状态</th><th class="font-medium px-6 py-2.5">最近触发</th></tr></thead>
              <tbody class="divide-y divide-slate-100 whitespace-nowrap">
                <tr><td class="px-6 py-3">默认限流</td><td class="px-3 py-3 text-xs">全部接口</td><td class="px-3 py-3 font-mono text-xs">200 QPS / app</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">生效</span></td><td class="px-6 py-3 text-xs text-slate-500">今天 09:41</td></tr>
                <tr><td class="px-6 py-3">看板高峰限流</td><td class="px-3 py-3 text-xs">运营看板应用</td><td class="px-3 py-3 font-mono text-xs">500 QPS 08-10 时</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">生效</span></td><td class="px-6 py-3 text-xs text-slate-500">今天 08:05</td></tr>
                <tr><td class="px-6 py-3">日汇总缓存</td><td class="px-3 py-3 text-xs">/sales/store-daily</td><td class="px-3 py-3 font-mono text-xs">TTL 10min</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">命中率 78%</span></td><td class="px-6 py-3 text-xs text-slate-500">—</td></tr>
                <tr class="bg-coral-50/40"><td class="px-6 py-3">动销率熔断</td><td class="px-3 py-3 text-xs">/goods/sell-through</td><td class="px-3 py-3 font-mono text-xs">err &gt; 20% · 60s</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-coral-50 text-coral-500">熔断中</span></td><td class="px-6 py-3 text-xs text-coral-500">今天 07:22</td></tr>
                <tr><td class="px-6 py-3">慢查询超时</td><td class="px-3 py-3 text-xs">会员接口组</td><td class="px-3 py-3 font-mono text-xs">2s</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100 text-slate-500">停用</span></td><td class="px-6 py-3 text-xs text-slate-500">—</td></tr>
              </tbody>
            </table>
          </div>
        </section>
        <aside class="space-y-5 self-start">
          <section class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
            <h2 class="font-semibold text-slate-900">触发记录</h2>
            <ol class="mt-4 space-y-3 text-xs">
              <li class="flex gap-3"><span class="w-2.5 h-2.5 mt-1 rounded-full bg-coral-500 shrink-0"></span><div><div class="font-medium text-slate-800">07:22 熔断开启 · /goods/sell-through</div><div class="text-slate-500">错误率 34%，上游 ClickHouse 超时</div></div></li>
              <li class="flex gap-3"><span class="w-2.5 h-2.5 mt-1 rounded-full bg-amber-500 shrink-0"></span><div><div class="font-medium text-slate-800">09:41 限流 · 营销触达平台</div><div class="text-slate-500 font-mono">req-a19c0e72 等 128 次</div></div></li>
              <li class="flex gap-3"><span class="w-2.5 h-2.5 mt-1 rounded-full bg-emerald-500 shrink-0"></span><div><div class="font-medium text-slate-800">昨天 22:10 熔断恢复</div><div class="text-slate-500">半开探测 5/5 成功</div></div></li>
            </ol>
          </section>
          <section class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
            <h2 class="font-semibold text-slate-900">异常提醒</h2>
            <div class="mt-3 space-y-2 text-sm">
              <div class="flex items-center justify-between p-3 rounded-2xl bg-canvas/50">站内消息<i aria-hidden="true" class="fa-solid fa-check text-brand-500"></i></div>
              <div class="flex items-center justify-between p-3 rounded-2xl bg-canvas/50">企业 IM<i aria-hidden="true" class="fa-solid fa-check text-brand-500"></i></div>
              <div class="flex items-center justify-between p-3 rounded-2xl bg-canvas/50 text-slate-400">邮件<i aria-hidden="true" class="fa-regular fa-square"></i></div>
            </div>
            <div class="mt-3 text-xs text-slate-500">接收人：接口负责人、订阅应用负责人</div>
          </section>
        </aside>
      </div>
    </main>
</template>
