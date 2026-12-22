<!--
[INPUT]: Vue 响应式状态与平台运营设计和工作区交互。
[OUTPUT]: 平台运营页面。
[POS]: PDA 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed} from 'vue'
import {ui} from '../workspace'
const range=ref('近 30 日'),domain=ref('全部业务域')
const factor=computed(()=>({'近 7 日':.36,'近 30 日':1,'近 90 日':2.1}[range.value])*(domain.value==='全部业务域'?1:domain.value==='销售业务域'?.72:.28))
</script>
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="flex flex-wrap items-end justify-between gap-3 px-1">
        <div>
          <h1 class="text-2xl font-semibold text-slate-900">平台运营</h1>
          <p class="text-sm text-slate-500 mt-1">按时间与业务域统计用户活跃度、资产使用率、热门标签与 API，识别闲置资产。</p>
        </div>
        <div class="flex flex-wrap gap-2">
<div class="flex flex-wrap gap-1" @click.stop><button v-for="opt in ['近 7 日','近 30 日','近 90 日']" :key="opt" :class="range===opt?'primary':'minor'" @click="range=opt">{{opt}}</button></div>

<select class="control" v-model="domain" aria-label="业务域"><option>全部业务域</option><option>销售业务域</option><option>会员业务域</option></select>
          <button class="h-11 px-4 rounded-2xl bg-white text-sm text-brand-600 font-medium"><i aria-hidden="true" class="fa-solid fa-download mr-2"></i>导出报表</button>
        </div>
      </div>
      <section id="kpis" class="grid grid-cols-2 md:grid-cols-3 xl:grid-cols-5 gap-4">
        <div class="rounded-[24px] bg-white p-5 shadow-sm shadow-slate-900/[0.04]"><div class="flex items-center justify-between"><span class="text-sm text-slate-500">活跃用户</span><span class="w-9 h-9 rounded-xl bg-brand-500 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-users text-sm"></i></span></div><div class="mt-3 text-2xl font-semibold text-slate-900">{{Math.round(2846*factor).toLocaleString()}}</div><div class="text-xs text-emerald-600 mt-0.5"><i aria-hidden="true" class="fa-solid fa-arrow-up text-[10px]"></i> 8.4% 环比</div></div>
        <div class="rounded-[24px] bg-white p-5 shadow-sm shadow-slate-900/[0.04]"><div class="flex items-center justify-between"><span class="text-sm text-slate-500">查询人数</span><span class="w-9 h-9 rounded-xl bg-aqua-400 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-magnifying-glass-chart text-sm"></i></span></div><div class="mt-3 text-2xl font-semibold text-slate-900">{{Math.round(1412*factor).toLocaleString()}}</div><div class="text-xs text-emerald-600 mt-0.5"><i aria-hidden="true" class="fa-solid fa-arrow-up text-[10px]"></i> 5.1% 环比</div></div>
        <div class="rounded-[24px] bg-white p-5 shadow-sm shadow-slate-900/[0.04]"><div class="flex items-center justify-between"><span class="text-sm text-slate-500">API 调用量</span><span class="w-9 h-9 rounded-xl bg-[#5A8DF0] text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-plug text-sm"></i></span></div><div class="mt-3 text-2xl font-semibold text-slate-900">{{(68.2*factor).toFixed(1)}}M</div><div class="text-xs text-emerald-600 mt-0.5"><i aria-hidden="true" class="fa-solid fa-arrow-up text-[10px]"></i> 12.7% 环比</div></div>
        <div class="rounded-[24px] bg-white p-5 shadow-sm shadow-slate-900/[0.04]"><div class="flex items-center justify-between"><span class="text-sm text-slate-500">资产使用率</span><span class="w-9 h-9 rounded-xl bg-violet-500 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-chart-pie text-sm"></i></span></div><div class="mt-3 text-2xl font-semibold text-slate-900">{{(65+factor*6.3).toFixed(1)}}%</div><div class="text-xs text-emerald-600 mt-0.5"><i aria-hidden="true" class="fa-solid fa-arrow-up text-[10px]"></i> 2.1 pt</div></div>
        <div class="rounded-[24px] bg-coral-500 text-white p-5 shadow-lg shadow-coral-500/25"><div class="flex items-center justify-between"><span class="text-sm text-white/85">闲置资产</span><span class="w-9 h-9 rounded-xl bg-white text-coral-500 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-box-archive text-sm"></i></span></div><div class="mt-3 text-2xl font-semibold">37</div><div class="text-xs text-white/80 mt-0.5">30 日无查询或调用</div></div>
      </section>
      <section class="grid grid-cols-1 xl:grid-cols-3 gap-5">
        <div id="card-active" class="xl:col-span-2 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
          <div class="flex items-center justify-between">
            <div><h2 class="font-semibold text-slate-900">用户活跃趋势</h2><p class="text-xs text-slate-500 mt-0.5">日活跃用户与查询人数</p></div>
            <div class="flex gap-3 text-xs text-slate-500"><span><span class="inline-block w-2.5 h-2.5 rounded-full bg-brand-500 mr-1"></span>活跃用户</span><span><span class="inline-block w-2.5 h-2.5 rounded-full bg-aqua-400 mr-1"></span>查询人数</span></div>
          </div>
          <div id="chart-active" class="h-[300px] mt-2"></div>
        </div>
        <div id="card-usage" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
          <h2 class="font-semibold text-slate-900">资产使用率 · 业务域</h2>
          <p class="text-xs text-slate-500 mt-0.5">被查询或调用过的资产占比</p>
          <div id="chart-usage" class="h-[300px] mt-2"></div>
        </div>
      </section>
      <section class="grid grid-cols-1 xl:grid-cols-3 gap-5">
        <div id="card-api" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
          <h2 class="font-semibold text-slate-900">API 日调用量</h2>
          <p class="text-xs text-slate-500 mt-0.5">单位：百万次 · 内网服务</p>
          <div id="chart-api" class="h-[260px] mt-2"></div>
        </div>
        <div id="hot-tags" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
          <div class="flex items-center justify-between"><h2 class="font-semibold text-slate-900">热门标签</h2><span class="text-xs text-slate-400">查询人数</span></div>
          <ol class="mt-4 space-y-3.5">
            <li class="flex items-center gap-3"><span class="w-6 h-6 rounded-lg bg-brand-500 text-white text-xs font-semibold flex items-center justify-center">1</span><div class="flex-1 min-w-0"><div class="flex justify-between text-sm"><span class="truncate text-slate-800">支付金额合计</span><span class="font-mono text-slate-500">842</span></div><div class="mt-1 h-1.5 rounded-full bg-slate-100"><div class="h-1.5 rounded-full bg-brand-500 w-full"></div></div></div></li>
            <li class="flex items-center gap-3"><span class="w-6 h-6 rounded-lg bg-brand-200 text-brand-700 text-xs font-semibold flex items-center justify-center">2</span><div class="flex-1 min-w-0"><div class="flex justify-between text-sm"><span class="truncate text-slate-800">支付人数</span><span class="font-mono text-slate-500">716</span></div><div class="mt-1 h-1.5 rounded-full bg-slate-100"><div class="h-1.5 rounded-full bg-brand-500/80 w-[85%]"></div></div></div></li>
            <li class="flex items-center gap-3"><span class="w-6 h-6 rounded-lg bg-brand-100 text-brand-700 text-xs font-semibold flex items-center justify-center">3</span><div class="flex-1 min-w-0"><div class="flex justify-between text-sm"><span class="truncate text-slate-800">会员活跃天数</span><span class="font-mono text-slate-500">588</span></div><div class="mt-1 h-1.5 rounded-full bg-slate-100"><div class="h-1.5 rounded-full bg-brand-500/60 w-[70%]"></div></div></div></li>
            <li class="flex items-center gap-3"><span class="w-6 h-6 rounded-lg bg-slate-100 text-slate-500 text-xs font-semibold flex items-center justify-center">4</span><div class="flex-1 min-w-0"><div class="flex justify-between text-sm"><span class="truncate text-slate-800">客单价</span><span class="font-mono text-slate-500">503</span></div><div class="mt-1 h-1.5 rounded-full bg-slate-100"><div class="h-1.5 rounded-full bg-brand-500/50 w-[60%]"></div></div></div></li>
            <li class="flex items-center gap-3"><span class="w-6 h-6 rounded-lg bg-slate-100 text-slate-500 text-xs font-semibold flex items-center justify-center">5</span><div class="flex-1 min-w-0"><div class="flex justify-between text-sm"><span class="truncate text-slate-800">商品动销率</span><span class="font-mono text-slate-500">391</span></div><div class="mt-1 h-1.5 rounded-full bg-slate-100"><div class="h-1.5 rounded-full bg-brand-500/40 w-[46%]"></div></div></div></li>
          </ol>
        </div>
        <div id="hot-apis" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
          <div class="flex items-center justify-between"><h2 class="font-semibold text-slate-900">热门 API</h2><span class="text-xs text-slate-400">调用量 · 成功率</span></div>
          <ul class="mt-4 space-y-3">
            <li class="flex items-center gap-3 p-3 rounded-2xl bg-canvas/50"><span class="text-[10px] font-bold font-mono px-1.5 py-1 rounded-lg bg-coral-500 text-white">POST</span><div class="min-w-0 flex-1"><div class="text-[13px] font-mono text-slate-800 truncate">/sales/store-daily</div><div class="text-[11px] text-slate-500">22.4M · 99.92%</div></div></li>
            <li class="flex items-center gap-3 p-3 rounded-2xl bg-canvas/50"><span class="text-[10px] font-bold font-mono px-1.5 py-1 rounded-lg bg-coral-500 text-white">POST</span><div class="min-w-0 flex-1"><div class="text-[13px] font-mono text-slate-800 truncate">/member/profile-tags</div><div class="text-[11px] text-slate-500">15.1M · 99.87%</div></div></li>
            <li class="flex items-center gap-3 p-3 rounded-2xl bg-canvas/50"><span class="text-[10px] font-bold font-mono px-1.5 py-1 rounded-lg bg-aqua-500 text-white">GET</span><div class="min-w-0 flex-1"><div class="text-[13px] font-mono text-slate-800 truncate">/order/status</div><div class="text-[11px] text-slate-500">11.8M · 99.98%</div></div></li>
            <li class="flex items-center gap-3 p-3 rounded-2xl bg-canvas/50"><span class="text-[10px] font-bold font-mono px-1.5 py-1 rounded-lg bg-aqua-500 text-white">GET</span><div class="min-w-0 flex-1"><div class="text-[13px] font-mono text-slate-800 truncate">/goods/sell-through</div><div class="text-[11px] text-slate-500">6.3M · <span class="text-coral-500">98.41%</span></div></div></li>
          </ul>
        </div>
      </section>
      <section id="idle-assets" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden">
        <div class="flex flex-wrap items-center justify-between gap-3 px-5 pt-5 pb-4">
          <div><h2 class="font-semibold text-slate-900">闲置资产</h2><p class="text-xs text-slate-500 mt-0.5">30 日内无查询、无 API 调用的已发布资产</p></div>
          <button class="h-9 px-3 rounded-xl bg-brand-50 text-brand-600 text-xs font-medium"><i aria-hidden="true" class="fa-regular fa-paper-plane mr-1"></i>批量通知负责人</button>
        </div>
        <div class="overflow-x-auto">
          <table class="w-full text-sm min-w-[720px]">
            <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100 whitespace-nowrap"><th class="font-medium px-5 py-2.5">资产</th><th class="font-medium px-3 py-2.5">业务域</th><th class="font-medium px-3 py-2.5">负责人</th><th class="font-medium px-3 py-2.5">最近使用</th><th class="font-medium px-3 py-2.5">下游引用</th><th class="font-medium px-5 py-2.5 text-right">建议</th></tr></thead>
            <tbody class="divide-y divide-slate-100">
              <tr><td class="px-5 py-3"><div class="font-medium text-slate-800">门店坪效（旧）</div><div class="text-[11px] font-mono text-slate-400">TAG_STORE_AREA_EFF · 组合标签</div></td><td class="px-3 py-3 text-xs text-slate-600">销售 › 门店</td><td class="px-3 py-3 text-xs text-slate-600">王振宇</td><td class="px-3 py-3 text-xs text-slate-500">94 天前</td><td class="px-3 py-3 text-xs text-slate-500">0</td><td class="px-5 py-3 text-right"><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100 text-slate-600">建议归档</span></td></tr>
              <tr><td class="px-5 py-3"><div class="font-medium text-slate-800">商品库存快照模型</div><div class="text-[11px] font-mono text-slate-400">ods_stock_snapshot · 物理表模型</div></td><td class="px-3 py-3 text-xs text-slate-600">供应链 › 库存</td><td class="px-3 py-3 text-xs text-slate-600">何嘉豪</td><td class="px-3 py-3 text-xs text-slate-500">41 天前</td><td class="px-3 py-3 text-xs text-slate-500">2 标签</td><td class="px-5 py-3 text-right"><span class="text-[11px] px-2 py-0.5 rounded-full bg-amber-50 text-amber-700">通知负责人</span></td></tr>
              <tr><td class="px-5 py-3"><div class="font-medium text-slate-800">会员积分流水接口</div><div class="text-[11px] font-mono text-slate-400">GET /member/points-log · v1</div></td><td class="px-3 py-3 text-xs text-slate-600">会员 › 会员行为</td><td class="px-3 py-3 text-xs text-slate-600">周雨桐</td><td class="px-3 py-3 text-xs text-slate-500">36 天前</td><td class="px-3 py-3 text-xs text-slate-500">1 应用订阅</td><td class="px-5 py-3 text-right"><span class="text-[11px] px-2 py-0.5 rounded-full bg-coral-50 text-coral-500">建议下线</span></td></tr>
            </tbody>
          </table>
        </div>
      </section>
    </main>
</template>
