<!--
[INPUT]: Vue 响应式状态与标签预览设计和工作区交互。
[OUTPUT]: 标签预览页面。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ui} from '../workspace'
import {computed} from 'vue'
const dim=computed({get:()=>ui.previewDim||'城市',set:v=>ui.previewDim=v})
</script>
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="px-1">
        <div class="text-xs text-slate-400">PDT 标签中心 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 标签（指标）</div>
        <h1 class="text-2xl font-semibold text-slate-900 mt-1">标签预览</h1>
        <p class="text-sm text-slate-500 mt-1">选取时间范围和维度试算，对比样例、分布和历史趋势。试算结果按你的权限脱敏。</p>
      </div>
      <section id="controls" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-4 flex flex-wrap items-center gap-3">
        <div class="h-11 px-4 rounded-2xl bg-brand-50 flex items-center gap-2 text-sm"><i aria-hidden="true" class="fa-solid fa-tag text-brand-500"></i><span class="font-semibold text-slate-900">支付金额合计</span><span class="text-xs font-mono text-slate-500">v3</span><span class="text-slate-300">vs</span><span class="text-xs font-mono text-coral-500">v4 草稿</span></div>
        <div class="h-11 px-4 rounded-2xl bg-canvas/70 flex items-center gap-2 text-sm font-mono"><i aria-hidden="true" class="fa-regular fa-calendar text-slate-400"></i>05-19 ~ 06-17</div>
<div class="flex flex-wrap gap-1" @click.stop><button v-for="opt in ['城市','门店','渠道']" :key="opt" :class="dim===opt?'primary':'minor'" @click="dim=opt">{{opt}}</button></div>
        <button class="ml-auto h-11 px-5 rounded-2xl bg-brand-500 text-white text-sm font-semibold shadow-sm shadow-brand-500/30"><i aria-hidden="true" class="fa-solid fa-play mr-2"></i>试算</button>
      </section>
      <section id="stats" class="grid grid-cols-2 md:grid-cols-4 gap-4">
        <div class="rounded-[24px] bg-white p-5 shadow-sm shadow-slate-900/[0.04]"><div class="text-sm text-slate-500">结果值（30 日）</div><div class="mt-2 text-2xl font-semibold text-slate-900">¥ 1.82 亿</div><div class="text-xs text-coral-500 mt-0.5">v4 草稿 −2.6%</div></div>
        <div class="rounded-[24px] bg-white p-5 shadow-sm shadow-slate-900/[0.04]"><div class="text-sm text-slate-500">空值率</div><div class="mt-2 text-2xl font-semibold text-slate-900">0.00%</div><div class="text-xs text-emerald-600 mt-0.5">正常</div></div>
        <div class="rounded-[24px] bg-white p-5 shadow-sm shadow-slate-900/[0.04]"><div class="text-sm text-slate-500">异常值</div><div class="mt-2 text-2xl font-semibold text-amber-600">3</div><div class="text-xs text-slate-500 mt-0.5">单日 &gt; 3σ</div></div>
        <div class="rounded-[24px] bg-white p-5 shadow-sm shadow-slate-900/[0.04]"><div class="text-sm text-slate-500">样本行数</div><div class="mt-2 text-2xl font-semibold text-slate-900">12.8M</div><div class="text-xs text-slate-500 mt-0.5">数据截至 06-17</div></div>
      </section>
      <section class="grid grid-cols-1 xl:grid-cols-3 gap-5">
        <div class="xl:col-span-2 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
          <div class="flex items-center justify-between"><h2 class="font-semibold text-slate-900">历史趋势 · 单位万元</h2><div class="flex gap-3 text-xs text-slate-500"><span><span class="inline-block w-2.5 h-2.5 rounded-full bg-brand-500 mr-1"></span>v3 已发布</span><span><span class="inline-block w-2.5 h-2.5 rounded-full bg-coral-500 mr-1"></span>v4 草稿</span></div></div>
          <div id="chart-trend" class="h-[280px] mt-2"></div>
        </div>
        <div class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
          <h2 class="font-semibold text-slate-900">按城市分布 · 万元</h2>
          <div id="chart-dist" class="h-[280px] mt-2"></div>
        </div>
      </section>
      <section id="samples" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden">
        <div class="px-5 pt-5 pb-4 flex items-center justify-between"><h2 class="font-semibold text-slate-900">样例数据</h2><span class="text-xs text-slate-400">仅显示前 5 行</span></div>
        <div class="overflow-x-auto">
          <table class="w-full text-sm min-w-[640px]">
            <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100"><th class="font-medium px-5 py-2.5">城市</th><th class="font-medium px-3 py-2.5">支付日期</th><th class="font-medium px-3 py-2.5 text-right">v3</th><th class="font-medium px-3 py-2.5 text-right">v4 草稿</th><th class="font-medium px-5 py-2.5 text-right">差异</th></tr></thead>
            <tbody class="divide-y divide-slate-100 font-mono text-[13px]">
              <tr><td class="px-5 py-3 font-sans">上海</td><td class="px-3 py-3 text-slate-500">06-17</td><td class="px-3 py-3 text-right">2,318,402.10</td><td class="px-3 py-3 text-right">2,254,880.60</td><td class="px-5 py-3 text-right text-coral-500">−2.7%</td></tr>
              <tr><td class="px-5 py-3 font-sans">杭州</td><td class="px-3 py-3 text-slate-500">06-17</td><td class="px-3 py-3 text-right">1,402,115.30</td><td class="px-3 py-3 text-right">1,371,902.00</td><td class="px-5 py-3 text-right text-coral-500">−2.2%</td></tr>
              <tr><td class="px-5 py-3 font-sans">南京</td><td class="px-3 py-3 text-slate-500">06-17</td><td class="px-3 py-3 text-right">986,240.80</td><td class="px-3 py-3 text-right">962,118.40</td><td class="px-5 py-3 text-right text-coral-500">−2.4%</td></tr>
              <tr><td class="px-5 py-3 font-sans">苏州</td><td class="px-3 py-3 text-slate-500">06-17</td><td class="px-3 py-3 text-right">874,031.50</td><td class="px-3 py-3 text-right">851,377.20</td><td class="px-5 py-3 text-right text-coral-500">−2.6%</td></tr>
            </tbody>
          </table>
        </div>
        <div class="px-5 py-4 text-xs text-slate-500 border-t border-slate-100"><i aria-hidden="true" class="fa-solid fa-circle-info mr-1"></i>v4 草稿剔除优惠券抵扣（coupon_amt），差异属预期；发布前需通知 2 个 API 负责人。</div>
      </section>
    </main>
</template>
