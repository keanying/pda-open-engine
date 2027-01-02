<!--
[INPUT]: 来自标签目录的选中任务或预选指标。当前环境的任务或接口目录、登录授权、可用的本体映射和从查询转入的口径。
[OUTPUT]: 同步普通 API 密钥状态。分开显示调试、管理、编辑与密钥。保留目录位置。订阅回执标明目标账号和版本。
[POS]: PDT 与 PDD 共享。向 MetricWorkbench 提供当前标题和返回动作。订阅和管理以服务端校验为准。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {directory as endpointDirectory} from '../../store/endpoints.js'
import {computed,ref,watch,onUnmounted,nextTick} from 'vue'
import {can,identity} from '../../store/identity.js'
import {metricRequest} from '../../api/metrics.js'
import CopyButton from './CopyButton.vue'
import {modes,batchNotice} from './metricPlan.js'
import MetricCallExample from './MetricCallExample.vue'
import MetricRegistryInfo from './MetricRegistryInfo.vue'
import {publishedLevels} from './hierarchyQuery.js'
import MetricPlanner from './MetricPlanner.vue'

const props=defineProps({module:String,book:Object,act:Function,reload:Function,source:Object,initialCode:String})
const api=props.module==='pdd',editor=ref(props.source||null)
const label=api?'接口':'任务',mayEdit=can('develop')&&can('query')
const keywords=ref(''),page=ref(1),selected=ref(props.initialCode||''),confirm=ref(''),account=ref(''),key=ref('')

const emit=defineEmits(['change','backToQuery'])
const info=ref(false),keyOpen=ref(false),filter=ref(''),directory=ref(),origin=ref(null)
const entries=computed(()=>api?props.book.services:props.book.jobs)
const current=computed(()=>entries.value.find(i=>i.code===selected.value))
const exposed=computed(()=>publishedLevels(props.book,current.value?.query?.hierarchy))
const states={ready:'计算成功',running:'计算中',failed:'计算失败',scope_changed:'批次范围不匹配'}
const owner=item=>mayEdit&&(item.owner===identity.user.id||can('system'))
const editable=computed(()=>current.value?.query&&owner(current.value))
const callable=computed(()=>api&&current.value?.query&&!current.value.disabled&&!current.value.stale)
const managing=computed(()=>info.value||!callable.value)
const filtered=computed(()=>entries.value.filter(item=>{
  if(filter.value==='mine'&&item.owner!==identity.user.id)return false
  if(filter.value==='subscribed'&&!item.subscribed)return false
  if(filter.value==='issues'&&!issue(item))return false
  return (item.name+' '+item.code+' '+item.owner).toLowerCase().includes(keywords.value.trim().toLowerCase())
}))
const pages=computed(()=>Math.max(1,Math.ceil(filtered.value.length/8)))
const visible=computed(()=>filtered.value.slice((page.value-1)*8,page.value*8))
watch([keywords,filter],()=>{page.value=1})
watch(pages,n=>{page.value=Math.min(n,page.value)})
watch(()=>current.value?.revision,()=>{account.value=confirm.value=''})
watch(current,(next,old)=>{if(selected.value&&old&&!next)leave()})
onUnmounted(()=>{key.value=''})
const screen=computed(()=>{
  const backLabel='返回'+label+'列表'
  if(editor.value){
    const title=editor.value.code?'编辑'+label:api?'发布指标 API':'新建计算任务'
    return {id:'edit',title,backLabel:current.value?'返回'+label+'详情':api&&editor.value===props.source?'返回指标查询':backLabel,back:finishEdit}
  }
  if(keyOpen.value)return {id:'key',title:'服务端密钥',backLabel,back:leave}
  const item=current.value
  if(!item)return null
  return {id:item.code+'/'+(managing.value?'info':'call'),title:item.name,method:api?item.method:'',refresh:true,
    backLabel,back:leave,call:!managing.value,toggle:callable.value?toggleInfo:null}
})
defineExpose({screen})

function issue(item){
  return item.disabled||item.stale||!item.query||['failed','scope_changed'].includes(item.refresh?.state)
}
function status(item){
  if(item.disabled)return '已停用'
  if(item.stale)return '需复核'
  if(!item.query)return '无数据权限'
  return item.mode==='realtime'?'已上线':states[item.refresh?.state]||'待计算'
}
function mode(item){
  const job=item.job&&props.book.jobs?.find(j=>j.code===item.job.code&&j.revision===item.job.revision)
  return modes[job?.mode||item.mode]
}
function remember(){
  origin.value=document.activeElement
  emit('change')
}
function inspect(item){
  remember()
  selected.value=item.code
  info.value=false
}
function toggleInfo(){
  info.value=!info.value
  confirm.value=account.value=''
}
function edit(item){
  if(!current.value)remember()
  editor.value=item
  confirm.value=account.value=''
}
async function finishEdit(saved){
  if(api&&!saved&&props.source&&editor.value===props.source){emit('backToQuery');return}
  editor.value=null
  if(current.value){
    if(saved)info.value=true
    return
  }
  if(saved){
    keywords.value=filter.value=''
    await nextTick()
    const index=filtered.value.findIndex(item=>item.code===saved)
    if(index>=0)page.value=1+Math.floor(index/8)
  }
  await leave(!!saved)
}
async function leave(keepNotice=false){
  if(!keepNotice)emit('change')
  selected.value=confirm.value=account.value=key.value=''
  keyOpen.value=info.value=false
  await nextTick()
  const source=origin.value?.isConnected?origin.value:directory.value?.querySelector('input')
  source?.focus({preventScroll:true})
  source?.scrollIntoView({block:'nearest'})
  origin.value=null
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
  },{refresh:'计算完成',disable:label+'已停用',grant:`已为 ${account.value} 授权订阅 v${item.revision}`,remove:`已撤销 ${account.value} 对 v${item.revision} 的订阅`}[action])
}
function credential(action){
  props.act(async()=>{
    key.value=''
    const result=await metricRequest('pdd','/key',{action})
    key.value=result.key
    if(endpointDirectory.engine)endpointDirectory.hasKey=!!result.key
    confirm.value=''
  },action==='rotate'?'已生成新密钥，请及时复制':'服务端密钥已撤销')
}

</script>
<template>
 <MetricPlanner v-if="editor" :asset="editor" :module="module" :book="book" :act="act" :reload="reload" @done="finishEdit"/>
 <section v-else-if="keyOpen" class="keys">
  <p>此密钥适用于当前环境中本账号订阅的普通与指标接口。请只保存在可信服务端。</p>
  <div v-if="key" class="key-result">
   <strong>仅显示一次，请立即复制</strong>
   <code>{{key}}</code>
   <CopyButton class="minor" :text="key" hint="复制服务端密钥" label="复制"/>
   <button type="button" class="op" @click="key=''">隐藏密钥</button>
  </div>
  <div v-else-if="confirm" class="key-actions">
   <p>旧密钥将立即失效，使用旧密钥的调用会中断。</p>
   <button type="button" class="minor" @click="confirm=''">取消</button>
   <button type="button" class="primary danger" @click="credential(confirm)">{{confirm==='rotate'?'确认生成':'确认撤销'}}</button>
  </div>
  <div v-else class="key-actions">
   <button type="button" class="primary" @click="confirm='rotate'">生成或更换</button>
   <button type="button" class="op-danger" @click="confirm='revoke'">撤销</button>
  </div>
 </section>
  <section v-show="!editor&&!keyOpen&&!current" ref="directory" class="registry">
   <div class="reg-tools">
    <label class="reg-search"><i class="fa-solid fa-magnifying-glass" aria-hidden="true"></i>
     <input type="search" v-model="keywords" :aria-label="'搜索'+label" placeholder="搜索名称、编码或负责人">
    </label>
    <select v-model="filter" class="field" v-choice :aria-label="label+'范围'">
     <option value="">全部{{label}}</option><option v-if="api" value="subscribed">我已订阅</option>
     <option value="mine">我负责的</option><option value="issues">需关注</option>
    </select>
    <button type="button" class="op-icon" v-tip="'刷新状态'" aria-label="刷新状态" @click="act(reload,'已更新计算状态')"><i class="fa-solid fa-rotate-right" aria-hidden="true"></i></button>
    <button v-if="api&&can('query')" type="button" class="op-icon" v-tip="'服务端密钥'" aria-label="服务端密钥" @click="remember();keyOpen=true"><i class="fa-solid fa-key" aria-hidden="true"></i></button>
    <button v-if="mayEdit" type="button" class="primary" :disabled="!book.ready" @click="edit({})"><i aria-hidden="true" class="fa-solid fa-plus"></i>{{api?'发布指标 API':'新建计算任务'}}</button>
   </div>
   <div class="reg-grid" :class="{tasks:!api}">
    <div class="reg-line reg-head" aria-hidden="true">
     <span>{{label}}名称</span><span class="reg-mode">计算方式</span>
     <span class="reg-owner">负责人</span><span>状态</span><span>{{api?'订阅':'操作'}}</span><span></span>
    </div>
    <article v-for="item in visible" :key="item.code" class="reg-line">
     <div class="reg-title">
      <span v-if="api" class="metric-verb" :data-method="item.method">{{item.method}}</span>
      <div>
       <button class="reg-name" type="button" :aria-label="item.name" @click="inspect(item)">{{item.name}}</button>
       <div class="reg-id"><code>{{item.code}}</code><span>v{{item.revision}}</span><span v-if="api" class="small-sub">{{item.subscribed?'已订阅':'未订阅'}}</span></div>
      </div>
     </div>
     <span class="reg-mode">{{mode(item)}}<small v-if="item.mode==='scheduled'">每 {{item.interval}} 分钟</small></span>
     <span class="reg-owner">{{item.owner}}</span>
     <span class="reg-status" :class="{warn:issue(item),off:item.disabled,ok:!issue(item)&&(item.mode==='realtime'||item.refresh?.state==='ready')}">{{status(item)}}</span>
     <span v-if="api" class="reg-sub" :class="{yes:item.subscribed}">{{item.subscribed?'已订阅':'未订阅'}}</span>
     <span v-else class="reg-task"><button v-if="owner(item)&&item.query&&!item.disabled&&!item.stale" type="button" class="op" :disabled="!book.ready" @click="command(item,'refresh')">立即计算</button></span>
     <i class="fa-solid fa-chevron-right" aria-hidden="true"></i>
     <p v-if="item.query&&batchNotice(item.refresh?.state,item.refresh?.batch)" class="reg-alert" role="status">{{batchNotice(item.refresh.state,item.refresh.batch)}}</p>
    </article>
   </div>
   <div v-if="!visible.length" class="reg-empty">
    <p>{{keywords||filter?'没有匹配的'+label:'当前环境暂无可见'+label}}</p>
    <button v-if="keywords||filter" class="op" type="button" @click="keywords=filter=''">清空筛选</button>
   </div>
   <div class="reg-foot">
    <span>共 {{filtered.length}} 个{{label}}</span>
    <template v-if="pages>1">
     <button type="button" class="minor" :disabled="page===1" @click="page--">上一页</button>
     {{page}} / {{pages}}
     <button type="button" class="minor" :disabled="page>=pages" @click="page++">下一页</button>
    </template>
   </div>
  </section>
  <template v-if="current&&!editor">
   <MetricCallExample v-if="callable" v-show="!managing" :key="current.code+':'+current.revision" :item="current" :book="book"
      :levels="exposed" :act="act" :previewable="mayEdit&&current.subscribed"/>
   <MetricRegistryInfo v-if="managing" :item="current" :api="api" :owner="owner(current)" :editable="!!editable" :book="book" :levels="exposed"
      v-model:account="account" v-model:confirmation="confirm" @edit="edit(current)" @command="command(current,$event)"/>
  </template>
</template>

<style scoped>
.registry,.keys{font-size:13px;line-height:1.5;color:var(--metric-ink)}
.reg-tools,.reg-foot,.key-actions,.key-result{display:flex;flex-wrap:wrap;align-items:center;gap:10px}
.reg-tools{margin-bottom:16px}
.reg-tools .primary,.reg-tools .field,.reg-search,.keys .primary,.keys .minor{font-size:13px;height:34px;border-radius:7px;margin:0}
.reg-tools .primary{background:var(--metric-accent);padding-inline:14px;gap:7px}
.reg-tools .primary:hover{background:#383ab5}
.reg-tools .field{width:132px;border:1px solid var(--metric-line);background-color:white;margin-right:auto}
.reg-search{display:flex;align-items:center;gap:10px;border:1px solid #dfe3ee;padding-inline:12px;flex:0 1 322px;color:var(--metric-muted)}
.reg-search:focus-within{border-color:var(--metric-accent)}
.reg-search input{width:100%;min-width:0;outline:none;background:transparent;color:var(--metric-ink);font-size:13px}
.reg-search input::placeholder{color:#7a859e}
.reg-tools .op-icon{height:33px;width:33px}
.reg-grid{--cols:minmax(0,2.6fr) minmax(90px,1fr) minmax(72px,.85fr) minmax(96px,.95fr) minmax(56px,.6fr) 12px}
.reg-line{display:grid;grid-template-columns:var(--cols);align-items:center;gap:8px 14px;padding:13px 16px;border-bottom:1px solid var(--metric-line);color:#485771;overflow-wrap:anywhere}
.reg-head{padding-block:10px;color:#64728d;font-size:12px;background:var(--metric-surface);border-radius:7px 7px 0 0;border:none;font-weight:500}
article.reg-line{position:relative;isolation:isolate}
article.reg-line:hover,article.reg-line:focus-within{background:#f6f7ff}
.reg-title{display:flex;gap:14px;align-items:center}
.reg-title>div{min-width:0}
.reg-name{display:block;font-size:14px;line-height:21px;font-weight:600;color:var(--metric-ink);text-align:left;max-width:100%}
.reg-name::after{content:'';position:absolute;inset:0;z-index:1}
.reg-line:hover .reg-name,.reg-line:focus-within .reg-name{color:var(--metric-accent)}
.reg-id{display:flex;flex-wrap:wrap;align-items:baseline;gap:2px 9px;font-size:11px;color:var(--metric-muted);margin-top:2px}
.small-sub{display:none}
.reg-id code{min-width:0}
.reg-id span{color:#737e97}
.reg-line>.fa-chevron-right{font-size:10px;color:#8590a8}
.reg-status{display:inline-flex;align-items:center;gap:7px;line-height:18px;font-size:12px}
.reg-status::before{content:'';background:#8795ac;width:6px;height:6px;border-radius:50%;flex:none}
.reg-status.ok::before{background:#16a27a}
.reg-status.warn:not(.off){color:#a43c24}
.reg-status.warn:not(.off)::before{background:#dd6739}
.reg-sub{font-size:12px;color:#738099}
.reg-sub.yes{color:var(--metric-ok)}
.reg-task button{position:relative;z-index:2;font-size:12px}
.reg-mode small{display:block;color:var(--metric-muted);font-size:11px}
.reg-alert{grid-column:1/-1;font-size:12px;color:#9f5007}
.reg-empty{text-align:center;color:var(--metric-muted);padding:64px 10px}
.reg-empty button{margin-top:10px}
.reg-foot{font-size:12px;margin-top:14px;color:var(--metric-muted)}
.reg-foot span{margin-right:auto}
.keys{display:grid;gap:20px;padding-block:10px 16px}
.key-actions p,.key-result strong,.key-result code{width:100%;overflow-wrap:anywhere}
.key-actions p,.key-result strong{color:#9f5007}
.key-result code{padding:12px;background:var(--metric-surface);border-radius:6px}
@media(max-width:820px){
 .reg-grid{--cols:minmax(0,2fr) minmax(90px,1fr) 102px 72px 12px}
 .reg-owner{display:none}
 .reg-search{flex:1 1 200px}
 .reg-tools{gap:6px}
}
@media(max-width:660px){
 .reg-grid{--cols:minmax(0,1fr) auto 10px}
 .reg-head,.reg-owner,.reg-mode,.reg-sub{display:none}
 .small-sub{display:inline}
 .reg-line{padding:12px 3px;column-gap:10px}
 .reg-title{gap:10px}
 .reg-task{grid-row:2;grid-column:1/3;justify-self:start}
 .reg-task:empty{display:none}
 .reg-title .reg-name{font-size:13px}
 .reg-tools .field{width:102px}
 .reg-search{flex-basis:100%}
 .reg-tools .primary{padding-inline:9px}
 .reg-tools .op-icon{width:26px}
 .reg-grid.tasks .reg-task{margin-top:-4px}
}
@media(max-width:395px){
 .reg-grid .reg-title{align-items:flex-start;flex-direction:column;gap:5px}
 .reg-tools .primary{font-size:12px}
 .reg-tools .primary i{display:none}
 .reg-tools .field{width:96px}
}
</style>
