<!--
[INPUT]: UX Pilot 的权限申请设计和工作区交互。
[OUTPUT]: 权限申请页面。
[POS]: PDS 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ui } from "../workspace.js"
</script>
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="px-1">
        <div class="text-xs text-slate-400">PDS 安全中心 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 授权流程</div>
        <h1 class="text-2xl font-semibold text-slate-900 mt-1">权限申请</h1>
        <p class="text-sm text-slate-500 mt-1">填写用途，选择用户或应用、资产、操作、数据范围及有效期。F1 公共查看免申请，F2 及以上须申请并获批。</p>
      </div>
      <div class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_340px] gap-5">
        <section id="form" class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-6 space-y-6">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4 text-sm">
            <div><div class="text-xs text-slate-500 mb-1.5">申请主体</div><div class="flex p-1 rounded-2xl bg-canvas/70"><button v-for="name in ['用户','应用']" :key="name" @click.stop="ui.applicant=name" class="flex-1 h-9 rounded-xl" :class="{'bg-white text-brand-600':ui.applicant===name}">{{name}}</button></div></div>
            <div><div class="text-xs text-slate-500 mb-1.5">申请人</div><div class="h-11 px-4 rounded-2xl bg-canvas/60 flex items-center gap-2"><span class="w-6 h-6 rounded-full object-cover bg-brand-100 text-brand-600 inline-grid place-items-center"><i aria-hidden="true" class="fa-solid fa-user text-xs"></i></span>{{ui.applicant==='用户'?'林晓 · 开发 · 销售数据组':'运营看板应用'}}</div></div>
          </div>
          <div><div class="text-xs text-slate-500 mb-1.5">申请资产</div>
            <div class="flex flex-wrap gap-2"><span class="h-11 px-4 rounded-2xl bg-brand-50 ring-1 ring-brand-200 flex items-center gap-2 text-sm"><i aria-hidden="true" class="fa-solid fa-tag text-brand-500 text-xs"></i>{{ui.asset||"支付金额合计 v3"}}</span><button @click.stop="ui.keyword='';ui.type='全部';ui.search()" class="h-11 px-4 rounded-2xl border border-dashed border-slate-300 text-xs text-slate-500">选择资产</button></div>
            <div class="mt-2 text-[11px] text-slate-400">来源：PDQ 查询方案「门店支付金额 · 近 30 日」，获批后将从通知返回原方案</div>
          </div>
          <div><div class="text-xs text-slate-500 mb-2">申请操作</div>
            <div class="grid grid-cols-2 md:grid-cols-3 gap-2 text-sm">
              <label class="flex items-center gap-3 p-3 rounded-2xl bg-emerald-50 text-emerald-800"><i aria-hidden="true" class="fa-solid fa-circle-check"></i>查看 <span class="ml-auto text-[10px]">已有</span></label>
              <label class="flex gap-2 p-3 rounded-2xl border cursor-pointer has-[:checked]:bg-brand-50"><input type="checkbox" v-model="ui.operations" value="查询">查询</label>
              <label class="flex gap-2 p-3 rounded-2xl border cursor-pointer has-[:checked]:bg-brand-50"><input type="checkbox" v-model="ui.operations" value="明文">明文</label>
              <label class="flex gap-2 p-3 rounded-2xl border cursor-pointer has-[:checked]:bg-brand-50"><input type="checkbox" v-model="ui.operations" value="导出">导出</label>
              <label class="flex gap-2 p-3 rounded-2xl border cursor-pointer has-[:checked]:bg-brand-50"><input type="checkbox" v-model="ui.operations" value="API 发布">API 发布</label>
              <label class="flex gap-2 p-3 rounded-2xl border cursor-pointer has-[:checked]:bg-brand-50"><input type="checkbox" v-model="ui.operations" value="API 调用">API 调用</label>
            </div>
          </div>
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4 text-sm">
            <div><div class="text-xs text-slate-500 mb-1.5">数据范围</div><input class="field" aria-label="数据范围" v-model="ui.scope"></div>
            <div><div class="text-xs text-slate-500 mb-1.5">有效期</div>
              <div class="flex flex-wrap gap-2"><button class="h-11 px-4 rounded-2xl" :class="ui.period==='7 日'?'bg-brand-500 text-white':'bg-canvas/70'" @click.stop="ui.period='7 日'">7 日</button><button class="h-11 px-4 rounded-2xl" :class="ui.period==='30 日'?'bg-brand-500 text-white':'bg-canvas/70'" @click.stop="ui.period='30 日'">30 日</button><button class="h-11 px-4 rounded-2xl" :class="ui.period==='90 日'?'bg-brand-500 text-white':'bg-canvas/70'" @click.stop="ui.period='90 日'">90 日</button><button class="h-11 px-4 rounded-2xl" :class="ui.period==='N 年'?'bg-brand-500 text-white':'bg-canvas/70'" @click.stop="ui.period='N 年'">N 年</button><input v-if="ui.period==='N 年'" type="number" min="1" class="w-20 rounded-xl border px-2" v-model.number="ui.years" aria-label="年数"></div>
            </div>
          </div>
          <div><div class="text-xs text-slate-500 mb-1.5">使用用途 <span class="text-coral-500">*</span></div><textarea aria-label="用途" class="w-full min-h-[80px] p-4 rounded-2xl bg-canvas/60 text-sm" placeholder="请输入用途" v-model="ui.reason"></textarea></div>
          <div class="flex flex-col md:flex-row md:items-center gap-3 md:justify-between pt-1">
            <span class="text-xs text-slate-500"><i aria-hidden="true" class="fa-solid fa-circle-info mr-1"></i>申请单显示申请期限；授权记录显示实际生效时间和到期时间。</span>
            <div class="flex gap-2"><button class="h-10 px-4 rounded-2xl bg-canvas/70 text-sm text-slate-700">保存草稿</button><button class="primary">提交申请</button></div>
          </div>
        </section>
        <aside class="space-y-5 self-start">
          <section class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
            <h2 class="font-semibold text-slate-900">审批链示例</h2>
            <ol class="mt-4 space-y-3 text-xs">
              <li class="flex gap-3"><span class="w-6 h-6 rounded-full bg-brand-500 text-white flex items-center justify-center shrink-0">1</span><div><div class="font-medium text-slate-800">数据负责人 · 王振宇</div><div class="text-slate-500">F2 查询权限</div></div></li>
              <li class="flex gap-3 text-slate-400"><span class="w-6 h-6 rounded-full border border-slate-300 flex items-center justify-center shrink-0">2</span><div><div class="font-medium">安全负责人</div><div>若勾选明文 / 导出 / F3+ 时加签</div></div></li>
            </ol>
          </section>
          <section class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
            <h2 class="font-semibold text-slate-900">最近申请</h2>
            <ul class="mt-3 space-y-2 text-xs">
              <li class="flex items-center justify-between p-3 rounded-2xl bg-canvas/50"><span>会员档案 · 查询</span><span class="px-2 py-0.5 rounded-full bg-amber-50 text-amber-700">审批中</span></li>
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
