<!--
[INPUT]: UX Pilot 的权限申请设计和工作区交互。
[OUTPUT]: 权限申请页面；勾选明文时选择明文字段（F4 不可选）并限制期限为 7 日或 30 日；N 年最长 3 年；侧栏按等级和是否明文显示本次审批链。
[POS]: PDS 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ui } from "../../store/workspace.js"
import ApprovalRule from "../../components/business/ApprovalRule.vue"
import {computed,watch} from "vue"
import {maskedFields,assetLevel,maxLevel,PLAIN_PERIODS,MAX_YEARS} from "../../mock/catalog"
const plain=computed(()=>ui.operations.includes('明文'))
const masked=computed(()=>maskedFields())
const level=computed(()=>maxLevel(assetLevel(ui.asset||'支付金额合计'),...(plain.value?ui.plainFields.map(f=>masked.value.find(m=>m.field===f)?.level):[])))
// 明文期限只能 7 日或 30 日
watch(plain,v=>{if(v&&!PLAIN_PERIODS.includes(ui.period))ui.period='30 日'})
function togglePlain(f){ui.plainFields=ui.plainFields.includes(f)?ui.plainFields.filter(x=>x!==f):[...ui.plainFields,f]}
</script>
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 space-y-4">
      <PageHeader title="权限申请" desc="填写用途，选择用户或应用、资产、操作、数据范围及有效期。F1 公共查看免申请，F2 及以上须申请并获批。"/>
      <div class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_340px] gap-4">
        <section id="form" class="panel min-w-0 space-y-4">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4 text-sm">
            <div><div class="text-xs text-slate-500 mb-1.5">申请主体</div><div class="flex p-1 rounded-2xl bg-canvas/70"><button v-for="name in ['用户','应用']" :key="name" @click.stop="ui.applicant=name" class="flex-1 h-9 rounded-xl" :class="{'bg-white text-brand-600':ui.applicant===name}">{{name}}</button></div></div>
            <div><div class="text-xs text-slate-500 mb-1.5">申请人</div><div class="h-11 px-4 rounded-2xl bg-canvas/60 flex items-center gap-2"><span class="w-6 h-6 rounded-full object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span>{{ui.applicant==='用户'?'林晓 · 开发 · 销售数据组':'运营看板应用'}}</div></div>
          </div>
          <div><div class="text-xs text-slate-500 mb-1.5">申请资产</div>
            <div class="flex flex-wrap gap-2"><span class="h-11 px-4 rounded-2xl bg-brand-50 ring-1 ring-brand-200 flex items-center gap-2 text-sm"><i aria-hidden="true" class="fa-solid fa-tag text-brand-500 text-xs"></i>{{ui.asset||"支付金额合计 v3"}}</span><button @click.stop="ui.keyword='';ui.type='全部';ui.search()" class="h-11 px-4 rounded-2xl border border-dashed border-slate-300 text-xs text-slate-500">选择资产</button></div>
            <div class="mt-2 text-11 text-slate-400">来源：PDQ 查询方案「门店支付金额 · 近 30 日」，获批后将从通知返回原方案</div>
          </div>
          <div><div class="text-xs text-slate-500 mb-2">申请操作</div>
            <div class="grid grid-cols-2 md:grid-cols-3 gap-2 text-sm">
              <label class="flex items-center gap-3 p-3 rounded-2xl bg-emerald-50 text-emerald-800"><i aria-hidden="true" class="fa-solid fa-circle-check"></i>查看 <span class="ml-auto text-10">已有</span></label>
              <label class="flex gap-2 p-3 rounded-2xl border cursor-pointer has-[:checked]:bg-brand-50"><input type="checkbox" v-model="ui.operations" value="查询">查询</label>
              <label class="flex gap-2 p-3 rounded-2xl border cursor-pointer has-[:checked]:bg-brand-50"><input type="checkbox" v-model="ui.operations" value="明文">明文</label>
              <label class="flex gap-2 p-3 rounded-2xl border cursor-pointer has-[:checked]:bg-brand-50"><input type="checkbox" v-model="ui.operations" value="导出">导出</label>
              <label class="flex gap-2 p-3 rounded-2xl border cursor-pointer has-[:checked]:bg-brand-50"><input type="checkbox" v-model="ui.operations" value="API 发布">API 发布</label>
              <label class="flex gap-2 p-3 rounded-2xl border cursor-pointer has-[:checked]:bg-brand-50"><input type="checkbox" v-model="ui.operations" value="API 调用">API 调用</label>
            </div>
          </div>
          <div v-if="plain" id="plain-fields" class="rounded-lg border border-amber-200 bg-amber-50/60 p-3">
            <div class="flex items-center gap-2 text-xs"><b class="text-amber-800">明文字段</b><span class="text-amber-700">仅 F2、F3 脱敏字段可申请；至少两级审批，期限 7 日或 30 日</span></div>
            <div class="mt-2 flex flex-wrap gap-2 text-sm">
              <button v-for="m in masked" :key="m.field" type="button" :disabled="!m.allowed" @click.stop="togglePlain(m.field)" class="chip-btn" :class="{'is-on':ui.plainFields.includes(m.field),'opacity-50 cursor-not-allowed':!m.allowed}" :title="m.allowed?'':'F4 字段不可申请明文'">{{m.field}}<span class="ml-1 text-10 text-slate-400">{{m.level}}{{m.allowed?'':' · 不可申请'}}</span></button>
            </div>
          </div>
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4 text-sm">
            <div><div class="text-xs text-slate-500 mb-1.5">数据范围</div><input class="field" aria-label="数据范围" v-model="ui.scope"></div>
            <div><div class="text-xs text-slate-500 mb-1.5">有效期</div>
              <div class="flex flex-wrap gap-2"><button class="h-11 px-4 rounded-2xl" :class="ui.period==='7 日'?'bg-brand-500 text-white':'bg-canvas/70'" @click.stop="ui.period='7 日'">7 日</button><button class="h-11 px-4 rounded-2xl" :class="ui.period==='30 日'?'bg-brand-500 text-white':'bg-canvas/70'" @click.stop="ui.period='30 日'">30 日</button><button class="h-11 px-4 rounded-2xl disabled:opacity-40 disabled:cursor-not-allowed" :disabled="plain" :title="plain?'明文授权期限只能选 7 日或 30 日':''" :class="ui.period==='90 日'?'bg-brand-500 text-white':'bg-canvas/70'" @click.stop="ui.period='90 日'">90 日</button><button class="h-11 px-4 rounded-2xl disabled:opacity-40 disabled:cursor-not-allowed" :disabled="plain" :title="plain?'明文授权期限只能选 7 日或 30 日':''" :class="ui.period==='N 年'?'bg-brand-500 text-white':'bg-canvas/70'" @click.stop="ui.period='N 年'">N 年</button><input v-if="ui.period==='N 年'" type="number" min="1" :max="MAX_YEARS" class="w-20 rounded-xl border px-2" v-model.number="ui.years" aria-label="年数"><span v-if="ui.period==='N 年'" class="self-center text-11 text-slate-400">最长 {{MAX_YEARS}} 年</span></div>
            </div>
          </div>
          <div><div class="text-xs text-slate-500 mb-1.5">使用用途 <span class="text-coral-500">*</span></div><textarea aria-label="用途" class="w-full min-h-[80px] p-4 rounded-2xl bg-canvas/60 text-sm" placeholder="请输入用途" v-model="ui.reason"></textarea></div>
          <div class="flex flex-col md:flex-row md:items-center gap-3 md:justify-between pt-1">
            <span class="text-xs text-slate-500"><i aria-hidden="true" class="fa-solid fa-circle-info mr-1"></i>期限从最后一级审批通过时起算；到期前 7 天提醒（7 日授权提前 1 天），续期需重新审批并从原到期日顺延。</span>
            <div class="flex gap-2"><button class="minor">保存草稿</button><button class="primary">提交申请</button></div>
          </div>
        </section>
        <aside class="space-y-4 self-start">
          <ApprovalRule kind="权限申请" :asset="ui.asset||'支付金额合计'" :level="level" :plain="plain&&ui.plainFields.length>0"/>
          <section class="panel">
            <h2 class="font-semibold text-slate-900">最近申请</h2>
            <ul class="mt-3 space-y-2 text-xs">
              <li class="flex items-center justify-between p-3 rounded-2xl bg-canvas/50"><span>会员档案 · 查询</span><span class="px-2 py-0.5 rounded-full bg-sky-50 text-sky-700">审批中</span></li>
              <li class="flex items-center justify-between p-3 rounded-2xl bg-canvas/50"><span>订单明细 · 查询</span><span class="px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700">已通过</span></li>
              <li class="flex items-center justify-between p-3 rounded-2xl bg-canvas/50"><span>门店订单 · 导出</span><span class="px-2 py-0.5 rounded-full bg-rose-50 text-rose-600">已驳回</span></li>
              <li class="flex items-center justify-between p-3 rounded-2xl bg-canvas/50"><span>手机号 · 明文</span><span class="px-2 py-0.5 rounded-full bg-slate-100 text-slate-500">已撤回</span></li>
              <li class="flex items-center justify-between p-3 rounded-2xl bg-canvas/50"><span>客单价 · API 发布</span><span class="px-2 py-0.5 rounded-full bg-slate-100 text-slate-600">草稿</span></li>
            </ul>
          </section>
        </aside>
      </div>
    </main>
</template>
