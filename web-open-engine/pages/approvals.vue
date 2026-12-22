<!--
[INPUT]: UX Pilot 的审批中心设计和工作区交互。
[OUTPUT]: 审批中心页面。
[POS]: PDA 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="flex flex-wrap items-end justify-between gap-3 px-1">
        <div>
          <h1 class="text-2xl font-semibold text-slate-900">审批中心</h1>
          <p class="text-sm text-slate-500 mt-1">汇总我的申请与待我审批。授权决定由 PDS 安全中心办理和保存，审批完成后可返回原工作。</p>
        </div>
        <a href="#/review" class="h-10 px-4 rounded-2xl bg-brand-500 text-white text-sm font-medium flex items-center shadow-sm shadow-brand-500/30"><i aria-hidden="true" class="fa-solid fa-plus mr-2"></i>发起权限申请</a>
      </div>
      <div id="layout" class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_320px] gap-5">
        <section id="requests" class="min-w-0 self-start bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden">
          <div class="px-5 pt-5 flex flex-wrap items-center gap-3">
            <div class="flex p-1 rounded-2xl bg-canvas/70 text-sm">
              <button class="px-4 h-9 rounded-xl bg-white shadow-sm font-semibold text-slate-800">我的申请 <span class="text-xs text-brand-600 ml-1">6</span></button>
              <button class="px-4 h-9 rounded-xl text-slate-500">待我审批 <span class="text-xs text-coral-500 ml-1">2</span></button>
              <button class="px-4 h-9 rounded-xl text-slate-500">审批历史</button>
            </div>
            <div id="status-chips" class="flex flex-wrap gap-1.5 ml-auto">
              <span class="text-xs px-3 py-1.5 rounded-full bg-brand-500 text-white">全部</span>
              <span class="text-xs px-3 py-1.5 rounded-full bg-amber-50 text-amber-700">审批中 2</span>
              <span class="text-xs px-3 py-1.5 rounded-full bg-emerald-50 text-emerald-700">已通过 2</span>
              <span class="text-xs px-3 py-1.5 rounded-full bg-rose-50 text-rose-600">已驳回 1</span>
              <span class="text-xs px-3 py-1.5 rounded-full bg-slate-100 text-slate-500">已撤回 1</span>
            </div>
          </div>
          <div class="overflow-x-auto mt-4">
            <table class="w-full text-sm min-w-[760px]">
              <thead>
                <tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100 whitespace-nowrap">
                  <th class="font-medium px-5 py-2.5">申请</th>
                  <th class="font-medium px-3 py-2.5">资产</th>
                  <th class="font-medium px-3 py-2.5">期限 / 范围</th>
                  <th class="font-medium px-3 py-2.5">状态</th>
                  <th class="font-medium px-3 py-2.5">当前节点</th>
                  <th class="font-medium px-5 py-2.5 text-right">操作</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-slate-100">
                <tr class="bg-brand-50/60">
                  <td class="px-5 py-3.5 border-l-4 border-brand-500"><div class="flex items-center gap-3"><span class="w-9 h-9 rounded-xl bg-brand-500 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-magnifying-glass text-xs"></i></span><div><div class="font-semibold text-slate-900">查询权限</div><div class="text-[11px] font-mono text-slate-400 whitespace-nowrap">AP-20250618-0101</div></div></div></td>
                  <td class="px-3 py-3.5"><div class="text-slate-800">支付金额合计</div><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span></td>
                  <td class="px-3 py-3.5 text-xs text-slate-600">30 日<br><span class="text-slate-400">华东区门店</span></td>
                  <td class="px-3 py-3.5"><span class="whitespace-nowrap text-[11px] px-2 py-0.5 rounded-full bg-amber-50 text-amber-700">审批中</span></td>
                  <td class="px-3 py-3.5 text-xs text-slate-600">数据负责人<br><span class="text-slate-400">王振宇</span></td>
                  <td class="px-5 py-3.5 text-right whitespace-nowrap"><button class="text-xs text-slate-500 hover:text-coral-500">撤回</button></td>
                </tr>
                <tr>
                  <td class="px-5 py-3.5"><div class="flex items-center gap-3"><span class="w-9 h-9 rounded-xl bg-coral-50 text-coral-500 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-file-export text-xs"></i></span><div><div class="font-medium text-slate-800">数据导出</div><div class="text-[11px] font-mono text-slate-400 whitespace-nowrap">EX-20250618-0042</div></div></div></td>
                  <td class="px-3 py-3.5"><div class="text-slate-800">华东门店日销售.xlsx</div><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-emerald-100 text-emerald-700">F1</span></td>
                  <td class="px-3 py-3.5 text-xs text-slate-600">单次<br><span class="text-slate-400">12 个字段</span></td>
                  <td class="px-3 py-3.5"><span class="whitespace-nowrap text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">已通过</span></td>
                  <td class="px-3 py-3.5 text-xs text-slate-600">生成文件中</td>
                  <td class="px-5 py-3.5 text-right whitespace-nowrap"><a href="#/tasks" class="text-xs text-brand-600 font-medium">查看任务</a></td>
                </tr>
                <tr>
                  <td class="px-5 py-3.5"><div class="flex items-center gap-3"><span class="w-9 h-9 rounded-xl bg-rose-50 text-rose-500 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-file-export text-xs"></i></span><div><div class="font-medium text-slate-800">数据导出</div><div class="text-[11px] font-mono text-slate-400 whitespace-nowrap">EX-20250617-0031</div></div></div></td>
                  <td class="px-3 py-3.5"><div class="text-slate-800">门店订单明细.csv</div><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-amber-100 text-amber-700">F3</span></td>
                  <td class="px-3 py-3.5 text-xs text-slate-600">单次<br><span class="text-slate-400">含手机号</span></td>
                  <td class="px-3 py-3.5"><span class="whitespace-nowrap text-[11px] px-2 py-0.5 rounded-full bg-rose-50 text-rose-600">已驳回</span></td>
                  <td class="px-3 py-3.5 text-xs text-slate-600 max-w-[180px]">“请移除手机号字段”</td>
                  <td class="px-5 py-3.5 text-right whitespace-nowrap"><a href="#/analysis" class="text-xs text-brand-600 font-medium">修改后重提</a></td>
                </tr>
                <tr>
                  <td class="px-5 py-3.5"><div class="flex items-center gap-3"><span class="w-9 h-9 rounded-xl bg-aqua-50 text-aqua-500 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-plug text-xs"></i></span><div><div class="font-medium text-slate-800">API 调用</div><div class="text-[11px] font-mono text-slate-400 whitespace-nowrap">AC-20250612-0007</div></div></div></td>
                  <td class="px-3 py-3.5"><div class="text-slate-800">会员标签画像接口</div><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span></td>
                  <td class="px-3 py-3.5 text-xs text-slate-600">1 年<br><span class="text-slate-400">测试应用</span></td>
                  <td class="px-3 py-3.5"><span class="whitespace-nowrap text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">已通过</span></td>
                  <td class="px-3 py-3.5 text-xs text-slate-600">已生效</td>
                  <td class="px-5 py-3.5 text-right whitespace-nowrap"><a href="#/assets" class="text-xs text-brand-600 font-medium">查看授权</a></td>
                </tr>
                <tr>
                  <td class="px-5 py-3.5"><div class="flex items-center gap-3"><span class="w-9 h-9 rounded-xl bg-violet-50 text-violet-600 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-upload text-xs"></i></span><div><div class="font-medium text-slate-800">资产发布审核</div><div class="text-[11px] font-mono text-slate-400 whitespace-nowrap">PB-20250617-0019</div></div></div></td>
                  <td class="px-3 py-3.5"><div class="text-slate-800">客单价 · 组合标签</div><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span></td>
                  <td class="px-3 py-3.5 text-xs text-slate-600">—<br><span class="text-slate-400">PDT 审核</span></td>
                  <td class="px-3 py-3.5"><span class="whitespace-nowrap text-[11px] px-2 py-0.5 rounded-full bg-amber-50 text-amber-700">审核中</span></td>
                  <td class="px-3 py-3.5 text-xs text-slate-600">域负责人<br><span class="text-slate-400">王振宇</span></td>
                  <td class="px-5 py-3.5 text-right whitespace-nowrap"><a href="#/tags" class="text-xs text-brand-600 font-medium">查看</a></td>
                </tr>
                <tr class="text-slate-400">
                  <td class="px-5 py-3.5"><div class="flex items-center gap-3"><span class="w-9 h-9 rounded-xl bg-slate-100 text-slate-400 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-unlock text-xs"></i></span><div><div class="font-medium">明文查看</div><div class="text-[11px] font-mono whitespace-nowrap">AP-20250610-0088</div></div></div></td>
                  <td class="px-3 py-3.5"><div>会员手机号</div><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-amber-100 text-amber-700">F3</span></td>
                  <td class="px-3 py-3.5 text-xs">7 日</td>
                  <td class="px-3 py-3.5"><span class="whitespace-nowrap text-[11px] px-2 py-0.5 rounded-full bg-slate-100">已撤回</span></td>
                  <td class="px-3 py-3.5 text-xs">—</td>
                  <td class="px-5 py-3.5 text-right whitespace-nowrap"><button class="text-xs text-slate-500">重新申请</button></td>
                </tr>
              </tbody>
            </table>
          </div>
          <div class="px-5 py-4 text-[11px] text-slate-500 border-t border-slate-100"><i aria-hidden="true" class="fa-solid fa-circle-info mr-1"></i>资产发布审核（PDT）与数据访问审批（PDS）分开记录。所有等级的数据导出均须审批。</div>
        </section>
        <aside class="space-y-5">
          <section id="request-detail" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
            <div class="flex items-center gap-2"><span class="whitespace-nowrap text-[11px] px-2 py-0.5 rounded-full bg-amber-50 text-amber-700">审批中</span><span class="text-[11px] font-mono text-slate-400 whitespace-nowrap">AP-20250618-0101</span></div>
            <h2 class="mt-3 font-semibold text-slate-900">支付金额合计 · 查询权限</h2>
            <div class="mt-3 grid grid-cols-2 gap-2 text-xs">
              <div class="p-3 rounded-2xl bg-canvas/50"><div class="text-slate-500">期限</div><div class="font-medium text-slate-800 mt-0.5">30 日</div></div>
              <div class="p-3 rounded-2xl bg-canvas/50"><div class="text-slate-500">范围</div><div class="font-medium text-slate-800 mt-0.5">华东区门店</div></div>
            </div>
            <p class="mt-3 text-xs text-slate-600 leading-relaxed p-3 rounded-2xl border border-slate-100">用途：按门店分析近 30 日支付金额，用于门店销售汇总接口口径核对。</p>
            <ol class="mt-4 space-y-3.5">
              <li class="flex gap-3"><span class="w-6 h-6 rounded-full bg-emerald-500 text-white text-[10px] flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-check"></i></span><div class="text-xs"><div class="font-medium text-slate-800">已提交</div><div class="text-slate-400">06-18 09:02</div></div></li>
              <li class="flex gap-3"><span class="w-6 h-6 rounded-full bg-brand-500 text-white text-[10px] flex items-center justify-center shrink-0 ring-4 ring-brand-100">2</span><div class="text-xs"><div class="font-semibold text-brand-600">数据负责人 · 王振宇</div><div class="text-slate-400">处理中 · 已等待 1 小时</div></div></li>
              <li class="flex gap-3"><span class="w-6 h-6 rounded-full border border-slate-300 text-slate-400 text-[10px] flex items-center justify-center shrink-0">3</span><div class="text-xs"><div class="font-medium text-slate-500">授权生效</div><div class="text-slate-400">生效后通知并返回原方案</div></div></li>
            </ol>
            <a href="#/analysis" class="mt-4 flex items-center gap-3 p-3 rounded-2xl bg-aqua-50 hover:bg-aqua-50/70">
              <i aria-hidden="true" class="fa-solid fa-magnifying-glass-chart text-aqua-500"></i>
              <div class="min-w-0 text-xs"><div class="text-slate-500">原工作已保留</div><div class="font-medium text-slate-800 truncate">门店支付金额 · 近 30 日</div></div>
              <i aria-hidden="true" class="fa-solid fa-arrow-right text-xs text-aqua-500 ml-auto"></i>
            </a>
            <div class="mt-4 grid grid-cols-2 gap-2">
              <button class="h-10 rounded-2xl bg-canvas/70 text-sm text-slate-600">撤回</button>
              <a href="#/review" class="h-10 rounded-2xl bg-brand-500 text-white text-sm font-medium flex items-center justify-center">在 PDS 查看</a>
            </div>
          </section>
          <section id="todo-approve" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
            <div class="flex items-center justify-between"><h2 class="font-semibold text-slate-900">待我审批</h2><span class="whitespace-nowrap text-[11px] px-2 py-0.5 rounded-full bg-coral-50 text-coral-500">2</span></div>
            <ul class="mt-3 space-y-2">
              <li class="flex items-center gap-3 p-3 rounded-2xl border border-slate-100">
                <span class="w-8 h-8 rounded-full object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span>
                <div class="min-w-0 text-xs"><div class="font-medium text-slate-800 truncate">何嘉豪 · 引用「客单价」发布 API</div><div class="text-slate-400">标签负责人确认 · 1 小时前</div></div>
              </li>
              <li class="flex items-center gap-3 p-3 rounded-2xl border border-slate-100">
                <span class="w-8 h-8 rounded-full object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span>
                <div class="min-w-0 text-xs"><div class="font-medium text-slate-800 truncate">周雨桐 · 订阅门店销售汇总接口</div><div class="text-slate-400">API 负责人确认 · 昨天</div></div>
              </li>
            </ul>
            <a href="#/review" class="mt-3 block text-center text-xs text-brand-600 font-medium">前往 PDS 办理 →</a>
          </section>
        </aside>
      </div>
    </main>
</template>
