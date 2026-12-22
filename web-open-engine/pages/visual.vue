<!--
[INPUT]: UX Pilot 的可视化查询设计和工作区交互。
[OUTPUT]: 可视化查询页面。
[POS]: PDQ 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="flex flex-wrap items-end justify-between gap-3 px-1">
        <div>
          <div class="text-xs text-slate-400">PDQ 即席分析 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 查询</div>
          <h1 class="text-2xl font-semibold text-slate-900 mt-1">可视化查询</h1>
          <p class="text-sm text-slate-500 mt-1">拖拽字段组合查询，嵌套「且 / 或」条件组。</p>
        </div>
        <div class="flex gap-2"><button class="h-10 px-4 rounded-2xl bg-white text-sm text-slate-700"><i aria-hidden="true" class="fa-solid fa-code mr-2 text-brand-500"></i>查看 SQL</button><a href="#/results" class="h-10 px-5 rounded-2xl bg-brand-500 text-white text-sm font-semibold shadow-sm shadow-brand-500/30 flex items-center"><i aria-hidden="true" class="fa-solid fa-play mr-2"></i>运行</a></div>
      </div>
      <div class="grid grid-cols-1 xl:grid-cols-[230px_minmax(0,1fr)] gap-5">
        <aside id="palette" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-4 self-start text-sm">
          <div class="text-xs font-semibold text-slate-700 px-1">维度</div>
          <div class="mt-2 space-y-1.5">
            <div class="flex items-center gap-2 px-3 py-2 rounded-xl bg-aqua-50 cursor-grab"><i aria-hidden="true" class="fa-solid fa-grip-vertical text-[10px] text-slate-300"></i><i aria-hidden="true" class="fa-solid fa-store text-[11px] text-aqua-500"></i>门店</div>
            <div class="flex items-center gap-2 px-3 py-2 rounded-xl bg-aqua-50 cursor-grab"><i aria-hidden="true" class="fa-solid fa-grip-vertical text-[10px] text-slate-300"></i><i aria-hidden="true" class="fa-solid fa-city text-[11px] text-aqua-500"></i>城市</div>
            <div class="flex items-center gap-2 px-3 py-2 rounded-xl bg-aqua-50 cursor-grab"><i aria-hidden="true" class="fa-solid fa-grip-vertical text-[10px] text-slate-300"></i><i aria-hidden="true" class="fa-solid fa-mobile-screen text-[11px] text-aqua-500"></i>渠道</div>
            <div class="flex items-center gap-2 px-3 py-2 rounded-xl bg-aqua-50 cursor-grab"><i aria-hidden="true" class="fa-solid fa-grip-vertical text-[10px] text-slate-300"></i><i aria-hidden="true" class="fa-regular fa-calendar text-[11px] text-aqua-500"></i>支付日期</div>
            <div class="flex items-center gap-2 px-3 py-2 rounded-xl bg-aqua-50 cursor-grab"><i aria-hidden="true" class="fa-solid fa-grip-vertical text-[10px] text-slate-300"></i><i aria-hidden="true" class="fa-solid fa-crown text-[11px] text-aqua-500"></i>会员等级</div>
          </div>
          <div class="text-xs font-semibold text-slate-700 px-1 mt-5">指标</div>
          <div class="mt-2 space-y-1.5">
            <div class="flex items-center gap-2 px-3 py-2 rounded-xl bg-brand-50 cursor-grab"><i aria-hidden="true" class="fa-solid fa-grip-vertical text-[10px] text-slate-300"></i><i aria-hidden="true" class="fa-solid fa-tag text-[11px] text-brand-500"></i>支付人数</div>
            <div class="flex items-center gap-2 px-3 py-2 rounded-xl bg-brand-50 cursor-grab"><i aria-hidden="true" class="fa-solid fa-grip-vertical text-[10px] text-slate-300"></i><i aria-hidden="true" class="fa-solid fa-tag text-[11px] text-brand-500"></i>订单数</div>
            <div class="flex items-center gap-2 px-3 py-2 rounded-xl bg-amber-50 text-slate-500 cursor-not-allowed"><i aria-hidden="true" class="fa-solid fa-lock text-[10px] text-amber-600"></i>支付金额合计</div>
          </div>
        </aside>
        <div class="min-w-0 space-y-5">
          <section id="drop-zones" class="grid grid-cols-1 md:grid-cols-2 gap-5">
            <div class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
              <div class="text-xs font-semibold text-slate-500 mb-3"><i aria-hidden="true" class="fa-solid fa-table-columns mr-1 text-aqua-500"></i>分组维度</div>
              <div class="min-h-[92px] rounded-2xl border-2 border-dashed border-aqua-400/40 bg-aqua-50/40 p-3 flex flex-wrap gap-2 content-start">
                <span class="h-9 px-3 rounded-xl bg-white shadow-sm text-sm flex items-center gap-2"><i aria-hidden="true" class="fa-solid fa-city text-[11px] text-aqua-500"></i>城市<i aria-hidden="true" class="fa-solid fa-xmark text-[10px] text-slate-400"></i></span>
                <span class="h-9 px-3 rounded-xl bg-white shadow-sm text-sm flex items-center gap-2"><i aria-hidden="true" class="fa-solid fa-mobile-screen text-[11px] text-aqua-500"></i>渠道<i aria-hidden="true" class="fa-solid fa-xmark text-[10px] text-slate-400"></i></span>
                <span class="h-9 px-3 rounded-xl border border-dashed border-slate-300 text-xs text-slate-400 flex items-center">拖入维度</span>
              </div>
            </div>
            <div class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
              <div class="text-xs font-semibold text-slate-500 mb-3"><i aria-hidden="true" class="fa-solid fa-hashtag mr-1 text-brand-500"></i>输出指标</div>
              <div class="min-h-[92px] rounded-2xl border-2 border-dashed border-brand-200 bg-brand-50/40 p-3 flex flex-wrap gap-2 content-start">
                <span class="h-9 px-3 rounded-xl bg-white shadow-sm text-sm flex items-center gap-2"><i aria-hidden="true" class="fa-solid fa-tag text-[11px] text-brand-500"></i>支付人数<i aria-hidden="true" class="fa-solid fa-xmark text-[10px] text-slate-400"></i></span>
                <span class="h-9 px-3 rounded-xl bg-white shadow-sm text-sm flex items-center gap-2"><i aria-hidden="true" class="fa-solid fa-tag text-[11px] text-brand-500"></i>订单数<i aria-hidden="true" class="fa-solid fa-xmark text-[10px] text-slate-400"></i></span>
              </div>
            </div>
          </section>
          <section id="condition-builder" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-6">
            <div class="flex items-center justify-between"><h2 class="font-semibold text-slate-900">条件编排</h2><div class="flex gap-2 text-xs"><button class="h-8 px-3 rounded-xl bg-brand-50 text-brand-600">+ 条件</button><button class="h-8 px-3 rounded-xl bg-aqua-50 text-aqua-500">+ 条件组</button></div></div>
            <div class="mt-5 relative pl-6">
              <div class="absolute left-2 top-4 bottom-4 w-0.5 bg-brand-200 rounded"></div>
              <span class="absolute -left-1 top-0 text-[11px] font-semibold px-2 py-0.5 rounded-full bg-brand-500 text-white">且</span>
              <div class="space-y-3 pt-7">
                <div class="flex flex-wrap items-center gap-2"><span class="w-4 h-0.5 bg-brand-200 -ml-4"></span><span class="h-10 px-3 rounded-xl bg-canvas/70 text-sm flex items-center">支付日期</span><span class="h-10 px-3 rounded-xl bg-canvas/70 text-sm font-mono flex items-center">介于</span><span class="h-10 px-3 rounded-xl bg-canvas/70 text-sm font-mono flex items-center">06-01 ~ 06-17</span></div>
                <div class="flex flex-wrap items-center gap-2"><span class="w-4 h-0.5 bg-brand-200 -ml-4"></span><span class="h-10 px-3 rounded-xl bg-canvas/70 text-sm flex items-center">城市</span><span class="h-10 px-3 rounded-xl bg-canvas/70 text-sm font-mono flex items-center">属于</span><span class="h-10 px-3 rounded-xl bg-canvas/70 text-sm flex items-center">上海、杭州、南京</span></div>
                <div class="relative ml-0 pl-6 py-3 pr-3 rounded-2xl bg-aqua-50/60 border border-aqua-400/30">
                  <span class="absolute -left-4 top-1/2 w-4 h-0.5 bg-brand-200"></span>
                  <div class="absolute left-2 top-10 bottom-5 w-0.5 bg-aqua-400/50 rounded"></div>
                  <span class="text-[11px] font-semibold px-2 py-0.5 rounded-full bg-aqua-500 text-white">或</span>
                  <div class="space-y-2 mt-3">
                    <div class="flex flex-wrap items-center gap-2"><span class="w-4 h-0.5 bg-aqua-400/50 -ml-4"></span><span class="h-9 px-3 rounded-xl bg-white text-sm flex items-center">渠道</span><span class="h-9 px-3 rounded-xl bg-white text-sm font-mono flex items-center">=</span><span class="h-9 px-3 rounded-xl bg-white text-sm flex items-center">小程序</span></div>
                    <div class="flex flex-wrap items-center gap-2"><span class="w-4 h-0.5 bg-aqua-400/50 -ml-4"></span><span class="h-9 px-3 rounded-xl bg-white text-sm flex items-center">会员等级</span><span class="h-9 px-3 rounded-xl bg-white text-sm font-mono flex items-center">≥</span><span class="h-9 px-3 rounded-xl bg-white text-sm flex items-center">GOLD</span></div>
                  </div>
                </div>
              </div>
            </div>
          </section>
          <section id="summary" class="rounded-[28px] bg-brand-500 text-white p-6 shadow-lg shadow-brand-500/25 relative overflow-hidden">
            <div class="pointer-events-none absolute -right-10 -bottom-16 w-48 h-48 rounded-full border-[22px] border-white/10"></div>
            <div class="text-xs text-white/70">条件摘要</div>
            <p class="mt-2 text-base leading-relaxed relative">统计 <b>6 月 1 日—17 日</b>，<b>上海、杭州、南京</b> 的订单中，<b>渠道为小程序</b> 或 <b>会员等级不低于 GOLD</b> 的数据，按 <b>城市 × 渠道</b> 输出 <b>支付人数、订单数</b>。</p>
          </section>
        </div>
      </div>
    </main>
</template>
