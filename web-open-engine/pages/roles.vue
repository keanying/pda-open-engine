<!--
[INPUT]: UX Pilot 的角色与功能权限设计和工作区交互。
[OUTPUT]: 角色与功能权限页面。
[POS]: PDS 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="px-1">
        <div class="text-xs text-slate-400">PDS 安全中心 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 身份与组织</div>
        <h1 class="text-2xl font-semibold text-slate-900 mt-1">角色与功能权限</h1>
        <p class="text-sm text-slate-500 mt-1">角色决定可以发起哪些操作；数据等级、授权范围和有效期共同约束可用数据。</p>
      </div>
      <div class="grid grid-cols-1 xl:grid-cols-[280px_minmax(0,1fr)] gap-5">
        <aside id="roles" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-3 self-start space-y-1.5">
          <div class="p-3.5 rounded-2xl hover:bg-slate-50"><div class="flex items-center justify-between"><span class="font-medium">普通（只读）</span><span class="text-[11px] text-slate-400">2,104</span></div><div class="text-[11px] text-slate-500 mt-0.5">浏览公共及获准查看的内容</div></div>
          <div class="p-3.5 rounded-2xl bg-brand-500 text-white shadow-md shadow-brand-500/25"><div class="flex items-center justify-between"><span class="font-semibold">数据分析</span><span class="text-[11px] text-white/75">186</span></div><div class="text-[11px] text-white/75 mt-0.5">使用获权数据完成分析</div></div>
          <div class="p-3.5 rounded-2xl hover:bg-slate-50"><div class="flex items-center justify-between"><span class="font-medium">开发</span><span class="text-[11px] text-slate-400">94</span></div><div class="text-[11px] text-slate-500 mt-0.5">建设数据资产和发布服务</div></div>
          <div class="p-3.5 rounded-2xl hover:bg-slate-50"><div class="flex items-center justify-between"><span class="font-medium">管理员</span><span class="text-[11px] text-slate-400">21</span></div><div class="text-[11px] text-slate-500 mt-0.5">职责范围内的日常运营</div></div>
          <div class="p-3.5 rounded-2xl hover:bg-slate-50"><div class="flex items-center justify-between"><span class="font-medium">超级管理员</span><span class="text-[11px] text-slate-400">3</span></div><div class="text-[11px] text-slate-500 mt-0.5">平台全局设置及管理职责分配</div></div>
          <div class="p-3.5 rounded-2xl hover:bg-slate-50"><div class="flex items-center justify-between"><span class="font-medium">权限管理员</span><span class="text-[11px] text-slate-400">6</span></div><div class="text-[11px] text-slate-500 mt-0.5">授权规则、审批、回收、审计核查</div></div>
        </aside>
        <section id="matrix" class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden self-start">
          <div class="flex flex-wrap items-center gap-3 px-6 pt-5 pb-4">
            <div><h2 class="text-lg font-semibold text-slate-900">数据分析</h2><div class="text-xs text-slate-500">186 名成员 · 继承：普通（只读）</div></div>
            <div class="ml-auto flex gap-2"><button class="h-9 px-3 rounded-xl bg-canvas/70 text-xs text-slate-700"><i aria-hidden="true" class="fa-solid fa-user-plus mr-1"></i>成员</button><button class="h-9 px-3 rounded-xl bg-brand-500 text-white text-xs font-medium">保存</button></div>
          </div>
          <div class="overflow-x-auto">
            <table class="w-full text-sm min-w-[720px]">
              <thead><tr class="text-xs text-slate-500 bg-slate-50 border-y border-slate-100 whitespace-nowrap"><th class="font-medium px-6 py-2.5 text-left">菜单 / 功能</th><th class="font-medium px-3 py-2.5">菜单可见</th><th class="font-medium px-3 py-2.5">查看</th><th class="font-medium px-3 py-2.5">新建 / 编辑</th><th class="font-medium px-3 py-2.5">发布 / 审批</th><th class="font-medium px-3 py-2.5">导出申请</th></tr></thead>
              <tbody class="text-center">
                <tr class="bg-canvas/40"><td colspan="6" class="px-6 py-2 text-left text-[11px] font-semibold text-slate-500">PDA 数据平台引擎</td></tr>
                <tr class="border-b border-slate-100"><td class="px-6 py-3 text-left">工作台、搜索、资产目录</td><td><i aria-hidden="true" class="fa-solid fa-square-check text-brand-500"></i></td><td><i aria-hidden="true" class="fa-solid fa-square-check text-brand-500"></i></td><td><span class="text-slate-300">—</span></td><td><span class="text-slate-300">—</span></td><td><span class="text-slate-300">—</span></td></tr>
                <tr class="bg-canvas/40"><td colspan="6" class="px-6 py-2 text-left text-[11px] font-semibold text-slate-500">PDT 标签中心</td></tr>
                <tr class="border-b border-slate-100"><td class="px-6 py-3 text-left">标签目录 / 资产血缘</td><td><i aria-hidden="true" class="fa-solid fa-square-check text-brand-500"></i></td><td><i aria-hidden="true" class="fa-solid fa-square-check text-brand-500"></i></td><td><i aria-hidden="true" class="fa-regular fa-square text-slate-300"></i></td><td><i aria-hidden="true" class="fa-regular fa-square text-slate-300"></i></td><td><span class="text-slate-300">—</span></td></tr>
                <tr class="border-b border-slate-100"><td class="px-6 py-3 text-left">标签定义（草稿）</td><td><i aria-hidden="true" class="fa-solid fa-square-check text-brand-500"></i></td><td><i aria-hidden="true" class="fa-solid fa-square-check text-brand-500"></i></td><td><i aria-hidden="true" class="fa-solid fa-square-check text-brand-500"></i></td><td><i aria-hidden="true" class="fa-regular fa-square text-slate-300"></i></td><td><span class="text-slate-300">—</span></td></tr>
                <tr class="bg-canvas/40"><td colspan="6" class="px-6 py-2 text-left text-[11px] font-semibold text-slate-500">PDQ 即席分析</td></tr>
                <tr class="border-b border-slate-100"><td class="px-6 py-3 text-left">标签 / 模型 / 可视化查询</td><td><i aria-hidden="true" class="fa-solid fa-square-check text-brand-500"></i></td><td><i aria-hidden="true" class="fa-solid fa-square-check text-brand-500"></i></td><td><i aria-hidden="true" class="fa-solid fa-square-check text-brand-500"></i></td><td><span class="text-slate-300">—</span></td><td><i aria-hidden="true" class="fa-solid fa-square-check text-brand-500"></i></td></tr>
                <tr class="border-b border-slate-100"><td class="px-6 py-3 text-left">SQL 工作台</td><td><i aria-hidden="true" class="fa-regular fa-square text-slate-300"></i></td><td><i aria-hidden="true" class="fa-regular fa-square text-slate-300"></i></td><td><i aria-hidden="true" class="fa-regular fa-square text-slate-300"></i></td><td><span class="text-slate-300">—</span></td><td><span class="text-slate-300">—</span></td></tr>
                <tr class="bg-canvas/40"><td colspan="6" class="px-6 py-2 text-left text-[11px] font-semibold text-slate-500">PDD 数据服务</td></tr>
                <tr class="border-b border-slate-100"><td class="px-6 py-3 text-left">API 目录 / 接口文档</td><td><i aria-hidden="true" class="fa-solid fa-square-check text-brand-500"></i></td><td><i aria-hidden="true" class="fa-solid fa-square-check text-brand-500"></i></td><td><i aria-hidden="true" class="fa-regular fa-square text-slate-300"></i></td><td><i aria-hidden="true" class="fa-regular fa-square text-slate-300"></i></td><td><span class="text-slate-300">—</span></td></tr>
                <tr class="bg-canvas/40"><td colspan="6" class="px-6 py-2 text-left text-[11px] font-semibold text-slate-500">PDS 安全中心</td></tr>
                <tr><td class="px-6 py-3 text-left">权限申请 / 我的授权</td><td><i aria-hidden="true" class="fa-solid fa-square-check text-brand-500"></i></td><td><i aria-hidden="true" class="fa-solid fa-square-check text-brand-500"></i></td><td><i aria-hidden="true" class="fa-solid fa-square-check text-brand-500"></i></td><td><i aria-hidden="true" class="fa-solid fa-lock text-slate-300"></i></td><td><span class="text-slate-300">—</span></td></tr>
              </tbody>
            </table>
          </div>
          <div class="m-6 p-4 rounded-2xl bg-brand-50 text-xs text-brand-700 leading-relaxed"><i aria-hidden="true" class="fa-solid fa-circle-info mr-1"></i>功能权限只决定能否发起操作。管理员与超级管理员同样遵守导出审批规则；各级审批人另行配置，不在角色中预设。</div>
        </section>
      </div>
    </main>
</template>
