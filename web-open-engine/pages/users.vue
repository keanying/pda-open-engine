<!--
[INPUT]: UX Pilot 的组织与用户设计和工作区交互。
[OUTPUT]: 组织与用户页面。
[POS]: PDS 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="flex flex-wrap items-end justify-between gap-3 px-1">
        <div>
          <div class="text-xs text-slate-400">PDS 安全中心 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 身份与组织</div>
          <h1 class="text-2xl font-semibold text-slate-900 mt-1">组织与用户</h1>
          <p class="text-sm text-slate-500 mt-1">维护组织、部门、成员和账号状态。组织架构与统一身份平台每日同步。</p>
        </div>
        <button class="h-10 px-4 rounded-2xl bg-white text-sm text-slate-700"><i aria-hidden="true" class="fa-solid fa-arrows-rotate mr-2 text-brand-500"></i>立即同步</button>
      </div>
      <div class="grid grid-cols-1 xl:grid-cols-[260px_minmax(0,1fr)] gap-5">
        <aside id="org-tree" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-4 self-start text-sm">
          <div class="flex items-center gap-2 px-2 py-2 font-semibold"><i aria-hidden="true" class="fa-solid fa-chevron-down text-[9px] text-slate-400 w-3"></i><i aria-hidden="true" class="fa-solid fa-building text-brand-500 text-xs"></i>集团总部<span class="ml-auto text-[11px] text-slate-400 font-normal">2,846</span></div>
          <div class="ml-4 border-l border-slate-200 pl-2 space-y-0.5">
            <div class="flex items-center gap-2 px-2 py-2 font-medium"><i aria-hidden="true" class="fa-solid fa-chevron-down text-[9px] text-slate-400 w-3"></i>数据中心<span class="ml-auto text-[11px] text-slate-400 font-normal">64</span></div>
            <div class="ml-4 space-y-0.5">
              <div class="flex items-center gap-2 px-3 py-2 rounded-xl bg-brand-500 text-white font-medium">销售数据组<span class="ml-auto text-[11px]">14</span></div>
              <div class="flex items-center gap-2 px-3 py-2 rounded-xl hover:bg-slate-50 text-slate-600">会员数据组<span class="ml-auto text-[11px] text-slate-400">12</span></div>
              <div class="flex items-center gap-2 px-3 py-2 rounded-xl hover:bg-slate-50 text-slate-600">数据安全组<span class="ml-auto text-[11px] text-slate-400">6</span></div>
            </div>
            <div class="flex items-center gap-2 px-2 py-2 text-slate-600"><i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] text-slate-400 w-3"></i>华东运营部<span class="ml-auto text-[11px] text-slate-400">420</span></div>
            <div class="flex items-center gap-2 px-2 py-2 text-slate-600"><i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] text-slate-400 w-3"></i>会员运营部<span class="ml-auto text-[11px] text-slate-400">86</span></div>
            <div class="flex items-center gap-2 px-2 py-2 text-slate-600"><i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] text-slate-400 w-3"></i>风控部<span class="ml-auto text-[11px] text-slate-400">38</span></div>
          </div>
        </aside>
        <section id="members" class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden self-start">
          <div class="flex flex-wrap items-center gap-4 px-6 pt-5 pb-4">
            <div><h2 class="text-lg font-semibold text-slate-900">销售数据组</h2><div class="text-xs text-slate-500">集团总部 › 数据中心 · 负责人 王振宇 · 14 人</div></div>
            <div class="ml-auto flex gap-2"><div class="h-9 px-3 rounded-xl bg-canvas/70 flex items-center gap-2 w-48"><i aria-hidden="true" class="fa-solid fa-magnifying-glass text-[11px] text-slate-400"></i><span class="text-xs text-slate-400">姓名或工号</span></div><button class="h-9 px-3 rounded-xl bg-brand-500 text-white text-xs font-medium"><i aria-hidden="true" class="fa-solid fa-user-plus mr-1"></i>添加成员</button></div>
          </div>
          <div class="overflow-x-auto">
            <table class="w-full text-sm min-w-[820px]">
              <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100 whitespace-nowrap"><th class="font-medium px-6 py-2.5">成员</th><th class="font-medium px-3 py-2.5">工号</th><th class="font-medium px-3 py-2.5">角色</th><th class="font-medium px-3 py-2.5">在职状态</th><th class="font-medium px-3 py-2.5">账号</th><th class="font-medium px-3 py-2.5">最近登录</th><th class="font-medium px-6 py-2.5 text-right">操作</th></tr></thead>
              <tbody class="divide-y divide-slate-100 whitespace-nowrap">
                <tr><td class="px-6 py-3"><div class="flex items-center gap-3"><span class="w-8 h-8 rounded-full object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span><span class="font-medium">王振宇</span></div></td><td class="px-3 py-3 font-mono text-xs">E10231</td><td class="px-3 py-3"><div class="flex gap-1"><span class="text-[10px] px-1.5 py-0.5 rounded bg-coral-50 text-coral-500">权限管理员</span><span class="text-[10px] px-1.5 py-0.5 rounded bg-brand-50 text-brand-600">管理员</span></div></td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">在职</span></td><td class="px-3 py-3"><span class="inline-block w-9 h-5 rounded-full bg-brand-500 relative"><span class="absolute right-0.5 top-0.5 w-4 h-4 rounded-full bg-white"></span></span></td><td class="px-3 py-3 text-xs text-slate-500">刚刚</td><td class="px-6 py-3 text-right"><button class="text-xs text-brand-600">查看权限</button></td></tr>
                <tr><td class="px-6 py-3"><div class="flex items-center gap-3"><span class="w-8 h-8 rounded-full object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span><span class="font-medium">林晓</span></div></td><td class="px-3 py-3 font-mono text-xs">E11804</td><td class="px-3 py-3"><span class="text-[10px] px-1.5 py-0.5 rounded bg-aqua-50 text-aqua-500">开发</span></td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">在职</span></td><td class="px-3 py-3"><span class="inline-block w-9 h-5 rounded-full bg-brand-500 relative"><span class="absolute right-0.5 top-0.5 w-4 h-4 rounded-full bg-white"></span></span></td><td class="px-3 py-3 text-xs text-slate-500">08:21</td><td class="px-6 py-3 text-right"><button class="text-xs text-brand-600">查看权限</button></td></tr>
                <tr><td class="px-6 py-3"><div class="flex items-center gap-3"><span class="w-8 h-8 rounded-full object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span><span class="font-medium">何嘉豪</span></div></td><td class="px-3 py-3 font-mono text-xs">E12077</td><td class="px-3 py-3"><span class="text-[10px] px-1.5 py-0.5 rounded bg-aqua-50 text-aqua-500">开发</span></td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">在职</span></td><td class="px-3 py-3"><span class="inline-block w-9 h-5 rounded-full bg-brand-500 relative"><span class="absolute right-0.5 top-0.5 w-4 h-4 rounded-full bg-white"></span></span></td><td class="px-3 py-3 text-xs text-slate-500">昨天</td><td class="px-6 py-3 text-right"><button class="text-xs text-brand-600">查看权限</button></td></tr>
                <tr class="bg-amber-50/40"><td class="px-6 py-3"><div class="flex items-center gap-3"><span class="w-8 h-8 rounded-full object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span><span class="font-medium">刘建国</span></div></td><td class="px-3 py-3 font-mono text-xs">E08312</td><td class="px-3 py-3"><span class="text-[10px] px-1.5 py-0.5 rounded bg-sky-50 text-sky-700">数据分析</span></td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-amber-50 text-amber-700">离职中 · 06-30</span></td><td class="px-3 py-3"><span class="inline-block w-9 h-5 rounded-full bg-brand-500 relative"><span class="absolute right-0.5 top-0.5 w-4 h-4 rounded-full bg-white"></span></span></td><td class="px-3 py-3 text-xs text-slate-500">06-16</td><td class="px-6 py-3 text-right"><a href="#/revoke" class="text-xs text-coral-500 font-medium">回收 9 项授权</a></td></tr>
                <tr class="text-slate-400"><td class="px-6 py-3"><div class="flex items-center gap-3"><span class="w-8 h-8 rounded-full bg-slate-200 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span><span class="font-medium">ext_ops02</span></div></td><td class="px-3 py-3 font-mono text-xs">X00412</td><td class="px-3 py-3"><span class="text-[10px] px-1.5 py-0.5 rounded bg-slate-100">普通（只读）</span></td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100">外包</span></td><td class="px-3 py-3"><span class="inline-block w-9 h-5 rounded-full bg-slate-200 relative"><span class="absolute left-0.5 top-0.5 w-4 h-4 rounded-full bg-white"></span></span></td><td class="px-3 py-3 text-xs">昨天</td><td class="px-6 py-3 text-right"><button class="text-xs">启用</button></td></tr>
              </tbody>
            </table>
          </div>
          <div class="px-6 py-4 text-xs text-slate-500 border-t border-slate-100"><i aria-hidden="true" class="fa-solid fa-circle-info mr-1"></i>成员离职或停用账号时，自动触发其全部授权的离职回收，并通知相关数据负责人。</div>
        </section>
      </div>
    </main>
</template>
