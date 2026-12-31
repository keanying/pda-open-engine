<!--
[INPUT]: 当前业务模块、服务端指标目录和本次打开的页签。
[OUTPUT]: 打开业务本体和层级画布、指标登记、任务、查询或发布弹窗，转 API 时保留查询视图，统一展示请求状态和错误。
[POS]: PDT、PDQ、PDD 页面入口。关闭弹窗后销毁表单、结果和一次性密钥。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref,nextTick} from 'vue'
import {identity} from '../../store/identity.js'
import {metricRequest} from '../../api/metrics.js'
import MetricDefinition from './MetricDefinition.vue'
import MetricOntology from './MetricOntology.vue'
import MetricHierarchy from './MetricHierarchy.vue'
import MetricRegistry from './MetricRegistry.vue'
import MetricPlanner from './MetricPlanner.vue'

const props=defineProps({module:String,label:String,start:String})
const dialog=ref(),book=ref(),tab=ref(''),busy=ref(false),error=ref(''),notice=ref(''),transfer=ref()
const titles={pdt:'共享指标',pdq:'指标查询',pdd:'指标 API'}
const title=computed(()=>tab.value==='relations'?'本体关系画布':tab.value==='publish'?titles.pdd:titles[props.module])
async function reload(){
  book.value=await metricRequest(props.module)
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
function choose(name){
  error.value=notice.value=''
  tab.value=name
}
async function open(){
  choose(props.start||props.module)
  dialog.value.showModal()
  await act(reload)
}
async function publish(spec){
  transfer.value=spec
  choose('publish')
  await nextTick()
}
function clear(){
  transfer.value=book.value=null
  tab.value=''
}
</script>
<template>
 <button type="button" class="minor" @click.stop="open"><i aria-hidden="true" class="fa-solid text-xs" :class="start==='relations'?'fa-sitemap':'fa-chart-column'"></i>{{label||titles[module]}}</button>
 <dialog ref="dialog" class="semi-modal" :class="tab==='relations'?'w-[1080px]':'w-[900px]'" :aria-label="title" @click.stop @close="clear" @cancel="busy&&$event.preventDefault()">
  <form @submit.prevent>
  <header class="semi-modal-h">
   <h2 tabindex="-1" autofocus>{{title}}</h2>
   <span class="text-xs text-slate-500">{{identity.environment}} · 服务端</span>
   <button type="button" class="op-icon ml-auto" :disabled="busy" aria-label="关闭" @click="dialog.close()"><i aria-hidden="true" class="fa-solid fa-xmark"></i></button>
  </header>
  <div class="semi-modal-b text-sm">
   <fieldset v-if="book" class="min-w-0 space-y-4" :disabled="busy" :inert="busy">
    <nav v-if="module==='pdt'" class="semi-tabs">
     <button type="button" :class="{on:tab==='pdt'}" @click="choose('pdt')">指标定义</button>
     <button type="button" :class="{on:tab==='concepts'}" @click="choose('concepts')">业务本体</button>
     <button type="button" :class="{on:tab==='relations'}" @click="choose('relations')">关系画布</button>
     <button type="button" :class="{on:tab==='jobs'}" @click="choose('jobs')">计算任务</button>
    </nav>
    <button v-if="tab==='publish'" class="op" type="button" @click="choose('pdq')"><span aria-hidden="true">← </span>返回指标查询</button>
    <p v-if="!book.ready" class="p-3 text-xs bg-amber-50 rounded-md text-amber-800">当前环境尚未连接指标数据源。请配置 metrics.{{identity.environment}} 后再查询、计算或发布。</p>
    <MetricDefinition v-if="tab==='pdt'" :book="book" :act="act" :reload="reload"/>
    <MetricOntology v-else-if="tab==='concepts'" :book="book" :act="act" :reload="reload"/>
    <MetricHierarchy v-else-if="tab==='relations'" :book="book" :act="act" :reload="reload" @concepts="choose('concepts')"/>
    <KeepAlive v-if="module==='pdq'">
     <MetricPlanner v-if="tab==='pdq'" module="pdq" :book="book" :act="act" :reload="reload" @publish="publish"/>
    </KeepAlive>
    <MetricRegistry v-if="['jobs','pdd','publish'].includes(tab)" :module="tab==='publish'?'pdd':module" :book="book" :act="act" :reload="reload" :source="transfer"/>
   </fieldset>
   <button v-else-if="!busy" type="button" class="minor" @click="act(reload)">重新加载</button>
  </div>
  <footer class="semi-modal-f text-sm">
   <span v-if="busy" role="status" class="mr-auto text-slate-500">正在请求服务…</span>
   <span v-else-if="error" role="alert" class="mr-auto text-rose-600 break-words">{{error}}</span>
   <span v-else-if="notice" role="status" class="mr-auto text-emerald-700">{{notice}}</span>
   <button class="minor" type="button" :disabled="busy" @click="dialog.close()">关闭</button>
  </footer>
  </form>
 </dialog>
</template>
