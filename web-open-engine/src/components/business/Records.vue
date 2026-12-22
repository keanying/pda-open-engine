<!--
[INPUT]: 工作区申请、审核结果与导出字段快照。。
[OUTPUT]: 筛选申请，确认审批，下载已批准的样例。。
[POS]: 审批中心、导出页与我的记录共享同一状态。。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref,watch} from 'vue'
import {ui,go} from '../../store/workspace'
import {download} from '../../store/ledger'
const props=defineProps({scope:String})
const emit=defineEmits(['edit','resume'])
const term=ref(''),status=ref(props.scope==='review'?'审批中':props.scope==='revoke'?'已通过':''),page=ref(1)
const dialog=ref(),current=ref(),action=ref(''),comment=ref('')
const rows=computed(()=>ui.records.filter(r=>
 (!props.scope||(props.scope==='export'?r.kind==='导出申请':r.kind.endsWith('申请')))&&
 (!status.value||r.status===status.value)&&
 [r.name,r.kind,r.detail].join(' ').toLowerCase().includes(term.value.trim().toLowerCase())))
watch([term,status],()=>page.value=1)
const last=computed(()=>Math.max(1,Math.ceil(rows.value.length/5)))
watch(last,n=>page.value=Math.min(page.value,n))
function confirm(r,a){
 current.value=r
 action.value=a
 comment.value=''
 dialog.value.showModal()
}
function decide(){
 const r=current.value
 if(action.value==='删除'){
  ui.records=ui.records.filter(entry=>entry.id!==r.id)
  localStorage.setItem('pda.mock.v1',JSON.stringify(ui.records))
 }else ui.save({...r,status:action.value,comment:comment.value})
 dialog.value.close()
}
function resume(r){
 if(!props.scope)return emit('resume',r)
 ui.asset=r.name
 if(r.page==='export'){ui.exportReason=r.reason;if(r.report)ui.report=r.report;else ui.fields=[...(r.fields||ui.fields)];ui.format=r.format}
 if(r.page==='apply')ui.reason=r.reason||''
 go(r.page)
}
function file(r){
 if(r.status!=='已通过'||!r.fields?.length)return
 const samples=[{'门店':'南京西路旗舰店','支付日期':'06-15','支付人数':'2048','店长手机号':'139****2218'},{'门店':'湖滨银泰店','支付日期':'06-16','支付人数':'1754','店长手机号':'138****2246'}]
 const filename=r.report?'运营报表':'门店样例'
 const data=r.report||[r.fields,...samples.map(s=>r.fields.map(f=>s[f]))]
 if(r.format==='Excel'){
  const xml=data.map(row=>'<Row>'+row.map(v=>'<Cell><Data ss:Type="String">'+String(v).replaceAll('&','&amp;').replaceAll('<','&lt;')+'</Data></Cell>').join('')+'</Row>').join('')
  download(filename+'.xml','<?xml version="1.0"?><?mso-application progid="Excel.Sheet"?><Workbook xmlns="urn:schemas-microsoft-com:office:spreadsheet" xmlns:ss="urn:schemas-microsoft-com:office:spreadsheet"><Worksheet ss:Name="样例"><Table>'+xml+'</Table></Worksheet></Workbook>','application/xml')
 }else download(filename+'.csv','\ufeff'+data.map(row=>row.map(v=>'\"'+String(v).replaceAll('\"','\"\"')+'\"').join(',')).join('\r\n'),'text/csv')
}
</script>
<template>
<section class="space-y-3" @click.stop>
 <div class="flex gap-2 flex-wrap items-center">
  <input class="control" type="search" v-model="term" placeholder="搜索名称、用途或类型">
  <select class="control" aria-label="记录状态" v-model="status"><option value="">全部状态</option><option v-for="s in ['审批中','已通过','已驳回','已撤回','已撤销','已发布','草稿','成功']" :key="s">{{s}}</option></select>
  <span class="text-sm text-slate-500">共 {{rows.length}} 条</span>
 </div>
 <p v-if="!rows.length" class="text-slate-500 py-6">暂无匹配记录。<a href="#/apply" class="text-brand-600">发起权限申请</a></p>
 <article v-for="r in rows.slice((page-1)*5,page*5)" :key="r.id" class="border rounded-2xl p-4 text-sm">
  <span class="float-right pill">{{r.status}}</span><b>{{r.name}}</b>
  <p class="text-xs text-slate-500 my-2">{{r.kind}} · {{r.time}} {{r.method}} {{r.path}}</p>
  <p class="whitespace-pre-wrap break-words">{{r.detail}}</p><p v-if="r.comment">处理意见 · {{r.comment}}</p>
  <div class="flex gap-2 flex-wrap mt-3">
   <template v-if="r.status==='审批中'">
    <button class="primary" @click="confirm(r,'已通过')">模拟通过</button>
    <button class="minor" @click="confirm(r,'已驳回')">模拟驳回</button>
    <button class="minor" @click="confirm(r,'已撤回')">撤回</button>
   </template>
   <template v-if="r.status==='已通过'">
    <button v-if="r.fields?.length" class="primary" @click="file(r)">下载</button>
    <button class="minor" @click="confirm(r,'已撤销')">撤销授权</button>
   </template>
   <template v-if="r.status==='草稿'&&!scope">
    <button class="minor" @click="emit('edit',r.kind,r)">编辑草稿</button>
    <button v-if="r.kind==='API'" class="primary" @click="confirm(r,'已发布')">模拟发布</button>
   </template>
   <button class="minor" @click="resume(r)">{{r.status==='已驳回'?'修改重提':'返回来源'}}</button>
   <button v-if="['已撤回','已驳回','已撤销'].includes(r.status)" class="text-rose-600" @click="confirm(r,'删除')">删除</button>
  </div>
 </article>
 <div class="flex gap-3 items-center justify-end">
  <button class="minor" :disabled="page===1" @click="page--">上一页</button>{{page}} / {{last}}
  <button class="minor" :disabled="page===last" @click="page++">下一页</button>
 </div>
 <dialog ref="dialog" class="rounded-3xl p-6 w-[440px] max-w-[90vw]">
  <form @submit.prevent="decide"><h2 class="font-semibold">确认{{action==='删除'?'删除记录':'将状态变更为「'+action+'」'}}？</h2>
   <p class="my-3">{{current?.name}}</p>
   <textarea v-if="action!=='删除'" class="field" placeholder="处理意见" v-model.trim="comment" :required="action==='已驳回'"></textarea>
   <button class="minor mr-2" type="button" @click="dialog.close()">取消</button><button class="primary">确认</button>
  </form>
 </dialog>
</section>
</template>
