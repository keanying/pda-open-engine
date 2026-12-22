<!--
[INPUT]: UX Pilot 的数据导出设计和工作区交互。
[OUTPUT]: 数据导出页面。
[POS]: PDQ 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ui } from "../workspace.js"
</script>
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="px-1">
        <div class="text-xs text-slate-400">PDQ 即席分析 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 管理</div>
        <h1 class="text-2xl font-semibold text-slate-900 mt-1">数据导出</h1>
        <p class="text-sm text-slate-500 mt-1">确认字段和数据范围后提交审批；获批后生成文件并记录下载。F1 至 F4 均须审批。</p>
      </div>
      <div class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_320px] gap-5">
        <section id="apply" class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-6 space-y-5">
          <div class="flex flex-wrap items-center gap-3">
            <h2 class="font-semibold text-slate-900">新建导出申请</h2>
            <span class="text-[11px] px-2 py-0.5 rounded-full bg-brand-50 text-brand-600">来源：门店支付人数趋势</span>
          </div>
          <div class="grid grid-cols-1 md:grid-cols-3 gap-4 text-sm">
            <div><div class="text-xs text-slate-500 mb-1.5">文件格式</div><div class="flex p-1 rounded-2xl bg-canvas/70"><button v-for="fmt in ['Excel','CSV']" :key="fmt" @click.stop="ui.format=fmt" class="flex-1 h-9 rounded-xl" :class="{'bg-white text-brand-600':ui.format===fmt}">{{fmt}}</button></div></div>
            <div><div class="text-xs text-slate-500 mb-1.5">数据范围</div><div class="h-11 px-4 rounded-2xl bg-canvas/60 flex items-center font-mono text-xs">06-01 ~ 06-17 · 华东区</div></div>
            <div><div class="text-xs text-slate-500 mb-1.5">预计行数</div><div class="h-11 px-4 rounded-2xl bg-canvas/60 flex items-center">48,210 行</div></div>
          </div>
          <div>
            <div class="text-xs text-slate-500 mb-2">输出字段</div>
            <div class="grid grid-cols-1 md:grid-cols-2 gap-2 text-sm">
              <label class="flex items-center gap-3 p-3 rounded-2xl bg-brand-50"><input type="checkbox" v-model="ui.fields" value="门店">门店<span class="ml-auto text-[10px] font-semibold px-1.5 rounded bg-emerald-100 text-emerald-700">F1</span></label>
              <label class="flex items-center gap-3 p-3 rounded-2xl bg-brand-50"><input type="checkbox" v-model="ui.fields" value="支付日期">支付日期<span class="ml-auto text-[10px] font-semibold px-1.5 rounded bg-emerald-100 text-emerald-700">F1</span></label>
              <label class="flex items-center gap-3 p-3 rounded-2xl bg-brand-50"><input type="checkbox" v-model="ui.fields" value="支付人数">支付人数<span class="ml-auto text-[10px] font-semibold px-1.5 rounded bg-sky-100 text-sky-700">F2</span></label>
              <label class="flex items-center gap-3 p-3 rounded-2xl bg-violet-50"><input type="checkbox" v-model="ui.fields" value="店长手机号">店长手机号<span class="ml-auto text-[10px] text-violet-700">保持脱敏 · F3</span></label>
            </div>
          </div>
          <div>
            <div class="text-xs text-slate-500 mb-1.5">用途 <span class="text-coral-500">*</span></div>
            <textarea aria-label="用途" class="w-full min-h-[72px] p-4 rounded-2xl bg-canvas/60 text-sm" placeholder="请输入用途" v-model="ui.exportReason"></textarea>
          </div>
          <div class="flex flex-col md:flex-row md:items-center gap-3 md:justify-between pt-1">
            <div class="text-xs text-slate-500"><i aria-hidden="true" class="fa-solid fa-shield-halved text-rose-400 mr-1"></i>批准导出不自动解除字段脱敏；文件 7 日后过期。</div>
            <div class="flex gap-2"><button class="h-10 px-4 rounded-2xl bg-canvas/70 text-sm text-slate-700">保存草稿</button><button class="h-10 px-5 rounded-2xl bg-coral-500 text-white text-sm font-semibold shadow-sm shadow-coral-500/30">提交审批</button></div>
          </div>
        </section>
        <aside class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5 self-start">
          <h2 class="font-semibold text-slate-900">审批与生成</h2>
          <ol class="mt-4 space-y-4 text-xs">
            <li class="flex gap-3"><span class="w-6 h-6 rounded-full bg-brand-500 text-white flex items-center justify-center shrink-0">1</span><div><div class="font-medium text-slate-800">提交申请</div><div class="text-slate-500">PDQ 传递用途、范围与字段</div></div></li>
            <li class="flex gap-3"><span class="w-6 h-6 rounded-full bg-brand-100 text-brand-700 flex items-center justify-center shrink-0">2</span><div><div class="font-medium text-slate-800">PDS 审批</div><div class="text-slate-500">含 F3 字段：数据负责人 + 安全负责人</div></div></li>
            <li class="flex gap-3"><span class="w-6 h-6 rounded-full bg-brand-100 text-brand-700 flex items-center justify-center shrink-0">3</span><div><div class="font-medium text-slate-800">PDQ 生成文件</div><div class="text-slate-500">按批准范围生成，进度见任务中心</div></div></li>
            <li class="flex gap-3"><span class="w-6 h-6 rounded-full bg-brand-100 text-brand-700 flex items-center justify-center shrink-0">4</span><div><div class="font-medium text-slate-800">下载并审计</div><div class="text-slate-500">下载记录写入 PDS 访问审计</div></div></li>
          </ol>
        </aside>
      </div>
      <section id="records" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden">
        <div class="px-5 pt-5 pb-4"><h2 class="font-semibold text-slate-900">导出记录</h2></div>
        <div class="overflow-x-auto">
          <table class="w-full text-sm min-w-[760px]">
            <thead><tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100 whitespace-nowrap"><th class="font-medium px-5 py-2.5">文件</th><th class="font-medium px-3 py-2.5">最高等级</th><th class="font-medium px-3 py-2.5">申请时间</th><th class="font-medium px-3 py-2.5">状态</th><th class="font-medium px-3 py-2.5">下载</th><th class="font-medium px-5 py-2.5 text-right">操作</th></tr></thead>
            <tbody class="divide-y divide-slate-100 whitespace-nowrap">
              <tr><td class="px-5 py-3">华东门店日销售.xlsx</td><td class="px-3 py-3"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-emerald-100 text-emerald-700">F1</span></td><td class="px-3 py-3 text-xs text-slate-500">今天 08:12</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-sky-50 text-sky-700">生成中 24%</span></td><td class="px-3 py-3 text-xs text-slate-400">—</td><td class="px-5 py-3 text-right"><a href="#/tasks" class="text-xs text-brand-600">进度</a></td></tr>
              <tr><td class="px-5 py-3">门店支付人数趋势.csv</td><td class="px-3 py-3"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-amber-100 text-amber-700">F3</span></td><td class="px-3 py-3 text-xs text-slate-500">今天 09:30</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-amber-50 text-amber-700">审批中</span></td><td class="px-3 py-3 text-xs text-slate-400">—</td><td class="px-5 py-3 text-right"><button class="text-xs text-slate-500">撤回</button></td></tr>
              <tr><td class="px-5 py-3">门店订单明细.csv</td><td class="px-3 py-3"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-amber-100 text-amber-700">F3</span></td><td class="px-3 py-3 text-xs text-slate-500">昨天 16:40</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-rose-50 text-rose-600">已驳回</span></td><td class="px-3 py-3 text-xs text-slate-400">—</td><td class="px-5 py-3 text-right"><button class="text-xs text-brand-600 font-medium">修改重提</button></td></tr>
              <tr><td class="px-5 py-3">门店月销售汇总.csv</td><td class="px-3 py-3"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span></td><td class="px-3 py-3 text-xs text-slate-500">06-16</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">可下载</span></td><td class="px-3 py-3 text-xs text-slate-600">已下载 1 次</td><td class="px-5 py-3 text-right"><button class="h-8 px-3 rounded-xl bg-brand-50 text-brand-600 text-xs font-medium"><i aria-hidden="true" class="fa-solid fa-download mr-1"></i>下载</button></td></tr>
              <tr><td class="px-5 py-3">会员等级分布.xlsx</td><td class="px-3 py-3"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span></td><td class="px-3 py-3 text-xs text-slate-500">06-12</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-coral-50 text-coral-500">失败</span></td><td class="px-3 py-3 text-xs text-slate-400">—</td><td class="px-5 py-3 text-right"><button class="text-xs text-brand-600">重试</button></td></tr>
              <tr class="text-slate-400"><td class="px-5 py-3">5 月门店汇总.csv</td><td class="px-3 py-3"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-emerald-100 text-emerald-700">F1</span></td><td class="px-3 py-3 text-xs">06-02</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100">已过期</span></td><td class="px-3 py-3 text-xs">已下载 2 次</td><td class="px-5 py-3 text-right"><button class="text-xs">重新申请</button></td></tr>
              <tr class="text-slate-400"><td class="px-5 py-3">会员手机号清单.csv</td><td class="px-3 py-3"><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-amber-100 text-amber-700">F3</span></td><td class="px-3 py-3 text-xs">06-10</td><td class="px-3 py-3"><span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100">已撤回</span></td><td class="px-3 py-3 text-xs">—</td><td class="px-5 py-3 text-right"><button class="text-xs">—</button></td></tr>
            </tbody>
          </table>
        </div>
      </section>
    </main>
</template>
