<!--
[INPUT]: canExport 控制下载。当前账号的本地申请，catalog 的审批链、记录范围、有效期和导出校验。
[OUTPUT]: 以 Semi 风格表格筛选申请、确认审批、下载已批准的样例，分页贴底；点击申请名称打开审批流程抽屉查看各节点；已通过的权限申请显示到期日，可续期（重新审批，通过后从原到期日顺延）；按审批链逐级通过（状态下显示当前节点），任一级驳回即结束。
[POS]: 审批中心、权限审核、权限回收与导出页共享同一状态。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref,watch} from 'vue'
import {ui,go} from '../../store/workspace'
import {canExport} from '../../store/identity'
import {download} from '../../store/ledger'
import ApprovalFlow from './ApprovalFlow.vue'
import {mock} from '../../mock/mock'
import {recordChain,recordLevel,APPROVERS,grant,expiryState,recordStatus,inApprovalScope,approvalBlocker} from '../../mock/catalog'
const props=defineProps({scope:String})
const emit=defineEmits(['edit','resume'])
const term=ref(''),status=ref(props.scope==='review'?'审批中':props.scope==='revoke'?'已通过':''),page=ref(1),size=ref(10)
const wide=computed(()=>!!props.scope)
const dialog=ref(),current=ref(),action=ref(''),comment=ref(''),flow=ref(null)
const warning=ref('')
const shown=r=>recordStatus(r)
const states=computed(()=>{
 if(props.scope==='revoke')return ['已通过','待生效','已撤销','已过期']
 const options=['审批中','已通过','已驳回','已撤回','已过期']
 if(props.scope!=='export')options.push('待生效','已撤销')
 if(!props.scope)options.push('已发布','草稿','成功')
 return options
})
const rows=computed(()=>ui.records.filter(r=>
 inApprovalScope(r,props.scope)&&(!status.value||shown(r)===status.value)&&
 [r.name,r.kind,r.detail,r.reason,r.applicantName].join(' ').toLowerCase().includes(term.value.trim().toLowerCase())))
watch([term,status],()=>{page.value=1;warning.value=''})
const visible=computed(()=>rows.value.slice((page.value-1)*size.value,page.value*size.value))
function confirm(r,a){
 warning.value=''
 current.value=r
 action.value=a
 comment.value=''
 dialog.value.showModal()
}
function decide(){
 const r=refresh(current.value)
 if(!r)return dialog.value.close()
 if(action.value==='删除'){
  ui.records=mock.remove(r.id)
 }else if(action.value==='已通过'&&r.status==='审批中'){
  warning.value=approvalBlocker(r,ui.records)
  if(warning.value)return dialog.value.close()
  // 逐级审批：未到最后一级时进入下一节点，仍为审批中
  const chain=recordChain(r),step=r.step||0,now=new Date().toLocaleString('zh-CN',{hour12:false})
  const trail=[...(r.trail||[]),{time:now,comment:comment.value}]
  ui.save(step+1<chain.length?{...r,step:step+1,trail,comment:comment.value}:{...r,step:chain.length,trail,status:'已通过',comment:comment.value,...grant(r,ui.records)})
 }else if(action.value==='已驳回')ui.save({...r,status:'已驳回',rejectedAt:r.step||0,decidedAt:new Date().toLocaleString('zh-CN',{hour12:false}),comment:comment.value})
 else ui.save({...r,status:action.value,comment:comment.value})
 dialog.value.close()
}
// 其他标签页可能已经撤销授权。每次操作都重新核对申请。
function refresh(row){
 ui.records=mock.list()
 const r=ui.records.find(x=>x.id===row.id)
 if(!r||r.status!==row.status||r.step!==row.step){
  warning.value='记录已变更，已刷新列表，请重新选择'
  return
 }
 warning.value=''
 return r
}
const exp=r=>r.status==='已通过'?expiryState(r):null
const renewing=r=>ui.records.some(x=>x.renewOf===r.id&&x.status==='审批中')
const renewed=r=>ui.records.find(x=>x.renewOf===r.id&&x.status==='已通过')
// 续期：按当前规则重新提交，审批通过后从原到期日顺延
function renew(r){
 if(!refresh(r)||renewing(r)||renewed(r))return
 const {id,step,trail,comment,approvedAt,startsAt,expiresAt,rejectedAt,decidedAt,time,...rest}=r
 ui.save({...rest,renewOf:r.id,status:'审批中',step:0,trail:[],detail:'续期 · '+r.detail})
}
// 当前节点说明：第 n/m 级 · 角色 处理人
function node(r){
 const chain=recordChain(r),step=r.step||0
 return chain[step]?`第 ${step+1}/${chain.length} 级 · ${chain[step]} ${APPROVERS[chain[step]]}`:''
}
function resume(r){
 if(!props.scope)return emit('resume',r)
 ui.asset=r.name
 if(r.page==='export'){ui.exportReason=r.reason;if(r.report)ui.report=r.report;else ui.fields=[...(r.fields||ui.fields)];ui.format=r.format}
 if(r.page==='apply')ui.reason=r.reason||''
 go(r.page)
}
function file(row){
 if(!canExport()){warning.value='导出权限已收回，请联系平台管理员';return}
 const r=refresh(row)
 if(!r||r.kind!=='导出申请'||!r.fields?.length)return
 if(shown(r)!=='已通过'){warning.value='导出文件已失效，请重新申请';return}
 warning.value=approvalBlocker(r,ui.records)
 if(warning.value)return
 const samples=[{'门店':'南京西路旗舰店','支付日期':'06-15','支付人数':'2048','店长手机号':'139****2218'},{'门店':'湖滨银泰店','支付日期':'06-16','支付人数':'1754','店长手机号':'138****2246'}]
 const filename=r.report?'运营报表':'门店样例'
 const plainPhone={'南京西路旗舰店':'13912342218','湖滨银泰店':'13856782246'}
 const data=r.report||[r.fields,...samples.map(s=>r.fields.map(f=>f==='店长手机号'&&r.plain?.includes(f)?plainPhone[s['门店']]:s[f]))]
 if(r.format==='Excel'){
  const xml=data.map(row=>'<Row>'+row.map(v=>'<Cell><Data ss:Type="String">'+String(v).replaceAll('&','&amp;').replaceAll('<','&lt;')+'</Data></Cell>').join('')+'</Row>').join('')
  download(filename+'.xml','<?xml version="1.0"?><?mso-application progid="Excel.Sheet"?><Workbook xmlns="urn:schemas-microsoft-com:office:spreadsheet" xmlns:ss="urn:schemas-microsoft-com:office:spreadsheet"><Worksheet ss:Name="样例"><Table>'+xml+'</Table></Worksheet></Workbook>','application/xml')
 }else download(filename+'.csv','\ufeff'+data.map(row=>row.map(v=>'\"'+String(v).replaceAll('\"','\"\"')+'\"').join(',')).join('\r\n'),'text/csv')
}
</script>
<template>
<section class="ledger flex flex-col" @click.stop>
 <div class="flex gap-2 flex-wrap items-center mb-3">
  <h2 v-if="wide" class="font-semibold text-base text-slate-900 mr-auto">申请记录 <small class="text-xs text-slate-400 font-normal">{{rows.length}}</small></h2>
  <span v-if="wide" class="pill" v-tip="'仅保存在当前账号的浏览器中，不会授予平台权限'">本地演示</span>
  <label class="search-box"><i aria-hidden="true" class="fa-solid fa-magnifying-glass"></i><input type="search" v-model="term" aria-label="搜索记录" placeholder="搜索名称、用途或类型"></label>
  <select v-choice class="control" aria-label="记录状态" v-model="status"><option value="">全部状态</option><option v-for="s in states" :key="s">{{s}}</option></select>
 </div>
 <p v-if="warning" role="alert" class="text-sm text-rose-600 mb-2">{{warning}}</p>
 <div class="overflow-x-auto">
  <table class="semi-table">
   <thead><tr><th>名称</th><th v-if="wide">类型</th><th v-if="wide">申请内容</th><th v-if="wide">提交时间</th><th>状态</th><th v-if="wide">处理意见</th><th>操作</th></tr></thead>
   <tbody><tr v-for="r in visible" :key="r.id">
    <td data-label="名称"><span v-if="!inApprovalScope(r,'review')">{{r.name}}</span><button v-else class="cell-link !font-semibold text-left" :title="'查看「'+r.name+'」审批流程'" @click.stop="flow=r">{{r.name}}</button><small v-if="!wide" class="block text-xs text-slate-500">{{r.kind}} · {{r.time}}</small></td>
    <td v-if="wide" data-label="类型"><span class="pill">{{r.kind}}</span></td>
    <td v-if="wide" data-label="申请内容"><span class="cell-text" :title="[r.detail,r.method,r.path].filter(Boolean).join(' ')">{{r.detail}} {{r.method}} {{r.path}}</span></td>
    <td v-if="wide" data-label="提交时间" class="whitespace-nowrap text-slate-500">{{r.time}}</td>
    <td data-label="状态"><StatusTag :text="shown(r)"/><small v-if="exp(r)" class="block mt-1 text-11 whitespace-nowrap" :class="{expired:'text-rose-500',soon:'text-amber-600',ok:'text-slate-500'}[exp(r).state]">{{exp(r).state==='expired'?exp(r).date+' 已到期':exp(r).date+' 到期'+(exp(r).state==='soon'?' · 剩 '+exp(r).left+' 天':'')}}</small><small v-if="r.status==='审批中'&&node(r)" class="block mt-1 text-11 text-slate-500 whitespace-nowrap">{{node(r)}}</small><small v-else-if="r.status==='已驳回'&&recordChain(r)[r.rejectedAt??0]" class="block mt-1 text-11 text-rose-500 whitespace-nowrap">驳回于 {{recordChain(r)[r.rejectedAt??0]}}</small></td>
    <td v-if="wide" data-label="处理意见"><span class="cell-text text-slate-500" :title="r.comment">{{r.comment||'—'}}</span></td>
    <td data-label="操作"><div class="flex items-center gap-3">
     <template v-if="r.status==='审批中'">
      <button class="op" @click="confirm(r,'已通过')">模拟通过</button>
      <button class="op" @click="confirm(r,'已驳回')">模拟驳回</button>
      <button class="op op-muted" @click="confirm(r,'已撤回')">撤回</button>
     </template>
     <template v-if="r.status==='已通过'">
      <template v-if="r.kind==='导出申请'&&r.fields?.length&&shown(r)==='已通过'">
       <span v-if="!canExport()" class="text-xs text-slate-500">未获导出权限</span>
       <span v-else-if="approvalBlocker(r,ui.records)" class="text-xs text-rose-600">{{approvalBlocker(r,ui.records)}}</span>
       <button v-else class="op" @click="file(r)">下载</button>
      </template>
      <template v-if="r.kind==='权限申请'&&exp(r)"><span v-if="renewed(r)" class="text-xs text-slate-400">已续期至 {{expiryState(renewed(r))?.date}}</span><span v-else-if="renewing(r)" class="text-xs text-slate-400">续期审批中</span><button v-else class="op" :class="{'!text-amber-600':exp(r).state!=='ok'}" @click="renew(r)">续期</button></template>
      <button v-if="r.kind==='权限申请'&&shown(r)!=='已过期'" class="op" @click="confirm(r,'已撤销')">撤销授权</button>
     </template>
     <template v-if="r.status==='草稿'&&!scope">
      <button class="op" @click="r.kind==='申请'?resume(r):emit('edit',r.kind,r)">编辑草稿</button>
      <button v-if="r.kind==='API'" class="op" @click="confirm(r,'已发布')">模拟发布</button>
     </template>
     <button class="op op-muted" @click="resume(r)">{{r.status==='已驳回'?'修改重提':'返回来源'}}</button>
     <button v-if="['已撤回','已驳回','已撤销'].includes(r.status)" class="op op-danger" @click="confirm(r,'删除')">删除</button>
    </div></td>
   </tr></tbody>
  </table>
  <EmptyState v-if="!rows.length" :text="term?'没有找到匹配的申请':status?'暂无「'+status+'」的申请':'暂无申请记录'" :hint="term||status?'换个关键词，或切换状态筛选':''"><button v-if="term||status" class="minor" @click.stop="term='';status=''">清空筛选</button><a href="#/apply" class="minor">发起权限申请</a></EmptyState>
 </div>
 <Pager v-model:page="page" v-model:size="size" :total="rows.length" :sizes="[5,10,20]"/>
 <dialog ref="dialog" class="rounded-3xl p-6 w-[440px] max-w-[90vw]">
  <form @submit.prevent="decide"><h2 class="font-semibold">{{action==='删除'?'确认删除记录？':current?.status==='审批中'&&['已通过','已驳回'].includes(action)?(action==='已通过'?'同意':'驳回')+'：'+node(current):'确认将状态变更为「'+action+'」？'}}</h2>
   <p class="my-3">{{current?.name}} <span v-if="current" class="pill ml-1">{{recordLevel(current)}} · {{current.kind}}</span></p>
   <p v-if="action==='已通过'&&current?.status==='审批中'&&(current.step||0)+1<recordChain(current).length" class="mb-3 text-xs text-slate-500">通过后流转到第 {{(current.step||0)+2}} 级：{{recordChain(current)[(current.step||0)+1]}} {{APPROVERS[recordChain(current)[(current.step||0)+1]]}}</p>
   <p v-if="action==='已驳回'" class="mb-3 text-xs text-rose-500">驳回后流程结束，申请人修改后重新提交，从第一级重新审批。</p>
   <textarea v-if="action!=='删除'" class="field" placeholder="处理意见" v-model.trim="comment" :required="action==='已驳回'"></textarea>
   <button class="minor mr-2" type="button" @click="dialog.close()">取消</button><button class="primary">确认</button>
  </form>
 </dialog>
 <ApprovalFlow v-if="flow" :record="flow" @close="flow=null"/>
</section>
</template>
