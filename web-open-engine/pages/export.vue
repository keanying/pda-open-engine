<!--
[INPUT]: Records 提供共享审批数据和数据导出设计和工作区交互。
[OUTPUT]: 数据导出页面。
[POS]: PDQ 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import Records from '../Records.vue'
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
            <span class="text-[11px] px-2 py-0.5 rounded-full bg-brand-50 text-brand-600">来源：{{ui.asset||"门店支付人数趋势"}}</span>
          </div>
          <div class="grid grid-cols-1 md:grid-cols-3 gap-4 text-sm">
            <div><div class="text-xs text-slate-500 mb-1.5">文件格式</div><div class="flex p-1 rounded-2xl bg-canvas/70"><button v-for="fmt in ['Excel','CSV']" :key="fmt" @click.stop="ui.format=fmt" class="flex-1 h-9 rounded-xl" :class="{'bg-white text-brand-600':ui.format===fmt}">{{fmt}}</button></div></div>
            <div><div class="text-xs text-slate-500 mb-1.5">数据范围</div><div class="h-11 px-4 rounded-2xl bg-canvas/60 flex items-center font-mono text-xs">{{ui.asset==='平台运营报表'?'运营指标快照':'06-01 ~ 06-17 · 华东区'}}</div></div>
            <div><div class="text-xs text-slate-500 mb-1.5">预计行数</div><div class="h-11 px-4 rounded-2xl bg-canvas/60 flex items-center">{{ui.asset==='平台运营报表'?ui.report?.length:2}} 行</div></div>
          </div>
          <div>
            <div class="text-xs text-slate-500 mb-2">输出字段</div>
            <p v-if="ui.asset==='平台运营报表'" class="pill">指标、数值、环比</p><div v-else class="grid grid-cols-1 md:grid-cols-2 gap-2 text-sm">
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
      <section class="panel"><div class="flex items-center gap-4 flex-wrap mb-5"><h1 class="font-semibold text-xl mr-auto">导出记录</h1><a href="#/apply" class="minor">发起权限申请</a><a href="#/export" class="minor">申请导出</a></div><Records scope="export"/></section>
</main>
</template>
