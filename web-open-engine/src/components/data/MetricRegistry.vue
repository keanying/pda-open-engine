<!--
[INPUT]: 冻结的本体版本、当前环境的任务或服务版本、最近计算状态和 PDS 角色。
[OUTPUT]: 搜索分页、刷新、改版、停用、版本订阅、可钻层级和按路径预览已订阅的响应。标出共同时间粒度、目录批次、行范围差异与失败后保留的批次。
[POS]: PDT 维护计算任务，PDD 维护接口。服务端密钥只在生成后显示一次。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref,watch,onUnmounted} from 'vue'
import {can,identity} from '../../store/identity.js'
import {metricRequest} from '../../api/metrics.js'
import CopyButton from './CopyButton.vue'
import {modes,groupingText,batchNotice} from './metricPlan.js'
import MetricCallExample from './MetricCallExample.vue'
import {publishedLevels} from './hierarchyQuery.js'
import MetricPlanner from './MetricPlanner.vue'

const props=defineProps({module:String,book:Object,act:Function,reload:Function,source:Object})
const api=props.module==='pdd',editor=ref(props.source||null)
const label=api?'接口':'任务',mayEdit=can('develop')&&can('query')
const keywords=ref(''),page=ref(1),selected=ref(''),confirm=ref(''),account=ref(''),key=ref('')
const exposed=item=>publishedLevels(props.book,item.query?.hierarchy)
const states={ready:'计算成功',running:'计算中',failed:'计算失败',scope_changed:'批次范围不匹配'}
const filtered=computed(()=>(api?props.book.services:props.book.jobs).filter(i=>
  (i.name+' '+i.code+' '+i.owner).toLowerCase().includes(keywords.value.trim().toLowerCase())))
const pages=computed(()=>Math.max(1,Math.ceil(filtered.value.length/8)))
const visible=computed(()=>filtered.value.slice((page.value-1)*8,page.value*8))
watch(keywords,()=>{page.value=1;selected.value=''})
watch(pages,n=>{page.value=Math.min(n,page.value)})
watch(page,()=>{selected.value=''})
watch(selected,()=>{confirm.value='';account.value=''})
onUnmounted(()=>{key.value=''})
const owner=item=>mayEdit&&(item.owner===identity.user.id||can('system'))
function inspect(item){
  selected.value=selected.value===item.code?'':item.code
}
function command(item,action) {
  const version=api?{apiId:item.code,revision:item.revision}:{jobId:item.code,revision:item.revision}
  const path=api?'/refresh':'/jobs/refresh'
  props.act(async()=>{
    if(action==='refresh'){
      try{await metricRequest(props.module,path,version)}
      catch(e){await props.reload();throw e}
    }else if(action==='disable')await metricRequest(props.module,api?'/publish':'/jobs',{...(api?version:{code:item.code,revision:item.revision}),disabled:true})
    else{
      if(!account.value)throw Error('请填写订阅账号 ID')
      await metricRequest('pdd','/subscription',{...version,account:account.value,remove:action==='remove'})
    }
    confirm.value=''
    await props.reload()
  },{refresh:'计算完成',disable:label+'已停用',grant:'已授权当前版本',remove:'已取消当前版本的订阅'}[action])
}
function credential(action){
  props.act(async()=>{
    key.value=''
    const result=await metricRequest('pdd','/key',{action})
    key.value=result.key
    confirm.value=''
  },action==='rotate'?'已生成新密钥，请及时复制':'服务端密钥已撤销')
}
</script>
<template>
 <MetricPlanner v-if="editor" :asset="editor" :module="module" :book="book" :act="act" :reload="reload" @done="editor=null;selected='';confirm=''"/>
 <section v-else class="space-y-4">
  <div class="flex gap-2 flex-wrap items-center">
   <input type="search" class="field min-w-40 flex-1" v-model="keywords" :aria-label="'搜索'+label" placeholder="输入名称、编码或负责人">
   <button type="button" class="minor" @click="act(reload,'已更新计算状态')">刷新状态</button>
   <button v-if="mayEdit" type="button" class="primary" :disabled="!book.ready" @click="editor={};key='';confirm=''">{{api?'发布指标 API':'新建计算任务'}}</button>
  </div>
  <p v-if="!visible.length" class="text-slate-500 text-center py-6">{{keywords?'没有匹配记录':'当前环境暂无可见'+label}}</p>
  <article v-for="item in visible" :key="item.code" class="rounded-lg border border-slate-200 p-3 space-y-3">
   <div class="flex gap-3 flex-wrap items-center">
    <div class="flex-1 min-w-0 basis-full sm:basis-44">
     <button class="op font-semibold break-all text-left" type="button" :aria-expanded="selected===item.code" @click="inspect(item)">{{item.name}}</button>
     <p class="mt-1 text-xs text-slate-500 break-all">{{item.code}} · v{{item.revision}} · {{item.owner}} · {{item.method}} {{modes[item.mode]}}{{item.mode==='scheduled'?' / '+item.interval+' 分钟':''}}</p>
    </div>
    <span v-if="api&&item.subscribed" class="text-xs text-emerald-700">已订阅</span>
    <span class="text-xs" :class="item.disabled||item.stale||['failed','scope_changed'].includes(item.refresh?.state)?'text-rose-600':'text-slate-600'">
     {{item.disabled?'已停用':item.stale?'需复核映射或任务':!item.query?'无数据权限':item.mode==='realtime'?'已上线':states[item.refresh?.state]||'待计算'}}
    </span>
    <div class="flex items-center flex-wrap gap-3">
     <button v-if="owner(item)&&item.query&&!item.disabled&&!item.stale&&!item.job&&item.mode!=='realtime'" type="button" class="op" :disabled="!book.ready" @click="command(item,'refresh')">立即计算</button>
     <button v-if="owner(item)&&item.query" type="button" class="op" @click="editor=item;key='';confirm=''">{{item.disabled?'重新启用':'编辑'}}</button>
     <button type="button" class="op" @click="inspect(item)">{{selected===item.code?'收起':api?'调用与订阅':'详情'}}</button>
    </div>
   </div>
   <p v-if="item.query&&batchNotice(item.refresh?.state,item.refresh?.batch)" class="text-xs text-amber-800" role="status">{{batchNotice(item.refresh.state,item.refresh.batch)}}</p>
   <div v-if="selected===item.code" class="space-y-2 bg-slate-50 p-3 rounded-md text-sm break-words">
    <p v-if="item.job">计算任务 · {{item.job.code}} v{{item.job.revision}}</p>
    <template v-if="item.query">
     <p>指标 · {{item.query.metrics.join('、')}}　分组 · {{groupingText(item.query,item.timeGrains)}}</p>
     <p v-if="item.query.hierarchy">层级 · {{item.query.hierarchy.code}} v{{item.query.hierarchy.revision}}　{{exposed(item).map(l=>l.name).join(' → ')}}　默认 {{item.query.hierarchy.level}}</p>
     <p v-if="item.query.concepts" class="text-xs text-slate-500">本体版本 · {{Object.entries(item.query.concepts).map(([k,v])=>k+' v'+v).join('、')}}</p>
     <p v-if="item.query.versions" class="text-xs text-slate-500">冻结版本 · {{Object.entries(item.query.versions).map(([k,v])=>k+' v'+v).join('、')}}</p>
     <p v-for="(v,k) in item.query.where" :key="k">固定筛选 · {{k}} ∈ {{v.join('、')}}</p>
     <p v-if="item.refresh?.ready" class="text-slate-500 text-xs">{{api?'目录批次':'最近成功批次'}} · {{new Date(item.refresh.ready).toLocaleString()}} · {{item.refresh.batch}}</p>
    </template>
    <template v-if="api&&!item.disabled">
     <MetricCallExample v-if="item.query&&!item.stale" :key="item.code+':'+item.revision" :item="item" :levels="exposed(item)" :act="act" :previewable="mayEdit&&item.subscribed"/>
     <div v-if="can('grant')" class="flex flex-wrap items-center gap-2">
      <input v-model.trim="account" class="field flex-1 min-w-32" aria-label="订阅账号 ID" placeholder="输入订阅账号 ID" @input="confirm=''">
      <button type="button" class="minor" :disabled="!account||!!item.stale" @click="confirm='grant'">授权订阅</button>
      <button type="button" class="op-danger" :disabled="!account" @click="confirm='remove'">撤销订阅</button>
     </div>
     <p v-else-if="!item.subscribed" class="text-xs text-slate-500">请由权限管理员为账号 {{identity.user.id}} 授权订阅此版本。</p>
    </template>
    <button v-if="owner(item)&&!item.disabled" type="button" class="op-danger" @click="confirm='disable'">停用{{label}}</button>
    <div v-if="['grant','remove','disable'].includes(confirm)" class="flex flex-wrap gap-2 items-center text-amber-800">
     {{confirm==='disable'?'停用后将停止刷新，引用方无法继续读取。':(confirm==='grant'?'授权 ':'撤销 ')+account+' 对 v'+item.revision+' 的订阅。'}}
     <button type="button" class="minor" @click="confirm=''">取消</button>
     <button type="button" class="primary" @click="command(item,confirm)">确认</button>
    </div>
   </div>
  </article>
  <div v-if="pages>1" class="flex gap-3 justify-end items-center">
   <button type="button" class="minor" :disabled="page===1" @click="page--">上一页</button>
   {{page}} / {{pages}}
   <button type="button" class="minor" :disabled="page>=pages" @click="page++">下一页</button>
  </div>
  <section v-if="api&&can('query')" class="border-t border-slate-100 pt-3 space-y-2">
   <div class="flex items-center flex-wrap gap-3">
    <strong>服务端密钥</strong><InfoTip text="同一环境下，本账号的全部指标接口共用密钥。请仅在可信服务端配置，勿放入网页或地址栏。"/>
    <button type="button" class="minor ml-auto" @click="confirm='rotate'">生成或更换</button>
    <button type="button" class="op-danger" @click="confirm='revoke'">撤销</button>
   </div>
   <div v-if="['rotate','revoke'].includes(confirm)" class="flex flex-wrap gap-3 text-amber-800 items-center">
    旧密钥将立即失效，使用旧密钥的调用会中断。
    <button type="button" class="minor" @click="confirm=''">取消</button>
    <button type="button" class="primary" @click="credential(confirm)">{{confirm==='rotate'?'确认生成':'确认撤销'}}</button>
   </div>
   <div v-if="key" class="flex gap-2 flex-wrap items-center">
    <span class="text-xs text-amber-800">仅显示一次</span>
    <code class="min-w-0 flex-1 break-all text-xs">{{key}}</code>
    <CopyButton class="minor" :text="key" hint="复制服务端密钥" label="复制"/>
    <button type="button" class="op" @click="key=''">关闭</button>
   </div>
  </section>
 </section>
</template>
