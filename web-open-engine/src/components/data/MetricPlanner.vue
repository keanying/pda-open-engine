<!--
[INPUT]: 已确认本体映射、共享指标目录、可用任务、已选择的版本和用户选择的查询。
[OUTPUT]: 就地刷新引用并列出版本差异，提示批次可用性，按路径查询与翻页。保留已执行时间分组的中文列名。保存分层任务，保留已选范围转为 API。
[POS]: 三个模块使用同一查询结构。跨模块只传口径，不传结果行。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref,watch} from 'vue'
import {can,canModule} from '../../store/identity.js'
import {metricRequest} from '../../api/metrics.js'
import {planChanges,queryDraft,queryBody,groupLabels,inspectMetrics,conceptVersions,modes,groupingText,batchNotice} from './metricPlan.js'
import MetricSelection from './MetricSelection.vue'
import MetricRows from './MetricRows.vue'
import HierarchySelect from './HierarchySelect.vue'
import {hierarchyOptions,planHierarchy,hierarchyGrouping,hierarchyColumns,scopeForPublication,resultPage} from './hierarchyQuery.js'

const props=defineProps({module:String,book:Object,asset:Object,act:Function,reload:Function})
const emit=defineEmits(['done','publish'])
const api=props.module==='pdd', analysis=props.module==='pdq', old=props.asset||{}
const draft=ref(queryDraft(old.query))
const method=ref(old.method||'POST'),mode=ref(old.job?'materialized':(old.mode||(analysis?'realtime':'scheduled')))
const name=ref(old.name||''),code=ref(old.code||''),interval=ref(old.interval||60)
const parameters=ref(old.parameters?[...old.parameters]:[])
const jobs=computed(()=>props.book.jobs.filter(j=>!j.disabled&&!j.stale&&j.query))
const jobCode=ref(old.job?.code||'')
const job=computed(()=>jobs.value.find(j=>j.code===jobCode.value))
const jobNotice=computed(()=>batchNotice(job.value?.refresh?.state,job.value?.refresh?.batch))
const useJob=computed(()=>mode.value==='materialized')
const options=computed(()=>Object.entries(modes).filter(([k])=>api || (analysis?['realtime','materialized']:['scheduled','precomputed']).includes(k)))
const hierarchy=ref({...old.query?.hierarchy})
const metrics=computed(()=>{
  try{return inspectMetrics(props.book.metrics,draft.value.metrics,props.book.concepts)}
  catch(e){return {keys:[],error:e.message}}
})
const hierarchies=computed(()=>hierarchyOptions(props.book,metrics.value.dependencies))
const selection=computed(()=>planHierarchy(hierarchies.value.find(h=>h.code===hierarchy.value.code),hierarchy.value))
const grouping=computed(()=>metrics.value.error?metrics.value:hierarchyGrouping(metrics.value,selection.value,props.book.concepts))
const choices=computed(()=>grouping.value.keys.filter(k=>!draft.value.filters.some(f=>f.key===k)))
const data=ref(null),executed=ref(null),columns=ref([]),confirmed=ref(false),pageSize=ref(50)
const headers=ref({})
const previous=ref(old)
const changes=computed(()=>planChanges(previous.value,props.book))
const selectedKeys=computed(()=>[...new Set([
  ...draft.value.group,...draft.value.filters.map(f=>f.key),...(mode.value==='realtime'?parameters.value:[])
])])
const selectedConcepts=computed(()=>selectedKeys.value
  .filter(k=>Object.hasOwn(grouping.value.concepts||{},k))
  .map(k=>grouping.value.concepts[k]))
function resetResults(){
  data.value=executed.value=null
  confirmed.value=false
}
watch([draft,hierarchy,mode,jobCode,pageSize,parameters,method,interval,name],resetResults,{deep:true})
// 从发布页返回时，如果目录已切换口径，不再展示旧结果。
watch(changes,items=>{if(items.length)resetResults()})
function refreshCatalog(){
  props.act(async()=>{
    resetResults()
    await props.reload()
  },'目录已刷新。已保留编辑内容，请核对口径。')
}
function source(){
  if(useJob.value){
    if(!job.value)throw Error('请选择可用的计算任务')
    return {job:{code:job.value.code,revision:job.value.revision}}
  }
  if(grouping.value.error)throw Error(grouping.value.error)
  if(selection.value?.error)throw Error(selection.value.error)
  const query=queryBody(draft.value,grouping.value.keys,grouping.value.filterKeys)
  if(selection.value)query.hierarchy=selection.value.query
  const selected=selectedKeys.value
  const concepts=conceptVersions(selected,grouping.value.concepts)
  if(selected.some(k=>Object.hasOwn(previous.value.query?.concepts||{},k)&&!Object.hasOwn(concepts,k)&&!selection.value?.levels?.some(l=>l.code===k)))throw Error('已选本体映射不可用，请移除该维度或在 PDT 重新确认')
  return {query:{...query,concepts,versions:grouping.value.versions}}
}
function run(page,position){
  props.act(async()=>{
    // 翻页、下钻和转 API 复用产生当前结果的请求。服务端发现目录改版时会拒绝旧版本。
    const spec=page==null?source():executed.value, q=spec.query||job.value?.query
    const nav=resultPage(data.value,page,position)
    if(page==null){
      previous.value=spec
      resetResults()
    }
    try{
      const result=await metricRequest('pdq',spec.job?'/batch':'/query',{...(spec.job||spec),...nav,pageSize:pageSize.value})
      const concepts=spec.job?Object.fromEntries(props.book.concepts.map(m=>[m.code,m])):grouping.value.concepts
      headers.value=groupLabels(q,concepts,spec.job?job.value.timeGrains:{})
      columns.value=[...hierarchyColumns(result.hierarchy),...(q.group||[]),...q.metrics]
      executed.value=spec
      data.value=result
    }catch(e){data.value=executed.value=null;throw e}
  })
}
function transfer(){
  props.act(async()=>emit('publish',scopeForPublication(executed.value,data.value.hierarchy)))
}
function submit(){
  props.act(async()=>{
    const spec=source()
    if(!/^[A-Za-z_]\w{0,127}$/.test(code.value)||!name.value)throw Error('请填写名称和有效编码，编码由字母、数字及下划线组成，首位不能是数字')
    const payload={...spec,revision:old.revision||0,name:name.value,mode:mode.value}
    if(mode.value==='scheduled'){
      if(!Number.isInteger(interval.value)||interval.value<1||interval.value>43200)throw Error('间隔应为 1 至 43200 的整数')
      payload.interval=interval.value
    }
    if(api){
      Object.assign(payload,{apiId:code.value,method:method.value})
      if(mode.value==='realtime'){
        if(parameters.value.some(k=>!choices.value.includes(k)))throw Error('请移除已固定或不兼容的开放参数')
        payload.parameters=parameters.value
      }
    }else payload.code=code.value
    if(old.revision&&!confirmed.value){confirmed.value=true;return}
    await metricRequest(props.module,api?'/publish':'/jobs',payload)
    await props.reload()
    emit('done')
  },old.revision&&!confirmed.value?'':api?'接口已发布，请为新版本授权订阅':'计算任务已保存')
}
</script>
<template>
 <section class="space-y-4">
  <div class="grid gap-3 sm:grid-cols-2" v-if="!analysis">
   <label>{{api?'API ID':'任务编码'}}<input v-model.trim="code" class="field" :disabled="!!old.revision" placeholder="字母、数字、下划线" maxlength="128"></label>
   <label>{{api?'接口名称':'任务名称'}}<input v-model.trim="name" class="field" maxlength="100"></label>
  </div>
  <div class="flex items-center flex-wrap gap-3">
   <label class="min-w-40">计算方式<select v-model="mode" v-choice class="field" aria-label="计算方式">
    <option v-for="[k,title] in options" :key="k" :value="k">{{title}}</option>
   </select></label>
   <label v-if="api">请求方式<select v-model="method" v-choice class="field" aria-label="请求方式"><option>GET</option><option>POST</option></select></label>
   <label v-if="mode==='scheduled'">间隔（分钟）<input v-model.number="interval" type="number" min="1" max="43200" class="field"></label>
   <button type="button" class="op ml-auto self-end mb-1" @click="refreshCatalog"><i class="fa-solid fa-rotate text-xs" aria-hidden="true"></i> 刷新目录</button>
  </div>
  <div v-if="changes.length" role="status" class="rounded-md bg-amber-50 text-amber-900 p-3 text-xs break-words">
   <strong>{{analysis?'上次查询':'原口径'}}的引用已变更</strong> · {{changes.join('、')}}。请核对后再{{analysis?'查询':'提交'}}。
  </div>
  <div v-if="mode!=='realtime'" class="text-xs text-slate-500">
   <p v-if="mode==='scheduled'">由当前环境的 PDG 调度器刷新</p>
   <p v-if="mode==='precomputed'">保存后，点击「立即计算」生成批次</p>
   <p v-if="useJob">读取任务的完整批次，发布人与读取人需具有相同行范围</p>
  </div>
  <div v-if="useJob" class="space-y-2">
   <label>计算任务<select v-model="jobCode" v-choice class="field" aria-label="计算任务">
    <option value="">选择任务</option>
    <option v-if="jobCode&&!job" :value="jobCode" disabled>{{jobCode}}（已失效）</option>
    <option v-for="item in jobs" :key="item.code" :value="item.code">{{item.name}} · {{item.code}} v{{item.revision}}</option>
   </select></label>
   <p v-if="!jobs.length" class="text-slate-500">暂无可用任务，请先到标签中心保存计算任务。</p>
   <div v-else-if="job" class="p-3 rounded-lg bg-slate-50 text-sm space-y-1 break-words">
    <p>分组 · {{groupingText(job.query)}}　指标 · {{job.query.metrics.join('、')}}</p>
    <p v-if="jobNotice" class="text-amber-800" role="status">{{jobNotice}}</p>
    <p v-if="job.refresh?.ready||!jobNotice" class="text-slate-500">{{job.refresh?.ready?'最近计算 '+new Date(job.refresh.ready).toLocaleString():'尚无成功批次'}}</p>
    <p v-if="job.query.hierarchy">关系层级 · {{job.query.hierarchy.code}} v{{job.query.hierarchy.revision}}　默认 {{job.query.hierarchy.level}}　最细 {{job.query.hierarchy.finest}}</p>
   </div>
  </div>
  <template v-else>
   <p v-if="old.stale" class="text-amber-700">原本体或计算任务已更新，请先确认映射与口径。</p>
   <MetricSelection :book="book" :draft="draft" :keys="grouping.keys" :concepts="grouping.concepts" :conflicts="grouping.conflicts"
    :dependencies="grouping.dependencies" :selected-concepts="selectedConcepts" :previous="old.query?.concepts"
    :selection="selection" :has-hierarchy="hierarchies.some(h=>!h.error)" :filter-keys="grouping.filterKeys">
    <HierarchySelect :options="hierarchies" :choice="hierarchy" :selection="selection" :analysis="analysis" @change="hierarchy=$event"/>
   </MetricSelection>
   <p v-if="grouping.error" class="text-rose-600">{{grouping.error}}</p>
   <section v-if="api&&mode==='realtime'">
    <strong>开放筛选参数</strong>
    <div class="mt-2 flex flex-wrap gap-3">
     <label v-for="k in choices" :key="k" class="flex gap-2 items-center"><input v-model="parameters" type="checkbox" :value="k">{{k}}</label>
     <button v-for="k in parameters.filter(k=>!choices.includes(k))" :key="k" type="button" class="op-danger" @click="parameters.splice(parameters.indexOf(k),1)">移除 {{k}}</button>
     <span v-if="!choices.length" class="text-slate-500 text-xs">暂无未固定的公共维度</span>
    </div>
   </section>
  </template>
  <div v-if="confirmed" class="flex flex-wrap items-center gap-3 text-amber-800 bg-amber-50 rounded-md p-3">
   <span>{{api?'发布后，旧版本订阅失效，须重新授权。':'新版本将使引用旧任务的接口暂停返回结果，需重新绑定。'}}请确认口径。</span>
   <button type="button" class="op" @click="confirmed=false">取消</button>
  </div>
  <div class="flex flex-wrap gap-2 items-center justify-end border-t border-slate-100 pt-3">
   <template v-if="analysis">
    <select v-choice v-model.number="pageSize" class="field !w-32" aria-label="每页行数"><option v-for="n in [20,50,100,500]" :value="n" :key="n">{{n}} 行 / 页</option></select>
    <button v-if="data && can('develop') && canModule('PDD')" type="button" class="minor" @click="transfer">转为指标 API</button>
    <button type="button" class="primary" :disabled="!book.ready || !can('query') || (!useJob&&!!selection?.error)" @click="run()">查询指标</button>
   </template>
   <template v-else>
    <button type="button" class="minor" @click="emit('done')">取消</button>
    <button type="button" class="primary" :disabled="!book.ready||(!useJob&&!!selection?.error)" @click="submit">{{confirmed?'确认':''}}{{api?'发布 API':'保存任务'}}</button>
   </template>
  </div>
  <p v-if="analysis&&data?.hierarchy" class="text-xs text-slate-500">{{useJob?'转为接口时引用完整任务，需先返回全部范围。':'转为接口将保留当前层级，并把已下钻的范围加入固定筛选。'}}</p>
  <MetricRows v-if="analysis" :data="data" :columns="columns" :headers="headers" @page="run" @navigate="run(1,$event)"/>
 </section>
</template>
