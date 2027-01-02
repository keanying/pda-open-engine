<!--
[INPUT]: 授权模型与指标、已确认的本体、SqlAssistant 的草稿状态和 metricLineage 的口径说明。
[OUTPUT]: 双向转换聚合和 SQL。核对公式依赖与影响。采用 AI 草稿后按当前口径试算，确认分组、条件、单位和样例再登记。
[POS]: 从个人标签显式导入单表口径。不会把原始 SQL 送到共享执行器。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref,watch} from 'vue'
import SqlAssistant from './SqlAssistant.vue'
import SqlEditor from '../editor/SqlEditor.vue'
import {tables,labels,specs} from '../../store/catalog.js'
import {identity,canTag,canModel,canField,can} from '../../store/identity.js'
import {M,metricDefinition,modelRow,tags} from '../../mock/catalog.js'
import {metricRequest} from '../../api/metrics.js'
import {calculation,conditions} from './metricLineage.js'
import {aggregates,baseDefinition,definitionFromSql,definitionSql,dependentMetrics,conceptVersions,inspectMetrics,dimensionMap} from './metricPlan.js'
import MetricRows from './MetricRows.vue'
import HierarchySelect from './HierarchySelect.vue'
import {hierarchyOptions,planHierarchy,hierarchyColumns} from './hierarchyQuery.js'

const props=defineProps({book:Object,act:Function,reload:Function,initial:{type:Object,default:()=>({})}})
const emit=defineEmits(['calculate'])
const live=computed(()=>Array.isArray(props.book.physical))
const mayCreate=computed(()=>live.value && identity.user?.data?.allTags && can('develop') && can('query'))
const allowed=computed(()=>{
  const names=new Map(labels.map(([name,k])=>[k,name]))
  for(const item of props.book.metrics)if(item.body.name)names.set(item.code,item.body.name)
  return [...names].filter(([k])=>canTag(k)).map(([k,name])=>[name,k])
})
const creating=ref(!!mayCreate.value&&(!!props.initial.create||!allowed.value.length))
const selected=ref(props.initial.code||allowed.value[0]?.[1]||'')
const name=ref(''),custom=ref(''),sql=ref('')
const code=computed(()=>creating.value?custom.value:selected.value)
const registered=computed(()=>(props.book.physical||[]).filter(m=>m.revision&&m.status==='registered'))
const models=computed(()=>creating.value?registered.value.map(m=>[m.name,m.code]):tables.filter(([,k])=>canModel(k)))
const form=ref({}), entries=ref([]), preview=ref(null), columns=ref([])
const pending=computed(()=>props.book.reviewMetrics||[])
const definitions=computed(()=>[...props.book.metrics,...pending.value])
const stored=computed(()=>creating.value?undefined:definitions.value.find(a=>a.code===code.value))
const dependents=computed(()=>dependentMetrics(definitions.value,code.value))
const status=k=>pending.value.some(m=>m.code===k)?' · 需复核':props.book.metrics.some(m=>m.code===k)?' · 已登记':''
const own=computed(()=>!stored.value || stored.value.owner===identity.user.id || can('system'))
const fields=computed(()=>(specs[form.value.model]?.fields||[]).map(([k])=>k).filter(k=>canField(form.value.model,k)))
const physical=computed(()=>props.book.physical?.find(m=>m.code===form.value.model))
const suggested=()=>physical.value?.columns.find(c=>/^(TINYINT|SMALLINT|INT|BIGINT|LARGEINT|DECIMAL|DOUBLE|FLOAT)/.test(c.type))?.name||fields.value[0]||''
const draft=computed(()=>tags().find(t=>t.values[1]===code.value && t.spec))
const operands=computed(()=>props.book.metrics.filter(m=>m.code!==code.value&&!dependents.value.has(m.code)))
const pendingFields=computed(()=>fields.value.filter(k=>!entries.value.some(r=>r.field===k)))
const nextField=ref(''),showPreview=ref(false),ai=ref(false)
const assistant=ref(),aiChanged=ref(false)
const awaitingDraft=computed(()=>!!assistant.value?.awaitingDraft)
const needsPreview=computed(()=>(creating.value||aiChanged.value)&&!preview.value)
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
const previewRule=computed(()=>{
  const {body,keys}=draftInfo.value
  if(!body)return ''
  const focus={name:body.name||metricName(body.code)}
  const upstream=body.formula?[body.formula.left,body.formula.right].map(code=>({code,name:metricName(code)})):[]
  const groups=body.formula?keys:Object.keys(body.dimensions)
  return [calculation({definition:body,focus,upstream}),body.unit,'分组 '+(groups.join('、')||'总计'),conditions(body)].filter(Boolean).join(' · ')
})

function fill(body) {
  ai.value=false
  aiChanged.value=false
  revision.value=stored.value?.revision||0
  previewChoice.value={}
  nextField.value=''
  const value=body?JSON.parse(JSON.stringify(body)):{model:props.initial.model||models.value[0]?.[1]||'',aggregate:'SUM'}
  entries.value=Object.entries(value.dimensions||{}).map(([name,field])=>({name,field}))
  form.value={...value,kind:value.formula?'formula':!body&&props.initial.formula?'formula':'field',filters:value.filters||[],
    formula:value.formula||{left:'',op:'-',right:'',zeroMissing:false}}
  if(!form.value.field)form.value.field=props.initial.field||suggested()
  sql.value=''
  preview.value=null
}
watch([selected,creating],()=>fill(stored.value?.body),{immediate:true})
watch([form,entries,previewChoice,custom,name,sql],()=>{preview.value=null},{deep:true})
function changeModel() {
  nextField.value=''
  form.value.field=suggested()
  sql.value=''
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
const pendingMode=ref('')
watch(sql,()=>{pendingMode.value=''})
function switchMode(kind,discard=false){
  const f=form.value
  pendingMode.value=''
  if(kind===f.kind)return
  if(f.kind==='sql'&&sql.value.trim()&&!discard){
    try{
      const value=definitionFromSql(code.value,f.model,sql.value,entries.value)
      f.field=value.field
      f.aggregate=value.aggregate
      f.filters=value.filters
      entries.value=Object.entries(value.dimensions).map(([name,field])=>({name,field}))
    }catch{
      pendingMode.value=kind
      return
    }
  }
  if(kind!=='formula'&&!f.model){
    f.model=models.value[0]?.[1]||''
    f.aggregate='SUM'
    changeModel()
  }
  if(kind==='sql')sql.value=definitionSql(f,entries.value)
  else ai.value=false
  f.kind=kind
}
function definition(){
  const f=form.value
  const base={code:code.value}
  if(creating.value){
    if(!name.value)throw Error('请填写标签名称')
    if(!/^[A-Za-z_]\w{0,127}$/.test(code.value))throw Error('编码限字母、数字和下划线，首位不能是数字')
    if(allowed.value.some(([,k])=>code.value===k))throw Error('该编码已登记，请更换编码或编辑已有标签')
    base.name=name.value
  }
  if(!code.value)throw Error('请选择指标')
  if(f.description)base.description=f.description
  if(f.kind==='formula'){
    if(!f.formula.left||!f.formula.right)throw Error('请选择左右两项指标')
    return {...base,formula:{...f.formula,zeroMissing:['+','-'].includes(f.formula.op)&&!!f.formula.zeroMissing}}
  }
  if(creating.value&&!registered.value.some(item=>item.code===f.model))throw Error('请先采集或同步物理表')
  if(physical.value?.revision)base.modelRevision=physical.value.revision
  if(f.kind==='sql'){
    return {...base,...definitionFromSql(code.value,f.model,sql.value,entries.value),unit:f.unit||''}
  }
  if(!fields.value.includes(f.field))throw Error('请选择已授权的模型字段')
  return {...base,model:f.model,field:f.field,aggregate:f.aggregate,unit:f.unit||'',
    dimensions:dimensionMap(entries.value),filters:f.filters}
}
function submit(save,position={}){
  if(awaitingDraft.value||save&&needsPreview.value)return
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
        if(info!==draftInfo.value)throw Error('定义已变更，请按当前口径重新预览')
        columns.value=[...hierarchyColumns(result.hierarchy),...group,code.value]
        preview.value=result
      }catch(e){preview.value=null;throw e}
      return
    }
    preview.value=null
    await metricRequest('pdt','',{definition:body,versions,revision:revision.value})
    await props.reload()
    selected.value=body.code
    creating.value=false
    name.value=custom.value=''
    fill(stored.value?.body)
  },save?'指标版本已登记。已发布的计算任务与 API 保留原口径':'')
}
</script>
<template>
 <section v-if="allowed.length||mayCreate" class="definition">
  <div class="flex flex-wrap items-end gap-3">
   <template v-if="creating">
    <label class="grow min-w-0">标签名称<input class="field mt-1" v-model.trim="name" maxlength="80" aria-label="标签名称" placeholder="如 实际成交额"></label>
    <label class="grow min-w-0">标签编码<input class="field mt-1 font-mono" v-model.trim="custom" maxlength="128" aria-label="标签编码" placeholder="如 actual_sales"></label>
    <button v-if="allowed.length" type="button" class="minor" @click="creating=false">已有标签</button>
   </template>
   <template v-else>
   <label class="metric-label">授权指标
    <select v-model="selected" v-choice class="field" aria-label="授权指标">
     <option v-for="[name,k] in allowed" :key="k" :value="k">{{name}} · {{k}}{{status(k)}}</option>
    </select>
   </label>
   <span class="text-xs text-slate-500 py-2">{{stored?'v'+stored.revision+' · '+stored.owner:'待登记'}}</span>
   <button v-if="mayCreate" class="op" type="button" @click="creating=true">新建标签</button>
   </template>
   <button type="button" class="op-icon ml-auto" v-tip="'刷新引用'" aria-label="刷新引用" @click="refresh"><i aria-hidden="true" class="fa-solid fa-rotate-right"></i></button>
   <button v-if="!creating && draft && own&&!changed" type="button" class="minor" @click="importTag">导入个人标签</button>
  </div>
  <div v-show="!showPreview" class="definition-body">
  <div v-if="pending.length" class="flex flex-wrap items-center gap-2 text-xs text-amber-900 bg-amber-50 rounded-md px-3 py-2">
   <strong>需复核单位 · {{pending.length}} 项</strong>
   <button v-for="m in pending" :key="m.code" type="button" class="op" :aria-pressed="m.code===code" @click="creating=false;selected=m.code">{{metricName(m.code)}} v{{m.revision}}</button>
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
   <button v-for="[id,name] in live?[['field','模型聚合'],['sql','SQL 定义'],['formula','组合公式']]:[['field','模型聚合'],['formula','组合公式']]" :key="id" type="button" :aria-pressed="form.kind===id" @click="switchMode(id)">{{name}}</button>
  </div>
  <div v-if="pendingMode" role="alert" class="text-xs text-amber-900 flex flex-wrap items-center gap-2">
   SQL 暂时无法转换。请修改语句或放弃本次 SQL 修改。
   <button type="button" class="op" @click="switchMode(pendingMode,true)">放弃修改并切换</button>
   <button type="button" class="op" @click="pendingMode=''">继续编辑</button>
  </div>
  <template v-if="form.kind!=='formula'">
   <div class="grid gap-4" :class="form.kind==='sql'?'sm:grid-cols-[minmax(0,1fr)_9rem_auto] items-end':'sm:grid-cols-2 lg:grid-cols-[1.4fr_1fr_1fr_.75fr]'">
    <label>物理模型<select v-model="form.model" v-choice class="field" aria-label="物理模型" @change="changeModel">
     <option v-for="[name,k] in models" :key="k" :value="k">{{name}} · {{k}}</option>
    </select></label>
    <label v-if="form.kind!=='sql'">字段<select v-model="form.field" v-choice class="field" aria-label="聚合字段"><option v-for="k in fields" :key="k">{{k}}</option></select></label>
    <label v-if="form.kind!=='sql'">聚合方式<select v-model="form.aggregate" v-choice class="field" aria-label="聚合方式"><option v-for="(name,k) in aggregates" :key="k" :value="k">{{name}}</option></select></label>
    <label>单位<input v-model.trim="form.unit" class="field" maxlength="16" placeholder="如 分、元、人"></label>
    <button v-if="form.kind==='sql'&&can('develop')&&can('query')&&form.model" type="button" class="minor" :aria-expanded="ai" @click="ai=!ai"><i class="fa-solid fa-wand-magic-sparkles" aria-hidden="true"></i>AI小数</button>
   </div>
   <p v-if="creating&&!models.length" role="status" class="text-xs text-amber-700">请在模型管理中采集或同步物理表，或选择组合公式。</p>
   <template v-if="form.kind==='sql'">
    <div class="grid gap-3 min-w-0" :class="{'sm:grid-cols-2':ai&&form.model}">
     <div class="min-w-0 flex flex-col gap-2">
      <span v-if="fields.length" class="text-xs text-slate-500 truncate" :title="fields.join('、')">可用字段　{{fields.join('、')}}</span>
      <div class="live-sql grow"><SqlEditor v-model="sql" label="标签 SQL"/></div>
     </div>
     <SqlAssistant v-if="ai&&form.model" ref="assistant" :key="form.model" module="pdt" :model="form.model" v-model:body="sql" @changed="aiChanged=true"/>
    </div>
    <p v-if="awaitingDraft" role="status" class="text-xs text-slate-500">采用草稿后可预览。要保留原 SQL，请关闭 AI 小数。</p>
    <p v-else class="text-xs text-slate-500" :class="{'text-amber-700':draftInfo.error}">{{draftInfo.error||previewRule}}</p>
   </template>
   <template v-else>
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
  <label v-if="live">业务口径<input v-model.trim="form.description" aria-label="业务口径" class="field mt-1" maxlength="500" placeholder="说明统计范围和计算方式（选填）"></label>
  <HierarchySelect :options="options" :choice="previewChoice" :selection="selection" analysis @change="previewChoice=$event"/>
  </div>
  <template v-if="showPreview">
   <div class="text-sm leading-6" role="group" aria-label="口径确认">
    <strong class="mr-2">口径确认</strong>{{previewRule}}
    <p v-if="form.description" class="text-slate-500">{{form.description}}</p>
   </div>
   <MetricRows :data="preview" :columns="columns" :metrics="[code]" preview @navigate="submit(false,$event)"/>
  </template>
  <div class="def-actions">
   <button v-if="preview" class="op mr-auto" type="button" :disabled="awaitingDraft" @click="showPreview=!showPreview">{{showPreview?'修改定义':'返回预览'}}</button>
   <span v-if="!own" class="mr-auto text-xs text-slate-500">当前版本由 {{stored.owner}} 维护</span>
   <button v-if="!showPreview" type="button" class="minor" v-tip="'层级仅用于预览，登记时保留原始粒度'" :disabled="awaitingDraft || !book.ready || !can('query') || !!selection?.error" @click="submit(false)">预览前 20 行</button>
   <button v-if="live&&stored&&can('develop')&&can('query')" class="minor" type="button" v-tip="'使用已登记版本 v'+stored.revision+'，修改后请先保存'" @click="emit('calculate',stored.code)">创建计算任务</button>
   <button v-if="own&&can('develop')&&can('query')" type="button" class="primary" :disabled="changed||awaitingDraft||needsPreview" @click="submit(true)">{{creating?'创建标签':stored?'保存新版本':'登记指标'}}</button>
  </div>
 </section>
 <p v-else class="py-8 text-center text-slate-500">未找到可用指标。请在当前环境的授权目录中登记标签编码，并向安全中心申请标签及模型字段权限。</p>
</template>

<style scoped>
.live-sql{height:166px;overflow:hidden;border:1px solid var(--metric-line);border-radius:7px}
.definition,.definition-body{display:flex;flex-direction:column;gap:17px;min-width:0;overflow-wrap:anywhere}
.metric-label{display:flex;align-items:center;gap:12px;white-space:nowrap;max-width:100%}
.metric-label select{width:min(265px,55vw)}
.def-type{display:flex;align-self:flex-start;gap:4px;padding:3px;background:#f0f2f7;border-radius:8px}
.def-type button{padding:5px 16px;border-radius:6px;color:var(--metric-muted)}
.def-type [aria-pressed=true]{background:white;color:var(--metric-accent);font-weight:600;box-shadow:0 1px 3px #26334c14}
.definition-body .grid>label:not(.flex) .field{margin-top:6px}
.def-actions{position:sticky;bottom:-2px;z-index:2;display:flex;align-items:center;flex-wrap:wrap;gap:9px;justify-content:flex-end;background:white;border-top:1px solid var(--metric-line);padding-top:15px}
</style>
