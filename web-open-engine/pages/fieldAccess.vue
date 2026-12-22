<!--
[INPUT]: UX Pilot 的字段权限设计和工作区交互。
[OUTPUT]: 字段权限页面。
[POS]: PDS 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="flex flex-wrap items-end justify-between gap-3 px-1">
        <div>
          <div class="text-xs text-slate-400">PDS 安全中心 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 数据权限</div>
          <h1 class="text-2xl font-semibold text-slate-900 mt-1">字段权限</h1>
          <p class="text-sm text-slate-500 mt-1">分开控制可见、查询、明文、脱敏和导出。能查询脱敏手机号，不代表可明文导出或发布为 API。</p>
        </div>
        <div class="flex gap-2 text-sm">
          <span class="h-10 px-4 rounded-2xl bg-white flex items-center gap-2">会员档案模型 <span class="text-[10px] font-semibold px-1.5 rounded bg-amber-100 text-amber-700">F3</span><i aria-hidden="true" class="fa-solid fa-chevron-down text-[10px] text-slate-400"></i></span>
          <span class="h-10 px-4 rounded-2xl bg-white flex items-center gap-2">角色：数据分析<i aria-hidden="true" class="fa-solid fa-chevron-down text-[10px] text-slate-400"></i></span>
        </div>
      </div>
      <div class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_320px] gap-5">
        <section id="field-matrix" class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden self-start">
          <div class="overflow-x-auto">
            <table class="w-full text-sm min-w-[760px]">
              <thead><tr class="text-xs text-slate-500 bg-slate-50 border-b border-slate-100 whitespace-nowrap"><th class="font-medium px-6 py-3 text-left">字段</th><th class="font-medium px-3 py-3">等级</th><th class="font-medium px-3 py-3">可见</th><th class="font-medium px-3 py-3">查询</th><th class="font-medium px-3 py-3">明文</th><th class="font-medium px-3 py-3 text-left">展示方式</th><th class="font-medium px-6 py-3">导出</th></tr></thead>
              <tbody class="divide-y divide-slate-100 text-center whitespace-nowrap">
                <tr><td class="px-6 py-3.5 text-left"><div class="font-mono text-[13px]">member_id</div><div class="text-[11px] text-slate-400">会员编号</div></td><td class="px-3"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-emerald-100 text-emerald-700">F1</span></td><td class="px-3"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500"></i></td><td class="px-3"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500"></i></td><td class="px-3"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500"></i></td><td class="px-3 text-left text-xs text-slate-600">明文</td><td class="px-6"><span class="text-[10px] px-1.5 py-0.5 rounded bg-amber-50 text-amber-700">需审批</span></td></tr>
                <tr class="bg-violet-50/40"><td class="px-6 py-3.5 text-left"><div class="font-mono text-[13px]">mobile</div><div class="text-[11px] text-slate-400">手机号</div></td><td class="px-3"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-amber-100 text-amber-700">F3</span></td><td class="px-3"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500"></i></td><td class="px-3"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500"></i></td><td class="px-3"><i aria-hidden="true" class="fa-regular fa-circle text-slate-300"></i></td><td class="px-3 text-left text-xs"><span class="px-2 py-0.5 rounded-full bg-violet-100 text-violet-700">部分遮盖</span> <span class="font-mono text-violet-600 ml-1">138****6672</span></td><td class="px-6"><span class="text-[10px] px-1.5 py-0.5 rounded bg-amber-50 text-amber-700">需审批 · 保持脱敏</span></td></tr>
                <tr class="bg-rose-50/40"><td class="px-6 py-3.5 text-left"><div class="font-mono text-[13px]">id_card</div><div class="text-[11px] text-slate-400">身份证号</div></td><td class="px-3"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-rose-100 text-rose-700">F4</span></td><td class="px-3"><i aria-hidden="true" class="fa-regular fa-circle text-slate-300"></i></td><td class="px-3"><i aria-hidden="true" class="fa-solid fa-lock text-slate-300"></i></td><td class="px-3"><i aria-hidden="true" class="fa-solid fa-lock text-slate-300"></i></td><td class="px-3 text-left text-xs text-slate-500">不返回</td><td class="px-6"><span class="text-[10px] px-1.5 py-0.5 rounded bg-rose-50 text-rose-600">禁止</span></td></tr>
                <tr><td class="px-6 py-3.5 text-left"><div class="font-mono text-[13px]">level</div><div class="text-[11px] text-slate-400">会员等级</div></td><td class="px-3"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span></td><td class="px-3"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500"></i></td><td class="px-3"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500"></i></td><td class="px-3"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500"></i></td><td class="px-3 text-left text-xs text-slate-600">明文</td><td class="px-6"><span class="text-[10px] px-1.5 py-0.5 rounded bg-amber-50 text-amber-700">需审批</span></td></tr>
                <tr><td class="px-6 py-3.5 text-left"><div class="font-mono text-[13px]">birthday</div><div class="text-[11px] text-slate-400">生日</div></td><td class="px-3"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-amber-100 text-amber-700">F3</span></td><td class="px-3"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500"></i></td><td class="px-3"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500"></i></td><td class="px-3"><i aria-hidden="true" class="fa-regular fa-circle text-slate-300"></i></td><td class="px-3 text-left text-xs"><span class="px-2 py-0.5 rounded-full bg-violet-100 text-violet-700">替换</span> <span class="font-mono text-violet-600 ml-1">1990-**-**</span></td><td class="px-6"><span class="text-[10px] px-1.5 py-0.5 rounded bg-amber-50 text-amber-700">需审批</span></td></tr>
                <tr><td class="px-6 py-3.5 text-left"><div class="font-mono text-[13px]">reg_channel</div><div class="text-[11px] text-slate-400">注册渠道</div></td><td class="px-3"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-emerald-100 text-emerald-700">F1</span></td><td class="px-3"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500"></i></td><td class="px-3"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500"></i></td><td class="px-3"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500"></i></td><td class="px-3 text-left text-xs text-slate-600">明文</td><td class="px-6"><span class="text-[10px] px-1.5 py-0.5 rounded bg-amber-50 text-amber-700">需审批</span></td></tr>
              </tbody>
            </table>
          </div>
        </section>
        <aside class="space-y-5 self-start">
          <section class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
            <h2 class="font-semibold text-slate-900">例外授权</h2>
            <div class="mt-3 space-y-2">
              <div class="p-3 rounded-2xl bg-amber-50 text-xs"><div class="flex items-center justify-between"><span class="font-medium text-slate-800">周雨桐 · mobile 明文</span><span class="text-amber-700">7 日</span></div><div class="text-slate-500 mt-1">会员回访核对 · 至 06-25 · AP-0093</div></div>
              <div class="p-3 rounded-2xl bg-canvas/50 text-xs"><div class="flex items-center justify-between"><span class="font-medium text-slate-800">客服质检组 · birthday 明文</span><span class="text-slate-500">30 日</span></div><div class="text-slate-500 mt-1">生日权益核验 · 至 07-10</div></div>
            </div>
          </section>
          <section class="rounded-[28px] bg-brand-500 text-white p-5 shadow-lg shadow-brand-500/25">
            <h2 class="font-semibold">六项权限分别判断</h2>
            <div class="mt-3 grid grid-cols-3 gap-2 text-[11px] text-center">
              <span class="py-2 rounded-xl bg-white/15">查看</span><span class="py-2 rounded-xl bg-white/15">查询</span><span class="py-2 rounded-xl bg-white/15">明文</span>
              <span class="py-2 rounded-xl bg-white/15">导出</span><span class="py-2 rounded-xl bg-white/15">API 发布</span><span class="py-2 rounded-xl bg-white/15">API 调用</span>
            </div>
          </section>
        </aside>
      </div>
    </main>
</template>
