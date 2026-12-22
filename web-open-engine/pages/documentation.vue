<!--
[INPUT]: UX Pilot 的接口文档设计和工作区交互。
[OUTPUT]: 接口文档页面。
[POS]: PDD 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="grid grid-cols-1 xl:grid-cols-[220px_minmax(0,1fr)] gap-5">
        <aside id="toc" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-4 self-start xl:sticky xl:top-24 text-sm space-y-1">
          <div class="px-3 pb-2 text-xs text-slate-400">目录</div>
          <a class="block px-3 py-2 rounded-xl bg-brand-50 text-brand-600 font-semibold">概述</a>
          <a class="block px-3 py-2 rounded-xl hover:bg-slate-50 text-slate-600">调用方式</a>
          <a class="block px-3 py-2 rounded-xl hover:bg-slate-50 text-slate-600">认证要求</a>
          <a class="block px-3 py-2 rounded-xl hover:bg-slate-50 text-slate-600">请求参数</a>
          <a class="block px-3 py-2 rounded-xl hover:bg-slate-50 text-slate-600">返回示例</a>
          <a class="block px-3 py-2 rounded-xl hover:bg-slate-50 text-slate-600">错误说明</a>
          <a class="block px-3 py-2 rounded-xl hover:bg-slate-50 text-slate-600">版本差异</a>
        </aside>
        <article id="doc" class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-8 space-y-8">
          <header class="flex flex-col lg:flex-row lg:items-start gap-4 lg:justify-between">
            <div>
              <div class="text-xs text-slate-400">PDD 数据服务 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 接口文档 · 按发布版本自动生成</div>
              <h1 class="text-2xl font-semibold text-slate-900 mt-1">门店支付金额日汇总</h1>
              <div class="mt-3 flex flex-wrap gap-2 text-[11px]">
                <span class="px-2 py-1 rounded-lg bg-coral-500 text-white font-mono font-bold">POST</span>
                <span class="px-2 py-1 rounded-lg bg-canvas font-mono text-slate-700">/api/v1/sales/store-daily</span>
                <span class="px-2 py-1 rounded-lg bg-emerald-50 text-emerald-700">内网服务</span>
                <span class="px-2 py-1 rounded-lg bg-brand-50 text-brand-600">引用：支付金额合计 v3 · 支付人数 v2</span>
              </div>
            </div>
            <div class="flex gap-2 shrink-0">
              <span class="h-10 px-3 rounded-2xl bg-canvas/70 text-sm flex items-center">版本 v2 <i aria-hidden="true" class="fa-solid fa-chevron-down text-[10px] ml-2 text-slate-400"></i></span>
              <button aria-label="查看操作" class="h-10 px-3 rounded-2xl bg-canvas/70 text-sm text-slate-700"><i aria-hidden="true" class="fa-solid fa-link"></i></button>
              <button class="h-10 px-4 rounded-2xl bg-brand-500 text-white text-sm font-medium"><i aria-hidden="true" class="fa-solid fa-download mr-2"></i>OpenAPI</button>
            </div>
          </header>
          <section>
            <h2 class="text-lg font-semibold text-slate-900">概述</h2>
            <p class="mt-2 text-sm text-slate-600 leading-relaxed">按门店与支付日期返回支付金额合计与支付人数。支付成功为固定口径，调用方不可修改；返回结果按调用应用在 PDS 中的授权门店范围过滤。</p>
          </section>
          <section>
            <h2 class="text-lg font-semibold text-slate-900">认证要求</h2>
            <div class="mt-3 p-4 rounded-2xl bg-canvas/50 text-sm text-slate-700 space-y-1.5">
              <div><i aria-hidden="true" class="fa-solid fa-key text-coral-500 mr-2"></i>请求头携带 <span class="font-mono text-xs px-1 rounded bg-white">Authorization: Bearer &lt;app_token&gt;</span>，凭证由 PDS 应用认证签发</div>
              <div><i aria-hidden="true" class="fa-solid fa-shield-halved text-brand-500 mr-2"></i>应用须已订阅本接口并获得 F2 调用授权；仅持有地址无法获取数据</div>
            </div>
          </section>
          <section>
            <h2 class="text-lg font-semibold text-slate-900">请求参数</h2>
            <div class="mt-3 overflow-x-auto rounded-2xl border border-slate-100">
              <table class="w-full text-sm min-w-[600px]">
                <thead><tr class="text-left text-xs text-slate-500 bg-slate-50"><th class="font-medium px-4 py-2.5">参数</th><th class="font-medium px-3 py-2.5">类型</th><th class="font-medium px-3 py-2.5">必填</th><th class="font-medium px-4 py-2.5">说明</th></tr></thead>
                <tbody class="divide-y divide-slate-100">
                  <tr><td class="px-4 py-3 font-mono text-[13px]">storeIds</td><td class="px-3 py-3 font-mono text-xs text-violet-700">string[]</td><td class="px-3 py-3 text-xs">是</td><td class="px-4 py-3 text-xs text-slate-600">门店编号，1~200 个</td></tr>
                  <tr><td class="px-4 py-3 font-mono text-[13px]">dateRange.start / end</td><td class="px-3 py-3 font-mono text-xs text-violet-700">date</td><td class="px-3 py-3 text-xs">是</td><td class="px-4 py-3 text-xs text-slate-600">支付日期区间，跨度 ≤ 92 天</td></tr>
                  <tr><td class="px-4 py-3 font-mono text-[13px]">pageNo / pageSize</td><td class="px-3 py-3 font-mono text-xs text-violet-700">int</td><td class="px-3 py-3 text-xs">否</td><td class="px-4 py-3 text-xs text-slate-600">默认 1 / 100，pageSize ≤ 500</td></tr>
                </tbody>
              </table>
            </div>
          </section>
          <section class="grid grid-cols-1 2xl:grid-cols-2 gap-5">
            <div>
              <h2 class="text-lg font-semibold text-slate-900">请求示例</h2>
<pre class="mt-3 text-[12px] leading-relaxed font-mono bg-slate-900 text-slate-100 rounded-2xl p-4 overflow-x-auto">curl -X POST https://dataapi.intra.corp/api/v1/sales/store-daily \
  -H "Authorization: Bearer $APP_TOKEN" \
  -d '{"storeIds":["SH001"],
       "dateRange":{"start":"2025-06-01","end":"2025-06-17"}}'</pre>
            </div>
            <div>
              <h2 class="text-lg font-semibold text-slate-900">返回示例</h2>
<pre class="mt-3 text-[12px] leading-relaxed font-mono bg-canvas/60 text-slate-700 rounded-2xl p-4 overflow-x-auto">{ "requestId": "req-7f3a91c2", "total": 17,
  "data": [{ "storeId": "SH001", "payDate": "2025-06-17",
             "payAmount": 231840.10, "payUsers": 2416 }] }</pre>
            </div>
          </section>
          <section>
            <h2 class="text-lg font-semibold text-slate-900">错误说明</h2>
            <div class="mt-3 grid grid-cols-2 md:grid-cols-5 gap-2 text-xs">
              <div class="p-3 rounded-2xl bg-coral-50"><div class="font-mono font-semibold text-coral-500">400</div><div class="text-slate-600 mt-0.5">参数不合法</div></div>
              <div class="p-3 rounded-2xl bg-coral-50"><div class="font-mono font-semibold text-coral-500">401</div><div class="text-slate-600 mt-0.5">凭证无效</div></div>
              <div class="p-3 rounded-2xl bg-coral-50"><div class="font-mono font-semibold text-coral-500">403</div><div class="text-slate-600 mt-0.5">无调用授权</div></div>
              <div class="p-3 rounded-2xl bg-coral-50"><div class="font-mono font-semibold text-coral-500">429</div><div class="text-slate-600 mt-0.5">超出限流 / 额度</div></div>
              <div class="p-3 rounded-2xl bg-coral-50"><div class="font-mono font-semibold text-coral-500">504</div><div class="text-slate-600 mt-0.5">查询超时</div></div>
            </div>
          </section>
          <section>
            <h2 class="text-lg font-semibold text-slate-900">版本差异 · v1 → v2</h2>
            <ul class="mt-3 space-y-2 text-sm">
              <li class="flex gap-3 p-3 rounded-2xl border border-slate-100"><span class="text-[10px] px-1.5 py-0.5 h-fit rounded bg-emerald-50 text-emerald-700">新增</span>返回字段 payUsers（支付人数 v2）</li>
              <li class="flex gap-3 p-3 rounded-2xl border border-slate-100"><span class="text-[10px] px-1.5 py-0.5 h-fit rounded bg-amber-50 text-amber-700">变更</span>payAmount 口径升级为支付金额合计 v3（剔除退款冲减）</li>
            </ul>
          </section>
        </article>
      </div>
    </main>
</template>
