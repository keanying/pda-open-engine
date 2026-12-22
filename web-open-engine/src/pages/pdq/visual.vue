<!--
[INPUT]: Vue 响应式状态与可视化查询设计和工作区交互。
[OUTPUT]: 可视化查询页面，底部窗口按当前维度和条件实时预览结果。
[POS]: PDQ 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed} from 'vue'
import {ui} from '../../store/workspace'
import Conditions from '../../components/business/Conditions.vue'
import {preview} from '../../mock/queries'
const choices=['支付人数','订单数','支付金额合计']
const live=computed(()=>{try{return {rows:preview('visual',ui)}}catch(e){return {rows:[],error:e.message}}})
</script>
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 space-y-4">
      <div class="page-head flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1 class="flex items-center gap-1 text-xl font-semibold text-slate-900">可视化查询<InfoTip text="勾选字段组合查询，嵌套「且 / 或」条件组。"/></h1>
        </div>
        <div class="flex gap-2"><button class="h-10 px-4 rounded-2xl bg-white text-sm text-slate-700"><i aria-hidden="true" class="fa-solid fa-code mr-2 text-brand-500"></i>查看 SQL</button><button class="h-10 px-5 rounded-2xl bg-brand-500 text-white text-sm font-semibold shadow-sm shadow-brand-500/30 flex items-center"><i aria-hidden="true" class="fa-solid fa-play mr-2"></i>运行</button></div>
      </div>
      <SideLayout title="维度与指标" width="230px">
        <template #side>
          <div class="text-xs font-semibold text-slate-700 px-1">维度</div>
          <div class="mt-2 space-y-1.5">
            <div class="flex items-center gap-2 px-3 py-2 rounded-xl bg-aqua-50 cursor-grab"><i aria-hidden="true" class="fa-solid fa-grip-vertical text-[10px] text-slate-300"></i><i aria-hidden="true" class="fa-solid fa-store text-[11px] text-aqua-500"></i>门店</div>
            <div class="flex items-center gap-2 px-3 py-2 rounded-xl bg-aqua-50 cursor-grab"><i aria-hidden="true" class="fa-solid fa-grip-vertical text-[10px] text-slate-300"></i><i aria-hidden="true" class="fa-solid fa-city text-[11px] text-aqua-500"></i>城市</div>
            <div class="flex items-center gap-2 px-3 py-2 rounded-xl bg-aqua-50 cursor-grab"><i aria-hidden="true" class="fa-solid fa-grip-vertical text-[10px] text-slate-300"></i><i aria-hidden="true" class="fa-solid fa-mobile-screen text-[11px] text-aqua-500"></i>渠道</div>
            <div class="flex items-center gap-2 px-3 py-2 rounded-xl bg-aqua-50 cursor-grab"><i aria-hidden="true" class="fa-solid fa-grip-vertical text-[10px] text-slate-300"></i><i aria-hidden="true" class="fa-regular fa-calendar text-[11px] text-aqua-500"></i>支付日期</div>
            <div class="flex items-center gap-2 px-3 py-2 rounded-xl bg-aqua-50 cursor-grab"><i aria-hidden="true" class="fa-solid fa-grip-vertical text-[10px] text-slate-300"></i><i aria-hidden="true" class="fa-solid fa-crown text-[11px] text-aqua-500"></i>会员等级</div>
          </div>
          <div class="text-xs font-semibold text-slate-700 px-1 mt-5">指标</div>
          <div class="mt-2 space-y-1.5">
            <div class="flex items-center gap-2 px-3 py-2 rounded-xl bg-brand-50 cursor-grab"><i aria-hidden="true" class="fa-solid fa-grip-vertical text-[10px] text-slate-300"></i><i aria-hidden="true" class="fa-solid fa-tag text-[11px] text-brand-500"></i>支付人数</div>
            <div class="flex items-center gap-2 px-3 py-2 rounded-xl bg-brand-50 cursor-grab"><i aria-hidden="true" class="fa-solid fa-grip-vertical text-[10px] text-slate-300"></i><i aria-hidden="true" class="fa-solid fa-tag text-[11px] text-brand-500"></i>订单数</div>
            <div class="flex items-center gap-2 px-3 py-2 rounded-xl bg-amber-50 text-slate-500 cursor-not-allowed"><i aria-hidden="true" class="fa-solid fa-lock text-[10px] text-amber-600"></i>支付金额合计</div>
          </div>
        </template>
        <div class="min-w-0 space-y-4">
          <section id="drop-zones" class="panel">
            <div class="grid grid-cols-1 md:grid-cols-[88px_minmax(0,1fr)] items-center gap-x-4 gap-y-3">
              <h2 class="text-xs font-medium text-slate-500">分组维度</h2>
              <div class="flex flex-wrap gap-2"><label v-for="d in ['城市','渠道','门店','支付日期']" :key="d" class="chip"><input type="checkbox" :value="d" v-model="ui.dimensions">{{d}}</label></div>
              <h2 class="text-xs font-medium text-slate-500">输出指标</h2>
              <div class="flex flex-wrap gap-2"><label v-for="x in choices" :key="x" class="chip"><input type="checkbox" v-model="ui.metrics" :value="x">{{x}}</label></div>
            </div>
          </section>
          <section id="condition-builder" class="bg-white rounded-card shadow-sm shadow-slate-900/[0.04] p-6">
<h2 class="font-semibold">条件编排</h2><Conditions/>

          </section>
          <section id="summary" class="rounded-card bg-brand-500 text-white p-6 shadow-lg shadow-brand-500/25 relative overflow-hidden">
            <div class="pointer-events-none absolute -right-10 -bottom-16 w-48 h-48 rounded-full border-[22px] border-white/10"></div>
            <div class="text-xs text-white/70">条件摘要</div>
            <p class="mt-2 text-base leading-relaxed relative">统计 <b>6 月 1 日—17 日</b>，<b>上海、杭州、南京</b> 的订单中，<b>渠道为小程序</b> 或 <b>会员等级不低于 GOLD</b> 的数据，按 <b>城市 × 渠道</b> 输出 <b>支付人数、订单数</b>。</p>
          </section>
          <ResultDock>
            <template #meta><span class="text-[11px] px-2 py-0.5 rounded-full bg-brand-50 text-brand-600">实时预览</span><span>{{live.rows.length}} 组 · 按 {{ui.dimensions.join(' × ')||'全部'}} 分组</span></template>
            <template #actions><a href="#/results" class="minor !py-1.5 !text-xs"><i aria-hidden="true" class="fa-solid fa-chart-column"></i><span class="hidden sm:inline">结果分析</span></a></template>
            <p v-if="live.error" class="p-5 text-sm text-amber-700"><i aria-hidden="true" class="fa-solid fa-circle-info mr-1"></i>{{live.error}}</p>
            <p v-else-if="!live.rows.length" class="p-5 text-sm text-slate-500">没有符合条件的记录，请调整条件。</p>
            <table v-else class="w-full text-sm min-w-[480px]">
              <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-b border-slate-100 whitespace-nowrap"><th v-for="(k,i) in Object.keys(live.rows[0])" :key="k" class="font-medium px-5 py-2.5" :class="{'text-right':typeof live.rows[0][k]==='number'}">{{k}}</th></tr></thead>
              <tbody class="divide-y divide-slate-100 text-[13px]"><tr v-for="(r,i) in live.rows" :key="i"><td v-for="(v,k) in r" :key="k" class="px-5 py-2.5" :class="typeof v==='number'?'text-right font-mono':''">{{typeof v==='number'?v.toLocaleString():v}}</td></tr></tbody>
            </table>
          </ResultDock>
        </div>
      </SideLayout>
    </main>
</template>
