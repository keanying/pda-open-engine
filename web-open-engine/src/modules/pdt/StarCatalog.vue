<!--
[INPUT]: 当前环境的授权表、标签和任务。数据领域页传入选中节点的模型范围。
[OUTPUT]: 向领域树提供分组。标记他人登记的条目。按权限打开建模、口径血缘和计算。向 PDQ 传一次问数意图。
[POS]: 六个 PDT 页面共用。在数据领域页嵌入右栏。仅展示服务端返回的资产。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref,onMounted,onUnmounted,nextTick,watch} from 'vue'
import {can,canModule,identity} from '../../store/identity.js'
import {metricRequest} from '../../api/metrics.js'
import {ui,go} from '../../store/workspace.js'
import MetricLineage from '../../components/data/MetricLineage.vue'
import DataList from '../../components/data/DataList.vue'
import MetricWorkbench from '../../components/data/MetricWorkbench.vue'
import ModelInspector from './ModelInspector.vue'
import {assetFlag,lineage,modelStatus,jobStatus,groupDomains,canEditModel} from './pdtAssets.js'
import {modes,groupingText} from '../../components/data/metricPlan.js'

const props=defineProps({page:String,domain:Object})
const emit=defineEmits(['model-saved'])
const titles={models:'模型管理',domains:'数据领域',sources:'数据源管理',definition:'标签定义',tags:'标签目录',calculation:'标签计算'}
const embedded=props.page==='domains'
const modelPage=embedded||['models','sources'].includes(props.page)
const view=ref(modelPage?'models':props.page==='calculation'?'jobs':'tags')
const trace=ref(),model=ref(),editing=ref(false),group=ref(''),table=ref(''),workbench=ref(),analysis=ref()
const book=ref({metrics:[],jobs:[],services:[]}),physical=ref([])
const loading=ref(true),busy=ref(false),notice=ref(''),error=ref('')
const editor=can('develop')&&can('query')
const createTag=editor&&identity.user?.data?.allTags
const query=canModule('PDQ')&&can('query')
const groups=computed(()=>groupDomains(physical.value))
defineExpose({groups})
const candidates=computed(()=>physical.value.filter(m=>!m.revision&&m.editable))
const selected=computed(()=>embedded?props.domain:groups.value.find(g=>g.id===group.value))
const tags=computed(()=>lineage(book.value,physical.value))
const registered=computed(()=>physical.value.filter(m=>m.revision))
const filteredModels=computed(()=>physical.value.filter(m=>!selected.value||selected.value.codes.includes(m.code)))
watch(filteredModels,models=>{if(table.value&&!models.some(m=>m.code===table.value))table.value=''})
const modelRows=computed(()=>filteredModels.value.map(m=>({
 id:m.code,item:m,flag:assetFlag(m),values:[m.name,m.code,m.business||'—',m.domain||'—',String(m.columns.length),modelStatus[m.status],m.revision?'v'+m.revision:'—']
})))
const tagRows=computed(()=>tags.value.filter(t=>(!table.value||t.sources.includes(table.value))&&(!selected.value||t.sources.some(k=>selected.value.codes.includes(k))))
 .map(t=>({id:t.code,item:t,flag:assetFlag(t),values:[t.name,t.code,t.body.formula?'组合公式':t.body.filters?.length?'条件聚合':'模型聚合',t.sources.join('、'),t.expression,'v'+t.revision,t.owner]})))
const jobRows=computed(()=>book.value.jobs.map(t=>({id:t.code,item:t,flag:assetFlag(t),values:[t.name,t.code,jobStatus(t),modes[t.mode]+(t.interval?' · '+t.interval+' 分钟':''),t.query?groupingText(t.query,t.timeGrains):'—',t.refresh?.ready?new Date(t.refresh.ready).toLocaleString('zh-CN',{hour12:false}):'—']})))
let sequence=0
async function load(message=''){
 const ticket=++sequence
 busy.value=true
 notice.value=error.value=''
 try{
   const [assets,items]=await Promise.all([metricRequest('pdt'),metricRequest('pdt','/models')])
   if(sequence!==ticket)return
   book.value=assets
   physical.value=items.models
   if(!groups.value.some(g=>g.id===group.value))group.value=''
   notice.value=message
 }catch(e){
   if(sequence!==ticket)return
   error.value=e.message
   book.value={metrics:[],jobs:[],services:[]}
   physical.value=[]
 }finally{if(sequence===ticket)loading.value=busy.value=false}
}
onMounted(()=>{if(can('query'))load();else loading.value=false})
onUnmounted(()=>sequence++)
function modelActions(_,row){
 const m=row.item
 const ops=['详情']
 if(canEditModel(m))ops.push(m.revision?'同步模型':'创建模型')
 if(createTag&&m.status==='registered')ops.push('新建标签')
 return ops
}
function inspect(item,change=false){editing.value=change;model.value=item}
function modelAction(action,row){
 if(action==='新建标签')newTag(row.item)
 else inspect(row.item,action!=='详情')
 return true
}
async function saved(result){
 model.value=null
 group.value=''
 emit('model-saved')
 await load('已采集 '+result.code+' · v'+result.revision+'，可在标签定义中选择该模型')
}
async function editTag(initial){
 model.value=null
 await nextTick()
 workbench.value.open(initial)
}
function newTag(item){editTag({create:true,model:item?.code})}
function traceTag(item){
 if(item.issue)return editTag({code:item.code})
 model.value=null
 trace.value={kind:'metric',code:item.code}
}
function traceModel(item){
 model.value=null
 trace.value={kind:'model',code:item.code}
}
function askMetric(intent){
 ui.metricQuestion=intent
 ui.sql=ui.asset=ui.queryModel=''
 trace.value=null
 go('query')
}
function tagActions(_,row){
 const t=row.item,ops=[]
 if(editor&&(t.owner===identity.user.id||can('system')))ops.push('编辑')
 if(!t.issue&&query)ops.push('组合查询')
 if(!t.issue&&editor)ops.push('创建任务')
 if(!t.issue)ops.push('口径与血缘')
 return ops.length?ops:['详情']
}
function tagAction(action,{item}){
 const query={metrics:[item.code],versions:{[item.code]:item.revision}}
 if(action==='组合查询')analysis.value.open({asset:{query}})
 else if(action==='创建任务')workbench.value.open({tab:'jobs',transfer:{query}})
 else if(action==='口径与血缘')traceTag(item)
 else editTag({code:item.code})
 return true
}
function jobActions(_,row){
 const t=row.item
 const ops=['详情']
 if(t.query&&!t.disabled&&!t.stale){
   if(query&&t.refresh?.batch)ops.push('查询结果')
   if(editor&&(t.owner===identity.user.id||can('system'))&&t.refresh?.state!=='running')ops.push('立即计算')
 }
 return ops
}
async function calculate(item){
 if(busy.value)return
 busy.value=true
 notice.value='正在计算 '+item.name
 try{
  await metricRequest('pdt','/jobs/refresh',{jobId:item.code,revision:item.revision})
  await load('计算完成 · '+item.name)
 }catch(e){await load();error.value=e.message}
}
function jobAction(action,{item}){
 if(action==='查询结果')analysis.value.open({asset:{job:{code:item.code,revision:item.revision}}})
 else if(action==='立即计算')calculate(item)
 else workbench.value.open({tab:'jobs',job:item.code})
 return true
}
function choose(tab){
 view.value=tab
 notice.value=''
 table.value=''
}
const unassigned=computed(()=>physical.value.filter(m=>!m.revision).length)
</script>
<template>
 <component :is="embedded?'section':'main'" :id="embedded?undefined:'main'" @click.stop class="live-catalog space-y-4" :class="{'px-4 sm:px-6 pb-8':!embedded}">
  <PageHeader v-if="!embedded" :title="titles[page]" :desc="modelPage?'采集已授权的 StarRocks 表，确认业务域、数据域和字段结构。':'按当前环境和权限查看标签与计算任务。'">
   <div v-if="page==='models'&&can('query')" class="flex flex-wrap gap-2 items-center">
    <MetricWorkbench module="pdt" label="业务本体" start="concepts" @closed="load()"/>
    <MetricWorkbench module="pdt" label="关系画布" start="relations" @closed="load()"/>
   </div>
  </PageHeader>
  <div v-if="!can('query')" class="panel text-sm">请先向安全中心申请查询权限。</div>
  <div v-else-if="loading" role="status" class="panel text-sm text-slate-500">正在读取授权目录…</div>
  <template v-else>
   <div v-if="page==='sources'" class="panel flex gap-3 items-center flex-wrap">
    <i aria-hidden="true" class="fa-solid fa-database text-brand-600"></i>
    <strong>StarRocks</strong><span class="pill">{{identity.environment}}</span>
    <span class="text-sm text-slate-500">授权表 {{physical.length}} 张 · 已采集 {{registered.length}} 张</span>
   </div>
   <div v-if="['definition','domains','tags'].includes(page)" class="semi-tabs" role="tablist" :aria-label="titles[page]">
    <button v-if="page!=='definition'" role="tab" :class="{on:view==='models'}" :aria-selected="view==='models'" @click="choose('models')">物理模型</button>
    <button role="tab" :class="{on:view==='tags'}" :aria-selected="view==='tags'" @click="choose('tags')">标签列表</button>
    <button v-if="page==='definition'" role="tab" :class="{on:view==='jobs'}" :aria-selected="view==='jobs'" @click="choose('jobs')">标签计算</button>
   </div>
   <p v-if="embedded&&!selected&&view==='models'&&unassigned" class="text-xs text-slate-500">{{unassigned}} 张表待采集，创建模型时确认归属</p>
   <div v-if="error" class="flex items-center gap-2 text-sm text-rose-700" role="alert">{{error}}<button type="button" class="minor" @click="load()">重试</button></div>
   <p v-if="notice" role="status" class="text-sm text-emerald-700">{{notice}}</p>
   <DataList v-if="view==='models'" title="物理模型" source="star-models" :items="modelRows" :columns="['模型','表名','业务域','数据域','字段数','来源状态','版本']"
    :on-open="(_,row)=>inspect(row.item)" :on-action="modelAction" :actions-for="modelActions" :creatable="false">
    <template #toolbar>
     <select v-if="page!=='domains'&&groups.length" class="control" v-choice v-model="group" aria-label="数据域">
      <option value="">全部数据域</option><option v-for="g in groups" :key="g.id" :value="g.id">{{g.business}} / {{g.domain}}</option>
     </select>
     <button class="minor" type="button" :disabled="busy" @click="load('已核对授权表和字段结构')"><i class="fa-solid fa-rotate" aria-hidden="true"></i>{{page==='sources'?'刷新表结构':'同步数据源表'}}</button>
     <button v-if="candidates.length" type="button" class="primary" :disabled="busy" @click="inspect(candidates[0],true)"><i aria-hidden="true" class="fa-solid fa-plus"></i>新建模型</button>
    </template>
   </DataList>
   <DataList v-else-if="view==='tags'" title="标签" source="star-tags" :items="tagRows" :columns="['标签','编码','类型','来源表','口径','版本','负责人']"
    :on-open="(_,row)=>traceTag(row.item)" :on-action="tagAction" :actions-for="tagActions" :creatable="false">
    <template #toolbar>
     <select v-choice class="control" aria-label="按模型筛选" v-model="table">
      <option value="">全部模型</option>
      <option v-for="m in filteredModels" :key="m.code" :value="m.code">{{m.name}}</option>
     </select>
     <button class="minor" :disabled="busy" @click="load()">刷新</button>
     <button v-if="createTag" class="primary" :disabled="busy" @click="newTag(registered.find(m=>m.code===table))"><i aria-hidden="true" class="fa-solid fa-plus"></i>新建标签</button>
     <button v-else-if="editor" class="primary" @click="editTag({})">登记授权指标</button>
    </template>
   </DataList>
   <DataList v-else title="计算任务" source="star-jobs" :items="jobRows" :columns="['任务','编码','状态','计算方式','分组','最近成功']" :creatable="false"
    :on-open="(_,row)=>jobAction('详情',row)" :actions-for="jobActions" :on-action="jobAction">
    <template #toolbar>
     <button class="minor" :disabled="busy" @click="load()">刷新状态</button>
     <button v-if="editor" class="primary" :disabled="busy" @click="workbench.open({tab:'jobs',transfer:{}})"><i aria-hidden="true" class="fa-solid fa-plus"></i>新建计算任务</button>
    </template>
   </DataList>
  </template>
  <ModelInspector v-if="model" :initial="model" :editing="editing" :models="physical" :tags="tags" :create-tag="createTag"
   @saved="saved" @close="model=null" @tag="traceTag" @lineage="traceModel" @new-tag="newTag"/>
  <MetricLineage v-if="trace" module="pdt" :target="trace" :ask="query" @close="trace=null" @ask="askMetric"/>
  <MetricWorkbench ref="workbench" headless module="pdt" @closed="load()"/>
  <MetricWorkbench v-if="query" ref="analysis" headless module="pdq" @closed="load()"/>
 </component>
</template>
<style scoped>
.live-catalog{font-size:13px;min-width:0;max-width:100%}
.live-catalog :deep(.ledger){min-width:0}
.live-catalog :deep(.cell-link),.live-catalog :deep(.cell-text){max-width:min(18vw,225px)}
@media(min-width:851px){
 .live-catalog :deep(.ledger tr>:last-child){position:sticky;right:0;z-index:1;box-shadow:-1px 0 #ebedf1}
 .live-catalog :deep(.ledger td:last-child){background:#fff}
 .live-catalog :deep(.ledger tr:hover td:last-child){background:#f5f5f5}
}
@media(min-width:851px) and (max-width:1180px){.live-catalog :deep(.ledger tr>*){padding-inline:.6rem}}
@media(max-width:700px){.live-catalog :deep(.cell-link),.live-catalog :deep(.cell-text){max-width:48vw}}
</style>
