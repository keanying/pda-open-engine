<!--
[INPUT]: UX Pilot 的访问审计设计和工作区交互。
[OUTPUT]: 访问审计页面。
[POS]: PDS 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="px-1">
        <div class="text-xs text-slate-400">PDS 安全中心 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 安全防护</div>
        <h1 class="text-2xl font-semibold text-slate-900 mt-1">访问审计</h1>
        <p class="text-sm text-slate-500 mt-1">按用户、应用、资源和时间追溯登录、查询、导出、调用与授权变更。审计记录保留授权依据和结果，不记录敏感原文。</p>
      </div>
      <section id="filters" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-4 flex flex-wrap items-center gap-2">
        <div class="h-10 px-3 rounded-2xl bg-canvas/70 flex items-center gap-2 w-56"><i aria-hidden="true" class="fa-solid fa-hashtag text-xs text-slate-400"></i><span class="text-sm font-mono text-slate-700">req-55e01b9d</span></div>
        <span class="text-xs px-3 py-2 rounded-full bg-brand-500 text-white">全部</span>
        <span class="text-xs px-3 py-2 rounded-full bg-canvas/70 text-slate-600">登录</span>
        <span class="text-xs px-3 py-2 rounded-full bg-canvas/70 text-slate-600">查询</span>
        <span class="text-xs px-3 py-2 rounded-full bg-canvas/70 text-slate-600">导出</span>
        <span class="text-xs px-3 py-2 rounded-full bg-canvas/70 text-slate-600">API 调用</span>
        <span class="text-xs px-3 py-2 rounded-full bg-canvas/70 text-slate-600">授权变更</span>
        <span class="ml-auto h-10 px-3 rounded-2xl bg-canvas/70 text-xs flex items-center"><i aria-hidden="true" class="fa-regular fa-calendar mr-2 text-slate-400"></i>今天</span>
      </section>
      <div class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_360px] gap-5">
        <section id="logs" class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden self-start">
          <div class="overflow-x-auto">
            <table class="w-full text-sm min-w-[860px]">
              <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-b border-slate-100 whitespace-nowrap"><th class="font-medium px-6 py-3">时间</th><th class="font-medium px-3 py-3">请求编号</th><th class="font-medium px-3 py-3">主体</th><th class="font-medium px-3 py-3">操作</th><th class="font-medium px-3 py-3">资源</th><th class="font-medium px-3 py-3">授权依据</th><th class="font-medium px-3 py-3">脱敏</th><th class="font-medium px-6 py-3">结果</th></tr></thead>
              <tbody class="divide-y divide-slate-100 whitespace-nowrap text-xs">
                <tr><td class="px-6 py-3 text-slate-500">09:41:07</td><td class="px-3 py-3 font-mono">req-a19c0e72</td><td class="px-3 py-3">营销触达平台</td><td class="px-3 py-3"><span class="px-2 py-0.5 rounded-full bg-aqua-50 text-aqua-500">API 调用</span></td><td class="px-3 py-3">store-daily v2</td><td class="px-3 py-3 font-mono">AC-0011</td><td class="px-3 py-3 text-slate-400">—</td><td class="px-6 py-3"><span class="px-2 py-0.5 rounded-full bg-amber-50 text-amber-700">429 限流</span></td></tr>
                <tr><td class="px-6 py-3 text-slate-500">09:30:12</td><td class="px-3 py-3 font-mono">req-3d10a8e4</td><td class="px-3 py-3">林晓</td><td class="px-3 py-3"><span class="px-2 py-0.5 rounded-full bg-coral-50 text-coral-500">导出申请</span></td><td class="px-3 py-3">门店支付人数趋势</td><td class="px-3 py-3 font-mono">EX-0047</td><td class="px-3 py-3">部分遮盖</td><td class="px-6 py-3"><span class="px-2 py-0.5 rounded-full bg-amber-50 text-amber-700">待审批</span></td></tr>
                <tr class="bg-brand-50/60"><td class="px-6 py-3 text-slate-500 border-l-4 border-brand-500">09:12:55</td><td class="px-3 py-3 font-mono font-semibold text-brand-600">req-55e01b9d</td><td class="px-3 py-3">BI 报表</td><td class="px-3 py-3"><span class="px-2 py-0.5 rounded-full bg-aqua-50 text-aqua-500">API 调用</span></td><td class="px-3 py-3">store-daily v2</td><td class="px-3 py-3 font-mono">AC-0021</td><td class="px-3 py-3 text-slate-400">—</td><td class="px-6 py-3"><span class="px-2 py-0.5 rounded-full bg-coral-50 text-coral-500">403 部分拒绝</span></td></tr>
                <tr><td class="px-6 py-3 text-slate-500">09:05:31</td><td class="px-3 py-3 font-mono">req-0be7f512</td><td class="px-3 py-3">林晓</td><td class="px-3 py-3"><span class="px-2 py-0.5 rounded-full bg-brand-50 text-brand-600">查询</span></td><td class="px-3 py-3">支付人数 v2</td><td class="px-3 py-3 font-mono">角色：开发</td><td class="px-3 py-3">店长手机号 遮盖</td><td class="px-6 py-3"><span class="px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">成功</span></td></tr>
                <tr><td class="px-6 py-3 text-slate-500">08:52:40</td><td class="px-3 py-3 font-mono">req-c4419d07</td><td class="px-3 py-3">王振宇</td><td class="px-3 py-3"><span class="px-2 py-0.5 rounded-full bg-violet-50 text-violet-700">授权变更</span></td><td class="px-3 py-3">会员档案 · 字段权限</td><td class="px-3 py-3 font-mono">AP-0093</td><td class="px-3 py-3 text-slate-400">—</td><td class="px-6 py-3"><span class="px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">成功</span></td></tr>
                <tr><td class="px-6 py-3 text-slate-500">08:21:03</td><td class="px-3 py-3 font-mono">req-91aa2b60</td><td class="px-3 py-3">林晓</td><td class="px-3 py-3"><span class="px-2 py-0.5 rounded-full bg-slate-100 text-slate-600">登录</span></td><td class="px-3 py-3">SSO</td><td class="px-3 py-3 text-slate-400">—</td><td class="px-3 py-3 text-slate-400">—</td><td class="px-6 py-3"><span class="px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">成功</span></td></tr>
              </tbody>
            </table>
          </div>
        </section>
        <aside id="trace" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5 self-start space-y-4">
          <div><div class="text-xs text-slate-400">访问追溯</div><h2 class="font-mono font-semibold text-slate-900 mt-0.5">req-55e01b9d</h2></div>
          <ol class="space-y-3 text-xs">
            <li class="flex gap-3"><span class="w-6 h-6 rounded-full bg-emerald-500 text-white flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-check text-[9px]"></i></span><div><div class="font-medium text-slate-800">身份核验</div><div class="text-slate-500">BI 报表 · ak_bi_••••7e21 有效</div></div></li>
            <li class="flex gap-3"><span class="w-6 h-6 rounded-full bg-emerald-500 text-white flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-check text-[9px]"></i></span><div><div class="font-medium text-slate-800">接口订阅</div><div class="text-slate-500">store-daily v2 · 已订阅</div></div></li>
            <li class="flex gap-3"><span class="w-6 h-6 rounded-full bg-coral-500 text-white flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-xmark text-[9px]"></i></span><div><div class="font-medium text-slate-800">数据范围</div><div class="text-slate-500">请求 SH001、NJ007；授权仅含华东上海门店</div></div></li>
            <li class="flex gap-3"><span class="w-6 h-6 rounded-full bg-slate-300 text-white flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-minus text-[9px]"></i></span><div><div class="font-medium text-slate-800">结果</div><div class="text-slate-500">返回 SH001，剔除 NJ007 · 403 部分拒绝</div></div></li>
          </ol>
          <div class="p-3 rounded-2xl bg-canvas/50 text-xs space-y-1"><div class="flex justify-between"><span class="text-slate-500">授权依据</span><span class="font-mono">AC-0021</span></div><div class="flex justify-between"><span class="text-slate-500">命中策略</span><span>应用授权门店（行级）</span></div><div class="flex justify-between"><span class="text-slate-500">接口版本</span><span class="font-mono">v2</span></div></div>
          <a href="#/monitoring" class="block text-center h-10 leading-10 rounded-2xl bg-brand-50 text-brand-600 text-sm font-medium">在 PDD 调用监控中查看</a>
        </aside>
      </div>
    </main>
</template>
