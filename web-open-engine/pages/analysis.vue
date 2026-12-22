<!--
[INPUT]: UX Pilot 的即席分析设计和工作区交互。
[OUTPUT]: 即席分析页面。
[POS]: PDQ 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <section id="page-head" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] px-6 py-5 flex flex-col xl:flex-row xl:items-center gap-4 xl:justify-between">
        <div class="flex items-center gap-4 min-w-0">
          <span class="w-12 h-12 rounded-2xl bg-aqua-400 text-white flex items-center justify-center shadow-md shadow-aqua-400/30 shrink-0"><i aria-hidden="true" class="fa-solid fa-magnifying-glass-chart text-lg"></i></span>
          <div class="min-w-0">
            <div class="text-xs text-slate-400">PDQ 即席分析 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 查询方案</div>
            <div class="flex items-center gap-2 mt-0.5">
              <h1 class="text-xl font-semibold text-slate-900 truncate">门店支付金额 · 近 30 日</h1>
              <i aria-hidden="true" class="fa-regular fa-pen-to-square text-slate-400 text-sm"></i>
            </div>
            <div class="text-[11px] text-slate-500 mt-0.5 truncate">已保存 10 分钟前 · 所有者 林晓 · 共享范围：销售数据组（仅共享定义）</div>
          </div>
        </div>
        <div class="flex flex-wrap xl:flex-nowrap items-center gap-2 shrink-0">
          <div id="mode-switch" class="flex p-1 rounded-2xl bg-canvas/70 text-sm">
            <button class="mode px-3 h-9 rounded-xl text-slate-500"><i aria-hidden="true" class="fa-solid fa-terminal mr-1.5 text-xs"></i>SQL 模式</button>
            <button class="mode px-3 h-9 rounded-xl text-slate-500"><i aria-hidden="true" class="fa-solid fa-table-cells mr-1.5 text-xs"></i>模型模式</button>
            <button class="mode px-3 h-9 rounded-xl bg-white text-brand-600 font-semibold shadow-sm"><i aria-hidden="true" class="fa-solid fa-tags mr-1.5 text-xs"></i>标签模式</button>
          </div>
          <button aria-label="查看操作" class="h-10 w-10 rounded-2xl bg-canvas/70 text-sm text-slate-500" title="共享查询定义"><i aria-hidden="true" class="fa-solid fa-share-nodes"></i></button>
          <button class="h-10 px-4 rounded-2xl bg-brand-50 text-brand-600 text-sm font-medium"><i aria-hidden="true" class="fa-solid fa-recycle mr-2"></i>成果复用<i aria-hidden="true" class="fa-solid fa-chevron-down text-[10px] ml-2"></i></button>
          <button class="h-10 px-4 rounded-2xl bg-brand-500 hover:bg-brand-600 text-white text-sm font-medium shadow-sm shadow-brand-500/30"><i aria-hidden="true" class="fa-regular fa-floppy-disk mr-2"></i>保存方案</button>
        </div>
      </section>
      <div id="layout" class="grid grid-cols-1 lg:grid-cols-[260px_minmax(0,1fr)] gap-5">
        <aside id="picker" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-4 self-start">
          <div class="h-10 px-3 rounded-2xl bg-canvas/70 flex items-center gap-2"><i aria-hidden="true" class="fa-solid fa-magnifying-glass text-xs text-slate-400"></i><input class="bg-transparent outline-none text-sm w-full placeholder:text-slate-400" placeholder="搜索已发布指标"></div>
          <div class="mt-4 flex items-center justify-between px-1">
            <span class="text-xs font-semibold text-slate-700">指标（标签）</span>
            <span class="text-[11px] text-slate-400">订单数据域</span>
          </div>
          <ul class="mt-2 space-y-1 text-sm">
            <li class="flex items-center gap-2.5 px-2 py-2 rounded-xl bg-brand-50">
              <span class="w-4 h-4 rounded-md bg-brand-500 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-check text-[9px]"></i></span>
              <span class="flex-1 truncate text-slate-800 font-medium">支付金额合计</span>
              <span class="text-[10px] font-semibold px-1 rounded bg-sky-100 text-sky-700">F2</span>
            </li>
            <li class="flex items-center gap-2.5 px-2 py-2 rounded-xl bg-brand-50">
              <span class="w-4 h-4 rounded-md bg-brand-500 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-check text-[9px]"></i></span>
              <span class="flex-1 truncate text-slate-800 font-medium">支付人数</span>
              <span class="text-[10px] font-semibold px-1 rounded bg-sky-100 text-sky-700">F2</span>
            </li>
            <li class="flex items-center gap-2.5 px-2 py-2 rounded-xl bg-brand-50">
              <span class="w-4 h-4 rounded-md bg-brand-500 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-check text-[9px]"></i></span>
              <span class="flex-1 truncate text-slate-800 font-medium">客单价</span>
              <span class="text-[10px] font-semibold px-1 rounded bg-sky-100 text-sky-700">F2</span>
            </li>
            <li class="flex items-center gap-2.5 px-2 py-2 rounded-xl hover:bg-slate-50">
              <span class="w-4 h-4 rounded-md border border-slate-300"></span>
              <span class="flex-1 truncate text-slate-600">订单数</span>
              <span class="text-[10px] font-semibold px-1 rounded bg-emerald-100 text-emerald-700">F1</span>
            </li>
            <li class="flex items-center gap-2.5 px-2 py-2 rounded-xl hover:bg-slate-50">
              <span class="w-4 h-4 rounded-md border border-slate-300"></span>
              <span class="flex-1 truncate text-slate-600">大额订单数</span>
              <span class="text-[10px] font-semibold px-1 rounded bg-emerald-100 text-emerald-700">F1</span>
            </li>
            <li class="flex items-center gap-2.5 px-2 py-2 rounded-xl text-slate-400" title="与已选维度「支付日期」统计周期不兼容">
              <span class="w-4 h-4 rounded-md border border-slate-200 bg-slate-50"></span>
              <span class="flex-1 truncate">首付后 30 日复购人数</span>
              <i aria-hidden="true" class="fa-solid fa-ban text-[10px]"></i>
            </li>
          </ul>
          <div class="mt-1 px-2 text-[10px] text-slate-400">灰色指标与当前维度不兼容，悬停查看原因</div>
          <div class="mt-5 px-1 text-xs font-semibold text-slate-700">维度</div>
          <div class="mt-2 flex flex-wrap gap-1.5">
            <span class="text-xs px-2.5 py-1 rounded-full bg-brand-500 text-white">门店</span>
            <span class="text-xs px-2.5 py-1 rounded-full bg-brand-500 text-white">支付日期</span>
            <span class="text-xs px-2.5 py-1 rounded-full bg-canvas/70 text-slate-600">城市</span>
            <span class="text-xs px-2.5 py-1 rounded-full bg-canvas/70 text-slate-600">区域</span>
            <span class="text-xs px-2.5 py-1 rounded-full bg-canvas/70 text-slate-600">渠道</span>
            <span class="text-xs px-2.5 py-1 rounded-full bg-canvas/70 text-slate-600">品类</span>
            <span class="text-xs px-2.5 py-1 rounded-full bg-canvas/70 text-slate-600">店长手机号</span>
          </div>
        </aside>
        <div id="content" class="min-w-0 space-y-5">
          <section id="builder" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5 space-y-4">
            <div class="grid grid-cols-1 md:grid-cols-[88px_minmax(0,1fr)] gap-2 md:gap-4 items-start">
              <div class="text-xs font-medium text-slate-500 pt-2">输出指标</div>
              <div class="flex flex-wrap gap-2">
                <span class="inline-flex items-center gap-2 h-9 pl-3 pr-2 rounded-xl bg-amber-50 border border-amber-200 text-sm text-slate-800"><i aria-hidden="true" class="fa-solid fa-lock text-[10px] text-amber-600"></i>支付金额合计 <span class="font-mono text-[10px] text-slate-400">v3</span><span class="text-[10px] font-semibold px-1 rounded bg-sky-100 text-sky-700">F2</span><i aria-hidden="true" class="fa-solid fa-xmark text-[10px] text-slate-400"></i></span>
                <span class="inline-flex items-center gap-2 h-9 pl-3 pr-2 rounded-xl bg-brand-50 text-sm text-slate-800">支付人数 <span class="font-mono text-[10px] text-slate-400">v2</span><i aria-hidden="true" class="fa-solid fa-xmark text-[10px] text-slate-400"></i></span>
                <span class="inline-flex items-center gap-2 h-9 pl-3 pr-2 rounded-xl bg-amber-50 border border-amber-200 text-sm text-slate-800"><i aria-hidden="true" class="fa-solid fa-lock text-[10px] text-amber-600"></i>客单价 <span class="font-mono text-[10px] text-slate-400">v1</span><i aria-hidden="true" class="fa-solid fa-xmark text-[10px] text-slate-400"></i></span>
                <button class="h-9 px-3 rounded-xl border border-dashed border-slate-300 text-xs text-slate-500"><i aria-hidden="true" class="fa-solid fa-plus mr-1"></i>添加指标</button>
              </div>
              <div class="text-xs font-medium text-slate-500 pt-2">分组维度</div>
              <div class="flex flex-wrap gap-2">
                <span class="inline-flex items-center gap-2 h-9 px-3 rounded-xl bg-aqua-50 text-sm text-slate-800"><i aria-hidden="true" class="fa-solid fa-store text-[11px] text-aqua-500"></i>门店</span>
                <span class="inline-flex items-center gap-2 h-9 px-3 rounded-xl bg-aqua-50 text-sm text-slate-800"><i aria-hidden="true" class="fa-regular fa-calendar text-[11px] text-aqua-500"></i>支付日期 · 按日</span>
              </div>
              <div class="text-xs font-medium text-slate-500 pt-2">时间范围</div>
              <div class="flex flex-wrap items-center gap-2">
                <span class="inline-flex items-center gap-2 h-9 px-3 rounded-xl bg-canvas/70 text-sm text-slate-700 font-mono"><i aria-hidden="true" class="fa-regular fa-calendar text-slate-400"></i>2025-05-19 ~ 2025-06-17</span>
                <span class="text-xs px-2.5 py-1 rounded-full bg-brand-500 text-white">近 30 日</span>
                <span class="text-xs px-2.5 py-1 rounded-full bg-canvas/70 text-slate-600">本月</span>
                <span class="text-xs px-2.5 py-1 rounded-full bg-canvas/70 text-slate-600">上季度</span>
              </div>
              <div class="text-xs font-medium text-slate-500 pt-2">筛选条件</div>
              <div id="conditions" class="rounded-2xl border border-slate-200 p-3 space-y-2">
                <div class="flex items-center gap-2">
                  <span class="text-[11px] font-semibold px-2 py-0.5 rounded-full bg-brand-500 text-white">且 AND</span>
                  <span class="text-[11px] text-slate-400">以下条件全部满足</span>
                </div>
                <div class="flex flex-wrap items-center gap-2 pl-3 border-l-2 border-brand-200">
                  <span class="h-8 px-3 rounded-lg bg-canvas/70 text-xs flex items-center">区域</span>
                  <span class="h-8 px-3 rounded-lg bg-canvas/70 text-xs flex items-center font-mono">=</span>
                  <span class="h-8 px-3 rounded-lg bg-canvas/70 text-xs flex items-center">华东区</span>
                  <i aria-hidden="true" class="fa-regular fa-trash-can text-xs text-slate-300 ml-1"></i>
                </div>
                <div class="pl-3 border-l-2 border-brand-200">
                  <div class="rounded-xl bg-aqua-50/60 border border-aqua-400/30 p-2.5 space-y-2">
                    <span class="text-[11px] font-semibold px-2 py-0.5 rounded-full bg-aqua-500 text-white">或 OR</span>
                    <div class="flex flex-wrap items-center gap-2">
                      <span class="h-8 px-3 rounded-lg bg-white text-xs flex items-center">渠道</span>
                      <span class="h-8 px-3 rounded-lg bg-white text-xs flex items-center font-mono">=</span>
                      <span class="h-8 px-3 rounded-lg bg-white text-xs flex items-center">小程序</span>
                    </div>
                    <div class="flex flex-wrap items-center gap-2">
                      <span class="h-8 px-3 rounded-lg bg-white text-xs flex items-center">门店类型</span>
                      <span class="h-8 px-3 rounded-lg bg-white text-xs flex items-center font-mono">IN</span>
                      <span class="h-8 px-3 rounded-lg bg-white text-xs flex items-center">旗舰店、社区店</span>
                    </div>
                  </div>
                </div>
                <div class="flex gap-3 pl-3 text-xs">
                  <button class="text-brand-600 hover:underline"><i aria-hidden="true" class="fa-solid fa-plus mr-1"></i>添加条件</button>
                  <button class="text-aqua-500 hover:underline"><i aria-hidden="true" class="fa-solid fa-layer-group mr-1"></i>添加条件组</button>
                </div>
              </div>
            </div>
            <div class="flex flex-col md:flex-row md:items-center gap-3 md:justify-between pt-1">
              <div class="text-xs text-slate-500"><i aria-hidden="true" class="fa-solid fa-circle-info text-slate-400 mr-1"></i>已发布指标沿用原口径，按门店 × 支付日期聚合，避免重复聚合</div>
              <div class="flex gap-2">
                <button class="h-10 px-4 rounded-2xl bg-canvas/70 text-sm text-slate-600">查看生成 SQL</button>
                <button class="h-10 px-5 rounded-2xl bg-brand-500 hover:bg-brand-600 text-white text-sm font-semibold shadow-sm shadow-brand-500/30"><i aria-hidden="true" class="fa-solid fa-play mr-2"></i>运行查询</button>
              </div>
            </div>
          </section>
          <section id="permission-banner" class="rounded-[24px] bg-amber-50 border border-amber-200 px-5 py-4 flex flex-col md:flex-row md:items-center gap-3">
            <span class="w-10 h-10 rounded-2xl bg-amber-400 text-white flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-hourglass-half"></i></span>
            <div class="flex-1 text-sm">
              <div class="font-semibold text-amber-900">「支付金额合计」F2 查询权限审批中 · 当前节点：数据负责人 王振宇</div>
              <div class="text-xs text-amber-800/80 mt-0.5">该列及依赖它的「客单价」暂不返回结果。门店与日期条件已保留，获批后从通知返回即可重跑；已获权的「支付人数」可继续使用。</div>
            </div>
            <div class="flex gap-2 shrink-0">
              <button class="h-9 px-3 rounded-xl bg-white text-xs text-amber-800 font-medium">查看申请</button>
              <button class="h-9 px-3 rounded-xl text-xs text-amber-800/70 hover:bg-white/60">撤回</button>
            </div>
          </section>
          <section id="result" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04]">
            <div class="flex flex-wrap items-center gap-3 px-5 pt-5 pb-4">
              <h2 class="font-semibold text-slate-900">查询结果</h2>
              <span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700"><i aria-hidden="true" class="fa-solid fa-circle-check mr-1"></i>成功</span>
              <div class="flex flex-wrap gap-x-4 gap-y-1 text-xs text-slate-500">
                <span>1,284 行</span><span>数据截至 06-17</span><span>耗时 1.6s</span><span class="text-violet-600"><i aria-hidden="true" class="fa-solid fa-eye-slash mr-1"></i>1 列按策略脱敏</span>
              </div>
              <div class="ml-auto flex p-1 rounded-xl bg-canvas/70 text-xs">
                <button class="px-3 h-7 rounded-lg bg-white shadow-sm font-medium text-slate-800"><i aria-hidden="true" class="fa-solid fa-table mr-1"></i>表格</button>
                <button class="px-3 h-7 rounded-lg text-slate-500"><i aria-hidden="true" class="fa-solid fa-chart-column mr-1"></i>图表</button>
              </div>
            </div>
            <div class="overflow-x-auto">
              <table class="w-full text-sm min-w-[760px]">
                <thead>
                  <tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100">
                    <th class="font-medium px-5 py-2.5">门店</th>
                    <th class="font-medium px-3 py-2.5">支付日期 <i aria-hidden="true" class="fa-solid fa-arrow-down-short-wide text-[10px] ml-1 text-brand-500"></i></th>
                    <th class="font-medium px-3 py-2.5">店长手机号</th>
                    <th class="font-medium px-3 py-2.5 text-right">支付人数</th>
                    <th class="font-medium px-3 py-2.5 text-right bg-amber-50/70"><i aria-hidden="true" class="fa-solid fa-lock text-[10px] text-amber-600 mr-1"></i>支付金额合计</th>
                    <th class="font-medium px-5 py-2.5 text-right bg-amber-50/70"><i aria-hidden="true" class="fa-solid fa-lock text-[10px] text-amber-600 mr-1"></i>客单价</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-slate-100 font-mono text-[13px]">
                  <tr><td class="px-5 py-3 font-sans text-slate-800">上海 · 南京西路旗舰店</td><td class="px-3 py-3 text-slate-600">2025-06-17</td><td class="px-3 py-3 text-violet-600">139****2218</td><td class="px-3 py-3 text-right text-slate-800">2,416</td><td class="px-3 py-3 text-right bg-amber-50/40 text-amber-700/70 font-sans text-xs"><i aria-hidden="true" class="fa-solid fa-lock text-[9px] mr-1"></i>待授权</td><td class="px-5 py-3 text-right bg-amber-50/40 text-amber-700/70 font-sans text-xs"><i aria-hidden="true" class="fa-solid fa-lock text-[9px] mr-1"></i>待授权</td></tr>
                  <tr><td class="px-5 py-3 font-sans text-slate-800">杭州 · 湖滨银泰店</td><td class="px-3 py-3 text-slate-600">2025-06-17</td><td class="px-3 py-3 text-violet-600">136****0571</td><td class="px-3 py-3 text-right text-slate-800">1,982</td><td class="px-3 py-3 text-right bg-amber-50/40 text-amber-700/70 font-sans text-xs"><i aria-hidden="true" class="fa-solid fa-lock text-[9px] mr-1"></i>待授权</td><td class="px-5 py-3 text-right bg-amber-50/40 text-amber-700/70 font-sans text-xs"><i aria-hidden="true" class="fa-solid fa-lock text-[9px] mr-1"></i>待授权</td></tr>
                  <tr><td class="px-5 py-3 font-sans text-slate-800">苏州 · 观前街店</td><td class="px-3 py-3 text-slate-600">2025-06-17</td><td class="px-3 py-3 text-violet-600">158****3306</td><td class="px-3 py-3 text-right text-slate-800">1,307</td><td class="px-3 py-3 text-right bg-amber-50/40 text-amber-700/70 font-sans text-xs"><i aria-hidden="true" class="fa-solid fa-lock text-[9px] mr-1"></i>待授权</td><td class="px-5 py-3 text-right bg-amber-50/40 text-amber-700/70 font-sans text-xs"><i aria-hidden="true" class="fa-solid fa-lock text-[9px] mr-1"></i>待授权</td></tr>
                  <tr><td class="px-5 py-3 font-sans text-slate-800">上海 · 徐家汇社区店</td><td class="px-3 py-3 text-slate-600">2025-06-17</td><td class="px-3 py-3 text-violet-600">137****9024</td><td class="px-3 py-3 text-right text-slate-800">864</td><td class="px-3 py-3 text-right bg-amber-50/40 text-amber-700/70 font-sans text-xs"><i aria-hidden="true" class="fa-solid fa-lock text-[9px] mr-1"></i>待授权</td><td class="px-5 py-3 text-right bg-amber-50/40 text-amber-700/70 font-sans text-xs"><i aria-hidden="true" class="fa-solid fa-lock text-[9px] mr-1"></i>待授权</td></tr>
                  <tr><td class="px-5 py-3 font-sans text-slate-800">南京 · 新街口店</td><td class="px-3 py-3 text-slate-600">2025-06-16</td><td class="px-3 py-3 text-violet-600">135****7781</td><td class="px-3 py-3 text-right text-slate-800">1,745</td><td class="px-3 py-3 text-right bg-amber-50/40 text-amber-700/70 font-sans text-xs"><i aria-hidden="true" class="fa-solid fa-lock text-[9px] mr-1"></i>待授权</td><td class="px-5 py-3 text-right bg-amber-50/40 text-amber-700/70 font-sans text-xs"><i aria-hidden="true" class="fa-solid fa-lock text-[9px] mr-1"></i>待授权</td></tr>
                </tbody>
              </table>
            </div>
            <div class="flex flex-col md:flex-row md:items-center gap-3 md:justify-between px-5 py-4 border-t border-slate-100">
              <div class="text-xs text-slate-500 leading-relaxed">
                <i aria-hidden="true" class="fa-solid fa-shield-halved text-rose-400 mr-1"></i>所有等级的数据导出均须审批（含 F1）；批准导出不自动解除字段脱敏。
              </div>
              <div class="flex gap-2 shrink-0">
                <button class="h-10 px-4 rounded-2xl bg-brand-50 text-brand-600 text-sm font-medium"><i aria-hidden="true" class="fa-solid fa-plug mr-2"></i>转为 API 草稿</button>
                <button class="h-10 px-4 rounded-2xl bg-coral-500 hover:bg-coral-400 text-white text-sm font-medium shadow-sm shadow-coral-500/30"><i aria-hidden="true" class="fa-solid fa-file-export mr-2"></i>申请导出 Excel / CSV</button>
              </div>
            </div>
          </section>
        </div>
      </div>
    </main>
</template>
