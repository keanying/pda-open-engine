<!--
[INPUT]: Records 提供共享审批数据和数据导出设计和工作区交互。
[OUTPUT]: 数据导出页面；脱敏字段可选输出明文（须已有明文查看权限，审批链加超级管理员）；侧栏按等级显示导出审批链。
[POS]: PDQ 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import Records from '../../components/business/Records.vue'
import ApprovalRule from '../../components/business/ApprovalRule.vue'
import {computed} from 'vue'
import {go} from '../../store/workspace.js'
import {hasPlain,assetLevel,maxLevel,fieldLevel} from '../../mock/catalog'
const plainOn=computed(()=>ui.asset==='平台运营报表'?[]:ui.exportPlain.filter(f=>ui.fields.includes(f)))
const missing=computed(()=>plainOn.value.filter(f=>!hasPlain(ui.records,f)))
const level=computed(()=>maxLevel(assetLevel(ui.asset||'门店支付人数趋势'),...plainOn.value.map(fieldLevel)))
function setPlain(f,on){ui.exportPlain=on?[...new Set([...ui.exportPlain,f])]:ui.exportPlain.filter(x=>x!==f)}
import { ui } from "../../store/workspace.js"
</script>
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 space-y-4">
      <PageHeader title="数据导出" desc="确认字段和数据范围后提交审批；获批后生成文件并记录下载。F1 至 F4 均须审批。"/>
      <div class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_320px] gap-4">
        <section id="apply" class="panel min-w-0 space-y-4">
          <div class="flex flex-wrap items-center gap-3">
            <h2 class="font-semibold text-slate-900">新建导出申请</h2>
            <span class="text-11 px-2 py-0.5 rounded-full bg-brand-50 text-brand-600">来源：{{ui.asset||"门店支付人数趋势"}}</span>
          </div>
          <div class="grid grid-cols-1 md:grid-cols-3 gap-4 text-sm">
            <div><div class="text-xs text-slate-500 mb-1.5">文件格式</div><div class="flex p-1 rounded-2xl bg-canvas/70"><button v-for="fmt in ['Excel','CSV']" :key="fmt" @click.stop="ui.format=fmt" class="flex-1 h-9 rounded-xl" :class="{'bg-white text-brand-600':ui.format===fmt}">{{fmt}}</button></div></div>
            <div><div class="text-xs text-slate-500 mb-1.5">数据范围</div><div class="h-11 px-4 rounded-2xl bg-canvas/60 flex items-center font-mono text-xs">{{ui.asset==='平台运营报表'?'运营指标快照':'06-01 ~ 06-17 · 华东区'}}</div></div>
            <div><div class="text-xs text-slate-500 mb-1.5">预计行数</div><div class="h-11 px-4 rounded-2xl bg-canvas/60 flex items-center">{{ui.asset==='平台运营报表'?ui.report?.length:2}} 行</div></div>
          </div>
          <div>
            <div class="text-xs text-slate-500 mb-2">输出字段</div>
            <p v-if="ui.asset==='平台运营报表'" class="pill">指标、数值、环比</p><div v-else class="grid grid-cols-1 md:grid-cols-2 gap-2 text-sm">
              <label class="flex items-center gap-3 p-3 rounded-2xl bg-brand-50"><input type="checkbox" v-model="ui.fields" value="门店">门店<span class="ml-auto text-10 font-semibold px-1.5 rounded bg-emerald-100 text-emerald-700">F1</span></label>
              <label class="flex items-center gap-3 p-3 rounded-2xl bg-brand-50"><input type="checkbox" v-model="ui.fields" value="支付日期">支付日期<span class="ml-auto text-10 font-semibold px-1.5 rounded bg-emerald-100 text-emerald-700">F1</span></label>
              <label class="flex items-center gap-3 p-3 rounded-2xl bg-brand-50"><input type="checkbox" v-model="ui.fields" value="支付人数">支付人数<span class="ml-auto text-10 font-semibold px-1.5 rounded bg-sky-100 text-sky-700">F2</span></label>
              <label class="flex items-center gap-3 p-3 rounded-2xl bg-violet-50"><input type="checkbox" v-model="ui.fields" value="店长手机号">店长手机号<span class="ml-auto flex items-center gap-2 text-10 text-violet-700">F3 · <select class="rounded border border-violet-200 bg-white px-1 py-0.5 text-10" aria-label="店长手机号输出方式" :value="ui.exportPlain.includes('店长手机号')?'明文':'脱敏'" @click.stop @change="setPlain('店长手机号',$event.target.value==='明文')"><option>脱敏</option><option>明文</option></select></span></label>
            </div>
          </div>
          <div v-if="plainOn.length" id="plain-export" class="rounded-lg border p-3 text-xs" :class="missing.length?'border-rose-200 bg-rose-50 text-rose-700':'border-amber-200 bg-amber-50/60 text-amber-800'">
            <template v-if="missing.length"><i aria-hidden="true" class="fa-solid fa-lock mr-1"></i>明文导出须先获得「{{missing.join('、')}}」有效的明文查看权限。<button type="button" class="ml-2 font-medium underline" @click.stop="ui.operations=['明文'];ui.plainFields=[...missing];go('apply')">申请明文</button></template>
            <template v-else><i aria-hidden="true" class="fa-solid fa-triangle-exclamation mr-1"></i>含明文字段「{{plainOn.join('、')}}」：导出审批链加超级管理员；文件加水印，下载写入访问审计。</template>
          </div>
          <div>
            <div class="text-xs text-slate-500 mb-1.5">用途 <span class="text-coral-500">*</span></div>
            <textarea aria-label="用途" class="w-full min-h-[72px] p-4 rounded-2xl bg-canvas/60 text-sm" placeholder="请输入用途" v-model="ui.exportReason"></textarea>
          </div>
          <div class="flex flex-col md:flex-row md:items-center gap-3 md:justify-between pt-1">
            <div class="text-xs text-slate-500"><i aria-hidden="true" class="fa-solid fa-shield-halved text-rose-400 mr-1"></i>默认输出脱敏值，明文导出须已有明文权限并加签超级管理员；文件 7 日后过期。</div>
            <div class="flex gap-2"><button class="minor">保存草稿</button><button class="primary danger">提交审批</button></div>
          </div>
        </section>
        <aside class="self-start space-y-4">
          <ApprovalRule kind="导出申请" :asset="ui.asset||'门店支付人数趋势'" :level="level" :plain="plainOn.length>0"/>
          <section class="panel text-xs text-slate-500"><h2 class="font-semibold text-slate-900 text-sm">获批之后</h2><p class="mt-2">PDQ 按批准范围生成文件，进度见任务中心；下载记录写入 PDS 访问审计。批准导出不自动解除字段脱敏。</p></section>
        </aside>
      </div>
      <section class="panel flex flex-col"><div class="flex items-center gap-4 flex-wrap mb-5"><h1 class="font-semibold text-xl mr-auto">导出记录</h1><a href="#/apply" class="minor">发起权限申请</a><a href="#/export" class="minor">申请导出</a></div><Records scope="export" class="flex-1"/></section>
</main>
</template>
