<!--
[INPUT]: UX Pilot 的任务中心设计和工作区交互。
[OUTPUT]: 任务中心页面。
[POS]: PDA 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="px-1">
        <h1 class="text-2xl font-semibold text-slate-900">任务中心</h1>
        <p class="text-sm text-slate-500 mt-1">汇总查询、计算与导出任务的进度和失败原因。任务由来源模块执行，处理请前往对应模块。</p>
      </div>
      <section id="status-cards" class="grid grid-cols-2 md:grid-cols-5 gap-4">
        <div class="rounded-[24px] bg-white p-4 shadow-sm shadow-slate-900/[0.04]"><div class="flex items-center gap-2 text-sm text-slate-500"><span class="w-2.5 h-2.5 rounded-full bg-slate-400"></span>排队中</div><div class="mt-2 text-2xl font-semibold text-slate-900">1</div></div>
        <div class="rounded-[24px] bg-brand-500 text-white p-4 shadow-lg shadow-brand-500/25"><div class="flex items-center gap-2 text-sm text-white/80"><span class="w-2.5 h-2.5 rounded-full bg-white animate-pulse"></span>运行中</div><div class="mt-2 text-2xl font-semibold">2</div></div>
        <div class="rounded-[24px] bg-white p-4 shadow-sm shadow-slate-900/[0.04]"><div class="flex items-center gap-2 text-sm text-slate-500"><span class="w-2.5 h-2.5 rounded-full bg-emerald-500"></span>成功</div><div class="mt-2 text-2xl font-semibold text-slate-900">14</div></div>
        <div class="rounded-[24px] bg-white p-4 shadow-sm shadow-slate-900/[0.04] ring-2 ring-coral-400/40"><div class="flex items-center gap-2 text-sm text-slate-500"><span class="w-2.5 h-2.5 rounded-full bg-coral-500"></span>失败</div><div class="mt-2 text-2xl font-semibold text-coral-500">1</div></div>
        <div class="rounded-[24px] bg-white p-4 shadow-sm shadow-slate-900/[0.04]"><div class="flex items-center gap-2 text-sm text-slate-500"><span class="w-2.5 h-2.5 rounded-full bg-slate-300"></span>已取消</div><div class="mt-2 text-2xl font-semibold text-slate-400">2</div></div>
      </section>
      <section id="task-table" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden">
        <div class="flex flex-wrap items-center gap-3 px-5 pt-5 pb-4">
          <div id="type-seg" class="flex p-1 rounded-2xl bg-canvas/70 text-sm">
            <button class="seg px-4 h-9 rounded-xl bg-white shadow-sm font-semibold text-slate-800">全部</button>
            <button class="seg px-4 h-9 rounded-xl text-slate-500">查询</button>
            <button class="seg px-4 h-9 rounded-xl text-slate-500">计算</button>
            <button class="seg px-4 h-9 rounded-xl text-slate-500">导出</button>
          </div>
          <button class="h-9 px-3 rounded-xl bg-canvas/70 text-xs text-slate-600">来源：全部模块 <i aria-hidden="true" class="fa-solid fa-chevron-down text-[9px] ml-1"></i></button>
          <button class="h-9 px-3 rounded-xl bg-canvas/70 text-xs text-slate-600"><i aria-hidden="true" class="fa-regular fa-calendar mr-1"></i>近 7 日</button>
          <div class="ml-auto h-9 px-3 rounded-xl bg-canvas/70 flex items-center gap-2 w-52"><i aria-hidden="true" class="fa-solid fa-magnifying-glass text-[11px] text-slate-400"></i><input class="bg-transparent outline-none text-xs w-full placeholder:text-slate-400" placeholder="任务名称或编号"></div>
        </div>
        <div class="overflow-x-auto">
          <table class="w-full text-sm min-w-[860px]">
            <thead>
              <tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100 whitespace-nowrap">
                <th class="font-medium px-5 py-2.5">任务</th>
                <th class="font-medium px-3 py-2.5">来源</th>
                <th class="font-medium px-3 py-2.5">状态</th>
                <th class="font-medium px-3 py-2.5 w-52">进度</th>
                <th class="font-medium px-3 py-2.5">提交 / 耗时</th>
                <th class="font-medium px-5 py-2.5 text-right">操作</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-100">
              <tr>
                <td class="px-5 py-3.5"><div class="font-medium text-slate-800">支付金额合计 · 增量计算</div><div class="text-[11px] font-mono text-slate-400">T-20250618-0412</div></td>
                <td class="px-3 py-3.5"><span class="text-[11px] font-mono px-1.5 py-0.5 rounded bg-violet-50 text-violet-700">PDT 计算</span></td>
                <td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-sky-50 text-sky-700">运行中</span></td>
                <td class="px-3 py-3.5"><div class="flex items-center gap-2"><div class="flex-1 h-2 rounded-full bg-slate-100"><div class="h-2 rounded-full bg-brand-500 w-[68%]"></div></div><span class="text-xs text-brand-600 w-9 text-right">68%</span></div><div class="text-[11px] text-slate-400 mt-1">预计 4 分钟</div></td>
                <td class="px-3 py-3.5 text-xs text-slate-500">09:12 · 6m</td>
                <td class="px-5 py-3.5 text-right whitespace-nowrap"><button class="text-xs text-slate-500 hover:text-coral-500">取消</button></td>
              </tr>
              <tr class="bg-coral-50/40">
                <td class="px-5 py-3.5"><div class="font-medium text-slate-800"><i aria-hidden="true" class="fa-solid fa-chevron-down text-[10px] text-coral-500 mr-1.5"></i>门店 × 品类 支付人数</div><div class="text-[11px] font-mono text-slate-400 pl-4">Q-20250618-1187</div></td>
                <td class="px-3 py-3.5"><span class="text-[11px] font-mono px-1.5 py-0.5 rounded bg-sky-50 text-sky-700">PDQ 查询</span></td>
                <td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-coral-50 text-coral-500 font-medium">失败</span></td>
                <td class="px-3 py-3.5"><div class="flex items-center gap-2"><div class="flex-1 h-2 rounded-full bg-slate-100"><div class="h-2 rounded-full bg-coral-500 w-[42%]"></div></div><span class="text-xs text-coral-500 w-9 text-right">42%</span></div></td>
                <td class="px-3 py-3.5 text-xs text-slate-500">08:47 · 38s</td>
                <td class="px-5 py-3.5 text-right whitespace-nowrap"><button class="text-xs text-slate-600 hover:text-brand-600">重试</button></td>
              </tr>
              <tr class="bg-coral-50/40">
                <td colspan="6" class="px-5 pb-5 pt-0">
                  <div class="rounded-2xl bg-white border border-coral-400/30 p-4 grid grid-cols-1 lg:grid-cols-[minmax(0,1fr)_auto] gap-4">
                    <div class="min-w-0">
                      <div class="text-sm font-semibold text-slate-900"><i aria-hidden="true" class="fa-solid fa-circle-exclamation text-coral-500 mr-1.5"></i>失败原因：关联模型一对多，可能重复统计</div>
                      <p class="text-xs text-slate-600 mt-1.5">「订单 × 门店」关联中 store_id 对应多条门店品类记录，支付人数在品类维度会被重复计数。建议改用已发布标签「支付人数」，或在模型模式中先按订单去重。</p>
                      <pre class="mt-3 text-[11px] font-mono bg-slate-900 text-slate-300 rounded-xl p-3 overflow-x-auto">[08:47:21] planner  join rel_order_store (1:N) detected
[08:47:52] guard    duplicate-count risk on COUNT(DISTINCT user_id) × category
[08:47:59] aborted  rows_scanned=12,804,113</pre>
                    </div>
                    <div class="flex lg:flex-col gap-2 shrink-0">
                      <a href="#/analysis" class="h-10 px-4 rounded-2xl bg-brand-500 text-white text-sm font-medium flex items-center justify-center shadow-sm shadow-brand-500/30">前往 PDQ 处理 <i aria-hidden="true" class="fa-solid fa-arrow-right ml-2 text-xs"></i></a>
                      <button class="h-10 px-4 rounded-2xl bg-canvas/70 text-sm text-slate-700">按原参数重试</button>
                    </div>
                  </div>
                </td>
              </tr>
              <tr>
                <td class="px-5 py-3.5"><div class="font-medium text-slate-800">华东门店日销售.xlsx</div><div class="text-[11px] text-slate-400">导出 · 12 字段 · 48,210 行</div></td>
                <td class="px-3 py-3.5"><span class="text-[11px] font-mono px-1.5 py-0.5 rounded bg-amber-50 text-amber-700">PDQ 导出</span></td>
                <td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-sky-50 text-sky-700">已获批 · 生成中</span></td>
                <td class="px-3 py-3.5"><div class="flex items-center gap-2"><div class="flex-1 h-2 rounded-full bg-slate-100"><div class="h-2 rounded-full bg-aqua-400 w-[24%]"></div></div><span class="text-xs text-aqua-500 w-9 text-right">24%</span></div></td>
                <td class="px-3 py-3.5 text-xs text-slate-500">08:30 · 2m</td>
                <td class="px-5 py-3.5 text-right whitespace-nowrap"><span class="text-xs text-slate-300">下载</span></td>
              </tr>
              <tr>
                <td class="px-5 py-3.5"><div class="font-medium text-slate-800">会员月度活跃 · 模型查询</div><div class="text-[11px] font-mono text-slate-400">Q-20250618-1179</div></td>
                <td class="px-3 py-3.5"><span class="text-[11px] font-mono px-1.5 py-0.5 rounded bg-sky-50 text-sky-700">PDQ 查询</span></td>
                <td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100 text-slate-600">排队中 · 第 2 位</span></td>
                <td class="px-3 py-3.5"><div class="h-2 rounded-full bg-slate-100"></div></td>
                <td class="px-3 py-3.5 text-xs text-slate-500">08:26</td>
                <td class="px-5 py-3.5 text-right whitespace-nowrap"><button class="text-xs text-slate-500 hover:text-coral-500">取消</button></td>
              </tr>
              <tr>
                <td class="px-5 py-3.5"><div class="font-medium text-slate-800">门店订单明细.csv</div><div class="text-[11px] text-slate-400">导出 · 含 F3 字段</div></td>
                <td class="px-3 py-3.5"><span class="text-[11px] font-mono px-1.5 py-0.5 rounded bg-amber-50 text-amber-700">PDQ 导出</span></td>
                <td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-rose-50 text-rose-600">审批已驳回</span></td>
                <td class="px-3 py-3.5 text-[11px] text-slate-400">未生成文件</td>
                <td class="px-3 py-3.5 text-xs text-slate-500">昨天 16:40</td>
                <td class="px-5 py-3.5 text-right whitespace-nowrap"><a href="#/approvals" class="text-xs text-brand-600 font-medium">查看意见</a></td>
              </tr>
              <tr>
                <td class="px-5 py-3.5"><div class="font-medium text-slate-800">门店月销售汇总.csv</div><div class="text-[11px] text-slate-400">导出 · 2.4 MB · 7 日后过期</div></td>
                <td class="px-3 py-3.5"><span class="text-[11px] font-mono px-1.5 py-0.5 rounded bg-amber-50 text-amber-700">PDQ 导出</span></td>
                <td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">可下载</span></td>
                <td class="px-3 py-3.5"><div class="flex items-center gap-2"><div class="flex-1 h-2 rounded-full bg-emerald-100"><div class="h-2 rounded-full bg-emerald-500 w-full"></div></div><span class="text-xs text-emerald-600 w-9 text-right">100%</span></div></td>
                <td class="px-3 py-3.5 text-xs text-slate-500">昨天 · 1m</td>
                <td class="px-5 py-3.5 text-right whitespace-nowrap"><button class="h-8 px-3 rounded-xl bg-brand-50 text-brand-600 text-xs font-medium"><i aria-hidden="true" class="fa-solid fa-download mr-1"></i>下载</button></td>
              </tr>
              <tr class="text-slate-400">
                <td class="px-5 py-3.5"><div class="font-medium">客单价 · 全量计算</div><div class="text-[11px] font-mono">T-20250617-0388</div></td>
                <td class="px-3 py-3.5"><span class="text-[11px] font-mono px-1.5 py-0.5 rounded bg-violet-50 text-violet-700">PDT 计算</span></td>
                <td class="px-3 py-3.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100">已取消</span></td>
                <td class="px-3 py-3.5 text-[11px]">由 林晓 取消</td>
                <td class="px-3 py-3.5 text-xs">06-17 18:02</td>
                <td class="px-5 py-3.5 text-right whitespace-nowrap"><button class="text-xs text-slate-500 hover:text-brand-600">重新运行</button></td>
              </tr>
            </tbody>
          </table>
        </div>
        <div class="flex items-center justify-between px-5 py-4 text-xs text-slate-500 border-t border-slate-100">
          <span>共 20 个任务 · 导出文件保留 7 日，下载记录写入访问审计</span>
          <div class="flex gap-1"><button class="w-8 h-8 rounded-xl bg-brand-500 text-white">1</button><button class="w-8 h-8 rounded-xl bg-canvas/70">2</button></div>
        </div>
      </section>
    </main>
</template>
