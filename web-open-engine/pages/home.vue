<!--
[INPUT]: UX Pilot 的工作台设计和工作区交互。
[OUTPUT]: 工作台页面。
[POS]: PDA 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ui } from "../workspace.js"
</script>
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 py-6 space-y-6">
      <section id="greeting" class="relative overflow-hidden rounded-[32px] bg-brand-500 text-white px-6 sm:px-8 py-7 flex flex-col xl:flex-row xl:items-center gap-6 xl:justify-between">
        <div class="pointer-events-none absolute -right-10 -bottom-24 w-64 h-64 rounded-full border-[28px] border-white/10"></div>
        <div class="pointer-events-none absolute right-40 -top-16 w-40 h-40 rounded-full bg-white/5"></div>
        <div class="relative">
          <div class="text-xs text-white/70 flex items-center gap-2"><i aria-hidden="true" class="fa-regular fa-calendar"></i>2025 年 6 月 18 日 星期三 · 数据截至 06:00</div>
          <h1 class="mt-2 text-[26px] font-semibold">早上好，<span class="font-bold">林晓</span></h1>
          <p class="text-sm text-white/80 mt-1.5">你有 <span class="font-semibold text-white">2 项申请审批中</span>、<span class="font-semibold text-white">1 个任务失败</span>、<span class="font-semibold text-white">1 项权限 3 日内到期</span>。</p>
        </div>
        <div id="quick-actions" class="relative grid grid-cols-2 sm:flex gap-2">
          <button class="flex items-center justify-center gap-2 h-11 px-4 rounded-2xl bg-white/15 hover:bg-white/25 text-sm text-white"><i aria-hidden="true" class="fa-solid fa-tags text-aqua-400"></i>用标签分析</button>
          <button class="flex items-center justify-center gap-2 h-11 px-4 rounded-2xl bg-white/15 hover:bg-white/25 text-sm text-white"><i aria-hidden="true" class="fa-solid fa-terminal text-aqua-400"></i>新建 SQL 查询</button>
          <button class="flex items-center justify-center gap-2 h-11 px-4 rounded-2xl bg-white/15 hover:bg-white/25 text-sm text-white"><i aria-hidden="true" class="fa-solid fa-key text-coral-400"></i>申请权限</button>
          <button class="flex items-center justify-center gap-2 h-11 px-5 rounded-2xl bg-white hover:bg-brand-50 text-sm text-brand-600 font-semibold shadow-sm"><i aria-hidden="true" class="fa-solid fa-plus"></i>创建 API</button>
        </div>
      </section>
      <section id="module-entries" class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-5 gap-4">
        <a href="#/tags" class="group rounded-[28px] bg-white p-5 shadow-sm shadow-slate-900/[0.04] hover:ring-2 hover:ring-brand-200 transition">
          <div class="flex items-center justify-between"><span class="w-12 h-12 rounded-2xl bg-brand-500 text-white flex items-center justify-center font-mono font-bold text-xs shadow-md shadow-brand-500/30">PDT</span><i aria-hidden="true" class="fa-solid fa-arrow-right text-slate-300 group-hover:text-brand-500"></i></div>
          <div class="mt-4 font-semibold text-slate-900">标签中心</div>
          <div class="text-xs text-slate-500 mt-1">业务域、模型、标签定义与计算、血缘、质量</div>
          <div class="mt-3 text-[11px] text-brand-600">10 项功能 · 审核中 8</div>
        </a>
        <a href="#/analysis" class="group rounded-[28px] bg-white p-5 shadow-sm shadow-slate-900/[0.04] hover:ring-2 hover:ring-brand-200 transition">
          <div class="flex items-center justify-between"><span class="w-12 h-12 rounded-2xl bg-aqua-400 text-white flex items-center justify-center font-mono font-bold text-xs shadow-md shadow-aqua-400/30">PDQ</span><i aria-hidden="true" class="fa-solid fa-arrow-right text-slate-300 group-hover:text-brand-500"></i></div>
          <div class="mt-4 font-semibold text-slate-900">即席分析</div>
          <div class="text-xs text-slate-500 mt-1">SQL / 模型 / 标签三种模式取数、分析与导出</div>
          <div class="mt-3 text-[11px] text-brand-600">10 项功能 · 运行中 2</div>
        </a>
        <a href="#/endpoints" class="group rounded-[28px] bg-white p-5 shadow-sm shadow-slate-900/[0.04] hover:ring-2 hover:ring-brand-200 transition">
          <div class="flex items-center justify-between"><span class="w-12 h-12 rounded-2xl bg-[#5A8DF0] text-white flex items-center justify-center font-mono font-bold text-xs shadow-md shadow-blue-400/30">PDD</span><i aria-hidden="true" class="fa-solid fa-arrow-right text-slate-300 group-hover:text-brand-500"></i></div>
          <div class="mt-4 font-semibold text-slate-900">数据服务</div>
          <div class="text-xs text-slate-500 mt-1">创建、调试、发布 API，订阅、治理与监控</div>
          <div class="mt-3 text-[11px] text-brand-600">11 项功能 · 草稿 1</div>
        </a>
        <a href="#/review" class="group rounded-[28px] bg-white p-5 shadow-sm shadow-slate-900/[0.04] hover:ring-2 hover:ring-brand-200 transition">
          <div class="flex items-center justify-between"><span class="w-12 h-12 rounded-2xl bg-coral-500 text-white flex items-center justify-center font-mono font-bold text-xs shadow-md shadow-coral-500/30">PDS</span><i aria-hidden="true" class="fa-solid fa-arrow-right text-slate-300 group-hover:text-brand-500"></i></div>
          <div class="mt-4 font-semibold text-slate-900">安全中心</div>
          <div class="text-xs text-slate-500 mt-1">认证、分级、授权审批、脱敏、审计与告警</div>
          <div class="mt-3 text-[11px] text-brand-600">15 项功能 · 我的申请 2</div>
        </a>
        <div class="rounded-[28px] bg-white/50 border-2 border-dashed border-slate-300 p-5 text-slate-400">
          <div class="flex items-center justify-between"><span class="w-12 h-12 rounded-2xl bg-slate-200 text-slate-500 flex items-center justify-center font-mono font-bold text-xs">PDK</span><span class="text-[10px] px-2 py-0.5 rounded-full border border-slate-300">首版预留</span></div>
          <div class="mt-4 font-semibold text-slate-500">知识服务</div>
          <div class="text-xs mt-1">业务术语、知识库、分析案例，后续启用</div>
        </div>
      </section>
      <section id="kpis" class="grid grid-cols-2 xl:grid-cols-4 gap-4">
        <div id="kpi-tags" role="link" tabindex="0" @keydown.enter="$event.target.click()" @click="ui.jump('tags')" class="cursor-pointer bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
          <div class="flex items-center justify-between">
            <span class="text-sm text-slate-500">已发布标签</span>
            <span class="w-11 h-11 rounded-2xl bg-brand-500 text-white flex items-center justify-center shadow-md shadow-brand-500/30"><i aria-hidden="true" class="fa-solid fa-tags"></i></span>
          </div>
          <div class="mt-3 text-[28px] font-semibold text-slate-900 tracking-tight">1,284</div>
          <div class="mt-1 text-xs text-slate-500">本周新发布 <span class="text-emerald-600 font-medium">+23</span> · 审核中 8</div>
        </div>
        <div id="kpi-models" role="link" tabindex="0" @keydown.enter="$event.target.click()" @click="ui.jump('models')" class="cursor-pointer bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
          <div class="flex items-center justify-between">
            <span class="text-sm text-slate-500">数据模型</span>
            <span class="w-11 h-11 rounded-2xl bg-aqua-400 text-white flex items-center justify-center shadow-md shadow-aqua-400/30"><i aria-hidden="true" class="fa-solid fa-table-cells"></i></span>
          </div>
          <div class="mt-3 text-[28px] font-semibold text-slate-900 tracking-tight">326</div>
          <div class="mt-1 text-xs text-slate-500">物理表 214 · SQL 71 · 关联 41</div>
        </div>
        <div id="kpi-apis" role="link" tabindex="0" @keydown.enter="$event.target.click()" @click="ui.jump('endpoints')" class="cursor-pointer bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
          <div class="flex items-center justify-between">
            <span class="text-sm text-slate-500">已发布 API</span>
            <span class="w-11 h-11 rounded-2xl bg-[#5A8DF0] text-white flex items-center justify-center shadow-md shadow-blue-400/30"><i aria-hidden="true" class="fa-solid fa-plug"></i></span>
          </div>
          <div class="mt-3 text-[28px] font-semibold text-slate-900 tracking-tight">158</div>
          <div class="mt-1 text-xs text-slate-500">今日调用 <span class="text-slate-700 font-medium">2.41M</span> · 成功率 99.86%</div>
        </div>
        <div id="kpi-todo" role="link" tabindex="0" @keydown.enter="$event.target.click()" @click="ui.jump('approvals')" class="cursor-pointer bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
          <div class="flex items-center justify-between">
            <span class="text-sm text-slate-500">我的待办</span>
            <span class="w-11 h-11 rounded-2xl bg-coral-500 text-white flex items-center justify-center shadow-md shadow-coral-500/30"><i aria-hidden="true" class="fa-solid fa-inbox"></i></span>
          </div>
          <div class="mt-3 text-[28px] font-semibold text-slate-900 tracking-tight">7</div>
          <div class="mt-1 text-xs text-slate-500">待我处理 3 · 我的申请 2 · 到期提醒 2</div>
        </div>
      </section>
      <section id="row-work" class="grid grid-cols-1 xl:grid-cols-3 gap-6">
        <div id="recent-work" class="xl:col-span-2 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04]">
          <div class="flex items-center justify-between px-5 pt-5 pb-3">
            <div>
              <h2 class="font-semibold text-slate-900">继续最近工作</h2>
              <p class="text-xs text-slate-500 mt-0.5">从中断处继续，审批通过后自动回到原方案</p>
            </div>
            <div class="flex text-xs bg-canvas rounded-full p-1" id="recent-tabs">
              <button class="px-3 py-1.5 rounded-full" @click.stop="ui.recent='全部'" :class="ui.recent==='全部'?'bg-white shadow-sm text-slate-800':'text-slate-500'">全部</button>
              <button class="px-3 py-1.5 rounded-full" @click.stop="ui.recent='查询'" :class="ui.recent==='查询'?'bg-white shadow-sm text-slate-800':'text-slate-500'">查询</button>
              <button class="px-3 py-1.5 rounded-full" @click.stop="ui.recent='API 草稿'" :class="ui.recent==='API 草稿'?'bg-white shadow-sm text-slate-800':'text-slate-500'">API 草稿</button>
            </div>
          </div>
          <ul class="divide-y divide-slate-100">
            <li id="recent-1" class="px-5 py-4 flex items-center gap-4 hover:bg-slate-50" v-show="ui.recent==='全部'||ui.recent==='查询'">
              <span class="w-11 h-11 rounded-2xl bg-sky-50 text-sky-600 flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-magnifying-glass-chart"></i></span>
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-2 flex-wrap">
                  <span class="font-medium text-slate-800 truncate">门店支付金额 · 近 30 日</span>
                  <span class="text-[10px] font-mono px-1.5 py-0.5 rounded bg-sky-50 text-sky-700">PDQ · 标签模式</span>
                  <span class="text-[10px] px-1.5 py-0.5 rounded bg-amber-50 text-amber-700 border border-amber-100"><i aria-hidden="true" class="fa-solid fa-hourglass-half mr-1"></i>F2 权限审批中</span>
                </div>
                <div class="text-xs text-slate-500 mt-1 truncate">支付金额合计 v3 · 维度：门店 · 支付日期 2025-05-19 ~ 06-17 · 已保留条件</div>
              </div>
              <div class="hidden sm:block text-xs text-slate-400 shrink-0">10 分钟前</div>
              <button class="shrink-0 h-8 px-3 rounded-xl bg-brand-50 text-xs text-brand-600 font-medium hover:border-brand-500 hover:text-brand-600">继续</button>
            </li>
            <li id="recent-2" class="px-5 py-4 flex items-center gap-4 hover:bg-slate-50" v-show="ui.recent==='全部'||ui.recent==='API 草稿'">
              <span class="w-11 h-11 rounded-2xl bg-emerald-50 text-emerald-600 flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-code"></i></span>
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-2 flex-wrap">
                  <span class="font-medium text-slate-800 truncate">门店销售汇总接口</span>
                  <span class="text-[10px] font-mono px-1.5 py-0.5 rounded bg-emerald-50 text-emerald-700">PDD · 草稿</span>
                  <span class="text-[10px] font-mono px-1.5 py-0.5 rounded bg-slate-100 text-slate-600">POST /sales/store-summary</span>
                </div>
                <div class="text-xs text-slate-500 mt-1 truncate">来源：PDQ 查询方案「门店支付金额」 · 参数 storeIds[] → 门店编号，dateRange → 支付时间</div>
              </div>
              <div class="hidden sm:block text-xs text-slate-400 shrink-0">1 小时前</div>
              <button class="shrink-0 h-8 px-3 rounded-xl bg-brand-50 text-xs text-brand-600 font-medium hover:border-brand-500 hover:text-brand-600">继续</button>
            </li>
            <li id="recent-3" class="px-5 py-4 flex items-center gap-4 hover:bg-slate-50" v-show="ui.recent==='全部'||ui.recent==='查询'">
              <span class="w-11 h-11 rounded-2xl bg-violet-50 text-violet-600 flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-divide"></i></span>
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-2 flex-wrap">
                  <span class="font-medium text-slate-800 truncate">客单价</span>
                  <span class="text-[10px] font-mono px-1.5 py-0.5 rounded bg-violet-50 text-violet-700">PDT · 组合标签</span>
                  <span class="text-[10px] px-1.5 py-0.5 rounded bg-slate-100 text-slate-600">审核中</span>
                </div>
                <div class="text-xs text-slate-500 mt-1 truncate font-mono">支付金额合计 ÷ 支付人数 · 除零返回 NULL</div>
              </div>
              <div class="hidden sm:block text-xs text-slate-400 shrink-0">昨天 17:42</div>
              <button class="shrink-0 h-8 px-3 rounded-xl bg-brand-50 text-xs text-brand-600 font-medium hover:border-brand-500 hover:text-brand-600">查看</button>
            </li>
            <li id="recent-4" class="px-5 py-4 flex items-center gap-4 hover:bg-slate-50" v-show="ui.recent==='全部'||ui.recent==='查询'">
              <span class="w-11 h-11 rounded-2xl bg-sky-50 text-sky-600 flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-terminal"></i></span>
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-2 flex-wrap">
                  <span class="font-medium text-slate-800 truncate">首付后 30 日复购人数校验</span>
                  <span class="text-[10px] font-mono px-1.5 py-0.5 rounded bg-sky-50 text-sky-700">PDQ · SQL 模式</span>
                  <span class="text-[10px] px-1.5 py-0.5 rounded bg-emerald-50 text-emerald-700">成功 · 1.8s</span>
                </div>
                <div class="text-xs text-slate-500 mt-1 truncate font-mono">SELECT store_id, COUNT(DISTINCT user_id) FROM dwd_order_detail …</div>
              </div>
              <div class="hidden sm:block text-xs text-slate-400 shrink-0">昨天 15:10</div>
              <button class="shrink-0 h-8 px-3 rounded-xl bg-brand-50 text-xs text-brand-600 font-medium hover:border-brand-500 hover:text-brand-600">继续</button>
            </li>
            <li id="recent-5" class="px-5 py-4 flex items-center gap-4 hover:bg-slate-50" v-show="ui.recent==='全部'||ui.recent==='查询'">
              <span class="w-11 h-11 rounded-2xl bg-indigo-50 text-indigo-600 flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-diagram-project"></i></span>
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-2 flex-wrap">
                  <span class="font-medium text-slate-800 truncate">订单 × 门店 关联模型</span>
                  <span class="text-[10px] font-mono px-1.5 py-0.5 rounded bg-indigo-50 text-indigo-700">PDT · 关联模型</span>
                  <span class="text-[10px] px-1.5 py-0.5 rounded bg-slate-100 text-slate-600">草稿</span>
                </div>
                <div class="text-xs text-slate-500 mt-1 truncate">主模型：订单明细 · 关联键 store_id · 一对多，需确认重复统计风险</div>
              </div>
              <div class="hidden sm:block text-xs text-slate-400 shrink-0">06-16</div>
              <button class="shrink-0 h-8 px-3 rounded-xl bg-brand-50 text-xs text-brand-600 font-medium hover:border-brand-500 hover:text-brand-600">继续</button>
            </li>
          </ul>
        </div>
        <div id="todos" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] flex flex-col">
          <div class="flex items-center justify-between px-5 pt-5 pb-3">
            <h2 class="font-semibold text-slate-900">待办与提醒</h2>
            <a href="#/approvals" class="text-xs text-brand-600 hover:underline">审批中心 <i aria-hidden="true" class="fa-solid fa-arrow-right text-[10px]"></i></a>
          </div>
          <div class="px-5 space-y-3 pb-5">
            <div id="todo-1" class="p-4 rounded-2xl border border-slate-200">
              <div class="flex items-center justify-between">
                <span class="text-[11px] text-slate-500">我的申请 · 查询权限</span>
                <span class="text-[11px] px-1.5 py-0.5 rounded bg-amber-50 text-amber-700">审批中</span>
              </div>
              <div class="mt-1.5 text-sm font-medium text-slate-800">支付金额合计 <span class="ml-1 text-[10px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span></div>
              <div class="mt-2 flex items-center gap-1.5 text-[11px] text-slate-500">
                <span class="w-1.5 h-1.5 rounded-full bg-emerald-500"></span>已提交
                <span class="w-4 h-px bg-slate-300"></span>
                <span class="w-1.5 h-1.5 rounded-full bg-amber-500 ring-2 ring-amber-100"></span><span class="text-amber-700">数据负责人</span>
                <span class="w-4 h-px bg-slate-300"></span>
                <span class="w-1.5 h-1.5 rounded-full bg-slate-300"></span>生效
              </div>
              <div class="mt-2 text-[11px] text-slate-400">期限 30 日 · 范围：华东区门店</div>
            </div>
            <div id="todo-2" class="p-4 rounded-2xl border border-rose-100 bg-rose-50/40">
              <div class="flex items-center justify-between">
                <span class="text-[11px] text-slate-500">我的申请 · 数据导出</span>
                <span class="text-[11px] px-1.5 py-0.5 rounded bg-rose-100 text-rose-700">已驳回</span>
              </div>
              <div class="mt-1.5 text-sm font-medium text-slate-800">门店订单明细.csv <span class="ml-1 text-[10px] font-semibold px-1.5 py-0.5 rounded bg-amber-100 text-amber-700">F3</span></div>
              <div class="mt-1.5 text-xs text-slate-600 leading-relaxed">“请移除手机号字段，或单独申请明文导出。” — 王振宇</div>
              <button class="mt-2 text-xs text-brand-600 font-medium hover:underline">修改范围后重新提交</button>
            </div>
            <div id="todo-3" class="p-4 rounded-2xl border border-slate-200">
              <div class="flex items-center justify-between">
                <span class="text-[11px] text-slate-500">待我处理 · 标签审核</span>
                <span class="text-[11px] px-1.5 py-0.5 rounded bg-brand-50 text-brand-600">退回修改</span>
              </div>
              <div class="mt-1.5 text-sm font-medium text-slate-800">大额订单（规则标签）</div>
              <div class="mt-1 text-xs text-slate-500">需补充：实付金额 ≥ 1000 元的币种口径</div>
            </div>
            <div id="todo-4" class="p-4 rounded-2xl bg-slate-50 flex items-center gap-3">
              <span class="w-8 h-8 rounded-lg bg-white border border-slate-200 text-rose-500 flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-regular fa-clock text-sm"></i></span>
              <div class="min-w-0 flex-1">
                <div class="text-sm font-medium text-slate-800 truncate">会员手机号 · 脱敏查询</div>
                <div class="text-[11px] text-rose-600">3 日后到期 · 2025-06-21</div>
              </div>
              <button class="text-xs h-7 px-2.5 rounded-md bg-white border border-slate-200 hover:border-brand-500 hover:text-brand-600 shrink-0">续期</button>
            </div>
          </div>
        </div>
      </section>
      <section id="row-tasks" class="grid grid-cols-1 xl:grid-cols-3 gap-6">
        <div id="task-center" class="xl:col-span-2 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04]">
          <div class="flex flex-wrap items-center justify-between gap-3 px-5 pt-5 pb-3">
            <div>
              <h2 class="font-semibold text-slate-900">任务中心</h2>
              <p class="text-xs text-slate-500 mt-0.5">汇总查询、计算与导出任务，失败可前往来源模块处理</p>
            </div>
            <div class="flex flex-wrap gap-1.5 text-[11px]">
              <span class="px-2 py-1 rounded-md bg-slate-100 text-slate-600">排队中 1</span>
              <span class="px-2 py-1 rounded-md bg-sky-50 text-sky-700">运行中 2</span>
              <span class="px-2 py-1 rounded-md bg-emerald-50 text-emerald-700">成功 14</span>
              <span class="px-2 py-1 rounded-md bg-rose-50 text-rose-700">失败 1</span>
              <span class="px-2 py-1 rounded-md bg-slate-50 text-slate-400">已取消 2</span>
            </div>
          </div>
          <div class="overflow-x-auto">
            <table class="w-full text-sm min-w-[640px]">
              <thead>
                <tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100">
                  <th class="font-medium px-5 py-2.5">任务</th>
                  <th class="font-medium px-3 py-2.5">类型</th>
                  <th class="font-medium px-3 py-2.5 w-48">进度</th>
                  <th class="font-medium px-3 py-2.5">提交时间</th>
                  <th class="font-medium px-5 py-2.5 text-right">操作</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-slate-100">
                <tr id="task-1">
                  <td class="px-5 py-3"><div class="font-medium text-slate-800">支付金额合计 · 增量计算</div><div class="text-[11px] text-slate-400 font-mono">T-20250618-0412</div></td>
                  <td class="px-3 py-3"><span class="text-[11px] font-mono px-1.5 py-0.5 rounded bg-violet-50 text-violet-700">PDT 计算</span></td>
                  <td class="px-3 py-3">
                    <div class="flex items-center gap-2"><div class="flex-1 h-1.5 rounded-full bg-slate-100"><div class="h-1.5 rounded-full bg-sky-500 w-[68%]"></div></div><span class="text-xs text-sky-700 w-9 text-right">68%</span></div>
                    <div class="text-[11px] text-slate-400 mt-1">运行中 · 预计 4 分钟</div>
                  </td>
                  <td class="px-3 py-3 text-xs text-slate-500">09:12</td>
                  <td class="px-5 py-3 text-right"><button class="text-xs text-slate-500 hover:text-rose-600">取消</button></td>
                </tr>
                <tr id="task-2" class="bg-rose-50/30">
                  <td class="px-5 py-3"><div class="font-medium text-slate-800">门店 × 品类 支付人数</div><div class="text-[11px] text-rose-600 mt-0.5"><i aria-hidden="true" class="fa-solid fa-circle-exclamation mr-1"></i>关联模型存在一对多，可能重复统计</div></td>
                  <td class="px-3 py-3"><span class="text-[11px] font-mono px-1.5 py-0.5 rounded bg-sky-50 text-sky-700">PDQ 查询</span></td>
                  <td class="px-3 py-3">
                    <div class="flex items-center gap-2"><div class="flex-1 h-1.5 rounded-full bg-slate-100"><div class="h-1.5 rounded-full bg-rose-500 w-[42%]"></div></div><span class="text-xs text-rose-600 w-9 text-right">失败</span></div>
                    <div class="text-[11px] text-slate-400 mt-1">耗时 38s 后中止</div>
                  </td>
                  <td class="px-3 py-3 text-xs text-slate-500">08:47</td>
                  <td class="px-5 py-3 text-right whitespace-nowrap"><button class="text-xs text-brand-600 font-medium hover:underline">去 PDQ 处理</button><span class="mx-1.5 text-slate-200">|</span><button class="text-xs text-slate-500 hover:text-slate-800">重试</button></td>
                </tr>
                <tr id="task-3">
                  <td class="px-5 py-3"><div class="font-medium text-slate-800">华东门店日销售.xlsx</div><div class="text-[11px] text-slate-400">导出 · 12 个字段 · 48,210 行</div></td>
                  <td class="px-3 py-3"><span class="text-[11px] font-mono px-1.5 py-0.5 rounded bg-amber-50 text-amber-700">PDQ 导出</span></td>
                  <td class="px-3 py-3">
                    <div class="flex items-center gap-2"><div class="flex-1 h-1.5 rounded-full bg-slate-100"><div class="h-1.5 rounded-full bg-sky-500 w-[24%]"></div></div><span class="text-xs text-sky-700 w-9 text-right">24%</span></div>
                    <div class="text-[11px] text-slate-400 mt-1">已获批 · 生成中</div>
                  </td>
                  <td class="px-3 py-3 text-xs text-slate-500">08:30</td>
                  <td class="px-5 py-3 text-right"><button class="text-xs text-slate-300 cursor-not-allowed">下载</button></td>
                </tr>
                <tr id="task-4">
                  <td class="px-5 py-3"><div class="font-medium text-slate-800">会员月度活跃 · 模型查询</div><div class="text-[11px] text-slate-400">排在第 2 位</div></td>
                  <td class="px-3 py-3"><span class="text-[11px] font-mono px-1.5 py-0.5 rounded bg-sky-50 text-sky-700">PDQ 查询</span></td>
                  <td class="px-3 py-3">
                    <div class="flex items-center gap-2"><div class="flex-1 h-1.5 rounded-full bg-slate-100"></div><span class="text-xs text-slate-500 w-9 text-right">排队</span></div>
                    <div class="text-[11px] text-slate-400 mt-1">排队中</div>
                  </td>
                  <td class="px-3 py-3 text-xs text-slate-500">08:26</td>
                  <td class="px-5 py-3 text-right"><button class="text-xs text-slate-500 hover:text-rose-600">取消</button></td>
                </tr>
                <tr id="task-5">
                  <td class="px-5 py-3"><div class="font-medium text-slate-800">门店月销售汇总.csv</div><div class="text-[11px] text-slate-400">导出 · 7 日后过期</div></td>
                  <td class="px-3 py-3"><span class="text-[11px] font-mono px-1.5 py-0.5 rounded bg-amber-50 text-amber-700">PDQ 导出</span></td>
                  <td class="px-3 py-3">
                    <div class="flex items-center gap-2"><div class="flex-1 h-1.5 rounded-full bg-emerald-100"><div class="h-1.5 rounded-full bg-emerald-500 w-full"></div></div><span class="text-xs text-emerald-600 w-9 text-right">成功</span></div>
                    <div class="text-[11px] text-slate-400 mt-1">可下载 · 2.4 MB</div>
                  </td>
                  <td class="px-3 py-3 text-xs text-slate-500">昨天</td>
                  <td class="px-5 py-3 text-right"><button class="text-xs text-brand-600 font-medium hover:underline"><i aria-hidden="true" class="fa-solid fa-download mr-1"></i>下载</button></td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
        <div id="messages" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04]">
          <div class="flex items-center justify-between px-5 pt-5 pb-3">
            <h2 class="font-semibold text-slate-900">消息中心</h2>
            <span class="text-xs text-slate-500">5 条未读</span>
          </div>
          <ul class="px-2 pb-3">
            <li id="msg-1" class="flex gap-3 px-3 py-3 rounded-xl hover:bg-slate-50">
              <span class="w-8 h-8 rounded-full bg-emerald-50 text-emerald-600 flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-check text-xs"></i></span>
              <div class="min-w-0 flex-1">
                <div class="text-sm text-slate-800"><span class="font-medium">导出审批已通过</span> · 华东门店日销售</div>
                <div class="text-[11px] text-slate-400 mt-0.5">审批结果 · 08:29</div>
              </div>
              <span class="w-2 h-2 rounded-full bg-brand-500 mt-1.5 shrink-0"></span>
            </li>
            <li id="msg-2" class="flex gap-3 px-3 py-3 rounded-xl hover:bg-slate-50">
              <span class="w-8 h-8 rounded-full bg-amber-50 text-amber-600 flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-code-branch text-xs"></i></span>
              <div class="min-w-0 flex-1">
                <div class="text-sm text-slate-800"><span class="font-medium">资产变更</span> · 订单明细模型 v5 新增字段 coupon_amt</div>
                <div class="text-[11px] text-slate-400 mt-0.5">影响 3 个标签、2 个 API · 07:55</div>
              </div>
              <span class="w-2 h-2 rounded-full bg-brand-500 mt-1.5 shrink-0"></span>
            </li>
            <li id="msg-3" class="flex gap-3 px-3 py-3 rounded-xl hover:bg-slate-50">
              <span class="w-8 h-8 rounded-full bg-rose-50 text-rose-600 flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-triangle-exclamation text-xs"></i></span>
              <div class="min-w-0 flex-1">
                <div class="text-sm text-slate-800"><span class="font-medium">异常通知</span> · 门店销售 API 响应耗时 P95 升至 860ms</div>
                <div class="text-[11px] text-slate-400 mt-0.5">PDD 调用监控 · 07:20</div>
              </div>
              <span class="w-2 h-2 rounded-full bg-brand-500 mt-1.5 shrink-0"></span>
            </li>
            <li id="msg-4" class="flex gap-3 px-3 py-3 rounded-xl hover:bg-slate-50">
              <span class="w-8 h-8 rounded-full bg-slate-100 text-slate-500 flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-regular fa-clock text-xs"></i></span>
              <div class="min-w-0 flex-1">
                <div class="text-sm text-slate-600"><span class="font-medium">权限到期</span> · 会员手机号脱敏查询 3 日后到期</div>
                <div class="text-[11px] text-slate-400 mt-0.5">昨天 18:00</div>
              </div>
            </li>
          </ul>
        </div>
      </section>
      <section id="row-assets" class="grid grid-cols-1 xl:grid-cols-3 gap-6">
        <div id="favorites" class="xl:col-span-2 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04]">
          <div class="flex flex-wrap items-center justify-between gap-3 px-5 pt-5 pb-3">
            <div>
              <h2 class="font-semibold text-slate-900">我的收藏资产</h2>
              <p class="text-xs text-slate-500 mt-0.5">销售业务域 › 订单数据域</p>
            </div>
            <div class="flex items-center gap-3 text-[11px] text-slate-500">
              <span class="flex items-center gap-1"><span class="w-2 h-2 rounded-sm bg-emerald-500"></span>F1 公共</span>
              <span class="flex items-center gap-1"><span class="w-2 h-2 rounded-sm bg-sky-500"></span>F2 受限</span>
              <span class="flex items-center gap-1"><span class="w-2 h-2 rounded-sm bg-amber-500"></span>F3 敏感</span>
              <span class="flex items-center gap-1"><span class="w-2 h-2 rounded-sm bg-rose-500"></span>F4 高敏</span>
            </div>
          </div>
          <div class="overflow-x-auto">
            <table class="w-full text-sm min-w-[680px]">
              <thead>
                <tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100">
                  <th class="font-medium px-5 py-2.5">资产</th>
                  <th class="font-medium px-3 py-2.5">等级</th>
                  <th class="font-medium px-3 py-2.5">口径摘要</th>
                  <th class="font-medium px-3 py-2.5">权限状态</th>
                  <th class="font-medium px-5 py-2.5 text-right">可用操作</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-slate-100">
                <tr id="fav-1">
                  <td class="px-5 py-3"><div class="flex items-center gap-2"><i aria-hidden="true" class="fa-solid fa-tag text-violet-500 text-xs"></i><span class="font-medium text-slate-800">支付金额合计</span></div><div class="text-[11px] text-slate-400 font-mono mt-0.5 whitespace-nowrap">TAG_PAY_AMT_SUM · 统计标签 · v3</div></td>
                  <td class="px-3 py-3"><span class="text-[11px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span></td>
                  <td class="px-3 py-3 text-xs text-slate-600">支付成功订单的实付金额合计</td>
                  <td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-amber-50 text-amber-700">审批中</span></td>
                  <td class="px-5 py-3 text-right whitespace-nowrap"><button class="text-xs text-brand-600 hover:underline">用标签分析</button><span class="mx-1.5 text-slate-200">|</span><button class="text-xs text-brand-600 hover:underline">创建 API</button></td>
                </tr>
                <tr id="fav-2">
                  <td class="px-5 py-3"><div class="flex items-center gap-2"><i aria-hidden="true" class="fa-solid fa-table-cells text-indigo-500 text-xs"></i><span class="font-medium text-slate-800">订单明细模型</span></div><div class="text-[11px] text-slate-400 font-mono mt-0.5 whitespace-nowrap">dwd_order_detail · 物理表模型 · v5</div></td>
                  <td class="px-3 py-3"><span class="text-[11px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span></td>
                  <td class="px-3 py-3 text-xs text-slate-600">每行表示一笔订单，按 T+1 更新</td>
                  <td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700 whitespace-nowrap">已获权 · 至 08-30</span></td>
                  <td class="px-5 py-3 text-right whitespace-nowrap"><button class="text-xs text-brand-600 hover:underline">查询</button><span class="mx-1.5 text-slate-200">|</span><button class="text-xs text-brand-600 hover:underline">血缘</button></td>
                </tr>
                <tr id="fav-3">
                  <td class="px-5 py-3"><div class="flex items-center gap-2"><i aria-hidden="true" class="fa-solid fa-font text-slate-500 text-xs"></i><span class="font-medium text-slate-800">会员手机号</span></div><div class="text-[11px] text-slate-400 font-mono mt-0.5 whitespace-nowrap">member.mobile · 字段</div></td>
                  <td class="px-3 py-3"><span class="text-[11px] font-semibold px-1.5 py-0.5 rounded bg-amber-100 text-amber-700">F3</span></td>
                  <td class="px-3 py-3 text-xs text-slate-600 font-mono">138****6672 <span class="font-sans text-slate-400">· 部分遮盖</span></td>
                  <td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-violet-50 text-violet-700"><i aria-hidden="true" class="fa-solid fa-eye-slash mr-1"></i>仅脱敏</span></td>
                  <td class="px-5 py-3 text-right whitespace-nowrap"><button class="text-xs text-brand-600 hover:underline">申请明文</button></td>
                </tr>
                <tr id="fav-4">
                  <td class="px-5 py-3"><div class="flex items-center gap-2"><i aria-hidden="true" class="fa-solid fa-tag text-violet-500 text-xs"></i><span class="font-medium text-slate-800">门店数</span></div><div class="text-[11px] text-slate-400 font-mono mt-0.5 whitespace-nowrap">TAG_STORE_CNT · 统计标签 · v1</div></td>
                  <td class="px-3 py-3"><span class="text-[11px] font-semibold px-1.5 py-0.5 rounded bg-emerald-100 text-emerald-700">F1</span></td>
                  <td class="px-3 py-3 text-xs text-slate-600">营业状态为正常的门店去重计数</td>
                  <td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100 text-slate-600">公共可查看</span></td>
                  <td class="px-5 py-3 text-right whitespace-nowrap"><button class="text-xs text-brand-600 hover:underline">用标签分析</button></td>
                </tr>
                <tr id="fav-5">
                  <td class="px-5 py-3"><div class="flex items-center gap-2"><i aria-hidden="true" class="fa-solid fa-tag text-violet-500 text-xs"></i><span class="font-medium text-slate-800">会员信用分段</span></div><div class="text-[11px] text-slate-400 font-mono mt-0.5 whitespace-nowrap">TAG_CREDIT_LVL · 规则标签 · v2</div></td>
                  <td class="px-3 py-3"><span class="text-[11px] font-semibold px-1.5 py-0.5 rounded bg-rose-100 text-rose-700">F4</span></td>
                  <td class="px-3 py-3 text-xs text-slate-400">定义可见 · 结果需授权</td>
                  <td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100 text-slate-500"><i aria-hidden="true" class="fa-solid fa-lock mr-1"></i>未获权</span></td>
                  <td class="px-5 py-3 text-right whitespace-nowrap"><button class="text-xs text-rose-600 font-medium hover:underline">申请权限</button></td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
        <div id="operations" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
          <div class="flex items-center justify-between">
            <h2 class="font-semibold text-slate-900">平台运营 · 近 7 日</h2>
            <a href="#/tasks" class="text-xs text-brand-600 hover:underline">详情</a>
          </div>
          <div class="grid grid-cols-2 gap-3 mt-4">
            <div class="rounded-xl bg-slate-50 p-3">
              <div class="text-[11px] text-slate-500">活跃用户</div>
              <div class="text-lg font-semibold text-slate-900 mt-0.5">1,962 <span class="text-[11px] font-medium text-emerald-600">+8.4%</span></div>
            </div>
            <div class="rounded-xl bg-slate-50 p-3">
              <div class="text-[11px] text-slate-500">资产使用率</div>
              <div class="text-lg font-semibold text-slate-900 mt-0.5">71.3% <span class="text-[11px] font-medium text-emerald-600">+2.1</span></div>
            </div>
          </div>
          <div class="mt-5">
            <div class="text-xs font-medium text-slate-500 mb-2.5">热门标签 · 查询人数</div>
            <div class="space-y-2.5">
              <div id="hot-tag-1"><div class="flex justify-between text-xs"><span class="text-slate-700">支付金额合计</span><span class="text-slate-500 font-mono">842</span></div><div class="mt-1 h-1.5 bg-slate-100 rounded-full"><div class="h-1.5 rounded-full bg-violet-500 w-full"></div></div></div>
              <div id="hot-tag-2"><div class="flex justify-between text-xs"><span class="text-slate-700">支付人数</span><span class="text-slate-500 font-mono">716</span></div><div class="mt-1 h-1.5 bg-slate-100 rounded-full"><div class="h-1.5 rounded-full bg-violet-400 w-[85%]"></div></div></div>
              <div id="hot-tag-3"><div class="flex justify-between text-xs"><span class="text-slate-700">客单价</span><span class="text-slate-500 font-mono">503</span></div><div class="mt-1 h-1.5 bg-slate-100 rounded-full"><div class="h-1.5 rounded-full bg-violet-300 w-[60%]"></div></div></div>
            </div>
          </div>
          <div class="mt-5">
            <div class="text-xs font-medium text-slate-500 mb-2.5">热门 API · 调用量</div>
            <div class="space-y-2.5">
              <div id="hot-api-1"><div class="flex justify-between text-xs"><span class="text-slate-700 font-mono truncate pr-2">/sales/store-summary</span><span class="text-slate-500 font-mono">6.2M</span></div><div class="mt-1 h-1.5 bg-slate-100 rounded-full"><div class="h-1.5 rounded-full bg-emerald-500 w-full"></div></div></div>
              <div id="hot-api-2"><div class="flex justify-between text-xs"><span class="text-slate-700 font-mono truncate pr-2">/member/profile-tags</span><span class="text-slate-500 font-mono">4.1M</span></div><div class="mt-1 h-1.5 bg-slate-100 rounded-full"><div class="h-1.5 rounded-full bg-emerald-400 w-[66%]"></div></div></div>
            </div>
          </div>
          <div class="mt-5 p-3 rounded-xl border border-dashed border-slate-300 flex items-center gap-3">
            <i aria-hidden="true" class="fa-solid fa-box-archive text-slate-400"></i>
            <div class="text-xs text-slate-600 flex-1">闲置资产 <span class="font-semibold text-slate-800">37</span> 个 · 30 日无查询或调用</div>
            <a href="#/review" class="text-xs text-brand-600 hover:underline shrink-0">处理</a>
          </div>
        </div>
      </section>
      <footer id="footer" class="pt-2 pb-4 text-[11px] text-slate-400 flex flex-wrap gap-x-4 gap-y-1 justify-between">
        <span>所有等级的数据导出均须审批 · 批准导出不自动解除字段脱敏</span>
        <span>PDA 数据平台引擎 · 规划稿 V1.0</span>
      </footer>
    </main>
</template>
