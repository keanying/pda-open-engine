<!--
[INPUT]: UX Pilot 的成果复用设计和工作区交互。
[OUTPUT]: 成果复用页面。
[POS]: PDQ 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="px-1">
        <div class="text-xs text-slate-400">PDQ 即席分析 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 管理</div>
        <h1 class="text-2xl font-semibold text-slate-900 mt-1">成果复用</h1>
        <p class="text-sm text-slate-500 mt-1">把查询方案转为 API 草稿，或提交为模型、标签草稿，交由目标模块审核发布。</p>
      </div>
      <section id="source" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5 flex flex-wrap items-center gap-4">
        <span class="w-12 h-12 rounded-2xl bg-aqua-400 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-regular fa-bookmark"></i></span>
        <div class="min-w-0"><div class="text-xs text-slate-500">来源查询方案</div><div class="font-semibold text-slate-900">门店支付金额 · 近 30 日</div><div class="text-[11px] text-slate-500">标签模式 · 支付金额合计 v3、支付人数 v2 · 维度 门店 × 支付日期</div></div>
        <button class="ml-auto h-10 px-4 rounded-2xl bg-canvas/70 text-sm text-slate-700">更换方案 <i aria-hidden="true" class="fa-solid fa-chevron-down text-[10px] ml-1"></i></button>
      </section>
      <section id="paths" class="grid grid-cols-1 lg:grid-cols-3 gap-5">
        <article class="relative overflow-hidden rounded-[28px] bg-brand-500 text-white p-6 shadow-lg shadow-brand-500/25">
          <div class="pointer-events-none absolute -right-10 -bottom-14 w-40 h-40 rounded-full border-[20px] border-white/10"></div>
          <span class="text-[10px] font-mono font-bold px-2 py-1 rounded-lg bg-white text-brand-600">→ PDD</span>
          <h2 class="mt-4 text-lg font-semibold">转为 API 草稿</h2>
          <ul class="mt-3 space-y-1.5 text-xs text-white/85">
            <li><i aria-hidden="true" class="fa-solid fa-check mr-1.5"></i>复制查询定义，保留来源引用</li>
            <li><i aria-hidden="true" class="fa-solid fa-check mr-1.5"></i>门店、日期可设为可变参数</li>
            <li><i aria-hidden="true" class="fa-solid fa-xmark mr-1.5"></i>不复制结果与个人权限</li>
          </ul>
          <a href="#/api" class="relative mt-5 inline-flex h-10 px-4 rounded-2xl bg-white text-brand-600 text-sm font-semibold items-center">生成 API 草稿 <i aria-hidden="true" class="fa-solid fa-arrow-right ml-2 text-xs"></i></a>
        </article>
        <article class="rounded-[28px] bg-white p-6 shadow-sm">
          <span class="text-[10px] font-mono font-bold px-2 py-1 rounded-lg bg-brand-50 text-brand-600">→ PDT</span>
          <h2 class="mt-4 text-lg font-semibold text-slate-900">提交为模型草稿</h2>
          <ul class="mt-3 space-y-1.5 text-xs text-slate-600">
            <li><i aria-hidden="true" class="fa-solid fa-check text-emerald-500 mr-1.5"></i>以查询结果定义 SQL 模型</li>
            <li><i aria-hidden="true" class="fa-solid fa-check text-emerald-500 mr-1.5"></i>需声明数据粒度：门店 × 日</li>
            <li><i aria-hidden="true" class="fa-solid fa-circle-info text-slate-400 mr-1.5"></i>PDT 审核通过后才可复用</li>
          </ul>
          <a href="#/models" class="mt-5 inline-flex h-10 px-4 rounded-2xl bg-brand-50 text-brand-600 text-sm font-semibold items-center">提交模型草稿</a>
        </article>
        <article class="rounded-[28px] bg-white p-6 shadow-sm">
          <span class="text-[10px] font-mono font-bold px-2 py-1 rounded-lg bg-brand-50 text-brand-600">→ PDT</span>
          <h2 class="mt-4 text-lg font-semibold text-slate-900">申请沉淀为标签</h2>
          <ul class="mt-3 space-y-1.5 text-xs text-slate-600">
            <li><i aria-hidden="true" class="fa-solid fa-check text-emerald-500 mr-1.5"></i>临时计算口径转为标签草稿</li>
            <li><i aria-hidden="true" class="fa-solid fa-check text-emerald-500 mr-1.5"></i>从五类标签中选择定义方式</li>
            <li><i aria-hidden="true" class="fa-solid fa-circle-info text-slate-400 mr-1.5"></i>经 PDT 审核发布后成为正式指标</li>
          </ul>
          <a href="#/definition" class="mt-5 inline-flex h-10 px-4 rounded-2xl bg-brand-50 text-brand-600 text-sm font-semibold items-center">提交标签草稿</a>
        </article>
      </section>
      <section id="records" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden">
        <div class="px-5 pt-5 pb-4"><h2 class="font-semibold text-slate-900">复用记录</h2></div>
        <div class="overflow-x-auto">
          <table class="w-full text-sm min-w-[720px]">
            <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100 whitespace-nowrap"><th class="font-medium px-5 py-2.5">成果</th><th class="font-medium px-3 py-2.5">目标模块</th><th class="font-medium px-3 py-2.5">草稿</th><th class="font-medium px-3 py-2.5">审核状态</th><th class="font-medium px-5 py-2.5 text-right">提交时间</th></tr></thead>
            <tbody class="divide-y divide-slate-100 whitespace-nowrap">
              <tr><td class="px-5 py-3">门店支付金额 · 近 30 日</td><td class="px-3 py-3"><span class="text-[11px] font-mono px-1.5 py-0.5 rounded bg-blue-50 text-blue-600">PDD</span></td><td class="px-3 py-3"><a href="#/api" class="text-xs text-brand-600">门店销售汇总接口 v0.3</a></td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100 text-slate-600">草稿编辑中</span></td><td class="px-5 py-3 text-right text-xs text-slate-500">今天 08:40</td></tr>
              <tr><td class="px-5 py-3">客单价临时计算</td><td class="px-3 py-3"><span class="text-[11px] font-mono px-1.5 py-0.5 rounded bg-brand-50 text-brand-600">PDT</span></td><td class="px-3 py-3"><a href="#/lifecycle" class="text-xs text-brand-600">客单价 v1</a></td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-amber-50 text-amber-700">审核中</span></td><td class="px-5 py-3 text-right text-xs text-slate-500">06-17</td></tr>
              <tr><td class="px-5 py-3">日门店订单汇总</td><td class="px-3 py-3"><span class="text-[11px] font-mono px-1.5 py-0.5 rounded bg-brand-50 text-brand-600">PDT</span></td><td class="px-3 py-3"><a href="#/models" class="text-xs text-brand-600">SQL 模型 v3</a></td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">已发布</span></td><td class="px-5 py-3 text-right text-xs text-slate-500">05-28</td></tr>
            </tbody>
          </table>
        </div>
      </section>
    </main>
</template>
