<!--
[INPUT]: Vue 响应式状态与聚合分析设计和工作区交互。
[OUTPUT]: 聚合分析页面。
[POS]: PDQ 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed} from 'vue'
import {ui} from '../workspace'
const fields=['order_id','coupon_amt','pay_amount']
</script>
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="flex flex-wrap items-end justify-between gap-3 px-1">
        <div>
          <div class="text-xs text-slate-400">PDQ 即席分析 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 分析</div>
          <h1 class="text-2xl font-semibold text-slate-900 mt-1">聚合分析</h1>
          <p class="text-sm text-slate-500 mt-1">对模型字段求和、计数、去重、平均和分组统计；已发布标签沿用原口径，避免重复聚合。</p>
        </div>
        <button class="h-10 px-5 rounded-2xl bg-brand-500 text-white text-sm font-semibold shadow-sm shadow-brand-500/30"><i aria-hidden="true" class="fa-solid fa-play mr-2"></i>计算</button>
      </div>
      <section id="measures" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-6">
        <div class="flex items-center justify-between"><h2 class="font-semibold text-slate-900">度量</h2><span class="text-xs text-slate-400">来源：订单明细模型 v5</span></div>
        <div class="mt-4 space-y-3">
<div v-for="(m,i) in ui.measures" :key="i" class="flex items-center flex-wrap gap-3" @click.stop><select v-model="m.field" class="control" aria-label="度量字段"><option v-for="f in fields" :key="f">{{f}}</option></select><button v-for="op in ['求和','计数','去重计数','平均']" :key="op" :class="op===m.op?'primary':'minor'" @click="m.op=op">{{op}}</button><button class="text-rose-600" @click="ui.measures.splice(i,1)">删除</button></div><button class="minor" @click.stop="ui.measures.push({field:'pay_amount',op:'求和'})">＋ 添加度量</button>

        </div>
        <div class="mt-5 flex flex-wrap items-center gap-2">
          <span class="text-xs text-slate-500 mr-1">分组</span>
          <span class="h-9 px-3 rounded-xl bg-aqua-50 text-sm flex items-center">城市</span>
          <span class="h-9 px-3 rounded-xl border border-dashed border-slate-300 text-xs text-slate-400 flex items-center">+ 维度</span>
          <span class="ml-auto text-[11px] px-2.5 py-1 rounded-full bg-amber-50 text-amber-700"><i aria-hidden="true" class="fa-solid fa-triangle-exclamation mr-1"></i>对「支付人数」求和会导致跨城市重复计数，已自动禁用</span>
        </div>
      </section>
      <div class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_420px] gap-5">
        <section class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
          <div class="flex items-center justify-between"><h2 class="font-semibold text-slate-900">按城市对比</h2><div class="flex gap-3 text-xs text-slate-500"><span><span class="inline-block w-2.5 h-2.5 rounded-sm bg-brand-500 mr-1"></span>订单量</span><span><span class="inline-block w-2.5 h-2.5 rounded-sm bg-aqua-400 mr-1"></span>支付人数</span></div></div>
          <div id="chart-agg" class="h-[300px] mt-2"></div>
        </section>
        <section class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden">
          <div class="px-5 pt-5 pb-4"><h2 class="font-semibold text-slate-900">结果</h2></div>
          <table class="w-full text-sm">
            <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100"><th class="font-medium px-5 py-2.5">城市</th><th class="font-medium px-3 py-2.5 text-right">订单量</th><th class="font-medium px-3 py-2.5 text-right">券抵扣额</th><th class="font-medium px-5 py-2.5 text-right">支付人数</th></tr></thead>
            <tbody class="divide-y divide-slate-100 font-mono text-[13px]">
              <tr><td class="px-5 py-2.5 font-sans">上海</td><td class="px-3 py-2.5 text-right">186,420</td><td class="px-3 py-2.5 text-right">1.28M</td><td class="px-5 py-2.5 text-right">121,904</td></tr>
              <tr><td class="px-5 py-2.5 font-sans">杭州</td><td class="px-3 py-2.5 text-right">114,233</td><td class="px-3 py-2.5 text-right">0.81M</td><td class="px-5 py-2.5 text-right">76,018</td></tr>
              <tr><td class="px-5 py-2.5 font-sans">南京</td><td class="px-3 py-2.5 text-right">80,914</td><td class="px-3 py-2.5 text-right">0.57M</td><td class="px-5 py-2.5 text-right">55,320</td></tr>
              <tr><td class="px-5 py-2.5 font-sans">苏州</td><td class="px-3 py-2.5 text-right">71,507</td><td class="px-3 py-2.5 text-right">0.49M</td><td class="px-5 py-2.5 text-right">48,661</td></tr>
              <tr class="bg-brand-50/60 font-semibold"><td class="px-5 py-2.5 font-sans">合计</td><td class="px-3 py-2.5 text-right">453,074</td><td class="px-3 py-2.5 text-right">3.15M</td><td class="px-5 py-2.5 text-right text-slate-400 font-sans text-xs font-normal">不可加总</td></tr>
            </tbody>
          </table>
        </section>
      </div>
    </main>
</template>
