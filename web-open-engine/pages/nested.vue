<!--
[INPUT]: UX Pilot 的复杂参数设计和工作区交互。
[OUTPUT]: 复杂参数页面。
[POS]: PDD 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <section id="page-head" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] px-6 py-5">
        <div class="flex flex-col md:flex-row md:items-center gap-3 md:justify-between">
          <div>
            <div class="text-xs text-slate-400">PDD 数据服务 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 创建 API <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 参数编排</div>
            <div class="flex flex-wrap items-center gap-2 mt-0.5"><h1 class="text-xl font-semibold text-slate-900">门店销售汇总接口 · 复杂参数</h1><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100 text-slate-600">草稿 · v0.3</span></div>
          </div>
          <div class="flex p-1 rounded-2xl bg-canvas/70 text-sm"><a href="#/api" class="px-4 h-9 rounded-xl text-slate-500 flex items-center">基础参数</a><span class="px-4 h-9 rounded-xl bg-white shadow-sm font-semibold text-brand-600 flex items-center">复杂参数</span></div>
        </div>
      </section>
      <div class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_380px] gap-5">
        <section id="schema" class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-6">
          <div class="flex items-center justify-between"><h2 class="font-semibold text-slate-900">Body 结构</h2><div class="flex gap-2 text-xs"><button class="h-8 px-3 rounded-xl bg-canvas/70 text-slate-600">导入 JSON 示例</button><button class="h-8 px-3 rounded-xl bg-brand-50 text-brand-600"><i aria-hidden="true" class="fa-solid fa-plus mr-1"></i>字段</button></div></div>
          <div class="mt-5 space-y-2 text-sm font-mono">
            <div class="flex items-center gap-3 p-3 rounded-2xl bg-canvas/50"><i aria-hidden="true" class="fa-solid fa-cube text-slate-400 text-xs"></i><span class="font-semibold">body</span><span class="text-[11px] px-1.5 rounded bg-violet-50 text-violet-700">object</span></div>
            <div class="ml-6 flex flex-wrap items-center gap-3 p-3 rounded-2xl border border-slate-100"><i aria-hidden="true" class="fa-solid fa-list text-slate-400 text-xs"></i><span>storeIds</span><span class="text-[11px] px-1.5 rounded bg-violet-50 text-violet-700">array&lt;string&gt;</span><span class="text-[10px] font-sans px-2 py-0.5 rounded-full bg-coral-50 text-coral-500">必填</span><span class="text-[11px] font-sans text-slate-500 ml-auto">1 ~ 200 项 · 去重</span></div>
            <div class="ml-6 flex flex-wrap items-center gap-3 p-3 rounded-2xl border border-slate-100"><i aria-hidden="true" class="fa-solid fa-cube text-slate-400 text-xs"></i><span>dateRange</span><span class="text-[11px] px-1.5 rounded bg-violet-50 text-violet-700">object</span><span class="text-[10px] font-sans px-2 py-0.5 rounded-full bg-coral-50 text-coral-500">必填</span><span class="text-[11px] font-sans text-slate-500 ml-auto">跨度 ≤ 92 天</span></div>
            <div class="ml-12 flex items-center gap-3 p-2.5 rounded-xl bg-canvas/40 text-[13px]"><span>start</span><span class="text-[11px] px-1.5 rounded bg-slate-100 text-slate-600">date</span><span class="text-[11px] font-sans text-slate-500 ml-auto">yyyy-MM-dd</span></div>
            <div class="ml-12 flex items-center gap-3 p-2.5 rounded-xl bg-canvas/40 text-[13px]"><span>end</span><span class="text-[11px] px-1.5 rounded bg-slate-100 text-slate-600">date</span><span class="text-[11px] font-sans text-slate-500 ml-auto">≥ start，≤ 昨天</span></div>
            <div class="ml-6 flex flex-wrap items-center gap-3 p-3 rounded-2xl bg-brand-50 ring-1 ring-brand-200"><i aria-hidden="true" class="fa-solid fa-layer-group text-brand-500 text-xs"></i><span class="font-semibold">filters</span><span class="text-[11px] px-1.5 rounded bg-violet-50 text-violet-700">array&lt;ConditionGroup&gt;</span><span class="text-[10px] font-sans px-2 py-0.5 rounded-full bg-slate-100 text-slate-500">选填</span><span class="text-[11px] font-sans text-slate-500 ml-auto">≤ 5 组 · 嵌套 ≤ 2 层</span></div>
            <div class="ml-12 flex items-center gap-3 p-2.5 rounded-xl bg-canvas/40 text-[13px]"><span>logic</span><span class="text-[11px] px-1.5 rounded bg-slate-100 text-slate-600">enum</span><span class="text-[11px] font-sans text-slate-500 ml-auto">AND / OR</span></div>
            <div class="ml-12 flex items-center gap-3 p-2.5 rounded-xl bg-canvas/40 text-[13px]"><span>conditions</span><span class="text-[11px] px-1.5 rounded bg-slate-100 text-slate-600">array</span><span class="text-[11px] font-sans text-slate-500 ml-auto">≤ 10 条</span></div>
            <div class="ml-[4.5rem] flex items-center gap-3 p-2.5 rounded-xl border border-dashed border-slate-200 text-[12px]"><span>field</span><span class="text-[11px] px-1.5 rounded bg-slate-100 text-slate-600">enum</span><span class="text-[11px] font-sans text-slate-500 ml-auto">channel / city / storeType</span></div>
            <div class="ml-[4.5rem] flex items-center gap-3 p-2.5 rounded-xl border border-dashed border-slate-200 text-[12px]"><span>op</span><span class="text-[11px] px-1.5 rounded bg-slate-100 text-slate-600">enum</span><span class="text-[11px] font-sans text-slate-500 ml-auto">EQ / IN / NE</span></div>
            <div class="ml-[4.5rem] flex items-center gap-3 p-2.5 rounded-xl border border-dashed border-slate-200 text-[12px]"><span>value</span><span class="text-[11px] px-1.5 rounded bg-slate-100 text-slate-600">string | array</span><span class="text-[11px] font-sans text-slate-500 ml-auto">IN 时 ≤ 50 项</span></div>
          </div>
          <div class="mt-5 p-4 rounded-2xl bg-slate-900 text-white text-xs flex items-center gap-3"><i aria-hidden="true" class="fa-solid fa-lock text-amber-300"></i><span>固定条件 <span class="font-mono">pay_status = 'SUCCESS'</span> 不出现在参数中，调用方不能通过 filters 覆盖。</span></div>
        </section>
        <aside class="space-y-5 self-start">
          <section class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
            <h2 class="font-semibold text-slate-900">组合关系</h2>
            <div class="mt-4 p-4 rounded-2xl bg-canvas/50 text-xs font-mono space-y-2">
              <div><span class="px-1.5 py-0.5 rounded bg-brand-500 text-white">AND</span> storeIds ∧ dateRange ∧ (</div>
              <div class="ml-4"><span class="px-1.5 py-0.5 rounded bg-aqua-500 text-white">OR</span> channel = 小程序</div>
              <div class="ml-4"><span class="px-1.5 py-0.5 rounded bg-aqua-500 text-white">OR</span> storeType IN [旗舰店]</div>
              <div>) ∧ <span class="text-slate-400">pay_status = SUCCESS</span></div>
            </div>
          </section>
          <section class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
            <h2 class="font-semibold text-slate-900">异常示例</h2>
            <div class="mt-3 space-y-2">
              <div class="p-3 rounded-2xl bg-coral-50"><div class="flex items-center justify-between text-xs"><span class="font-medium text-slate-800">门店超过 200 个</span><span class="font-mono text-coral-500">400</span></div><pre class="mt-2 text-[11px] font-mono text-slate-600 whitespace-pre-wrap break-all">{"code":"PARAM_LIMIT","field":"storeIds","max":200}</pre></div>
              <div class="p-3 rounded-2xl bg-coral-50"><div class="flex items-center justify-between text-xs"><span class="font-medium text-slate-800">日期跨度超过 92 天</span><span class="font-mono text-coral-500">400</span></div><pre class="mt-2 text-[11px] font-mono text-slate-600 whitespace-pre-wrap break-all">{"code":"RANGE_TOO_LONG","field":"dateRange"}</pre></div>
              <div class="p-3 rounded-2xl bg-coral-50"><div class="flex items-center justify-between text-xs"><span class="font-medium text-slate-800">不支持的运算符</span><span class="font-mono text-coral-500">400</span></div><pre class="mt-2 text-[11px] font-mono text-slate-600 whitespace-pre-wrap break-all">{"code":"OP_NOT_ALLOWED","op":"LIKE"}</pre></div>
            </div>
          </section>
          <a href="#/response" class="block text-center h-11 leading-[44px] rounded-2xl bg-brand-500 text-white text-sm font-semibold shadow-sm shadow-brand-500/30">下一步：返回配置 →</a>
        </aside>
      </div>
    </main>
</template>
