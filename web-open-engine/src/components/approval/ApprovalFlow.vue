<!--
[INPUT]: 申请记录、当前申请人和授权有效期。
[OUTPUT]: 审批详情抽屉：申请信息、数据等级与审批规则说明、纵向流程节点（提交 → 按等级生成的审批链 → 授权生效 / 生成文件），已完成、当前、驳回、撤回、跳过分别着色并显示处理人、时间和意见。
[POS]: 审批中心、权限审核、权限回收点击申请名称时打开。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed} from 'vue'
import {approvalNodes,recordChain,recordLevel,recordStatus} from '../../mock/catalog'
const props=defineProps({record:Object})
const emit=defineEmits(['close'])
const nodes=computed(()=>approvalNodes(props.record))
const level=computed(()=>recordLevel(props.record))
const chain=computed(()=>recordChain(props.record))
const rule=computed(()=>{
 const exp=props.record.kind==='导出申请'
 const plain=props.record.plain?.length?'（明文：'+props.record.plain.join('、')+'）':''
 if(!chain.value.length)return level.value+' 数据访问免审批，提交即生效'
 return level.value+(exp?' 数据导出':' 数据访问')+plain+'：'+chain.value.join(' → ')+'，共 '+chain.value.length+' 级'+(plain?(exp?'；明文导出加签超级管理员':'；明文至少两级，期限 7 日或 30 日'):exp&&level.value!=='F1'?'（导出比访问多一级权限管理员）':'')+'；任一级驳回即结束，重新提交从第一级审批'
})
const look={done:['fa-check','bg-emerald-500 text-white','已完成'],current:['fa-hourglass-half','bg-sky-500 text-white ring-4 ring-sky-100','处理中'],rejected:['fa-xmark','bg-rose-500 text-white','已驳回'],withdrawn:['fa-rotate-left','bg-slate-400 text-white','已撤回'],wait:['fa-circle','bg-slate-100 text-slate-300','待处理'],skip:['fa-minus','bg-slate-100 text-slate-300','未执行']}
</script>
<template>
<Drawer :title="record.name" :subtitle="record.kind+' · '+record.time" width="34rem" @close="emit('close')">
 <template #icon><span aria-hidden="true" class="grid place-items-center w-10 h-10 shrink-0 rounded-lg bg-brand-500 text-white"><i class="fa-solid fa-stamp"></i></span></template>
 <template #meta><StatusTag :text="recordStatus(record)"/><span>当前节点：{{nodes.find(n=>n.state==='current')?.name||(record.status==='已通过'?'已结束':'—')}}</span></template>
 <section class="rounded-lg bg-slate-50 p-4"><dl class="grid grid-cols-[5rem_1fr] gap-y-2">
  <dt class="text-slate-500">申请内容</dt><dd class="text-slate-800 break-words">{{record.detail}} {{record.method}} {{record.path}}</dd>
  <dt class="text-slate-500">用途</dt><dd class="text-slate-800">{{record.reason||'—'}}</dd>
  <dt class="text-slate-500">申请人</dt><dd><UserCell :name="nodes[0].who"/></dd>
  <dt class="text-slate-500">数据等级</dt><dd><span class="pill">{{level}}</span></dd>
  <dt class="text-slate-500">审批规则</dt><dd class="text-slate-600 text-xs leading-5 pt-0.5">{{rule}}</dd>
 </dl></section>
 <h3 class="drawer-h mt-6">审批流程</h3>
 <ol class="relative">
  <li v-for="(n,i) in nodes" :key="i" class="relative flex gap-3 pb-6 last:pb-0">
   <span v-if="i<nodes.length-1" aria-hidden="true" class="absolute left-[13px] top-7 bottom-0 w-0.5" :class="n.state==='done'?'bg-emerald-300':'bg-slate-200'"></span>
   <span class="relative z-10 grid place-items-center w-7 h-7 shrink-0 rounded-full text-xs" :class="look[n.state][1]"><i aria-hidden="true" class="fa-solid" :class="look[n.state][0]"></i></span>
   <div class="min-w-0 flex-1 pt-0.5">
    <div class="flex flex-wrap items-center gap-2"><b class="text-slate-900">{{n.name}}</b><span class="text-xs" :class="{done:'text-emerald-600',current:'text-sky-600',rejected:'text-rose-600'}[n.state]||'text-slate-400'">{{look[n.state][2]}}</span><span v-if="n.time" class="ml-auto text-xs text-slate-400">{{n.time}}</span></div>
    <div class="mt-0.5 text-xs text-slate-500">{{n.role}} · {{n.who}}</div>
    <p v-if="n.note" class="mt-1.5 rounded-md px-2.5 py-1.5 text-xs" :class="n.state==='rejected'?'bg-rose-50 text-rose-700':'bg-slate-50 text-slate-600'">{{n.note}}</p>
   </div>
  </li>
 </ol>
 <template #footer><slot name="footer"/><button class="minor ml-auto" @click="emit('close')">关闭</button></template>
</Drawer>
</template>
