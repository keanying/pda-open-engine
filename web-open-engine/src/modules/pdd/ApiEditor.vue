<!--
[INPUT]: PDQ 预填模型选列或单条 SQL。接口目录提供授权字段、分享标识和修订号。指标目录提供标签和概念。
[OUTPUT]: 编辑来源、分层参数与返回列。跳过 SQL 前导注释校验查询开头。保存或上线时提交原文和打开时的修订号。
[POS]: PDD 普通 API 的新建和编辑入口。按转入来源和修订号恢复草稿。提示跨窗口修订冲突。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import CodeSample from '../../components/data/CodeSample.vue'
import {ref,toRef,reactive,computed,onMounted,watch} from 'vue'
import SqlEditor from '../../components/editor/SqlEditor.vue'
import {sqlCode} from '../../components/editor/sqlLanguage.js'
import ScriptDraftStatus from '../../components/editor/ScriptDraftStatus.vue'
import {apiDraftSource,useScriptDraft} from '../../store/scriptDraft'
import ApiParamRows from './ApiParamRows.vue'
import {apiSpecOf,tagPlan,fieldsOf,saveApi,newApiId,DEFAULT_PARAMS,previewEnvelope,sampleEnvelope,activeFields as localFields,joinError,sampleArgs,addSqlParams} from '../../mock/apiService'
import {copyParams,newParam,paramError} from '../../mock/apiParams'
import {models,tags,M} from '../../mock/catalog'
import {directory,endpointRows,reloadEndpoints} from '../../store/endpoints.js'
import {endpointRequest,endpointPath} from '../../api/endpoints.js'
import {metricRequest} from '../../api/metrics.js'
import {labels} from '../../store/catalog.js'
import {inspectMetrics,conceptVersions} from '../../components/data/metricPlan.js'
import MetricPicker from '../../components/data/MetricPicker.vue'
import MetricSelection from '../../components/data/MetricSelection.vue'
import {directoryKey,endpointKeyForId} from '../../store/endpointIndex.js'
import {apiDirs} from '../../store/workspace'
const props=defineProps({row:Object,preset:Object})
const emit=defineEmits(['close','saved'])
const dialog=ref()
const editing=!!props.row
const old=props.row?apiSpecOf(props.row):null
const remote=!!directory.engine
// 编辑期间目录可刷新。恢复和提交始终使用打开表单时的修订号。
const revision=remote&&editing?(props.row.endpoint?.revision??0):undefined
const prefix=remote?directory.prefix:'/api'
const pool=computed(()=>remote?Object.keys(directory.models).sort():models().filter(m=>m.values[M.domain]&&m.values[M.assign]!=='待确认'&&m.values[M.src]!=='已归档').map(m=>m.values[0]))
const activeFields=model=>remote?(directory.models[model]?.fields||[]).map(field=>({field})):localFields(model)
const modelLabel=model=>remote?directory.models[model]?.name+' · '+model+(directory.models[model]?.shared?' · 已分享':''):model
const tagPool=computed(()=>remote?[]:tags().filter(t=>pool.value.includes(t.values[3])))
const presetKind=props.preset?.kind||(remote?'model':'tag')
const matched=pool.value.find(code=>code===props.preset?.asset||directory.models[code]?.name===props.preset?.asset)
const form=reactive({
 apiId:old?.id||(remote?'API'+Array.from(crypto.getRandomValues(new Uint8Array(8)),n=>n.toString(16).padStart(2,'0')).join(''):newApiId()),
 name:props.row?.values[0]||(props.preset?.asset?props.preset.asset+'接口':''),
 path:props.row?.values[1]||prefix+'/v1/',
 method:props.row?.values[2]||'POST',
 dir:props.preset?.dir??(props.row?apiDirs.map[directoryKey(props.row)]:'')??'',
 kind:old?.source.kind||presetKind,
 dimensions:remote?[...(old?.source.dimensions||[])]:old?.source.dimensions,
 periods:{...old?.source.periods},
 tags:old?.source.tags?[...old.source.tags]:!remote&&props.preset?.kind==='tag'&&tags().some(t=>t.values[0]===props.preset.asset)?[props.preset.asset]:[],
 models:old?.source.models?[...old.source.models]:[props.preset?.model||matched||pool.value[0]],
 joins:old?.source.joins||[],
 sql:old?.source.sql??props.preset?.sql??'',
 params:old?.params||[],
 paging:old?old.paging:true,
 fields:old?.fields.map(f=>f.name)??props.preset?.fields??null,
})
const book=ref(),bookError=ref('')
// 多选框会整体替换 group。把写入传回发布表单，避免勾选后仍按总计取数。
const metricDraft=reactive({metrics:toRef(form,'tags'),group:toRef(form,'dimensions'),periods:toRef(form,'periods')})
const available=computed(()=>{
 if(!book.value)return {keys:[],concepts:{}}
 try{return inspectMetrics(book.value.metrics,form.tags,book.value.concepts)}
 catch(error){return {keys:[],concepts:{},error:error.message}}
})
async function readTags(){
 bookError.value=''
 try{
  book.value=await metricRequest('pdd')
  if(!editing&&props.preset?.kind==='tag'&&props.preset.asset&&!form.tags.length){
   const match=book.value.metrics.find(m=>m.code===props.preset.asset||labels.some(([name,code])=>name===props.preset.asset&&code===m.code))
   if(match)form.tags=[match.code]
  }
 }catch(e){bookError.value=e.message}
}
watch(()=>form.kind,kind=>{if(remote&&kind==='tag'&&!book.value)readTags()},{immediate:true})
const identity=editing?['api',props.row.id]:['api','new',presetKind,props.preset?.dir||'',props.preset?.asset||'']
// 同名查询多次执行时，不恢复另一次查询留在本机的 SQL。
if(props.preset?.queryId)identity.push('pdq')
const draft=useScriptDraft(form,'kind',dialog,identity,apiDraftSource(props.preset),revision)
const tab=ref('source')
const TABS=[['source','① 数据来源'],['params','② 请求参数'],['response','③ 返回与分页']]
const KINDS=[['tag','数据标签','fa-tags','不同模型的标签组合成一个 API'],['model','数据模型','fa-table','单模型，或多个模型关联'],['sql','自定义 SQL','fa-code','开发者写 SQL 作为逻辑']]
// 标签来源：主模型取第一个选中标签所在的模型；其他模型的标签要配关联键
const tagModel=t=>tags().find(x=>x.values[0]===t)?.values[3]
const tagModels=computed(()=>remote?[]:[...new Set(form.tags.map(tagModel).filter(Boolean))])
watch(()=>JSON.stringify([form.tags,form.joins]),()=>{if(!remote)form.dimensions=undefined})
watch(()=>[form.kind,tagModels.value.join()],()=>{
 if(remote||form.kind!=='tag')return
 const main=tagModels.value[0]||form.models[0]
 const keep=main===form.models[0]?form.joins:[]
 form.models=[main]
 form.joins=tagModels.value.slice(1).map(m=>keep.find(j=>j.model===m)||guessJoin(main,m))
})
const mainFields=computed(()=>activeFields(form.models[0]))
const availableModels=computed(()=>pool.value.filter(m=>m!==form.models[0]&&!form.joins.some(j=>j.model===m)))
function guessJoin(main,model){
 const other=new Set(activeFields(model).map(f=>f.field))
 const common=activeFields(main).map(f=>f.field).filter(f=>other.has(f))
 const key=common.find(f=>/_id$/.test(f))||common[0]||''
 return {model,conditions:[{left:key,right:key}]}
}
function changeMain(){
 const main=form.models[0],fields=new Set(mainFields.value.map(f=>f.field))
 form.joins=form.joins.filter(j=>j.model!==main)
 for(const j of form.joins)for(const c of j.conditions)if(!fields.has(c.left))c.left=''
}
function addJoin(){
 const model=availableModels.value[0]
 if(model)form.joins.push(guessJoin(form.models[0],model))
}
const source=computed(()=>{
 if(form.kind==='sql')return {kind:'sql',sql:form.sql}
 if(remote&&form.kind==='tag')return {
  kind:'tag',tags:form.tags,dimensions:form.dimensions,
  periods:Object.fromEntries(form.dimensions.filter(k=>form.periods[k]).map(k=>[k,form.periods[k]])),
  concepts:conceptVersions(form.dimensions,available.value.concepts)
 }
 return {kind:form.kind,models:[form.models[0]],joins:form.joins,
  ...(form.kind==='tag'?{tags:[...form.tags],dimensions:form.dimensions}:{})}
})
const grouping=computed(()=>form.kind!=='tag'?{}:remote?{
 keys:form.dimensions,
 issue:bookError.value||available.value.error||(!book.value?'正在读取标签目录':form.dimensions.some(k=>!available.value.keys.includes(k))?'请移除不兼容的分组':'')
}:tagPlan(source.value))
const recognized=ref([]),busy=ref(false),serverError=ref('')
const allFields=computed(()=>remote?recognized.value:fieldsOf(source.value))
// 初次配置默认选中全部。明确选过列后，改写 SQL 或调整关联都不能自动增加输出。
const chosen=computed(()=>{
 const selected=form.fields&&new Set(form.fields)
 return allFields.value.map(f=>f.name).filter(name=>!selected||selected.has(name))
})
// 参数可映射的字段（SQL 来源用占位符，不需要映射）
const mapFields=computed(()=>form.kind==='sql'?null:remote&&form.kind==='tag'?form.dimensions:[...new Set([...mainFields.value,...form.joins.flatMap(j=>activeFields(j.model))].map(f=>f.field))])
const showExample=ref(false),showFixed=ref(false),filter=ref(''),panel=ref()
const match=(fields,word)=>fields.join(' ').toLowerCase().includes(word.trim().toLowerCase())
const visibleFields=computed(()=>allFields.value.filter(f=>match([f.name,f.from],filter.value)))
const visibleTags=computed(()=>tagPool.value.filter(t=>match([t.values[0],t.values[1],t.values[3]],filter.value)))
watch([tab,()=>form.method],()=>{
 showExample.value=false
 filter.value=''
 panel.value?.scrollTo(0,0)
},{flush:'post'})
function addParam(){form.params.push(newParam())}
// 切回 GET 时保留已编辑的子参数，提示用户改成简单类型或回到 POST。
const paramIssue=computed(()=>paramError(form.params,{
 method:form.method,fields:mapFields.value,reserved:DEFAULT_PARAMS.map(p=>p.name)
}))
const fixed=computed(()=>DEFAULT_PARAMS.filter(p=>!p.paging||form.paging))
const spec=computed(()=>({
 id:form.apiId,...(remote?{path:form.path}:{}),method:form.method,source:source.value,params:copyParams(form.params),
 paging:form.paging,fields:allFields.value.filter(f=>chosen.value.includes(f.name))
}))
const example=computed(()=>JSON.stringify(sampleArgs(spec.value),null,2))
const preview=computed(()=>{try{return JSON.stringify(remote?sampleEnvelope(spec.value):previewEnvelope(spec.value),null,2)}catch(e){return '// '+e.message}})
const sourceIssue=computed(()=>{
 if(!form.name.trim())return '请填写 API 名称'
 try{endpointPath(form.path.trim(),prefix)}catch(e){return e.message}
 if(form.kind==='tag'&&!form.tags.length)return '请至少选择一个标签'
 if((form.kind==='model'||!remote&&form.kind==='tag')&&!form.models[0])return '请选择数据模型'
 const invalidJoin=remote&&form.kind==='tag'?'':joinError(source.value,activeFields)
 if(invalidJoin)return invalidJoin
 if(grouping.value.issue)return grouping.value.issue
 if(form.kind==='sql'&&!/^\s*(select|with)\b/i.test(sqlCode(form.sql)))return 'SQL 须为只读查询（SELECT / WITH）'
 return ''
})
const responseIssue=computed(()=>{
 if(!chosen.value.length)return '请至少返回一个字段'
 if(grouping.value.keys?.some(k=>!chosen.value.includes(k)))return '返回字段必须保留全部分组键'
 return ''
})
const checks={source:sourceIssue,params:paramIssue,response:responseIssue}
const tried=ref('')
const error=computed(()=>serverError.value||(draft.state.value==='failed'&&draft.conflict.value)||(tried.value===tab.value?checks[tab.value].value:''))
function validateThrough(step){
 for(const [key] of TABS){
  if(checks[key].value){
   tried.value=tab.value=key
   showExample.value=false
   return false
  }
  if(key===step)break
 }
 tried.value=''
 return true
}
function payload(){
 return {...spec.value,name:form.name.trim(),path:endpointPath(form.path.trim(),prefix)}
}
const fieldSignature=()=>JSON.stringify([source.value,form.params,form.name,form.method,form.path])
let lastSignature=''
async function recognize(){
 const signature=fieldSignature()
 if(signature===lastSignature)return true
 const result=await endpointRequest('inspect',payload())
 if(signature!==fieldSignature())throw Error('配置已变化，请重新识别返回字段')
 recognized.value=result.fields
 lastSignature=signature
 return true
}

async function run(action){
 if(busy.value)return
 serverError.value=''
 busy.value=true
 try{await action()}
 catch(e){serverError.value=e.message}
 finally{busy.value=false}
}
watch(form,()=>{serverError.value=''})
async function selectStep(step){
 if(busy.value||step===tab.value)return
 if(!remote||step==='source'){tab.value=step;return}
 await run(async()=>{
  if(!validateThrough('source'))return
  if(form.kind==='sql')addSqlParams(form.sql,form.params)
  if(step==='response'){
   if(!validateThrough('params'))return
   await recognize()
  }
  tab.value=step
 })
}
function advance(){
 if(tab.value==='response'||!validateThrough(tab.value))return
 selectStep(tab.value==='source'?'params':'response')
}
function submit(status){
 run(async()=>{
  if(remote){
   if(form.kind==='sql')addSqlParams(form.sql,form.params)
   if(!validateThrough('params'))return
   await recognize()
  }
  if(!validateThrough('response'))return
  let row,dirKey
  if(remote){
   const spec=payload()
   if(status==='已发布'&&props.row?.endpoint?.online&&!window.confirm('发布新版本后，原版本订阅将失效。确认发布？'))return
   const saved=await endpointRequest('save',{spec,revision:revision??0,publish:status==='已发布'})
   await reloadEndpoints()
   dirKey=endpointKeyForId(saved.apiId)
   row=endpointRows.value.find(r=>r.id===saved.apiId&&r.endpoint.revision===saved.revision)
  }else{
   row=saveApi({name:form.name.trim(),path:form.path.trim(),method:form.method,spec:spec.value,status},props.row?.id)
   dirKey=directoryKey(row)
  }
  if(form.dir)apiDirs.map[dirKey]=form.dir;else delete apiDirs.map[dirKey]
  draft.clear()
  emit('saved',row);dialog.value.close()
 })
}
onMounted(()=>dialog.value.showModal())
</script>
<template>
<dialog ref="dialog" class="semi-modal work-modal api-editor" :aria-label="editing?'编辑 API':'新建 API'" @close="draft.flush()?emit('close'):dialog.showModal()" @click.stop>
 <form class="work-body" @submit.prevent="advance">
  <header class="semi-modal-h !pb-3">
   <h2 tabindex="-1" autofocus class="whitespace-nowrap">{{editing?'编辑 API':'新建 API'}}</h2>
   <span class="pill font-mono !bg-slate-100 !text-slate-600">{{form.apiId}}</span>
   <InfoTip text="选择数据来源，配置请求参数和返回字段。接口使用统一输出结构。"/>
   <ScriptDraftStatus v-if="form.kind==='sql'" :draft="draft" @discard="dialog.close()"/>
   <button type="button" class="op-icon ml-auto" aria-label="关闭" @click="dialog.close()"><i aria-hidden="true" class="fa-solid fa-xmark"></i></button>
  </header>
  <div v-if="tab==='source'" class="api-basics px-6 grid gap-3 items-end">
   <label class="text-sm">API 名称<span class="text-rose-500">*</span><input v-model="form.name" class="field" placeholder="如 门店销售汇总" aria-label="API 名称"></label>
   <label class="text-sm">路径<span class="text-rose-500">*</span><input v-model="form.path" class="field font-mono" placeholder="/api/v1/sales/summary" aria-label="路径"></label>
   <div class="text-sm"><span class="block">方法</span><div class="seg mt-1" role="radiogroup" aria-label="请求方法"><button v-for="m in ['GET','POST']" :key="m" type="button" role="radio" :aria-checked="form.method===m" :class="{on:form.method===m}" @click="form.method=m">{{m}}</button></div></div>
   <label class="text-sm">目录<select v-choice v-model="form.dir" class="field" aria-label="目录"><option value="">未分组</option><option v-for="d in apiDirs.list" :key="d" :value="d">{{d.replaceAll('/',' › ')}}</option></select></label>
  </div>
  <div v-else class="request-summary"><strong>{{form.name||'未命名 API'}}</strong> <code>{{form.method}} {{form.path}}</code> <button class="op" type="button" @click="tab='source'">修改</button></div>
  <div class="semi-tabs mx-6 mt-3" role="tablist" aria-label="API 配置"><button v-for="[k,l] in TABS" :key="k" type="button" role="tab" :aria-selected="tab===k" :class="{on:tab===k}" @click="selectStep(k)">{{l}}</button></div>
  <div ref="panel" class="flex-1 min-h-0 overflow-y-auto px-6 py-4">
   <!-- ① 数据来源 -->
   <div v-if="tab==='source'" id="api-source" class="space-y-4">
    <div class="source-options" role="radiogroup" aria-label="数据来源">
     <button v-for="[k,l,ic,d] in KINDS" :key="k" type="button" role="radio" :aria-checked="form.kind===k" v-tip="d" @click="form.kind=k">
      <i aria-hidden="true" class="fa-solid" :class="ic"></i>{{l}}
     </button>
    </div>
    <div v-if="remote&&form.kind==='tag'" class="server-tags">
     <p v-if="bookError" role="alert">{{bookError}} <button class="op" type="button" @click="readTags">重试</button></p>
     <template v-else-if="book">
      <MetricPicker v-model="form.tags" :metrics="book.metrics"/>
      <MetricSelection groups-only :draft="metricDraft" :keys="available.keys" :concepts="available.concepts" :conflicts="available.conflicts" :dependencies="available.dependencies"/>
     </template>
     <span v-else>正在读取当前环境的标签…</span>
    </div>
    <template v-else-if="form.kind==='tag'">
     <div class="text-sm flex items-center gap-2 flex-wrap">选择标签<InfoTip text="可跨模型组合。第一个标签所在的模型为主模型。"/><input v-if="tagPool.length" v-model="filter" type="search" class="field !w-56 ml-auto" placeholder="搜索标签或模型" aria-label="搜索来源标签"></div>
     <div class="grid gap-x-4 gap-y-1 sm:grid-cols-2 lg:grid-cols-3 max-h-48 overflow-y-auto rounded-lg border border-slate-100 p-2">
      <p v-if="!visibleTags.length" class="col-span-full text-slate-500 text-center py-4">{{tagPool.length?'没有匹配的标签':'暂无可用标签，请选择其他来源或先到标签中心登记。'}}</p>
      <label v-for="t in visibleTags" :key="t.id" class="flex items-center gap-2 px-2 py-1 rounded hover:bg-slate-50 text-sm"><input v-model="form.tags" type="checkbox" :value="t.values[0]"><span class="truncate">{{t.values[0]}}</span><small class="ml-auto text-11 text-slate-400 truncate">{{t.values[3]}}</small></label>
     </div>
     <div v-if="form.tags.length" class="flex flex-wrap items-center gap-2 text-xs text-slate-500">
      <span v-if="grouping.issue" class="text-coral-600" role="alert">{{grouping.issue}}</span>
      <span v-else>每行代表 {{grouping.keys.join(' × ') || '整表合计'}}</span>
      <button v-if="grouping.issue && grouping.common" type="button" class="op" @click="form.dimensions=[...grouping.common]">按{{grouping.common.join(' × ')||'整表'}}重算</button>
      <button v-if="form.dimensions" type="button" class="op" @click="form.dimensions=undefined">恢复原粒度</button>
     </div>
    </template>
    <label v-else-if="form.kind==='model'" class="block text-sm">主模型<select v-choice v-model="form.models[0]" class="field max-w-md" aria-label="主模型" @change="changeMain"><option v-for="m in pool" :key="m" :value="m">{{modelLabel(m)}}</option></select></label>
    <template v-else>
     <div class="flex flex-wrap items-center gap-2 text-sm">查询 SQL
      <InfoTip text="支持 :参数名、:filters.storeId 或 IN (:ids)。每个可选条件单独写一行。"/>
      <button type="button" class="op ml-auto text-xs" @click="addSqlParams(form.sql,form.params);tab='params'">识别参数</button>
     </div>
     <details v-if="remote" class="text-xs text-slate-500">
      <summary class="cursor-pointer">可用模型与字段（{{pool.length}}）</summary>
      <div class="space-y-2 mt-2 max-h-32 overflow-auto">
       <div v-for="name in pool" :key="name"><strong class="mr-3">{{modelLabel(name)}}</strong>{{directory.models[name].fields.join(' · ')}}</div>
       <span v-if="!pool.length">请先申请当前环境的模型权限。</span>
      </div>
     </details>
     <div class="source-sql"><SqlEditor v-model="form.sql" label="API 查询 SQL"/></div>
    </template>
    <section v-if="form.kind==='model'||(!remote&&form.kind==='tag'&&form.joins.length)" class="space-y-2 text-sm" aria-label="关联模型">
     <div class="flex flex-wrap items-center gap-2">
      <b class="font-medium">{{form.kind==='tag'?'关联键':'关联模型'}}</b>
      <InfoTip :text="'主模型「'+form.models[0]+'」与关联模型的所有条件须同时满足。'"/>
      <button v-if="form.kind==='model'" type="button" class="op ml-auto text-xs" :disabled="!availableModels.length" @click="addJoin"><i aria-hidden="true" class="fa-solid fa-plus mr-1"></i>添加关联</button>
     </div>
     <div v-for="(j,i) in form.joins" :key="i" class="join-row rounded-lg border border-slate-200 px-3 py-2.5 flex flex-wrap gap-3 items-start">
      <div class="flex items-center gap-2">
       <span class="pill font-mono">LEFT JOIN</span>
       <select v-choice v-if="form.kind==='model'" class="field !my-0 w-44" :value="j.model" :aria-label="'关联模型 '+(i+1)" @change="form.joins[i]=guessJoin(form.models[0],$event.target.value)">
        <option v-for="m in pool.filter(m=>m===j.model||availableModels.includes(m))" :key="m">{{m}}</option>
       </select>
       <b v-else class="font-medium leading-8">{{j.model}}</b>
      </div>
      <div class="flex-1 min-w-0 basis-[22rem] space-y-2">
       <div v-for="(c,k) in j.conditions" :key="k" class="join-condition grid items-center gap-1.5">
        <span class="font-mono text-xs text-slate-500">{{k?'AND':'ON'}}</span>
        <select v-choice v-model="c.left" class="field !my-0" :aria-label="'主模型关联键 '+(i+1)+' 条件 '+(k+1)">
         <option disabled value="">主模型字段</option>
         <option v-for="f in mainFields" :key="f.field" :value="f.field">{{f.field}}</option>
        </select>
        <span class="text-slate-400">=</span>
        <select v-choice v-model="c.right" class="field !my-0" :aria-label="'关联模型关联键 '+(i+1)+' 条件 '+(k+1)">
         <option disabled value="">关联字段</option>
         <option v-for="f in activeFields(j.model)" :key="f.field" :value="f.field">{{f.field}}</option>
        </select>
        <button v-if="j.conditions.length>1" type="button" class="op-icon" :aria-label="j.model+' 删除条件 '+(k+1)" title="删除条件" @click="j.conditions.splice(k,1)"><i aria-hidden="true" class="fa-solid fa-xmark"></i></button>
       </div>
      </div>
      <div class="flex items-center gap-2 ml-auto min-h-8">
       <button type="button" class="op text-xs" @click="j.conditions.push({left:'',right:''})"><i aria-hidden="true" class="fa-solid fa-plus mr-1"></i>添加条件</button>
       <button v-if="form.kind==='model'" type="button" class="op-icon" :aria-label="'删除关联 '+(i+1)" title="删除整个关联" @click="form.joins.splice(i,1)"><i aria-hidden="true" class="fa-regular fa-trash-can"></i></button>
      </div>
     </div>
     <p v-if="!form.joins.length" class="text-xs text-slate-400">只用主模型</p>
    </section>
   </div>
   <!-- ② 请求参数 -->
   <div v-else-if="tab==='params'" id="api-params" class="space-y-3">
    <div class="flex flex-wrap gap-2 items-center text-xs text-slate-500">
     <span class="pill font-mono">{{form.method}}</span>
     <InfoTip v-if="form.method==='GET'" text="查询参数支持 string、number 和 bool。复杂参数请使用 POST。"/>
     <InfoTip v-else text="数组可选元素类型，对象和对象数组可添加子参数。必填参数为空时返回 4001。"/>
     <button v-if="!showExample" type="button" class="op" :aria-expanded="showFixed" @click="showFixed=!showFixed">{{showFixed?'收起':'查看'}}系统参数（{{fixed.length}}）</button>
     <button v-if="form.method==='POST'" type="button" class="op ml-auto" :aria-pressed="showExample" @click="showExample=!showExample">
      <i aria-hidden="true" class="fa-solid fa-code mr-1"></i>{{showExample?'返回参数编辑':'查看 JSON 示例'}}
     </button>
    </div>
    <CodeSample v-if="showExample&&form.method==='POST'" :items="[{name:'请求体示例',language:'json',text:example}]"/>
    <template v-else>
    <table class="semi-table params-table w-full text-sm">
     <thead><tr><th class="w-[22%]">参数名</th><th class="w-[14%]">类型</th><th class="w-[9%]">可为空</th><th v-if="mapFields" class="w-[30%]">映射字段</th><th>说明</th><th class="w-12" aria-label="操作"></th></tr></thead>
     <tbody>
      <tr v-for="p in showFixed?fixed:[]" :key="p.name" class="default-param text-slate-500">
       <td class="font-mono">{{p.name}}<span class="pill ml-1 !text-10">默认</span></td><td class="font-mono">{{p.type}}</td><td>{{p.nullable?'是':'否'}}</td><td v-if="mapFields">—</td><td>{{p.desc}}</td><td></td>
      </tr>
      <ApiParamRows :params="form.params" :method="form.method" :fields="mapFields"/>
     </tbody>
    </table>
    <p v-if="!form.params.length" class="text-xs text-slate-500">尚无自定义参数。系统参数会自动携带。</p>
    <button type="button" class="op text-sm" @click="addParam"><i aria-hidden="true" class="fa-solid fa-plus mr-1"></i>添加参数</button>
    </template>
   </div>
   <!-- ③ 返回与分页 -->
   <div v-else id="api-response">
    <div class="response-tools">
     <label class="flex items-center gap-3 text-sm">
      <span class="switch"><input v-model="form.paging" type="checkbox" aria-label="分页"><span></span></span>分页
     </label>
     <InfoTip :text="form.paging?'返回 page 和 pageSize，默认第 1 页，每页 50 条。':'不分页，一次返回全部数据。'"/>
     <button type="button" class="op ml-auto" :aria-pressed="showExample" @click="showExample=!showExample">
      <i aria-hidden="true" class="fa-solid fa-code mr-1"></i>{{showExample?'返回字段选择':'预览标准输出'}}
     </button>
    </div>
    <CodeSample v-if="showExample" :items="[{name:'标准输出预览',language:'json',text:preview}]"/>
    <template v-else>
     <div class="response-tools">
      <strong>返回字段</strong><span class="text-slate-500 text-xs">已选 {{chosen.length}} / {{allFields.length}}</span>
      <input v-if="allFields.length" v-model="filter" class="field !w-56 ml-auto" type="search" placeholder="搜索字段或来源" aria-label="搜索返回字段">
     </div>
     <div class="response-fields">
      <label v-for="f in visibleFields" :key="f.name">
       <input type="checkbox" :checked="chosen.includes(f.name)" @change="form.fields=$event.target.checked?[...chosen,f.name]:chosen.filter(x=>x!==f.name)">
       <code>{{f.name}}</code><small>{{f.from}}</small>
      </label>
     </div>
     <p v-if="!visibleFields.length" class="text-slate-500">{{filter?'没有匹配的字段':'暂无可选字段，请检查数据来源。'}}</p>
    </template>
   </div>
  </div>
  <footer class="semi-modal-f !justify-between border-t border-slate-100">
   <p v-if="error" class="text-xs text-rose-600" role="alert">{{error}}</p>
   <InfoTip v-else text="API Key 仅在当前环境生效。上线并订阅后即可用 API ID 调用。"/>
    <div class="flex gap-2 flex-wrap justify-end">
    <button v-if="tab!=='source'" type="button" class="minor" @click="tab=TABS[TABS.findIndex(t=>t[0]===tab)-1][0]">上一步</button>
    <button type="button" class="minor" :disabled="busy" @click="submit('草稿')">保存草稿</button>
    <button v-if="tab!=='response'" type="submit" class="primary" :disabled="busy">{{busy?'正在校验…':'下一步'}}</button>
    <button v-else type="button" class="primary" :disabled="busy" @click="submit('已发布')">保存并上线</button>
   </div>
  </footer>
 </form>
</dialog>
</template>
<style scoped>
.server-tags{--metric-muted:#64748b;--metric-accent:#4c4edb;--metric-ink:#17213a;display:grid;grid-template-columns:minmax(220px,1fr) minmax(0,1.5fr);gap:22px;font-size:13px}
.server-tags :deep(.choices){max-height:200px}
@media(max-width:700px){.server-tags{grid-template-columns:1fr}}

.api-editor{width:1060px;overflow-wrap:anywhere;font-size:13px;color:#202942}
.api-editor>.work-body{height:min(var(--dialog-limit),685px)}
.api-editor :is(.text-sm,.semi-tabs button,.field,.primary,.minor){font-size:13px}
.api-editor .field{border:1px solid #dfe4ef;border-radius:7px;background:white;min-height:34px}
.api-editor .api-basics>*{min-width:0}
.api-editor .semi-modal-f{padding-block:14px}
.request-summary,.source-options,.response-tools,.response-fields label{display:flex;flex-wrap:wrap;align-items:center;gap:10px}
.request-summary{margin:6px 22px;color:#56647b}
.request-summary strong{color:#202942}
.source-options{width:fit-content;background:#f0f2f7;border-radius:8px;padding:4px;gap:4px}
.source-options button{padding:6px 14px;display:flex;align-items:center;gap:7px;color:#56647b;border-radius:6px}
.source-options [aria-checked=true]{color:#4c4edb;background:white;box-shadow:0 1px 3px #26334c14;font-weight:600}
.source-sql{height:clamp(168px,29dvh,270px)}
.response-tools{margin-bottom:17px}
.response-fields{display:grid;gap:5px 15px;grid-template-columns:repeat(auto-fit,minmax(min(100%,278px),1fr))}
.response-fields label{padding:9px;background:#f7f8fb;border-radius:7px;cursor:pointer}
.response-fields input{accent-color:#4c4edb}
.response-fields small{color:#63718a;margin-left:auto;font-size:12px}
.api-editor :deep(.sample){--sample-height:min(36dvh,305px)}
@media(max-width:570px){
 .source-options button{font-size:12px;padding:6px}
 .source-options i{display:none}
 .api-editor .semi-modal-h{flex-wrap:wrap}
 .request-summary{margin-inline:14px}
}
.api-basics{grid-template-columns:minmax(0,1.2fr) minmax(0,1.4fr) auto minmax(0,1fr)}
.join-condition{grid-template-columns:2rem minmax(0,1fr) auto minmax(0,1fr) 2rem}
.params-table{table-layout:fixed}
.params-table thead{position:sticky;top:0;z-index:1}
.params-table th,.default-param td{padding:.7rem .75rem}
@media(max-width:1023px){
 .api-basics{grid-template-columns:repeat(2,minmax(0,1fr));row-gap:.25rem}
 .params-table th,.default-param td{padding:.5rem .35rem}
}
@media(max-width:800px){
 .params-table,.params-table tbody{display:block}
 .params-table thead,.default-param td:nth-child(3),.default-param td:nth-child(4):not(:nth-last-child(2)),.default-param td:last-child{display:none}
 .default-param{display:grid;grid-template-columns:7rem 4rem 1fr;align-items:center;font-size:11px}
 .default-param td{border:0;padding:.25rem 0}
 .api-editor :is(.semi-modal-h,.semi-modal-f){padding:12px 16px}
 .api-editor .semi-modal-f{flex-wrap:wrap;justify-content:flex-end!important;gap:.5rem}
 .api-editor .semi-modal-f p:not(.text-rose-600){display:none}
 .api-editor .semi-modal-f p{overflow-wrap:anywhere}
 .api-editor .semi-tabs{margin:.5rem 1rem 0;gap:1rem}
 .api-editor .px-6{padding-left:1rem;padding-right:1rem}
}
@media(max-width:639px),(max-width:1023px) and (max-height:540px),(max-height:420px){
 .api-editor form>div.flex-1{flex:none;overflow:visible}
 .api-editor .semi-modal-f{position:sticky;bottom:0;background:white;z-index:2;margin-top:auto}
}
@media(max-width:639px){
 .api-basics{grid-template-columns:auto minmax(0,1fr)}
 .api-basics>label:nth-child(-n+2){grid-column:1/-1}
 .join-row select{min-width:0}
 .join-row>div:first-child{max-width:100%}
 .api-editor .semi-tabs{flex-wrap:nowrap}
 .api-editor .semi-tabs button{font-size:12px}
 .api-editor .semi-modal-f>div{gap:.375rem}
 .api-editor .semi-tabs{gap:.65rem}
 .api-editor .semi-modal-f:has([role=alert]){gap:.25rem}
 .api-editor .semi-modal-f button{padding:0 .5rem;font-size:12px}
}
@media(max-width:480px){
 .join-condition{grid-template-columns:2rem minmax(0,1fr) auto}
 .join-condition span:nth-of-type(2){grid-row:2;grid-column:1;text-align:center}
 .join-condition select:nth-of-type(2){grid-row:2;grid-column:2}
 .join-condition button{grid-column:3;grid-row:1/3}
}
</style>
