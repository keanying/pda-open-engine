<!--
[INPUT]: PDT 物理模型或标签目录预选项。当前业务模块、服务端指标目录、目录子视图标题和返回动作。
[OUTPUT]: 支持指定标签、计算任务及查询初值。打开业务本体和层级画布、指标登记、任务、查询或发布弹窗，转 API 时保留查询视图，统一列表、单项操作及选择栏的弹窗框架。
[POS]: PDT、PDQ、PDD 页面入口。关闭弹窗后销毁表单、结果和一次性密钥。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref,nextTick,watch} from 'vue'
import {source} from '../../store/catalog.js'
import {identity} from '../../store/identity.js'
import {metricRequest} from '../../api/metrics.js'
import MetricDefinition from './MetricDefinition.vue'
import MetricOntology from './MetricOntology.vue'
import MetricHierarchy from './MetricHierarchy.vue'
import MetricRegistry from './MetricRegistry.vue'
import MetricPlanner from './MetricPlanner.vue'

const props=defineProps({module:String,label:String,start:String,headless:Boolean})
const emit=defineEmits(['closed'])
const initial=ref({})
const dialog=ref(),book=ref(),tab=ref(''),busy=ref(false),error=ref(''),notice=ref(''),transfer=ref()
const registry=ref(),ontology=ref(),body=ref(),heading=ref()
const screen=computed(()=>registry.value?.screen||ontology.value?.screen)
const inRegistry=computed(()=>['jobs','pdd','publish'].includes(tab.value))
const split=computed(()=>tab.value==='pdq'||screen.value?.id==='edit'||screen.value?.call)
const titles={pdt:'共享指标',pdq:'指标查询',pdd:'指标 API'}
const title=computed(()=>screen.value?.title||(tab.value==='relations'?'本体关系画布':tab.value==='publish'?titles.pdd:titles[props.module]))
watch([tab,()=>screen.value?.id],async ([tabId,current],[lastTab,previous])=>{
  await nextTick()
  if(!dialog.value?.open)return
  if(!current&&previous&&tabId===lastTab)return
  body.value?.scrollTo(0,0)
  if(current)heading.value?.focus({preventScroll:true})
})
function clearNotice(){error.value=notice.value=''}
function back(){
  clearNotice()
  if(tab.value==='publish'&&!screen.value)choose('pdq')
  else screen.value?.back()
}
async function reload(){
  const next=await metricRequest(props.module)
  if(props.module==='pdt'&&source.starrocks&&tab.value==='pdt'){
    next.physical=(await metricRequest('pdt','/models')).models
  }
  book.value=next
}
async function act(operation,message=''){
  if(busy.value)return
  error.value=notice.value=''
  busy.value=true
  try{
    await operation()
    notice.value=message
  }catch(e){error.value=e.message||'请求失败，请稍后再试'}
  finally{busy.value=false}
}
function createJob(code){
  choose('jobs',{query:{metrics:[code]}})
}
function choose(name,spec){
  transfer.value=spec
  error.value=notice.value=''
  tab.value=name
  if(name==='pdt'&&source.starrocks&&book.value&&!book.value.physical)act(reload)
}
async function open(options={}){
  initial.value=options
  choose(options.tab||props.start||props.module,options.transfer)
  dialog.value.showModal()
  await act(reload)
}
async function publish(spec){
  choose('publish',spec)
  await nextTick()
}
defineExpose({open})
function clear(){
  initial.value={}
  transfer.value=book.value=null
  emit('closed')
  tab.value=''
}
</script>
<template>
 <button v-if="!headless" type="button" class="minor" @click.stop="open()"><i aria-hidden="true" class="fa-solid text-xs" :class="start==='relations'?'fa-sitemap':'fa-chart-column'"></i>{{label||titles[module]}}</button>
 <dialog ref="dialog" class="semi-modal metric-dialog" :class="{'registry-mode':inRegistry,'split-mode':split,'wide-mode':tab==='relations'||tab==='pdq'}" :aria-label="title" @click.stop @close="clear" @cancel="busy&&$event.preventDefault()">
  <form @submit.prevent>
  <header class="semi-modal-h">
   <button v-if="screen||tab==='publish'" type="button" class="op-icon" :disabled="busy" :aria-label="screen?.backLabel||'返回指标查询'" v-tip="screen?.backLabel||'返回指标查询'" @click="back"><i aria-hidden="true" class="fa-solid fa-arrow-left"></i></button>
   <span v-if="screen?.method" class="metric-verb" :data-method="screen.method">{{screen.method}}</span>
   <h2 ref="heading" tabindex="-1" autofocus>{{title}}</h2>
   <span v-if="!screen" class="metric-env">{{identity.environment}}</span>
   <div class="ml-auto"></div>
   <button v-if="screen?.toggle" type="button" class="metric-info" :disabled="busy" @click="clearNotice();screen.toggle()">
    <i aria-hidden="true" class="fa-solid" :class="screen.call?'fa-sliders':'fa-play'"></i>{{screen.call?'接口管理':'返回调试'}}
   </button>
   <button v-if="screen?.refresh" type="button" class="op-icon" :disabled="busy" aria-label="刷新状态" v-tip="'刷新状态'" @click="act(reload,'已更新计算状态')">
    <i aria-hidden="true" class="fa-solid fa-rotate-right"></i>
   </button>
   <button type="button" class="op-icon" :disabled="busy" aria-label="关闭" @click="dialog.close()"><i aria-hidden="true" class="fa-solid fa-xmark"></i></button>
  </header>
  <div ref="body" class="semi-modal-b text-sm">
   <fieldset v-if="book" class="min-w-0" :class="{'space-y-4':!split}" :disabled="busy" :inert="busy">
    <nav v-if="module==='pdt'&&!screen" class="semi-tabs">
     <button type="button" :class="{on:tab==='pdt'}" @click="choose('pdt')">指标定义</button>
     <button type="button" :class="{on:tab==='concepts'}" @click="choose('concepts')">业务本体</button>
     <button type="button" :class="{on:tab==='relations'}" @click="choose('relations')">关系画布</button>
     <button type="button" :class="{on:tab==='jobs'}" @click="choose('jobs')">计算任务</button>
    </nav>
    <p v-if="!book.ready" class="p-3 text-xs bg-amber-50 rounded-md text-amber-800">当前环境尚未连接指标数据源。请配置 metrics.{{identity.environment}} 后再查询、计算或发布。</p>
    <MetricDefinition v-if="tab==='pdt'&&(!source.starrocks||book.physical)" :initial="initial" @calculate="createJob" :book="book" :act="act" :reload="reload"/>
    <MetricOntology ref="ontology" v-else-if="tab==='concepts'" :book="book" :act="act" :reload="reload"/>
    <MetricHierarchy v-else-if="tab==='relations'" :book="book" :act="act" :reload="reload" @concepts="choose('concepts')"/>
    <KeepAlive v-if="module==='pdq'">
     <MetricPlanner v-if="tab==='pdq'" :asset="initial.asset" module="pdq" :book="book" :act="act" :reload="reload" @publish="publish"/>
    </KeepAlive>
    <MetricRegistry v-if="inRegistry" ref="registry" @change="clearNotice" @back-to-query="choose('pdq')" :module="tab==='publish'?'pdd':module" :book="book" :act="act" :reload="reload" :source="transfer" :initial-code="initial.job"/>
   </fieldset>
   <button v-else-if="!busy" type="button" class="minor" @click="act(reload)">重新加载</button>
  </div>
  <footer v-if="busy||error||notice" class="semi-modal-f text-sm">
   <span v-if="busy" role="status" class="mr-auto text-slate-500">正在请求服务…</span>
   <span v-else-if="error" role="alert" class="mr-auto text-rose-600 break-words">{{error}}</span>
   <span v-else-if="notice" role="status" class="mr-auto text-emerald-700">{{notice}}</span>
  </footer>
  </form>
 </dialog>
</template>

<style scoped>
.metric-dialog{width:900px;--metric-ink:#202942;--metric-muted:#63718a;--metric-line:#e6e9f0;--metric-surface:#f7f8fb;--metric-accent:#4c4edb;--metric-ok:#087962}
.metric-dialog.wide-mode{width:1060px}
.metric-dialog.registry-mode{width:980px}
.metric-dialog.split-mode{width:1060px}
.metric-dialog .semi-modal-h{color:var(--metric-ink)}
.metric-dialog h2{min-width:0;overflow:hidden;white-space:nowrap;text-overflow:ellipsis;outline:none}
.metric-dialog .op-icon{height:30px;width:30px;font-size:14px}
.metric-dialog :deep(button:focus-visible),.metric-dialog :deep(summary:focus-visible){outline:2px solid var(--metric-accent);outline-offset:2px}
.metric-dialog :deep(.metric-verb){display:inline-flex;flex:none;align-items:center;justify-content:center;color:#116959;background:#e6f7ee;min-width:48px;padding:2px 7px;border-radius:5px;font:600 11px/18px 'JetBrains Mono',monospace}
.metric-dialog :deep(.metric-verb[data-method="POST"]){background:#edf0ff;color:#4747bf}
.metric-env{border-radius:4px;background:#f1f3f7;color:#53617b;padding:2px 6px;font-size:11px}
.metric-info{display:flex;flex:none;align-items:center;gap:6px;color:#4d5c77;font-size:13px;font-weight:500}
.metric-info:hover{color:var(--metric-accent)}
.metric-dialog .semi-modal-h{padding:16px 22px;gap:10px}
.metric-dialog .semi-modal-b{padding-bottom:20px;font-size:13px;line-height:1.55;color:var(--metric-ink)}
.metric-dialog .semi-tabs>button{font-size:13px}
.metric-dialog :deep(.field){min-width:0;min-height:34px;font-size:13px;background:white;border:1px solid #dfe4ef;border-radius:7px}
.metric-dialog :deep(.field:focus){border-color:#8689ed;box-shadow:0 0 0 2px #5557dd10}
.metric-dialog :deep(select.field){max-width:100%}
.metric-dialog :deep(.field:disabled){background:var(--metric-surface)}
.metric-dialog :deep(input[type=checkbox]){width:14px;height:14px;flex:none;accent-color:var(--metric-accent)}
.metric-dialog :deep(label:has(input[type=checkbox])){cursor:pointer}
.metric-dialog :deep(:is(.primary,.minor)){font-size:13px;min-height:32px;border-radius:7px;display:inline-flex;align-items:center;justify-content:center;gap:6px;padding:0 12px}
.metric-dialog :deep(.op){font-size:13px}
.metric-dialog :deep(.primary){background:var(--metric-accent)}
.metric-dialog :deep(.primary:hover:not(:disabled)){background:#383abd}
.metric-dialog :deep(.primary:disabled){opacity:.5}
.metric-dialog :deep(.primary.danger){background:#c9334e}
.metric-dialog :deep(.text-xs){font-size:12px;line-height:1.5}
.metric-dialog :deep(.text-sm){font-size:13px}
.metric-dialog :deep(:is(input,textarea)::placeholder){color:#8896ac}

.metric-dialog .semi-modal-f{padding:9px 22px;border-top:1px solid var(--metric-line);font-size:13px}
.split-mode .semi-modal-h{border-bottom:1px solid var(--metric-line)}
.split-mode .semi-modal-b{padding:0}
.split-mode .semi-modal-b>fieldset>p{margin:10px}
@media(max-width:680px){
 .metric-dialog .semi-modal-h{padding:10px;gap:5px}
 .metric-dialog h2{font-size:14px;line-height:20px;white-space:normal;overflow-wrap:anywhere;display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical}
 .metric-dialog:not(.split-mode) .semi-modal-b{padding:0 14px 16px}
 .metric-dialog :deep(:is(.primary,.minor)){font-size:12px;padding:0 9px}
 .metric-dialog .semi-tabs{gap:11px}
 .metric-dialog .semi-tabs>button{font-size:12px}
 .metric-dialog .metric-info{font-size:12px}
 .metric-dialog .metric-info i,.metric-dialog .metric-verb{display:none}
}
</style>
