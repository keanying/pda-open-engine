<!--
[INPUT]: 已确认本体映射、共享指标目录、可用任务、已选择的版本和用户选择的查询。
[OUTPUT]: 标注已分享的计算任务。独立选择指标，按步骤配置分组与查看结果。刷新后展示版本差异，保留可用草稿。保留已执行时间分组的中文列名。保存分层任务，按开发和查询权限保留计算方式和已选范围转为 API。
[POS]: 三个模块使用同一查询结构。跨模块只传口径，不传结果行。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref,watch} from 'vue'
import MetricPicker from './MetricPicker.vue'
import {labels} from '../../store/catalog.js'
import {can,canCreateApi,isShared} from '../../store/identity.js'
import {metricRequest} from '../../api/metrics.js'
import {planChanges,queryDraft,queryBody,groupLabels,inspectMetrics,conceptVersions,modes,groupSummary,batchNotice} from './metricPlan.js'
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
const headers=ref({}),results=ref(false),panel=ref()
const concepts=computed(()=>Object.fromEntries(props.book.concepts.map(c=>[c.code,c])))
const dimension=k=>concepts.value[k]?.body?.name||k
const metric=k=>labels.find(([,key])=>key===k)?.[0]||k
const modeHelp={
  scheduled:'由当前环境的 PDG 调度器按间隔刷新。',
  precomputed:'保存后点击「立即计算」生成批次。',
  materialized:'读取任务的完整批次，发布人与读取人需具有相同行范围。',
  realtime:'每次查询或翻页重新计算。'
}
const specReady=computed(()=>props.book.ready&&(useJob.value?!!job.value:!!draft.value.metrics.length&&!selection.value?.error))
const tip=computed(()=>useJob.value?'发布时引用完整任务，请先返回全部范围。':'发布时保留当前层级，将已下钻范围设为固定筛选。')
watch(results,()=>panel.value?.scrollTo(0,0),{flush:'post'})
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
  results.value=false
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
      headers.value=groupLabels(q,spec.job?concepts.value:grouping.value.concepts,spec.job?job.value.timeGrains:{})
      columns.value=[...hierarchyColumns(result.hierarchy),...(q.group||[]),...q.metrics]
      executed.value=spec
      data.value=result
      results.value=true
    }catch(e){resetResults();throw e}
  })
}
function transfer(){
  props.act(async()=>{
    const spec=scopeForPublication(executed.value,data.value.hierarchy)
    emit('publish',{...spec,mode:spec.job?'materialized':'realtime'})
  })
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
    emit('done',code.value)
  },old.revision&&!confirmed.value?'':api?'接口已发布，请为新版本授权订阅':'计算任务已保存')
}
</script>
<template>
 <section class="planner" :class="{'with-results':results}">
  <aside class="plan-source">
   <div class="origin-title">
    <strong>计算方式</strong><InfoTip :text="modeHelp[mode]"/>
    <button type="button" class="op-icon ml-auto" aria-label="刷新目录" v-tip="'刷新目录'" @click="refreshCatalog"><i class="fa-solid fa-rotate-right" aria-hidden="true"></i></button>
   </div>
   <select v-model="mode" v-choice class="field" aria-label="计算方式">
    <option v-for="[k,title] in options" :key="k" :value="k">{{title}}</option>
   </select>
   <template v-if="useJob">
    <label class="mt-3"><strong>计算任务</strong>
     <select v-model="jobCode" v-choice class="field mt-2" aria-label="计算任务">
      <option value="">选择任务</option>
      <option v-if="jobCode&&!job" :value="jobCode" disabled>{{jobCode}}（已失效）</option>
      <option v-for="item in jobs" :key="item.code" :value="item.code">{{item.name}} · {{item.code}} v{{item.revision}}{{isShared(item)?' · 已分享':''}}</option>
     </select>
    </label>
    <p v-if="!jobs.length" class="hint">暂无可用任务，请先到标签中心保存计算任务。</p>
    <div v-if="job" class="job-summary">
     <span>{{job.code}} · v{{job.revision}}</span>
     <span>{{job.refresh?.ready?'最近计算 '+new Date(job.refresh.ready).toLocaleString('zh-CN',{hour12:false}):'尚无成功批次'}}</span>
    </div>
   </template>
   <MetricPicker v-else v-model="draft.metrics" :metrics="book.metrics"/>
  </aside>
  <div class="plan-main">
   <div ref="panel" class="plan-body">
    <div v-if="changes.length" role="status" class="plan-warning">
     <strong>{{analysis?'上次查询':'原口径'}}的引用已变更</strong> · {{changes.join('、')}}。请核对后再{{analysis?'查询':'提交'}}。
    </div>
    <div v-show="!results" class="plan-fields">
     <div v-if="!analysis" class="basics">
      <label>{{api?'接口名称':'任务名称'}}<input v-model.trim="name" class="field" maxlength="100" :placeholder="api?'输入接口名称':'输入任务名称'"></label>
      <label>{{api?'API ID':'任务编码'}}<input v-model.trim="code" class="field" :disabled="!!old.revision" placeholder="字母、数字、下划线" maxlength="128"></label>
      <label v-if="api">请求方式<select v-model="method" v-choice class="field" aria-label="请求方式"><option>GET</option><option>POST</option></select></label>
      <label v-if="mode==='scheduled'">间隔（分钟）<input v-model.number="interval" type="number" min="1" max="43200" class="field"></label>
     </div>
     <template v-if="useJob">
      <dl v-if="job" class="plan-summary">
       <dt>输出指标</dt><dd>{{job.query.metrics.map(metric).join('、')}}</dd>
       <dt>默认分组</dt><dd>{{groupSummary(job.query,concepts,job.timeGrains)}}</dd>
       <template v-if="job.query.hierarchy"><dt>最细层级</dt><dd>{{dimension(job.query.hierarchy.finest)}}</dd></template>
       <template v-for="(values,k) in job.query.where" :key="k"><dt>{{dimension(k)}}</dt><dd>{{values.join('、')}}</dd></template>
      </dl>
      <div v-else class="plan-empty"><i class="fa-regular fa-clock" aria-hidden="true"></i>选择计算任务以查看指标和分组</div>
      <p v-if="jobNotice" class="plan-warning" role="status">{{jobNotice}}</p>
     </template>
     <template v-else>
      <p v-if="old.stale" class="plan-warning">原本体或计算任务已更新，请先确认映射与口径。</p>
      <div v-if="!draft.metrics.length" class="plan-empty">
       <i class="fa-solid fa-chart-column" aria-hidden="true"></i>
       <strong>选择要输出的指标</strong>
       <span>选择后可设置层级、分组和筛选条件</span>
      </div>
      <MetricSelection :draft="draft" :keys="grouping.keys" :concepts="grouping.concepts" :conflicts="grouping.conflicts"
       :dependencies="grouping.dependencies" :selected-concepts="selectedConcepts" :previous="old.query?.concepts"
       :selection="selection" :has-hierarchy="hierarchies.some(h=>!h.error)" :filter-keys="grouping.filterKeys">
       <HierarchySelect :options="hierarchies" :choice="hierarchy" :selection="selection" :analysis="analysis" @change="hierarchy=$event"/>
      </MetricSelection>
      <p v-if="grouping.error&&draft.metrics.length" class="text-rose-600">{{grouping.error}}</p>
      <section v-if="api&&mode==='realtime'&&(choices.length||parameters.length)" class="param-choices">
       <strong>开放筛选参数</strong>
       <InfoTip text="仅开放未固定的公共维度，调用方可以传入多个值。"/>
       <label v-for="k in choices" :key="k" v-tip="k"><input v-model="parameters" type="checkbox" :value="k">{{dimension(k)}}</label>
       <button v-for="k in parameters.filter(k=>!choices.includes(k))" :key="k" type="button" class="op-danger" @click="parameters.splice(parameters.indexOf(k),1)">移除 {{k}}</button>
      </section>
     </template>
    </div>
    <MetricRows v-if="analysis&&results" :data="data" :columns="columns" :headers="headers"
       :metrics="executed.query?.metrics||job?.query.metrics" @page="run" @navigate="run(1,$event)"/>
   </div>
   <div v-if="confirmed" class="plan-warning confirm" role="status">
    <span>{{api?'发布后，旧版本订阅失效，须重新授权。':'新版本将使引用旧任务的接口暂停返回结果，需重新绑定。'}}</span>
    <button type="button" class="op" @click="confirmed=false">继续编辑</button>
   </div>
   <div class="plan-actions">
    <template v-if="analysis">
     <button v-if="data" type="button" class="op mr-auto" @click="results=!results">
      <i class="fa-solid" :class="results?'fa-sliders':'fa-table'" aria-hidden="true"></i> {{results?'修改条件':'返回结果'}}
     </button>
     <select v-if="!results" v-choice v-model.number="pageSize" class="field rows" aria-label="每页行数">
      <option v-for="n in [20,50,100,500]" :value="n" :key="n">{{n}} 行 / 页</option>
     </select>
     <button v-if="results&&canCreateApi()" type="button" v-tip="tip" class="minor" @click="transfer">转为指标 API</button>
     <button type="button" class="primary" :disabled="!specReady||!can('query')" @click="run()">
      <i class="fa-solid fa-play" aria-hidden="true"></i> 查询指标
     </button>
    </template>
    <template v-else>
     <button type="button" class="minor" @click="emit('done')">取消</button>
     <button type="button" class="primary" :disabled="!specReady" @click="submit">{{confirmed?'确认':''}}{{api?'发布 API':'保存任务'}}</button>
    </template>
   </div>
  </div>
 </section>
</template>

<style scoped>
.planner{display:grid;grid-template-columns:clamp(248px,26%,300px) minmax(0,1fr);height:clamp(380px,calc(var(--dialog-limit) - 110px),560px);font-size:13px;color:var(--metric-ink);overflow-wrap:anywhere}
.plan-source,.plan-main,.plan-body,.plan-fields{display:flex;flex-direction:column;min-width:0;min-height:0}
.plan-source{gap:10px;padding:15px 20px 17px;background:var(--metric-surface);border-right:1px solid var(--metric-line);overflow:auto}
.plan-source>*{flex:none;min-width:0}
.plan-source .metric-picker{flex:auto;margin-top:9px;min-height:160px}
.origin-title,.plan-actions,.param-choices,.confirm{display:flex;align-items:center;gap:9px;flex-wrap:wrap}
.job-summary{display:grid;gap:5px}
.hint,.job-summary,.plan-empty{font-size:12px;color:var(--metric-muted)}
.plan-empty{flex:1;align-items:center;justify-content:center;display:flex;flex-direction:column;text-align:center;gap:7px;min-height:124px}
.plan-empty i{font-size:25px;color:#8589e8;margin-bottom:9px}
.plan-empty strong{color:#48566c;font-size:14px;font-weight:500}
.plan-body{flex:1;overflow:auto;padding:22px 24px;gap:17px;scrollbar-gutter:stable;scroll-padding-block:15px}
.plan-fields{flex:1 0 auto;gap:18px}
.basics{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:14px 18px;border-bottom:1px solid var(--metric-line);padding-bottom:18px}
.basics label{display:grid;gap:6px;font-weight:500}
.basics .field{font-weight:400}
.param-choices{padding-top:14px;border-top:1px solid var(--metric-line)}
.param-choices label{display:flex;gap:6px;align-items:center}
.plan-summary{display:grid;grid-template-columns:auto minmax(0,1fr);gap:18px 28px}
.plan-summary dt{color:var(--metric-muted)}
.plan-actions{border-top:1px solid var(--metric-line);padding:15px 22px;justify-content:flex-end}
.plan-actions .rows{width:120px}
.plan-warning{padding:10px 13px;background:#fff8e8;color:#91520c;font-size:12px;border-radius:6px}
.confirm{justify-content:space-between;margin:0 20px 9px}
@media(max-width:740px){
 .planner{display:block;height:auto}
 .plan-source{padding:13px 16px;border-right:none;border-bottom:1px solid var(--metric-line)}
 .plan-body{padding:16px;overflow:visible;scrollbar-gutter:auto}
 .plan-actions{position:sticky;bottom:0;background:white;z-index:3;padding:12px 15px}
 .with-results .plan-source{display:none}
 .plan-empty{min-height:64px}
 .plan-empty i{display:none}
 .basics{gap:10px}
}
@media(max-width:485px){.basics{grid-template-columns:minmax(0,1fr)}}
</style>
