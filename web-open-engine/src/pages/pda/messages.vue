<!--
[INPUT]: resources 提供消息列与样例，mock/catalog 提供消息正文和按类型的操作。
[OUTPUT]: 消息列表；点击消息弹窗查看正文并标为已读，弹窗按消息类型给出后续操作（审批 → 查看审批记录，权限到期 → 申请续期，资产变更 → 查看模型 / 受影响标签，异常 → 查看数据源，接口 → API 目录）。
[POS]: PDA 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,nextTick} from 'vue'
import DataList from "../../components/business/DataList.vue"
import {resources} from "../../mock/resources"
import {list,commit} from "../../store/ledger"
import {messageDetail} from "../../mock/catalog"
import {go} from "../../store/workspace"
const dialog=ref(),msg=ref(null)
const icon={审批:['fa-stamp','bg-brand-50 text-brand-600'],权限:['fa-key','bg-amber-50 text-amber-600'],资产:['fa-table','bg-sky-50 text-sky-600'],异常:['fa-triangle-exclamation','bg-rose-50 text-rose-600']}
async function open(values){
 const row=list('messages',resources.messages.seed).find(r=>r.values[0]===values[0])
 if(row&&row.values[2]!=='已读')commit('messages',{...row,values:[row.values[0],row.values[1],'已读']})
 msg.value=messageDetail(values)
 await nextTick();dialog.value.showModal()
}
function act(page){dialog.value.close();go(page)}
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="消息中心" desc="审批结果、权限到期、资产变更和异常通知。点击消息查看内容，按消息类型处理。"/>
 <DataList v-bind="resources.messages" :on-open="open"/>
 <dialog ref="dialog" class="p-0 rounded-2xl w-[480px] max-w-[94vw]" :aria-label="msg?.title" @click.stop @click.self="dialog.close()">
  <div v-if="msg" class="p-6">
   <div class="flex items-start gap-3">
    <span aria-hidden="true" class="grid place-items-center w-10 h-10 shrink-0 rounded-lg" :class="(icon[msg.kind]||icon.审批)[1]"><i class="fa-solid" :class="(icon[msg.kind]||icon.审批)[0]"></i></span>
    <div class="min-w-0 flex-1"><h2 class="text-lg font-semibold text-slate-900">{{msg.title}}</h2><p class="text-xs text-slate-400 mt-0.5"><span class="pill mr-2">{{msg.kind}}</span>{{msg.time}}</p></div>
    <button class="op-icon" aria-label="关闭" @click="dialog.close()"><i aria-hidden="true" class="fa-solid fa-xmark"></i></button>
   </div>
   <p class="mt-4 text-sm text-slate-700 leading-relaxed">{{msg.body[0]}}</p>
   <p v-if="msg.body[1]" class="mt-2 rounded-lg bg-slate-50 px-3 py-2 text-xs text-slate-500">{{msg.body[1]}}</p>
   <div class="flex flex-wrap justify-end gap-2 mt-6">
    <button class="minor" @click="dialog.close()">关闭</button>
    <button v-for="([label,page],i) in msg.actions" :key="label" :class="i===msg.actions.length-1?'primary':'minor'" @click="act(page)">{{label}}</button>
   </div>
  </div>
 </dialog>
</main>
</template>
