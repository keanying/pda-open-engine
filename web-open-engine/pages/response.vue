<!--
[INPUT]: UX Pilot 的返回配置设计和工作区交互。
[OUTPUT]: 返回配置页面。
[POS]: PDD 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <section id="page-head" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] px-6 py-5">
        <div class="flex flex-col md:flex-row md:items-center gap-3 md:justify-between">
          <div>
            <div class="text-xs text-slate-400">PDD 数据服务 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 创建 API</div>
            <div class="flex flex-wrap items-center gap-2 mt-0.5"><h1 class="text-xl font-semibold text-slate-900">门店销售汇总接口</h1><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100 text-slate-600">草稿 · v0.3</span></div>
          </div>
          <div class="flex gap-2"><button class="h-10 px-4 rounded-2xl bg-canvas/70 text-sm text-slate-700">保存草稿</button><a href="#/debug" class="h-10 px-4 rounded-2xl bg-brand-500 text-white text-sm font-medium flex items-center shadow-sm shadow-brand-500/30">下一步：接口调试<i aria-hidden="true" class="fa-solid fa-arrow-right ml-2"></i></a></div>
        </div>
        <ol class="mt-5 grid grid-cols-3 md:grid-cols-6 gap-2">
          <li class="flex items-center gap-2 p-2.5 rounded-2xl bg-emerald-50"><span class="w-7 h-7 rounded-full bg-emerald-500 text-white flex items-center justify-center text-xs shrink-0"><i aria-hidden="true" class="fa-solid fa-check"></i></span><span class="text-xs font-medium text-emerald-800 truncate">选择来源</span></li>
          <a href="#/request" class="flex items-center gap-2 p-2.5 rounded-2xl bg-emerald-50"><span class="w-7 h-7 rounded-full bg-emerald-500 text-white flex items-center justify-center text-xs shrink-0"><i aria-hidden="true" class="fa-solid fa-check"></i></span><span class="text-xs font-medium text-emerald-800 truncate">请求配置</span></a>
          <a href="#/api" class="flex items-center gap-2 p-2.5 rounded-2xl bg-emerald-50"><span class="w-7 h-7 rounded-full bg-emerald-500 text-white flex items-center justify-center text-xs shrink-0"><i aria-hidden="true" class="fa-solid fa-check"></i></span><span class="text-xs font-medium text-emerald-800 truncate">参数编排</span></a>
          <li class="flex items-center gap-2 p-2.5 rounded-2xl bg-brand-500 shadow-md shadow-brand-500/25"><span class="w-7 h-7 rounded-full bg-white text-brand-600 flex items-center justify-center text-xs font-bold shrink-0">4</span><span class="text-xs font-semibold text-white truncate">返回配置</span></li>
          <a href="#/debug" class="flex items-center gap-2 p-2.5 rounded-2xl bg-canvas/60"><span class="w-7 h-7 rounded-full bg-white text-slate-500 flex items-center justify-center text-xs font-semibold shrink-0">5</span><span class="text-xs text-slate-500 truncate">接口调试</span></a>
          <a href="#/release" class="flex items-center gap-2 p-2.5 rounded-2xl bg-canvas/60"><span class="w-7 h-7 rounded-full bg-white text-slate-500 flex items-center justify-center text-xs font-semibold shrink-0">6</span><span class="text-xs text-slate-500 truncate">发布</span></a>
        </ol>
      </section>
      <div class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_340px] gap-5">
        <div class="min-w-0 space-y-5">
          <section id="fields" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden">
            <div class="flex items-center justify-between px-6 pt-5 pb-4"><h2 class="font-semibold text-slate-900">输出字段</h2><span class="text-xs text-slate-400">拖拽调整返回顺序</span></div>
            <div class="overflow-x-auto">
              <table class="w-full text-sm min-w-[760px]">
                <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100 whitespace-nowrap"><th class="w-8 px-4 py-2.5"></th><th class="font-medium px-2 py-2.5">别名</th><th class="font-medium px-3 py-2.5">来源</th><th class="font-medium px-3 py-2.5">类型 / 单位</th><th class="font-medium px-3 py-2.5">脱敏要求</th><th class="font-medium px-3 py-2.5">示例值</th><th class="font-medium px-5 py-2.5">输出</th></tr></thead>
                <tbody class="divide-y divide-slate-100 whitespace-nowrap">
                  <tr><td class="px-4 py-3 text-slate-300"><i aria-hidden="true" class="fa-solid fa-grip-vertical"></i></td><td class="px-2 py-3 font-mono text-[13px]">storeId</td><td class="px-3 py-3 text-xs text-slate-600">store_id 门店编号</td><td class="px-3 py-3 text-xs font-mono text-slate-500">string</td><td class="px-3 py-3 text-xs text-slate-400">—</td><td class="px-3 py-3 font-mono text-xs">SH001</td><td class="px-5 py-3"><span class="inline-block w-9 h-5 rounded-full bg-brand-500 relative"><span class="absolute right-0.5 top-0.5 w-4 h-4 rounded-full bg-white"></span></span></td></tr>
                  <tr><td class="px-4 py-3 text-slate-300"><i aria-hidden="true" class="fa-solid fa-grip-vertical"></i></td><td class="px-2 py-3 font-mono text-[13px]">storeName</td><td class="px-3 py-3 text-xs text-slate-600">store_name 门店名称</td><td class="px-3 py-3 text-xs font-mono text-slate-500">string</td><td class="px-3 py-3 text-xs text-slate-400">—</td><td class="px-3 py-3 text-xs">南京西路旗舰店</td><td class="px-5 py-3"><span class="inline-block w-9 h-5 rounded-full bg-brand-500 relative"><span class="absolute right-0.5 top-0.5 w-4 h-4 rounded-full bg-white"></span></span></td></tr>
                  <tr><td class="px-4 py-3 text-slate-300"><i aria-hidden="true" class="fa-solid fa-grip-vertical"></i></td><td class="px-2 py-3 font-mono text-[13px]">payAmount</td><td class="px-3 py-3 text-xs text-slate-600">支付金额合计 v3</td><td class="px-3 py-3 text-xs font-mono text-slate-500">decimal · 元</td><td class="px-3 py-3 text-xs text-slate-400">—</td><td class="px-3 py-3 font-mono text-xs">3862140.50</td><td class="px-5 py-3"><span class="inline-block w-9 h-5 rounded-full bg-brand-500 relative"><span class="absolute right-0.5 top-0.5 w-4 h-4 rounded-full bg-white"></span></span></td></tr>
                  <tr><td class="px-4 py-3 text-slate-300"><i aria-hidden="true" class="fa-solid fa-grip-vertical"></i></td><td class="px-2 py-3 font-mono text-[13px]">payUsers</td><td class="px-3 py-3 text-xs text-slate-600">支付人数 v2</td><td class="px-3 py-3 text-xs font-mono text-slate-500">int · 人</td><td class="px-3 py-3 text-xs text-slate-400">—</td><td class="px-3 py-3 font-mono text-xs">61204</td><td class="px-5 py-3"><span class="inline-block w-9 h-5 rounded-full bg-brand-500 relative"><span class="absolute right-0.5 top-0.5 w-4 h-4 rounded-full bg-white"></span></span></td></tr>
                  <tr class="bg-violet-50/40"><td class="px-4 py-3 text-slate-300"><i aria-hidden="true" class="fa-solid fa-grip-vertical"></i></td><td class="px-2 py-3 font-mono text-[13px]">managerMobile</td><td class="px-3 py-3 text-xs text-slate-600">店长手机号 F3</td><td class="px-3 py-3 text-xs font-mono text-slate-500">string</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-violet-100 text-violet-700">部分遮盖</span></td><td class="px-3 py-3 font-mono text-xs text-violet-600">139****2218</td><td class="px-5 py-3"><span class="inline-block w-9 h-5 rounded-full bg-slate-200 relative"><span class="absolute left-0.5 top-0.5 w-4 h-4 rounded-full bg-white"></span></span></td></tr>
                </tbody>
              </table>
            </div>
          </section>
          <section class="grid grid-cols-1 md:grid-cols-2 gap-5">
            <div class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5"><h2 class="font-semibold text-slate-900">分页</h2><div class="mt-3 grid grid-cols-2 gap-2 text-xs"><div class="p-3 rounded-2xl bg-canvas/50"><div class="text-slate-500">默认每页</div><div class="font-semibold text-slate-900 mt-0.5">100</div></div><div class="p-3 rounded-2xl bg-canvas/50"><div class="text-slate-500">最大每页</div><div class="font-semibold text-slate-900 mt-0.5">500</div></div></div></div>
            <div class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5"><h2 class="font-semibold text-slate-900">排序</h2><div class="mt-3 flex flex-wrap gap-2 text-xs"><span class="h-9 px-3 rounded-xl bg-aqua-50 flex items-center"><i aria-hidden="true" class="fa-solid fa-arrow-down-wide-short mr-1.5 text-aqua-500"></i>payAmount 降序</span><span class="h-9 px-3 rounded-xl bg-canvas/70 flex items-center">storeId 升序</span></div></div>
          </section>
          <section id="errors" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden">
            <div class="px-6 pt-5 pb-4"><h2 class="font-semibold text-slate-900">错误响应</h2></div>
            <table class="w-full text-sm">
              <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100"><th class="font-medium px-6 py-2.5">HTTP</th><th class="font-medium px-3 py-2.5">错误码</th><th class="font-medium px-6 py-2.5">说明</th></tr></thead>
              <tbody class="divide-y divide-slate-100">
                <tr><td class="px-6 py-3 font-mono text-coral-500">400</td><td class="px-3 py-3 font-mono text-xs">PARAM_INVALID</td><td class="px-6 py-3 text-xs text-slate-600">参数缺失、类型错误或超出限制</td></tr>
                <tr><td class="px-6 py-3 font-mono text-coral-500">401</td><td class="px-3 py-3 font-mono text-xs">TOKEN_INVALID</td><td class="px-6 py-3 text-xs text-slate-600">应用凭证无效或已过期</td></tr>
                <tr><td class="px-6 py-3 font-mono text-coral-500">403</td><td class="px-3 py-3 font-mono text-xs">NO_PERMISSION</td><td class="px-6 py-3 text-xs text-slate-600">应用未获该接口或数据范围的调用授权</td></tr>
                <tr><td class="px-6 py-3 font-mono text-coral-500">429</td><td class="px-3 py-3 font-mono text-xs">RATE_LIMITED</td><td class="px-6 py-3 text-xs text-slate-600">超出限流或调用额度</td></tr>
                <tr><td class="px-6 py-3 font-mono text-coral-500">500</td><td class="px-3 py-3 font-mono text-xs">INTERNAL_ERROR</td><td class="px-6 py-3 text-xs text-slate-600">服务异常，携带 requestId 反馈</td></tr>
              </tbody>
            </table>
          </section>
        </div>
        <aside class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5 self-start">
          <h2 class="font-semibold text-slate-900">返回预览</h2>
<pre class="mt-3 text-[11.5px] leading-relaxed font-mono bg-slate-900 text-slate-100 rounded-2xl p-4 overflow-x-auto">{
  <span class="text-brand-200">"requestId"</span>: <span class="text-amber-300">"req-7f3a91c2"</span>,
  <span class="text-brand-200">"pageNo"</span>: 1,
  <span class="text-brand-200">"total"</span>: 2,
  <span class="text-brand-200">"data"</span>: [{
    <span class="text-brand-200">"storeId"</span>: <span class="text-amber-300">"SH001"</span>,
    <span class="text-brand-200">"storeName"</span>: <span class="text-amber-300">"南京西路旗舰店"</span>,
    <span class="text-brand-200">"payAmount"</span>: 3862140.50,
    <span class="text-brand-200">"payUsers"</span>: 61204
  }]
}</pre>
          <p class="mt-3 text-[11px] text-slate-500 leading-relaxed">字段的实际返回仍受订阅应用在 PDS 中的授权范围约束。</p>
        </aside>
      </div>
    </main>
</template>
