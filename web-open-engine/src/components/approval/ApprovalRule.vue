<!--
[INPUT]: 申请类型（权限申请 / 导出申请）与资产名称；审批规则来自 mock/catalog 的 approvalChain。
[OUTPUT]: 侧栏面板：本次申请的审批链（按等级和是否明文生成）与 F1～F4 的规则对照，当前等级高亮。
[POS]: 权限申请页、数据导出页提交前展示，与审批中心的 ApprovalFlow 使用同一套规则。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed} from 'vue'
import {approvalChain,assetLevel,plainAllowed,APPROVERS} from '../../mock/catalog'
const props=defineProps({kind:{type:String,default:'权限申请'},asset:String,level:String,plain:Boolean})
const level=computed(()=>props.level||assetLevel(props.asset))
const chain=computed(()=>approvalChain(props.kind,level.value,props.plain))
const levels=['F1','F2','F3','F4']
const exp=computed(()=>props.kind==='导出申请')
</script>
<template>
<section class="panel">
 <h2 class="font-semibold text-slate-900">本次审批链 <span class="pill ml-1 align-middle">{{level}} · {{exp?'导出':'访问'}}{{plain?' · 明文':''}}</span></h2>
 <ol class="mt-4 space-y-3 text-xs">
  <li v-if="!chain.length" class="flex gap-3"><span class="w-6 h-6 rounded-full bg-emerald-500 text-white flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-check"></i></span><div><div class="font-medium text-slate-800">免审批</div><div class="text-slate-500">F1 数据访问提交即生效</div></div></li>
  <li v-for="(r,i) in chain" :key="r" class="flex gap-3"><span class="w-6 h-6 rounded-full flex items-center justify-center shrink-0" :class="i?'bg-brand-100 text-brand-700':'bg-brand-500 text-white'">{{i+1}}</span><div><div class="font-medium text-slate-800">{{r}} · {{APPROVERS[r]}}</div><div class="text-slate-500">{{r==='数据负责人'?'资产所在数据域的负责人':r==='权限管理员'?'核对授权范围与期限':'高敏数据最终确认'}}</div></div></li>
  <li class="flex gap-3 text-slate-400"><span class="w-6 h-6 rounded-full border border-slate-300 flex items-center justify-center shrink-0">{{chain.length+1}}</span><div><div class="font-medium">{{exp?'生成文件':'授权生效'}}</div><div>{{exp?'按批准范围生成，进度见任务中心':'按申请期限生效，到期提醒续期'}}</div></div></li>
 </ol>
 <table class="mt-4 w-full text-11">
  <thead><tr class="text-slate-400 text-left"><th class="font-normal pb-1 w-10">等级</th><th class="font-normal pb-1">{{plain?'明文':''}}{{exp?'导出':'访问'}}审批</th></tr></thead>
  <tbody><tr v-for="l in levels" :key="l" :class="l===level?'text-brand-600 font-medium':'text-slate-500'"><td class="py-0.5">{{l}}</td><td class="py-0.5">{{plain?(plainAllowed(l)?approvalChain(kind,l,true).join(' → '):l==='F4'?'不可申请明文':'不脱敏'):approvalChain(kind,l).join(' → ')||'免审批'}}</td></tr></tbody>
 </table>
 <p class="mt-3 text-11 text-slate-400">任一级驳回即结束；修改后重新提交，从第一级重新审批。</p>
</section>
</template>
