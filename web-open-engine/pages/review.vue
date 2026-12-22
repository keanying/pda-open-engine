<!--
[INPUT]: UX Pilot 的安全中心设计和工作区交互。
[OUTPUT]: 安全中心页面。
[POS]: PDS 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <section id="page-head" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] px-6 py-5">
        <div class="flex flex-col xl:flex-row xl:items-center gap-4 xl:justify-between">
          <div class="flex items-center gap-4">
            <span class="w-12 h-12 rounded-2xl bg-coral-500 text-white flex items-center justify-center shadow-md shadow-coral-500/30"><i aria-hidden="true" class="fa-solid fa-shield-halved text-lg"></i></span>
            <div>
              <div class="text-xs text-slate-400">PDS 安全中心 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 权限审核</div>
              <h1 class="text-xl font-semibold text-slate-900 mt-0.5">权限审核</h1>
            </div>
          </div>
          <div class="grid grid-cols-3 gap-2 sm:gap-3">
            <div class="px-4 py-2 rounded-2xl bg-coral-50"><div class="text-[11px] text-slate-500">待我审批</div><div class="text-lg font-semibold text-coral-500">12</div></div>
            <div class="px-4 py-2 rounded-2xl bg-amber-50"><div class="text-[11px] text-slate-500">即将超时</div><div class="text-lg font-semibold text-amber-600">2</div></div>
            <div class="px-4 py-2 rounded-2xl bg-canvas/60"><div class="text-[11px] text-slate-500">本周已处理</div><div class="text-lg font-semibold text-slate-800">37</div></div>
          </div>
        </div>
      </section>
      <div id="layout" class="grid grid-cols-1 xl:grid-cols-[340px_minmax(0,1fr)] gap-5">
        <aside id="queue" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-4 self-start">
          <div class="flex p-1 rounded-2xl bg-canvas/70 text-xs">
            <button class="flex-1 h-8 rounded-xl bg-white shadow-sm font-semibold text-slate-800">待我审批 12</button>
            <button class="flex-1 h-8 rounded-xl text-slate-500">已处理</button>
            <button class="flex-1 h-8 rounded-xl text-slate-500">抄送我</button>
          </div>
          <div class="mt-3 flex flex-wrap gap-1.5">
            <span class="text-[11px] px-2.5 py-1 rounded-full bg-brand-500 text-white">全部</span>
            <span class="text-[11px] px-2.5 py-1 rounded-full bg-sky-50 text-sky-700">F2</span>
            <span class="text-[11px] px-2.5 py-1 rounded-full bg-amber-50 text-amber-700">F3</span>
            <span class="text-[11px] px-2.5 py-1 rounded-full bg-rose-50 text-rose-700">F4</span>
            <span class="text-[11px] px-2.5 py-1 rounded-full bg-canvas/70 text-slate-600">导出</span>
            <span class="text-[11px] px-2.5 py-1 rounded-full bg-canvas/70 text-slate-600">应用调用</span>
          </div>
          <ul class="mt-3 space-y-2">
            <li id="req-1" class="p-3.5 rounded-2xl bg-brand-50 ring-2 ring-brand-500">
              <div class="flex items-center gap-2.5">
                <span class="w-8 h-8 rounded-full object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span>
                <div class="min-w-0 flex-1"><div class="text-sm font-semibold text-slate-900">周雨桐</div><div class="text-[11px] text-slate-500">数据分析 · 会员运营部</div></div>
                <span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-amber-100 text-amber-700">F3</span>
              </div>
              <div class="mt-2 text-sm text-slate-800">会员档案模型 · 查询 + 导出</div>
              <div class="mt-1 flex items-center justify-between text-[11px] text-slate-500"><span>90 日 · 华东区</span><span class="text-amber-600"><i aria-hidden="true" class="fa-regular fa-clock mr-1"></i>剩余 6 小时</span></div>
            </li>
            <li id="req-2" class="p-3.5 rounded-2xl hover:bg-slate-50 border border-slate-100">
              <div class="flex items-center gap-2.5">
                <span class="w-8 h-8 rounded-full object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span>
                <div class="min-w-0 flex-1"><div class="text-sm font-semibold text-slate-900">林晓</div><div class="text-[11px] text-slate-500">开发 · 销售数据组</div></div>
                <span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span>
              </div>
              <div class="mt-2 text-sm text-slate-800">支付金额合计 · 查询</div>
              <div class="mt-1 flex items-center justify-between text-[11px] text-slate-500"><span>30 日 · 华东区门店</span><span>10 分钟前</span></div>
            </li>
            <li id="req-3" class="p-3.5 rounded-2xl hover:bg-slate-50 border border-slate-100">
              <div class="flex items-center gap-2.5">
                <span class="w-8 h-8 rounded-full bg-aqua-400 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-cube text-xs"></i></span>
                <div class="min-w-0 flex-1"><div class="text-sm font-semibold text-slate-900">运营看板应用</div><div class="text-[11px] text-slate-500">应用 · 负责人 何嘉豪</div></div>
                <span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span>
              </div>
              <div class="mt-2 text-sm text-slate-800">门店销售汇总接口 · API 调用</div>
              <div class="mt-1 flex items-center justify-between text-[11px] text-slate-500"><span>1 年 · 全部门店</span><span>1 小时前</span></div>
            </li>
            <li id="req-4" class="p-3.5 rounded-2xl hover:bg-slate-50 border border-slate-100">
              <div class="flex items-center gap-2.5">
                <span class="w-8 h-8 rounded-full object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span>
                <div class="min-w-0 flex-1"><div class="text-sm font-semibold text-slate-900">陈思远</div><div class="text-[11px] text-slate-500">数据分析 · 风控部</div></div>
                <span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-rose-100 text-rose-700">F4</span>
              </div>
              <div class="mt-2 text-sm text-slate-800">会员信用分段 · 查看 + 查询</div>
              <div class="mt-1 flex items-center justify-between text-[11px] text-slate-500"><span>7 日 · 风控样本</span><span class="text-amber-600"><i aria-hidden="true" class="fa-regular fa-clock mr-1"></i>剩余 1 天</span></div>
            </li>
            <li id="req-5" class="p-3.5 rounded-2xl hover:bg-slate-50 border border-slate-100">
              <div class="flex items-center gap-2.5">
                <span class="w-8 h-8 rounded-full object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span>
                <div class="min-w-0 flex-1"><div class="text-sm font-semibold text-slate-900">何嘉豪</div><div class="text-[11px] text-slate-500">开发 · 会员数据组</div></div>
                <span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-emerald-100 text-emerald-700">F1</span>
              </div>
              <div class="mt-2 text-sm text-slate-800">门店数 · 数据导出（CSV）</div>
              <div class="mt-1 flex items-center justify-between text-[11px] text-slate-500"><span>单次导出</span><span>昨天</span></div>
            </li>
          </ul>
        </aside>
        <section id="detail" class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04]">
          <div class="p-6 border-b border-slate-100 flex flex-col lg:flex-row lg:items-start gap-4 lg:justify-between">
            <div class="flex items-start gap-4">
              <span class="w-14 h-14 rounded-2xl object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span>
              <div>
                <div class="flex flex-wrap items-center gap-2">
                  <h2 class="text-lg font-semibold text-slate-900">周雨桐 申请 会员档案模型</h2>
                  <span class="text-[11px] font-semibold px-1.5 py-0.5 rounded bg-amber-100 text-amber-700">F3 敏感</span>
                  <span class="text-[11px] px-2 py-0.5 rounded-full bg-amber-50 text-amber-700">审批中</span>
                </div>
                <div class="text-xs text-slate-500 mt-1">数据分析 · 会员运营部 · 申请单 <span class="font-mono">AP-20250618-0093</span> · 提交于 06-18 08:12 · 来源：PDQ 查询方案「华东会员复购分析」</div>
              </div>
            </div>
            <a class="text-xs text-brand-600 hover:underline shrink-0"><i aria-hidden="true" class="fa-solid fa-diagram-project mr-1"></i>查看资产血缘与影响</a>
          </div>
          <div class="p-6 grid grid-cols-1 2xl:grid-cols-[minmax(0,1fr)_300px] gap-6">
            <div class="space-y-6 min-w-0">
              <div>
                <div class="text-xs font-medium text-slate-500 mb-2">使用用途</div>
                <p class="text-sm text-slate-700 leading-relaxed p-4 rounded-2xl bg-canvas/50">用于华东区会员 6 月复购分析，按会员等级与注册渠道统计复购率；需导出明细样本 5,000 条用于线下会员回访名单核对，手机号保持脱敏。</p>
              </div>
              <div>
                <div class="flex items-center justify-between mb-2">
                  <div class="text-xs font-medium text-slate-500">六项权限 · 分别判断</div>
                  <div class="flex gap-3 text-[11px] text-slate-500">
                    <span><span class="inline-block w-2 h-2 rounded-full bg-emerald-500 mr-1"></span>已有</span>
                    <span><span class="inline-block w-2 h-2 rounded-full bg-brand-500 mr-1"></span>本次申请</span>
                    <span><span class="inline-block w-2 h-2 rounded-full bg-slate-300 mr-1"></span>未申请</span>
                  </div>
                </div>
                <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-2">
                  <div class="p-3 rounded-2xl bg-emerald-50 text-center"><i aria-hidden="true" class="fa-regular fa-eye text-emerald-600"></i><div class="text-xs font-medium text-slate-800 mt-1">查看</div><div class="text-[10px] text-emerald-700 mt-0.5">已有 · 至 09-01</div></div>
                  <div class="p-3 rounded-2xl bg-brand-500 text-white text-center shadow-md shadow-brand-500/25"><i aria-hidden="true" class="fa-solid fa-magnifying-glass"></i><div class="text-xs font-semibold mt-1">查询</div><div class="text-[10px] text-white/80 mt-0.5">本次申请</div></div>
                  <div class="p-3 rounded-2xl bg-canvas/50 text-center text-slate-400"><i aria-hidden="true" class="fa-solid fa-unlock"></i><div class="text-xs font-medium mt-1">明文</div><div class="text-[10px] mt-0.5">未申请</div></div>
                  <div class="p-3 rounded-2xl bg-brand-500 text-white text-center shadow-md shadow-brand-500/25"><i aria-hidden="true" class="fa-solid fa-file-export"></i><div class="text-xs font-semibold mt-1">导出</div><div class="text-[10px] text-white/80 mt-0.5">本次申请</div></div>
                  <div class="p-3 rounded-2xl bg-canvas/50 text-center text-slate-400"><i aria-hidden="true" class="fa-solid fa-upload"></i><div class="text-xs font-medium mt-1">API 发布</div><div class="text-[10px] mt-0.5">未申请</div></div>
                  <div class="p-3 rounded-2xl bg-canvas/50 text-center text-slate-400"><i aria-hidden="true" class="fa-solid fa-plug"></i><div class="text-xs font-medium mt-1">API 调用</div><div class="text-[10px] mt-0.5">未申请</div></div>
                </div>
              </div>
              <div class="grid grid-cols-1 md:grid-cols-3 gap-3">
                <div class="p-4 rounded-2xl border border-slate-100"><div class="text-[11px] text-slate-500">行级范围</div><div class="text-sm font-medium text-slate-800 mt-1">区域 = 华东区</div><div class="text-[11px] text-slate-500 mt-0.5">组织 = 会员运营部</div></div>
                <div class="p-4 rounded-2xl border border-slate-100"><div class="text-[11px] text-slate-500">申请期限</div><div class="text-sm font-medium text-slate-800 mt-1">90 日</div><div class="text-[11px] text-slate-500 mt-0.5">自审批通过时起算</div></div>
                <div class="p-4 rounded-2xl border border-slate-100"><div class="text-[11px] text-slate-500">导出范围</div><div class="text-sm font-medium text-slate-800 mt-1">≤ 5,000 行 · CSV</div><div class="text-[11px] text-slate-500 mt-0.5">输出 4 个字段</div></div>
              </div>
              <div>
                <div class="text-xs font-medium text-slate-500 mb-2">字段与脱敏策略</div>
                <div class="overflow-x-auto rounded-2xl border border-slate-100">
                  <table class="w-full text-sm min-w-[560px]">
                    <thead><tr class="text-left text-xs text-slate-500 bg-slate-50"><th class="font-medium px-4 py-2.5">字段</th><th class="font-medium px-3 py-2.5">等级</th><th class="font-medium px-3 py-2.5">展示方式</th><th class="font-medium px-4 py-2.5">效果示例</th></tr></thead>
                    <tbody class="divide-y divide-slate-100">
                      <tr><td class="px-4 py-2.5"><span class="text-slate-800">会员手机号</span> <span class="font-mono text-[11px] text-slate-400">mobile</span></td><td class="px-3 py-2.5"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-amber-100 text-amber-700">F3</span></td><td class="px-3 py-2.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-violet-50 text-violet-700">部分遮盖</span></td><td class="px-4 py-2.5 font-mono text-xs text-violet-600">138****6672</td></tr>
                      <tr><td class="px-4 py-2.5"><span class="text-slate-800">身份证号</span> <span class="font-mono text-[11px] text-slate-400">id_card</span></td><td class="px-3 py-2.5"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-rose-100 text-rose-700">F4</span></td><td class="px-3 py-2.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-rose-50 text-rose-700">移除 · 不可申请</span></td><td class="px-4 py-2.5 text-xs text-slate-400">已从申请范围移除</td></tr>
                      <tr><td class="px-4 py-2.5"><span class="text-slate-800">会员等级</span> <span class="font-mono text-[11px] text-slate-400">level</span></td><td class="px-3 py-2.5"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span></td><td class="px-3 py-2.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">明文</span></td><td class="px-4 py-2.5 font-mono text-xs text-slate-600">GOLD</td></tr>
                      <tr><td class="px-4 py-2.5"><span class="text-slate-800">注册渠道</span> <span class="font-mono text-[11px] text-slate-400">reg_channel</span></td><td class="px-3 py-2.5"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-emerald-100 text-emerald-700">F1</span></td><td class="px-3 py-2.5"><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">明文</span></td><td class="px-4 py-2.5 font-mono text-xs text-slate-600">小程序</td></tr>
                    </tbody>
                  </table>
                </div>
                <div class="mt-2 text-[11px] text-slate-500"><i aria-hidden="true" class="fa-solid fa-circle-info mr-1"></i>以模型等级 F3 为下限；批准导出不自动解除字段脱敏。</div>
              </div>
            </div>
            <div class="grid grid-cols-1 md:grid-cols-2 2xl:grid-cols-1 gap-5 content-start">
              <div id="flow" class="p-4 rounded-2xl bg-canvas/50">
                <div class="text-xs font-medium text-slate-500 mb-3">审批流程</div>
                <ol class="relative space-y-4">
                  <li class="flex gap-3">
                    <span class="w-6 h-6 rounded-full bg-emerald-500 text-white flex items-center justify-center text-[10px] shrink-0"><i aria-hidden="true" class="fa-solid fa-check"></i></span>
                    <div><div class="text-sm font-medium text-slate-800">提交申请</div><div class="text-[11px] text-slate-500">周雨桐 · 06-18 08:12</div></div>
                  </li>
                  <li class="flex gap-3">
                    <span class="w-6 h-6 rounded-full bg-brand-500 text-white flex items-center justify-center text-[10px] shrink-0 ring-4 ring-brand-100">2</span>
                    <div><div class="text-sm font-semibold text-brand-600">数据负责人审批</div><div class="text-[11px] text-slate-500">王振宇（我） · 处理中</div></div>
                  </li>
                  <li class="flex gap-3">
                    <span class="w-6 h-6 rounded-full bg-white border border-slate-300 text-slate-400 flex items-center justify-center text-[10px] shrink-0">3</span>
                    <div><div class="text-sm font-medium text-slate-500">安全负责人审批</div><div class="text-[11px] text-slate-400">F3 导出需二级审批</div></div>
                  </li>
                  <li class="flex gap-3">
                    <span class="w-6 h-6 rounded-full bg-white border border-slate-300 text-slate-400 flex items-center justify-center text-[10px] shrink-0">4</span>
                    <div><div class="text-sm font-medium text-slate-500">授权生效</div><div class="text-[11px] text-slate-400">记录生效与到期时间</div></div>
                  </li>
                </ol>
              </div>
              <div id="audit" class="p-4 rounded-2xl border border-slate-100">
                <div class="text-xs font-medium text-slate-500 mb-3">申请人访问记录 · 近 30 日</div>
                <div class="space-y-2.5 text-xs">
                  <div class="flex justify-between"><span class="text-slate-600">查询次数</span><span class="font-semibold text-slate-800">142</span></div>
                  <div class="flex justify-between"><span class="text-slate-600">导出次数</span><span class="font-semibold text-slate-800">3</span></div>
                  <div class="flex justify-between"><span class="text-slate-600">安全告警</span><span class="font-semibold text-emerald-600">0</span></div>
                  <div class="flex justify-between"><span class="text-slate-600">历史驳回</span><span class="font-semibold text-slate-800">1</span></div>
                </div>
                <a href="#/audit" class="mt-3 inline-block text-xs text-brand-600 hover:underline">查看访问审计</a>
              </div>
            </div>
          </div>
          <div id="decision" class="px-6 pb-6">
            <div class="rounded-[24px] bg-canvas/50 p-4 space-y-3">
              <textarea rows="2" class="w-full resize-none rounded-2xl bg-white px-4 py-3 text-sm outline-none focus:ring-2 focus:ring-brand-200 placeholder:text-slate-400" placeholder="填写审批意见（驳回时必填）"></textarea>
              <div class="flex flex-col sm:flex-row sm:items-center gap-3 sm:justify-between">
                <div class="text-[11px] text-slate-500"><i aria-hidden="true" class="fa-solid fa-scale-balanced mr-1"></i>审计记录保留授权依据与结果，不记录敏感原文</div>
                <div class="flex gap-2">
                  <button class="h-10 px-4 rounded-2xl bg-white text-sm text-rose-600 font-medium hover:bg-rose-50"><i aria-hidden="true" class="fa-solid fa-xmark mr-2"></i>驳回</button>
                  <button class="h-10 px-4 rounded-2xl bg-white text-sm text-brand-600 font-medium hover:bg-brand-50"><i aria-hidden="true" class="fa-solid fa-sliders mr-2"></i>调整范围后通过</button>
                  <button class="h-10 px-5 rounded-2xl bg-brand-500 hover:bg-brand-600 text-white text-sm font-semibold shadow-sm shadow-brand-500/30"><i aria-hidden="true" class="fa-solid fa-check mr-2"></i>通过</button>
                </div>
              </div>
            </div>
          </div>
        </section>
      </div>
    </main>
</template>
