<!--
[INPUT]: UX Pilot 的生命周期设计和工作区交互。
[OUTPUT]: 生命周期页面。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref} from 'vue'
import {list,commit} from '../ledger'
import {resources} from '../resources'
const comment=ref('')
const row=list('definition',resources.definition.seed).find(r=>r.id===3)
const state=ref(row?.values[6])
function decide(v){
 state.value=v
 commit('definition',{...row,values:[...row.values.slice(0,6),v],comment:comment.value})
}
</script>
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="px-1">
        <div class="text-xs text-slate-400">PDT 标签中心 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 治理</div>
        <h1 class="text-2xl font-semibold text-slate-900 mt-1">生命周期</h1>
        <p class="text-sm text-slate-500 mt-1">提交审核、发布、变更、停用和归档。资产发布审核与 PDS 数据访问审批分开记录。</p>
      </div>
      <section id="kanban" class="grid grid-cols-1 md:grid-cols-3 xl:grid-cols-5 gap-4">
        <div class="rounded-[24px] bg-white/60 p-3">
          <div class="flex items-center justify-between px-2 py-1"><span class="text-sm font-semibold text-slate-700"><span class="inline-block w-2 h-2 rounded-full bg-slate-400 mr-2"></span>草稿</span><span class="text-xs text-slate-400">3</span></div>
          <div class="mt-2 space-y-2">
            <div class="p-3.5 rounded-2xl bg-white shadow-sm"><div class="text-sm font-medium">大额订单</div><div class="text-[11px] text-slate-500 mt-0.5">规则标签 · v1 · 林晓</div></div>
            <div class="p-3.5 rounded-2xl bg-white shadow-sm"><div class="text-sm font-medium">支付金额合计</div><div class="text-[11px] text-slate-500 mt-0.5">统计标签 · v4 · 王振宇</div></div>
            <div class="p-3.5 rounded-2xl bg-white shadow-sm"><div class="text-sm font-medium">订单 × 门店</div><div class="text-[11px] text-slate-500 mt-0.5">关联模型 · v1 · 林晓</div></div>
          </div>
        </div>
        <div class="rounded-[24px] bg-amber-50/70 p-3">
          <div class="flex items-center justify-between px-2 py-1"><span class="text-sm font-semibold text-amber-800"><span class="inline-block w-2 h-2 rounded-full bg-amber-500 mr-2"></span>审核中</span><span class="text-xs text-amber-700">2</span></div>
          <div class="mt-2 space-y-2">
            <div class="p-3.5 rounded-2xl bg-white shadow-sm ring-2 ring-brand-500"><div class="text-sm font-semibold">客单价</div><div class="text-[11px] text-slate-500 mt-0.5">组合标签 · v1 · 林晓</div><div class="mt-2 text-[10px] text-amber-700">等待 王振宇 审核</div></div>
            <div class="p-3.5 rounded-2xl bg-white shadow-sm"><div class="text-sm font-medium">会员活跃天数</div><div class="text-[11px] text-slate-500 mt-0.5">统计标签 · v2 · 周雨桐</div></div>
          </div>
        </div>
        <div class="rounded-[24px] bg-emerald-50/70 p-3">
          <div class="flex items-center justify-between px-2 py-1"><span class="text-sm font-semibold text-emerald-800"><span class="inline-block w-2 h-2 rounded-full bg-emerald-500 mr-2"></span>已发布</span><span class="text-xs text-emerald-700">142</span></div>
          <div class="mt-2 space-y-2">
            <div class="p-3.5 rounded-2xl bg-white shadow-sm"><div class="text-sm font-medium">支付金额合计</div><div class="text-[11px] text-slate-500 mt-0.5">统计标签 · v3 · 06-12</div></div>
            <div class="p-3.5 rounded-2xl bg-white shadow-sm"><div class="text-sm font-medium">支付人数</div><div class="text-[11px] text-slate-500 mt-0.5">统计标签 · v2 · 06-10</div></div>
            <div class="p-3.5 rounded-2xl bg-white shadow-sm"><div class="text-sm font-medium">订单明细模型</div><div class="text-[11px] text-slate-500 mt-0.5">物理表模型 · v5 · 06-15</div></div>
          </div>
        </div>
        <div class="rounded-[24px] bg-white/60 p-3">
          <div class="flex items-center justify-between px-2 py-1"><span class="text-sm font-semibold text-slate-700"><span class="inline-block w-2 h-2 rounded-full bg-coral-500 mr-2"></span>已停用</span><span class="text-xs text-slate-400">6</span></div>
          <div class="mt-2 space-y-2">
            <div class="p-3.5 rounded-2xl bg-white shadow-sm"><div class="text-sm font-medium">单笔实付金额（旧口径）</div><div class="text-[11px] text-slate-500 mt-0.5">基础标签 · 替代：v2</div></div>
            <div class="p-3.5 rounded-2xl bg-white shadow-sm"><div class="text-sm font-medium">门店坪效（旧）</div><div class="text-[11px] text-slate-500 mt-0.5">组合标签 · 94 天无使用</div></div>
          </div>
        </div>
        <div class="rounded-[24px] bg-white/60 p-3">
          <div class="flex items-center justify-between px-2 py-1"><span class="text-sm font-semibold text-slate-500"><span class="inline-block w-2 h-2 rounded-full bg-slate-300 mr-2"></span>已归档</span><span class="text-xs text-slate-400">23</span></div>
          <div class="mt-2 space-y-2">
            <div class="p-3.5 rounded-2xl bg-white/80 text-slate-500"><div class="text-sm font-medium">支付金额合计 v2</div><div class="text-[11px] mt-0.5">04-02 归档</div></div>
            <div class="p-3.5 rounded-2xl bg-white/80 text-slate-500"><div class="text-sm font-medium">订单明细模型 v4</div><div class="text-[11px] mt-0.5">06-15 归档</div></div>
          </div>
        </div>
      </section>
      <section id="review" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-6">
        <div class="flex flex-wrap items-center gap-2">
          <h2 class="text-lg font-semibold text-slate-900">发布审核 · 客单价 v1</h2>
          <span class="text-[11px] px-2 py-0.5 rounded-full bg-amber-50 text-amber-700">审核中</span>
          <span class="text-[11px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span>
          <span class="ml-auto text-xs text-slate-400">提交人 林晓 · 06-17 17:42</span>
        </div>
        <div class="mt-5 grid grid-cols-1 lg:grid-cols-3 gap-5">
          <div class="space-y-3">
            <div class="text-xs font-medium text-slate-500">口径与公式</div>
            <p class="text-sm text-slate-700">支付金额合计 ÷ 支付人数；支付人数为 0 时返回 NULL。</p>
            <pre class="text-[12px] font-mono bg-slate-900 text-slate-100 rounded-2xl p-4">TAG_PAY_AMT_SUM v3
  / NULLIF(TAG_PAY_USER_CNT v2, 0)</pre>
          </div>
          <div>
            <div class="text-xs font-medium text-slate-500 mb-2">审核检查</div>
            <ul class="space-y-2 text-xs">
              <li class="flex gap-2"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500 mt-0.5"></i>引用指标均为已发布版本</li>
              <li class="flex gap-2"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500 mt-0.5"></i>空值与除零处理已约定</li>
              <li class="flex gap-2"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500 mt-0.5"></i>试算结果与人工抽样一致</li>
              <li class="flex gap-2"><i aria-hidden="true" class="fa-solid fa-circle-exclamation text-amber-500 mt-0.5"></i>可用维度未包含「品类」</li>
            </ul>
          </div>
          <div class="space-y-3">
            <div class="text-xs font-medium text-slate-500">审核意见</div>
            <textarea v-model="comment" rows="3" class="w-full resize-none rounded-2xl bg-canvas/60 px-4 py-3 text-sm outline-none placeholder:text-slate-400" placeholder="退回时必填"></textarea>
            <div v-if="state==='审核中'" @click.stop><button class="minor" @click="decide('草稿')">退回修改</button> <button class="primary" @click="decide('已发布')">通过并发布</button></div><p v-else class="pill">{{state||'本地记录已删除'}}</p>
          </div>
        </div>
      </section>
    </main>
</template>
