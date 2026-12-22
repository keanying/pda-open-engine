<!--
[INPUT]: UX Pilot 的数据分级设计和工作区交互。
[OUTPUT]: 数据分级页面。
[POS]: PDS 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="px-1">
        <div class="text-xs text-slate-400">PDS 安全中心 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 数据权限</div>
        <h1 class="text-2xl font-semibold text-slate-900 mt-1">数据分级</h1>
        <p class="text-sm text-slate-500 mt-1">维护模型和字段的 F1～F4 等级，审查衍生指标。模型等级为下限，字段和衍生标签按适用的更高等级判断。</p>
      </div>
      <section id="levels" class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-4 gap-4">
        <div class="rounded-[28px] bg-white p-5 shadow-sm border-t-4 border-emerald-400"><div class="flex items-center justify-between"><span class="text-xl font-bold text-emerald-600">F1</span><span class="text-xs text-slate-500">公共 · 412 项</span></div><ul class="mt-3 space-y-1.5 text-xs text-slate-600"><li><i aria-hidden="true" class="fa-regular fa-eye w-4 text-slate-400"></i>全部登录用户跨组织可查看</li><li><i aria-hidden="true" class="fa-regular fa-clock w-4 text-slate-400"></i>公共查看免申请</li><li><i aria-hidden="true" class="fa-solid fa-file-export w-4 text-slate-400"></i>导出须审批</li></ul></div>
        <div class="rounded-[28px] bg-white p-5 shadow-sm border-t-4 border-sky-400"><div class="flex items-center justify-between"><span class="text-xl font-bold text-sky-600">F2</span><span class="text-xs text-slate-500">受限 · 638 项</span></div><ul class="mt-3 space-y-1.5 text-xs text-slate-600"><li><i aria-hidden="true" class="fa-regular fa-eye w-4 text-slate-400"></i>申请获批后按授权范围查看</li><li><i aria-hidden="true" class="fa-regular fa-clock w-4 text-slate-400"></i>7 日 / 30 日 / 90 日 / N 年</li><li><i aria-hidden="true" class="fa-solid fa-file-export w-4 text-slate-400"></i>导出须审批</li></ul></div>
        <div class="rounded-[28px] bg-white p-5 shadow-sm border-t-4 border-amber-400"><div class="flex items-center justify-between"><span class="text-xl font-bold text-amber-600">F3</span><span class="text-xs text-slate-500">敏感 · 174 项</span></div><ul class="mt-3 space-y-1.5 text-xs text-slate-600"><li><i aria-hidden="true" class="fa-regular fa-eye w-4 text-slate-400"></i>授权范围 + 脱敏策略查看</li><li><i aria-hidden="true" class="fa-regular fa-clock w-4 text-slate-400"></i>7 日 / 30 日 / 90 日 / N 年</li><li><i aria-hidden="true" class="fa-solid fa-file-export w-4 text-slate-400"></i>导出须审批</li></ul></div>
        <div class="rounded-[28px] bg-white p-5 shadow-sm border-t-4 border-rose-400"><div class="flex items-center justify-between"><span class="text-xl font-bold text-rose-600">F4</span><span class="text-xs text-slate-500">高敏 · 39 项</span></div><ul class="mt-3 space-y-1.5 text-xs text-slate-600"><li><i aria-hidden="true" class="fa-regular fa-eye w-4 text-slate-400"></i>最高等级，授权 + 脱敏查看</li><li><i aria-hidden="true" class="fa-regular fa-clock w-4 text-slate-400"></i>7 日 / 30 日 / 90 日 / N 年</li><li><i aria-hidden="true" class="fa-solid fa-file-export w-4 text-slate-400"></i>导出须审批</li></ul></div>
      </section>
      <div class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_340px] gap-5">
        <section id="assets" class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden self-start">
          <div class="flex flex-wrap items-center gap-2 px-6 pt-5 pb-4"><h2 class="font-semibold text-slate-900 mr-2">资产分级</h2><span class="text-xs px-3 py-1.5 rounded-full bg-brand-500 text-white">全部</span><span class="text-xs px-3 py-1.5 rounded-full bg-canvas/70 text-slate-600">模型</span><span class="text-xs px-3 py-1.5 rounded-full bg-canvas/70 text-slate-600">字段</span><span class="text-xs px-3 py-1.5 rounded-full bg-canvas/70 text-slate-600">衍生标签</span></div>
          <div class="overflow-x-auto">
            <table class="w-full text-sm min-w-[720px]">
              <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100 whitespace-nowrap"><th class="font-medium px-6 py-2.5">资产</th><th class="font-medium px-3 py-2.5">等级</th><th class="font-medium px-3 py-2.5">依据</th><th class="font-medium px-3 py-2.5">影响范围</th><th class="font-medium px-3 py-2.5">最近变更</th><th class="font-medium px-6 py-2.5 text-right">操作</th></tr></thead>
              <tbody class="divide-y divide-slate-100 whitespace-nowrap">
                <tr><td class="px-6 py-3"><div class="font-medium">会员档案模型</div><div class="text-[11px] text-slate-400">模型 · dim_member</div></td><td class="px-3 py-3"><span class="text-[11px] font-semibold px-1.5 py-0.5 rounded bg-amber-100 text-amber-700">F3</span></td><td class="px-3 py-3 text-xs text-slate-600">含个人联系方式</td><td class="px-3 py-3 text-xs">22 标签 · 3 API</td><td class="px-3 py-3 text-xs text-slate-500">05-02</td><td class="px-6 py-3 text-right"><button class="text-xs text-brand-600">调整等级</button></td></tr>
                <tr><td class="px-6 py-3"><div class="font-medium">身份证号</div><div class="text-[11px] text-slate-400">字段 · dim_member.id_card</div></td><td class="px-3 py-3"><span class="text-[11px] font-semibold px-1.5 py-0.5 rounded bg-rose-100 text-rose-700">F4</span></td><td class="px-3 py-3 text-xs text-slate-600">个人敏感信息</td><td class="px-3 py-3 text-xs">0 标签</td><td class="px-3 py-3 text-xs text-slate-500">04-18</td><td class="px-6 py-3 text-right"><button class="text-xs text-brand-600">调整等级</button></td></tr>
                <tr><td class="px-6 py-3"><div class="font-medium">订单明细模型</div><div class="text-[11px] text-slate-400">模型 · dwd_order_detail</div></td><td class="px-3 py-3"><span class="text-[11px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span></td><td class="px-3 py-3 text-xs text-slate-600">经营数据</td><td class="px-3 py-3 text-xs">86 标签 · 18 API</td><td class="px-3 py-3 text-xs text-slate-500">03-11</td><td class="px-6 py-3 text-right"><button class="text-xs text-brand-600">调整等级</button></td></tr>
                <tr class="bg-amber-50/40"><td class="px-6 py-3"><div class="font-medium">会员首单支付金额</div><div class="text-[11px] text-slate-400">衍生标签 · SQL 标签</div></td><td class="px-3 py-3"><span class="text-[11px] font-semibold px-1.5 py-0.5 rounded bg-amber-100 text-amber-700">F3</span> <i aria-hidden="true" class="fa-solid fa-arrow-up text-[10px] text-amber-600"></i></td><td class="px-3 py-3 text-xs text-slate-600">引用 F3 字段自动上调</td><td class="px-3 py-3 text-xs">1 方案</td><td class="px-3 py-3 text-xs text-amber-600">今天 · 待审查</td><td class="px-6 py-3 text-right"><button class="text-xs text-amber-700 font-medium">审查</button></td></tr>
                <tr><td class="px-6 py-3"><div class="font-medium">门店档案</div><div class="text-[11px] text-slate-400">模型 · dim_store</div></td><td class="px-3 py-3"><span class="text-[11px] font-semibold px-1.5 py-0.5 rounded bg-emerald-100 text-emerald-700">F1</span></td><td class="px-3 py-3 text-xs text-slate-600">公开经营信息</td><td class="px-3 py-3 text-xs">31 标签</td><td class="px-3 py-3 text-xs text-slate-500">02-20</td><td class="px-6 py-3 text-right"><button class="text-xs text-brand-600">调整等级</button></td></tr>
              </tbody>
            </table>
          </div>
        </section>
        <aside class="space-y-5 self-start">
          <section class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
            <h2 class="font-semibold text-slate-900">衍生指标审查</h2>
            <p class="text-xs text-slate-500 mt-1">PDT 发布新标签时自动计算建议等级，需人工确认。</p>
            <div class="mt-3 space-y-2">
              <div class="p-3 rounded-2xl bg-amber-50 text-xs"><div class="font-medium text-slate-800">会员首单支付金额 → F3</div><div class="text-slate-500 mt-0.5">来源：会员档案 F3 + 订单明细 F2</div></div>
              <div class="p-3 rounded-2xl bg-canvas/50 text-xs"><div class="font-medium text-slate-800">客单价 → F2</div><div class="text-slate-500 mt-0.5">来源：支付金额合计 F2 + 支付人数 F2</div></div>
            </div>
          </section>
          <section class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
            <h2 class="font-semibold text-slate-900">变更记录</h2>
            <ol class="mt-3 space-y-3 text-xs">
              <li class="flex gap-3"><span class="w-2 h-2 mt-1.5 rounded-full bg-amber-500 shrink-0"></span><div><div class="text-slate-800">会员档案模型 F2 → F3</div><div class="text-slate-500">王振宇 · 05-02 · 新增手机号字段</div></div></li>
              <li class="flex gap-3"><span class="w-2 h-2 mt-1.5 rounded-full bg-rose-500 shrink-0"></span><div><div class="text-slate-800">身份证号 F3 → F4</div><div class="text-slate-500">安全负责人 · 04-18</div></div></li>
            </ol>
          </section>
        </aside>
      </div>
    </main>
</template>
