<!--
[INPUT]: 已确认的本体映射、PDS 的指标和字段目录、PDT 已登记版本及个人标签。
[OUTPUT]: 提示下游影响，复核单位冲突，编辑物理字段映射或组合公式。核对依赖版本，说明补零条件，定义和试算分开显示。返回定义保留未改动的试算与层级。
[POS]: 从个人标签显式导入单表口径。不会把原始 SQL 送到共享执行器。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref,watch} from 'vue'
import {tables,labels,specs} from '../../store/catalog.js'
import {identity,canTag,canModel,canField,can} from '../../store/identity.js'
import {M,metricDefinition,modelRow,tags} from '../../mock/catalog.js'
import {metricRequest} from '../../api/metrics.js'
import {aggregates,baseDefinition,dependentMetrics,conceptVersions,inspectMetrics,dimensionMap} from './metricPlan.js'
import MetricRows from './MetricRows.vue'
import HierarchySelect from './HierarchySelect.vue'
import {hierarchyOptions,planHierarchy,hierarchyColumns} from './hierarchyQuery.js'

const props=defineProps({book:Object,act:Function,reload:Function})
const allowed=labels.filter(([,code])=>canTag(code))
const models=tables.filter(([,code])=>canModel(code))
const code=ref(allowed[0]?.[1]||''), form=ref({}), entries=ref([]), preview=ref(null), columns=ref([])
const pending=computed(()=>props.book.reviewMetrics||[])
const definitions=computed(()=>[...props.book.metrics,...pending.value])
const stored=computed(()=>definitions.value.find(a=>a.code===code.value))
const dependents=computed(()=>dependentMetrics(definitions.value,code.value))
const status=k=>pending.value.some(m=>m.code===k)?' · 需复核':props.book.metrics.some(m=>m.code===k)?' · 已登记':''
const own=computed(()=>!stored.value || stored.value.owner===identity.user.id || can('system'))
const fields=computed(()=>(specs[form.value.model]?.fields||[]).map(([k])=>k).filter(k=>canField(form.value.model,k)))
const draft=computed(()=>tags().find(t=>t.values[1]===code.value && t.spec))
const operands=computed(()=>props.book.metrics.filter(m=>m.code!==code.value&&!dependents.value.has(m.code)))
const pendingFields=computed(()=>fields.value.filter(k=>!entries.value.some(r=>r.field===k)))
const nextField=ref(''),showPreview=ref(false)
watch(preview,v=>{showPreview.value=!!v})

const previewChoice=ref({})
const revision=ref(0)
const changed=computed(()=>(stored.value?.revision||0)!==revision.value)
const draftInfo=computed(()=>{
  try{
    const body=definition()
    const info=inspectMetrics([...props.book.metrics,{code:body.code,body}],[body.code],props.book.concepts)
    const dependencies=info.dependencies.filter(m=>m.code!==body.code)
    const versions=Object.fromEntries(dependencies.map(m=>[m.code,m.revision]))
    return {...info,body,versions}
  }catch(e){return {error:e.message}}
})
const options=computed(()=>draftInfo.value.error?[]:hierarchyOptions(props.book,draftInfo.value.dependencies).filter(h=>!h.error))
const selection=computed(()=>planHierarchy(options.value.find(h=>h.code===previewChoice.value.code),previewChoice.value))
const formulaGrain=computed(()=>{
  if(!form.value.formula.left||!form.value.formula.right)return ''
  const {keys,error}=draftInfo.value
  if(error)return error
  if(keys.length)return '共同维度 · '+keys.join(' × ')
  return options.value.length?'无直接共同维度，可选择关系层级汇总。':'无共同维度或可用层级，组合后仅能计算总值'
})
watch(pendingFields,list=>{if(!list.includes(nextField.value))nextField.value=list[0]||''},{immediate:true})
const metricName=k=>labels.find(([,c])=>c===k)?.[0]||k

function fill(body) {
  revision.value=stored.value?.revision||0
  previewChoice.value={}
  nextField.value=''
  const value=body?JSON.parse(JSON.stringify(body)):{model:models[0]?.[1]||'',aggregate:'SUM'}
  entries.value=Object.entries(value.dimensions||{}).map(([name,field])=>({name,field}))
  form.value={...value,kind:value.formula?'formula':'field',filters:value.filters||[],
    formula:value.formula||{left:'',op:'-',right:'',zeroMissing:false}}
  if(!form.value.field)form.value.field=fields.value[0]||''
  preview.value=null
}
watch(code,()=>fill(stored.value?.body),{immediate:true})
watch([form,entries,previewChoice],()=>{preview.value=null},{deep:true})
function changeModel() {
  nextField.value=''
  form.value.field=fields.value[0]||''
  form.value.filters=[]
  entries.value=[]
}
function refresh(){
  props.act(async()=>{
    preview.value=null
    await props.reload()
  },'已刷新指标和层级目录，请重新预览后核对口径')
}
function importTag(){
  props.act(async()=>{
    const tag=draft.value, model=tag.values[3]
    fill(baseDefinition(code.value,modelRow(model)?.values[M.table],metricDefinition(tag.spec,model)))
  },'已载入口径，请核对后登记')
}
function definition(){
  if(!code.value)throw Error('请选择指标')
  const f=form.value
  if(f.kind==='formula'){
    if(!f.formula.left||!f.formula.right)throw Error('请选择左右两项指标')
    return {code:code.value,formula:{...f.formula,zeroMissing:['+','-'].includes(f.formula.op)&&!!f.formula.zeroMissing}}
  }
  if(!fields.value.includes(f.field))throw Error('请选择已授权的模型字段')
  return {code:code.value,model:f.model,field:f.field,aggregate:f.aggregate,unit:f.unit||'',
    dimensions:dimensionMap(entries.value),filters:f.filters}
}
function submit(save,position={}){
  props.act(async()=>{
    const info=draftInfo.value
    if(info.error)throw Error(info.error)
    const {body,versions}=info
    if(!save){
      if(selection.value?.error)throw Error(selection.value.error)
      const hierarchy=selection.value?.query
      const group=hierarchy?[]:(body.formula?info.keys:Object.keys(body.dimensions)).slice(0,12)
      const concepts=body.formula?conceptVersions(group,info.concepts):{}
      try{
        const result=await metricRequest('pdt','/preview',{definition:body,versions,group,concepts,hierarchy,...position})
        columns.value=[...hierarchyColumns(result.hierarchy),...group,code.value]
        preview.value=result
      }catch(e){preview.value=null;throw e}
      return
    }
    preview.value=null
    await metricRequest('pdt','',{definition:body,versions,revision:revision.value})
    await props.reload()
    fill(stored.value?.body)
  },save?'指标版本已登记。已发布的计算任务与 API 保留原口径':'')
}
</script>
<template>
 <section v-if="allowed.length" class="definition">
  <div class="flex flex-wrap items-end gap-3">
   <label class="metric-label">授权指标
    <select v-model="code" v-choice class="field" aria-label="授权指标">
     <option v-for="[name,k] in allowed" :key="k" :value="k">{{name}} · {{k}}{{status(k)}}</option>
    </select>
   </label>
   <span class="text-xs text-slate-500 py-2">{{stored?'v'+stored.revision+' · '+stored.owner:'待登记'}}</span>
   <button type="button" class="op-icon ml-auto" v-tip="'刷新引用'" aria-label="刷新引用" @click="refresh"><i aria-hidden="true" class="fa-solid fa-rotate-right"></i></button>
   <button v-if="draft && own&&!changed" type="button" class="minor" @click="importTag">导入个人标签</button>
  </div>
  <div v-show="!showPreview" class="definition-body">
  <div v-if="pending.length" class="flex flex-wrap items-center gap-2 text-xs text-amber-900 bg-amber-50 rounded-md px-3 py-2">
   <strong>需复核单位 · {{pending.length}} 项</strong>
   <button v-for="m in pending" :key="m.code" type="button" class="op" :aria-pressed="m.code===code" @click="code=m.code">{{metricName(m.code)}} v{{m.revision}}</button>
   <p v-if="stored?.problem" class="w-full break-words">{{stored.problem}}。请修正来源或组合公式后保存新版本。</p>
  </div>
  <p v-if="dependents.size" class="text-xs text-slate-500 break-words">
   可见下游 · {{[...dependents].map(metricName).join('、')}}。基础指标改版会影响这些公式的实时查询。
  </p>
  <p v-if="changed" role="alert" class="bg-amber-50 text-amber-900 px-3 py-2 rounded">
   当前指标已变更，草稿仍保留。重新载入会覆盖本次编辑。
   <button type="button" class="op" @click="fill(stored?.body)">载入最新定义</button>
  </p>
  <div class="def-type" role="group" aria-label="定义方式">
   <button v-for="[id,name] in [['field','模型聚合'],['formula','组合公式']]" :key="id" type="button" :aria-pressed="form.kind===id" @click="form.kind=id">{{name}}</button>
  </div>
  <template v-if="form.kind==='field'">
   <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-[1.4fr_1fr_1fr_.75fr]">
    <label>物理模型<select v-model="form.model" v-choice class="field" aria-label="物理模型" @change="changeModel">
     <option v-for="[name,k] in models" :key="k" :value="k">{{name}} · {{k}}</option>
    </select></label>
    <label>字段<select v-model="form.field" v-choice class="field" aria-label="聚合字段"><option v-for="k in fields" :key="k">{{k}}</option></select></label>
    <label>聚合方式<select v-model="form.aggregate" v-choice class="field" aria-label="聚合方式"><option v-for="(name,k) in aggregates" :key="k" :value="k">{{name}}</option></select></label>
    <label>单位<input v-model.trim="form.unit" class="field" maxlength="16" placeholder="如 分、元、人"></label>
   </div>
   <div class="flex items-center flex-wrap gap-2">
    <strong>可用维度</strong>
    <InfoTip text="维度名用于当前来源。跨模型时在「业务本体」确认同码或对照关系。未添加维度时只计算总值。"/>
    <div v-if="pendingFields.length" class="ml-auto flex max-w-full min-w-0 items-center gap-2">
     <select v-model="nextField" v-choice class="field" aria-label="待添加的维度"><option v-for="k in pendingFields" :key="k">{{k}}</option></select>
     <button type="button" class="minor" @click="entries.push({field:nextField,name:nextField})">添加维度</button>
    </div>
   </div>
   <div v-if="entries.length" class="grid gap-2 sm:grid-cols-2">
    <label v-for="(item,i) in entries" :key="item.field" class="flex items-center gap-2 min-w-0">
     <code class="truncate max-w-[40%]" :title="item.field">{{item.field}}</code> →
     <input v-model="item.name" class="field min-w-0 flex-1" :aria-label="item.field+' 的维度名'">
     <button type="button" class="op" @click.prevent="entries.splice(i,1)">移除</button>
    </label>
   </div>
   <div class="flex flex-wrap items-center gap-2">
    <strong>固定条件</strong><InfoTip text="全部满足后参与聚合。"/>
    <button type="button" class="minor ml-auto" :disabled="!fields.length" @click="form.filters.push({field:fields[0],op:'=',value:''})">添加条件</button>
   </div>
   <div v-for="(f,i) in form.filters" :key="i" class="flex flex-wrap items-center gap-2">
    <div class="flex-1 min-w-32"><select v-choice v-model="f.field" class="field" aria-label="条件字段"><option v-for="k in fields" :key="k">{{k}}</option></select></div>
    <select v-choice v-model="f.op" class="field !w-20" aria-label="运算符"><option v-for="op in ['=','!=','>','>=','<','<=']" :key="op">{{op}}</option></select>
    <input v-model="f.value" class="field flex-1 min-w-28" aria-label="条件值" placeholder="常量值">
    <button type="button" class="op" @click="form.filters.splice(i,1)">移除</button>
   </div>
  </template>
  <template v-else>
   <div class="grid gap-3 sm:grid-cols-[1fr_6rem_1fr]">
    <label v-for="(key,i) in ['left','op','right']" :key="key">{{['左侧指标','运算','右侧指标'][i]}}
     <select v-if="key==='op'" v-choice v-model="form.formula.op" class="field" aria-label="运算">
      <option v-for="op in ['+','-','*','/']" :key="op">{{op}}</option>
     </select>
     <select v-else v-choice v-model="form.formula[key]" class="field" :aria-label="i?'右侧指标':'左侧指标'">
      <option value="">请选择</option>
      <option v-if="form.formula[key]&&!operands.some(m=>m.code===form.formula[key])" :value="form.formula[key]" disabled>{{metricName(form.formula[key])}}（不可用）</option>
      <option v-for="m in operands" :key="m.code" :value="m.code">{{metricName(m.code)}} · {{m.code}}</option>
     </select>
    </label>
   </div>
   <p v-if="draftInfo.versions" class="text-xs text-slate-500 break-words">依赖版本 · {{Object.entries(draftInfo.versions).map(([k,v])=>metricName(k)+' v'+v).join('、')}}</p>
   <p v-if="formulaGrain" class="text-sm text-slate-600">{{formulaGrain}} <InfoTip text="先按共同维度聚合，再计算公式。除数为零时返回 NULL。"/></p>
   <label v-if="['+','-'].includes(form.formula.op)" class="flex items-center gap-2"><input type="checkbox" v-model="form.formula.zeroMissing">未匹配的分组按零计算</label>
   <p v-if="['+','-'].includes(form.formula.op)&&form.formula.zeroMissing" class="text-xs text-slate-500">仅一侧缺少记录时补零。金额为空或两侧均无记录时仍返回 NULL。</p>
  </template>
  <HierarchySelect :options="options" :choice="previewChoice" :selection="selection" analysis @change="previewChoice=$event"/>
  </div>
  <MetricRows v-if="showPreview" :data="preview" :columns="columns" :metrics="[code]" preview @navigate="submit(false,$event)"/>
  <div class="def-actions">
   <button v-if="preview" class="op mr-auto" type="button" @click="showPreview=!showPreview">{{showPreview?'修改定义':'返回预览'}}</button>
   <span v-if="!own" class="mr-auto text-xs text-slate-500">当前版本由 {{stored.owner}} 维护</span>
   <button v-if="!showPreview" type="button" class="minor" v-tip="'层级仅用于预览，登记时保留原始粒度'" :disabled="!book.ready || !can('query') || !!selection?.error" @click="submit(false)">预览前 20 行</button>
   <button v-if="own&&can('develop')&&can('query')" type="button" class="primary" :disabled="changed" @click="submit(true)">{{stored?'保存新版本':'登记指标'}}</button>
  </div>
 </section>
 <p v-else class="py-8 text-center text-slate-500">未找到可用指标。请在当前环境的授权目录中登记标签编码，并向安全中心申请标签及模型字段权限。</p>
</template>

<style scoped>
.definition,.definition-body{display:flex;flex-direction:column;gap:17px;min-width:0;overflow-wrap:anywhere}
.metric-label{display:flex;align-items:center;gap:12px;white-space:nowrap;max-width:100%}
.metric-label select{width:min(265px,55vw)}
.def-type{display:flex;align-self:flex-start;gap:4px;padding:3px;background:#f0f2f7;border-radius:8px}
.def-type button{padding:5px 16px;border-radius:6px;color:var(--metric-muted)}
.def-type [aria-pressed=true]{background:white;color:var(--metric-accent);font-weight:600;box-shadow:0 1px 3px #26334c14}
.definition-body .grid>label:not(.flex) .field{margin-top:6px}
.def-actions{position:sticky;bottom:-2px;z-index:2;display:flex;align-items:center;flex-wrap:wrap;gap:9px;justify-content:flex-end;background:white;border-top:1px solid var(--metric-line);padding-top:15px}
</style>
