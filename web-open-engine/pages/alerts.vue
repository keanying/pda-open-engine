<!--
[INPUT]: UX Pilot 的安全告警设计和工作区交互。
[OUTPUT]: 安全告警页面。
[POS]: PDS 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="px-1">
        <div class="text-xs text-slate-400">PDS 安全中心 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 安全防护</div>
        <h1 class="text-2xl font-semibold text-slate-900 mt-1">安全告警</h1>
        <p class="text-sm text-slate-500 mt-1">识别异常访问、大批量导出和高频调用，记录处理结果。</p>
      </div>
      <section class="grid grid-cols-2 xl:grid-cols-4 gap-4">
        <div class="rounded-[24px] bg-coral-500 text-white p-5 shadow-lg shadow-coral-500/25"><div class="text-sm text-white/85">待处理</div><div class="mt-2 text-2xl font-semibold">5</div></div>
        <div class="rounded-[24px] bg-white p-5 shadow-sm"><div class="text-sm text-slate-500">处理中</div><div class="mt-2 text-2xl font-semibold text-amber-600">3</div></div>
        <div class="rounded-[24px] bg-white p-5 shadow-sm"><div class="text-sm text-slate-500">今日新增</div><div class="mt-2 text-2xl font-semibold text-slate-900">4</div></div>
        <div class="rounded-[24px] bg-white p-5 shadow-sm"><div class="text-sm text-slate-500">近 7 日已关闭</div><div class="mt-2 text-2xl font-semibold text-emerald-600">26</div></div>
      </section>
      <section class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
        <div class="flex items-center justify-between"><h2 class="font-semibold text-slate-900">近 7 日告警分布</h2><div class="flex gap-3 text-xs text-slate-500"><span><span class="inline-block w-2.5 h-2.5 rounded-sm bg-brand-500 mr-1"></span>异常访问</span><span><span class="inline-block w-2.5 h-2.5 rounded-sm bg-coral-500 mr-1"></span>大批量导出</span><span><span class="inline-block w-2.5 h-2.5 rounded-sm bg-aqua-400 mr-1"></span>高频调用</span></div></div>
        <div id="chart-alerts" class="h-[220px] mt-2"></div>
      </section>
      <div class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_380px] gap-5">
        <section id="alert-list" class="min-w-0 space-y-3 self-start">
          <article class="p-5 rounded-[24px] bg-white shadow-sm ring-2 ring-coral-400/60 flex gap-4">
            <span class="w-11 h-11 rounded-2xl bg-coral-500 text-white flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-file-export"></i></span>
            <div class="min-w-0 flex-1"><div class="flex flex-wrap items-center gap-2"><span class="font-semibold text-slate-900">大批量导出</span><span class="text-[10px] px-1.5 py-0.5 rounded bg-coral-50 text-coral-500 font-semibold">高</span><span class="text-[11px] px-2 py-0.5 rounded-full bg-coral-50 text-coral-500">待处理</span><span class="ml-auto text-[11px] text-slate-400">09:48</span></div><div class="text-sm text-slate-600 mt-1">陈思远 申请导出会员档案明细 182,400 行（含 F3 字段）</div></div>
          </article>
          <article class="p-5 rounded-[24px] bg-white shadow-sm flex gap-4">
            <span class="w-11 h-11 rounded-2xl bg-aqua-400 text-white flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-bolt"></i></span>
            <div class="min-w-0 flex-1"><div class="flex flex-wrap items-center gap-2"><span class="font-semibold text-slate-900">高频调用</span><span class="text-[10px] px-1.5 py-0.5 rounded bg-amber-50 text-amber-700 font-semibold">中</span><span class="text-[11px] px-2 py-0.5 rounded-full bg-amber-50 text-amber-700">处理中</span><span class="ml-auto text-[11px] text-slate-400">09:41</span></div><div class="text-sm text-slate-600 mt-1">营销触达平台 1 分钟内调用 store-daily 18,320 次，触发限流</div></div>
          </article>
          <article class="p-5 rounded-[24px] bg-white shadow-sm flex gap-4">
            <span class="w-11 h-11 rounded-2xl bg-brand-500 text-white flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-user-secret"></i></span>
            <div class="min-w-0 flex-1"><div class="flex flex-wrap items-center gap-2"><span class="font-semibold text-slate-900">异常访问</span><span class="text-[10px] px-1.5 py-0.5 rounded bg-amber-50 text-amber-700 font-semibold">中</span><span class="text-[11px] px-2 py-0.5 rounded-full bg-coral-50 text-coral-500">待处理</span><span class="ml-auto text-[11px] text-slate-400">昨天 23:48</span></div><div class="text-sm text-slate-600 mt-1">外包账号 ext_ops02 非工作时间以账号密码登录并查询订单明细</div></div>
          </article>
          <article class="p-5 rounded-[24px] bg-white/70 shadow-sm flex gap-4 opacity-80">
            <span class="w-11 h-11 rounded-2xl bg-slate-200 text-slate-500 flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-check"></i></span>
            <div class="min-w-0 flex-1"><div class="flex flex-wrap items-center gap-2"><span class="font-semibold text-slate-700">高频调用</span><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">已关闭</span><span class="ml-auto text-[11px] text-slate-400">06-16</span></div><div class="text-sm text-slate-500 mt-1">BI 报表 夜间批量刷新，已确认为计划任务并加入白名单</div></div>
          </article>
        </section>
        <aside id="alert-detail" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5 self-start space-y-4">
          <div><div class="text-xs text-slate-400">告警详情 · ALT-20250618-012</div><h2 class="text-lg font-semibold text-slate-900 mt-0.5">大批量导出</h2></div>
          <div class="p-3 rounded-2xl bg-coral-50 text-xs text-slate-700"><div class="font-medium">触发规则</div><div class="mt-1">单次导出 &gt; 50,000 行 且 含 F3 及以上字段</div></div>
          <div class="space-y-2 text-xs">
            <div class="flex justify-between"><span class="text-slate-500">告警对象</span><span>陈思远 · 风控部</span></div>
            <div class="flex justify-between"><span class="text-slate-500">资产</span><span>会员档案模型 F3</span></div>
            <div class="flex justify-between"><span class="text-slate-500">行数 / 字段</span><span>182,400 / 9</span></div>
            <div class="flex justify-between"><span class="text-slate-500">关联审计</span><a href="#/audit" class="font-mono text-brand-600">req-7a02e1cc</a></div>
          </div>
          <textarea rows="3" class="w-full resize-none rounded-2xl bg-canvas/60 px-4 py-3 text-sm outline-none placeholder:text-slate-400" placeholder="处理记录"></textarea>
          <div class="grid grid-cols-3 gap-2">
            <button class="h-10 rounded-2xl bg-coral-500 text-white text-xs font-semibold">冻结导出</button>
            <button class="h-10 rounded-2xl bg-canvas/70 text-xs text-slate-700">标记误报</button>
            <button class="h-10 rounded-2xl bg-brand-500 text-white text-xs font-semibold">关闭</button>
          </div>
        </aside>
      </div>
    </main>
</template>
