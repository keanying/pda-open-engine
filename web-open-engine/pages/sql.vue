<!--
[INPUT]: UX Pilot 的SQL工作台设计和工作区交互。
[OUTPUT]: SQL工作台页面。
[POS]: PDQ 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ui } from "../workspace.js"
</script>
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="flex flex-wrap items-end justify-between gap-3 px-1">
        <div>
          <div class="text-xs text-slate-400">PDQ 即席分析 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> SQL 模式 · 面向数据开发人员</div>
          <h1 class="text-2xl font-semibold text-slate-900 mt-1">SQL 工作台</h1>
        </div>
        <span class="text-xs px-3 py-1.5 rounded-full bg-white text-slate-600"><i aria-hidden="true" class="fa-solid fa-lock text-[10px] mr-1 text-brand-500"></i>只读查询 · 遵循 PDS 权限与脱敏规则</span>
      </div>
      <div class="grid grid-cols-1 xl:grid-cols-[240px_minmax(0,1fr)] gap-5">
        <aside id="schema" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-4 self-start text-sm">
          <div class="h-10 px-3 rounded-2xl bg-canvas/70 flex items-center gap-2"><i aria-hidden="true" class="fa-solid fa-magnifying-glass text-xs text-slate-400"></i><span class="text-slate-400">检索模型和字段</span></div>
          <div class="mt-4 space-y-1">
            <div class="flex items-center gap-2 px-2 py-1.5 font-medium"><i aria-hidden="true" class="fa-solid fa-chevron-down text-[9px] text-slate-400 w-3"></i><i aria-hidden="true" class="fa-solid fa-table-cells text-aqua-500 text-xs"></i><span class="font-mono text-[13px]">dwd_order_detail</span></div>
            <div class="ml-6 space-y-0.5 font-mono text-[12px]">
              <div class="flex items-center justify-between px-2 py-1 rounded-lg hover:bg-slate-50"><span>order_id</span><span class="text-[10px] text-slate-400">STRING</span></div>
              <div class="flex items-center justify-between px-2 py-1 rounded-lg hover:bg-slate-50"><span>store_id</span><span class="text-[10px] text-slate-400">STRING</span></div>
              <div class="flex items-center justify-between px-2 py-1 rounded-lg bg-brand-50"><span class="text-brand-700">pay_amt</span><span class="text-[10px] text-slate-400">DECIMAL</span></div>
              <div class="flex items-center justify-between px-2 py-1 rounded-lg hover:bg-slate-50"><span>pay_status</span><span class="text-[10px] text-slate-400">STRING</span></div>
              <div class="flex items-center justify-between px-2 py-1 rounded-lg hover:bg-slate-50"><span>pay_time</span><span class="text-[10px] text-slate-400">TS</span></div>
              <div class="flex items-center justify-between px-2 py-1 rounded-lg text-violet-600"><span>buyer_mobile</span><i aria-hidden="true" class="fa-solid fa-eye-slash text-[10px]"></i></div>
            </div>
            <div class="flex items-center gap-2 px-2 py-1.5 font-medium mt-1"><i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] text-slate-400 w-3"></i><i aria-hidden="true" class="fa-solid fa-table-cells text-aqua-500 text-xs"></i><span class="font-mono text-[13px]">dim_store</span></div>
            <div class="flex items-center gap-2 px-2 py-1.5 font-medium"><i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] text-slate-400 w-3"></i><i aria-hidden="true" class="fa-solid fa-table-cells text-aqua-500 text-xs"></i><span class="font-mono text-[13px]">dim_member</span></div>
            <div class="flex items-center gap-2 px-2 py-1.5 text-slate-400"><i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] w-3"></i><i aria-hidden="true" class="fa-solid fa-lock text-xs"></i><span class="font-mono text-[13px]">dwd_order_receiver</span></div>
          </div>
          <div class="mt-4 p-3 rounded-2xl bg-canvas/50 text-[11px] text-slate-500 leading-relaxed">仅显示你有查询权限的模型；锁定模型需在 PDS 申请。</div>
        </aside>
        <div class="min-w-0 space-y-5">
          <section id="editor" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden">
            <div class="flex flex-wrap items-center gap-2 px-4 pt-4">
              <div class="flex gap-1 text-xs">
                <span class="h-9 px-3 rounded-xl bg-slate-900 text-white flex items-center gap-2 font-mono">复购校验.sql<i aria-hidden="true" class="fa-solid fa-xmark text-[9px] text-slate-400"></i></span>
                <span class="h-9 px-3 rounded-xl bg-canvas/70 text-slate-600 flex items-center gap-2 font-mono">门店日汇总.sql</span>
                <span class="h-9 px-3 rounded-xl bg-coral-50 text-coral-500 flex items-center gap-2 font-mono"><i aria-hidden="true" class="fa-solid fa-circle-exclamation text-[10px]"></i>草稿3.sql</span>
                <button aria-label="添加" class="h-9 w-9 rounded-xl bg-canvas/70 text-slate-500"><i aria-hidden="true" class="fa-solid fa-plus text-xs"></i></button>
              </div>
              <div class="ml-auto flex gap-2">
                <button class="h-9 px-3 rounded-xl bg-canvas/70 text-xs text-slate-700"><i aria-hidden="true" class="fa-solid fa-align-left mr-1"></i>格式化</button>
                <button class="h-9 px-3 rounded-xl bg-canvas/70 text-xs text-slate-700"><i aria-hidden="true" class="fa-regular fa-bookmark mr-1"></i>保存为方案</button>
                <button class="h-9 px-3 rounded-xl bg-canvas/70 text-xs text-slate-400"><i aria-hidden="true" class="fa-solid fa-stop mr-1"></i>取消</button>
                <button class="h-9 px-4 rounded-xl bg-brand-500 text-white text-xs font-semibold shadow-sm shadow-brand-500/30"><i aria-hidden="true" class="fa-solid fa-play mr-1"></i>运行 ⌘↵</button>
              </div>
            </div>
            <div class="m-4 rounded-2xl bg-slate-900 text-slate-200 font-mono text-[13px] leading-7 relative overflow-x-auto">
              <div class="flex min-w-[640px]">
                <div class="py-4 pl-4 pr-3 text-right text-slate-600 select-none">1<br>2<br>3<br>4<br>5<br>6<br>7<br>8<br>9</div>
                <textarea aria-label="SQL" spellcheck="false" class="p-4 bg-transparent w-full min-h-[260px] outline-none" v-model="ui.sql"></textarea>
              </div>
              <div class="absolute left-[480px] top-[150px] w-64 rounded-xl bg-white text-slate-700 shadow-xl text-[12px] font-mono overflow-hidden hidden md:block">
                <div class="px-3 py-2 bg-brand-50 text-brand-700 flex justify-between"><span>pay_time</span><span class="text-[10px] text-slate-400">dwd_order_detail</span></div>
                <div class="px-3 py-2 flex justify-between"><span>pay_amt</span><span class="text-[10px] text-slate-400">DECIMAL</span></div>
                <div class="px-3 py-2 flex justify-between"><span>pay_status</span><span class="text-[10px] text-slate-400">STRING</span></div>
              </div>
            </div>
          </section>
          <section id="result" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden">
            <div class="flex flex-wrap items-center gap-3 px-5 pt-5 pb-4">
              <div class="flex p-1 rounded-xl bg-canvas/70 text-xs"><button class="px-3 h-7 rounded-lg bg-white shadow-sm font-medium">结果</button><button class="px-3 h-7 rounded-lg text-slate-500">消息</button><button class="px-3 h-7 rounded-lg text-slate-500">执行计划</button></div>
              <span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700"><i aria-hidden="true" class="fa-solid fa-circle-check mr-1"></i>成功</span>
              <span class="text-xs text-slate-500">1,284 行 · 1.8s · 扫描 12.8M 行</span>
              <div class="ml-auto flex gap-2">
                <a href="#/results" class="h-9 px-3 rounded-xl bg-brand-50 text-brand-600 text-xs font-medium flex items-center"><i aria-hidden="true" class="fa-solid fa-chart-column mr-1"></i>结果分析</a>
                <a href="#/export" class="h-9 px-3 rounded-xl bg-coral-500 text-white text-xs font-medium flex items-center"><i aria-hidden="true" class="fa-solid fa-file-export mr-1"></i>申请导出</a>
              </div>
            </div>
            <div class="overflow-x-auto">
              <table class="w-full text-sm min-w-[520px] font-mono">
                <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100 font-sans"><th class="font-medium px-5 py-2.5 w-12">#</th><th class="font-medium px-3 py-2.5">store_id</th><th class="font-medium px-5 py-2.5 text-right">repurchase_users</th></tr></thead>
                <tbody class="divide-y divide-slate-100 text-[13px]">
                  <tr><td class="px-5 py-2.5 text-slate-400">1</td><td class="px-3 py-2.5">SH001</td><td class="px-5 py-2.5 text-right">8,412</td></tr>
                  <tr><td class="px-5 py-2.5 text-slate-400">2</td><td class="px-3 py-2.5">HZ014</td><td class="px-5 py-2.5 text-right">6,905</td></tr>
                  <tr><td class="px-5 py-2.5 text-slate-400">3</td><td class="px-3 py-2.5">NJ007</td><td class="px-5 py-2.5 text-right">5,231</td></tr>
                  <tr><td class="px-5 py-2.5 text-slate-400">4</td><td class="px-3 py-2.5">SZ022</td><td class="px-5 py-2.5 text-right">4,876</td></tr>
                </tbody>
              </table>
            </div>
            <div class="px-5 py-3 text-xs text-slate-500 border-t border-slate-100"><i aria-hidden="true" class="fa-solid fa-lightbulb text-amber-500 mr-1"></i>此查询与已发布 SQL 标签「首付后 30 日复购人数」口径一致，可直接用标签查询复用。</div>
          </section>
        </div>
      </div>
    </main>
</template>
