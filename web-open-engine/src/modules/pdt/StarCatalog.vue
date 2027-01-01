<!--
[INPUT]: 当前环境、PDS 授权、模型采集结果与共享指标版本。
[OUTPUT]: 提供模型管理、数据领域、数据源、标签与任务入口。按权限预选标签进入计算和 PDQ。
[POS]: 只读服务端共享资产。个人草稿由路由单独展示，读取失败不能切换到样本数据。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref,onMounted,onUnmounted,nextTick} from 'vue'
import {can,canModule,identity} from '../../store/identity.js'
import {metricRequest} from '../../api/metrics.js'
import DataList from '../../components/data/DataList.vue'
import MetricWorkbench from '../../components/data/MetricWorkbench.vue'
import ModelInspector from './ModelInspector.vue'
import {lineage,modelStatus,jobStatus,groupDomains,canEditModel} from './pdtAssets.js'
import {modes,groupingText} from '../../components/data/metricPlan.js'

const props=defineProps({page:String})
const emit=defineEmits(['personal'])
const titles={models:'模型管理',domains:'数据领域',sources:'数据源管理',definition:'标签定义',tags:'标签目录',calculation:'标签计算'}
const modelPage=['models','domains','sources'].includes(props.page)
const view=ref(modelPage?'models':props.page==='calculation'?'jobs':'tags')
const model=ref(),editing=ref(false),group=ref(''),table=ref(''),workbench=ref(),analysis=ref()
const book=ref({metrics:[],jobs:[],services:[]}),physical=ref([])
const loading=ref(true),busy=ref(false),notice=ref(''),error=ref('')
const editor=can('develop')&&can('query')
const createTag=editor&&identity.user?.data?.allTags
const query=canModule('PDQ')&&can('query')
const groups=computed(()=>groupDomains(physical.value))
const candidates=computed(()=>physical.value.filter(m=>!m.revision&&m.editable))
const selected=computed(()=>groups.value.find(g=>g.id===group.value))
const tags=computed(()=>lineage(book.value,physical.value))
const registered=computed(()=>physical.value.filter(m=>m.revision))
const filteredModels=computed(()=>physical.value.filter(m=>!selected.value||selected.value.codes.includes(m.code)))
const modelRows=computed(()=>filteredModels.value.map(m=>({
 id:m.code,item:m,values:[m.name,m.code,m.business||'—',m.domain||'—',String(m.columns.length),modelStatus[m.status],m.revision?'v'+m.revision:'—']
})))
const tagRows=computed(()=>tags.value.filter(t=>(!table.value||t.sources.includes(table.value))&&(!selected.value||t.sources.some(k=>selected.value.codes.includes(k))))
 .map(t=>({id:t.code,item:t,flag:t.issue,values:[t.name,t.code,t.body.formula?'组合公式':t.body.filters?.length?'条件聚合':'模型聚合',t.sources.join('、'),t.expression,'v'+t.revision,t.owner]})))
const jobRows=computed(()=>book.value.jobs.map(t=>({id:t.code,item:t,values:[t.name,t.code,jobStatus(t),modes[t.mode]+(t.interval?' · '+t.interval+' 分钟':''),t.query?groupingText(t.query,t.timeGrains):'—',t.refresh?.ready?new Date(t.refresh.ready).toLocaleString('zh-CN',{hour12:false}):'—']})))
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
   if(!physical.value.some(m=>m.code===table.value))table.value=''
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
 await load('已采集 '+result.code+' · v'+result.revision+'，可在标签定义中选择该模型')
}
async function editTag(initial){
 model.value=null
 await nextTick()
 workbench.value.open(initial)
}
function newTag(item){editTag({create:true,model:item?.code})}
function tagActions(_,row){
 const t=row.item,ops=[]
 if(editor&&(t.owner===identity.user.id||can('system')))ops.push('编辑')
 if(!t.issue&&query)ops.push('组合查询')
 if(!t.issue&&editor)ops.push('创建任务')
 return ops.length?ops:['详情']
}
function tagAction(action,{item}){
 const query={metrics:[item.code],versions:{[item.code]:item.revision}}
 if(action==='组合查询')analysis.value.open({asset:{query}})
 else if(action==='创建任务')workbench.value.open({tab:'jobs',transfer:{query}})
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
function toggleDomain(id){group.value=group.value===id?'':id}
const unassigned=computed(()=>physical.value.filter(m=>!m.revision).length)
</script>
<template>
 <main id="main" @click.stop class="live-catalog px-4 sm:px-6 pb-8 space-y-4">
  <PageHeader :title="titles[page]" :desc="modelPage?'采集已授权的 StarRocks 表，确认业务域、数据域和字段结构。':'共享标签、计算任务与接口均按当前环境和权限读取。'">
   <div class="flex flex-wrap gap-2 items-center">
    <button v-if="page!=='calculation'" type="button" class="op" @click="emit('personal')">个人目录</button>
    <template v-if="can('query')">
     <template v-if="page==='models'">
      <MetricWorkbench module="pdt" label="业务本体" start="concepts" @closed="load()"/>
      <MetricWorkbench module="pdt" label="关系画布" start="relations" @closed="load()"/>
     </template>
     <MetricWorkbench v-if="page==='definition'" module="pdt" @closed="load()"/>
     <MetricWorkbench v-if="page==='calculation'" module="pdt" start="jobs" label="共享计算任务" @closed="load()"/>
    </template>
   </div>
  </PageHeader>
  <div v-if="!can('query')" class="panel text-sm">请先向安全中心申请查询权限。</div>
  <div v-else-if="loading" role="status" class="panel text-sm text-slate-500">正在读取授权目录…</div>
  <template v-else>
   <div v-if="page==='sources'" class="panel flex gap-3 items-center flex-wrap">
    <i aria-hidden="true" class="fa-solid fa-database text-brand-600"></i>
    <strong>StarRocks</strong><span class="pill">{{identity.environment}}</span>
    <span class="text-sm text-slate-500">授权表 {{physical.length}} 张 · 已采集 {{registered.length}} 张</span>
    <button type="button" class="minor ml-auto" :disabled="busy" @click="load('已重新读取 StarRocks 元数据')">测试连接</button>
   </div>
   <div v-if="page==='domains'" class="panel flex gap-3 items-center flex-wrap domain-groups">
    <button class="minor" :aria-pressed="!group" @click="group=''">全部数据域</button>
    <button class="minor" v-for="g in groups" :key="g.id" :aria-pressed="g.id===group" @click="toggleDomain(g.id)">{{g.business}} / {{g.domain}} · {{g.codes.length}}</button>
    <span v-if="unassigned" class="text-xs text-slate-500">{{unassigned}} 张表待采集，创建模型时确认归属</span>
   </div>
   <div v-if="['definition','domains','tags'].includes(page)" class="semi-tabs" role="tablist" :aria-label="titles[page]">
    <button v-if="page!=='definition'" role="tab" :class="{on:view==='models'}" :aria-selected="view==='models'" @click="choose('models')">物理模型</button>
    <button role="tab" :class="{on:view==='tags'}" :aria-selected="view==='tags'" @click="choose('tags')">标签列表</button>
    <button v-if="page==='definition'" role="tab" :class="{on:view==='jobs'}" :aria-selected="view==='jobs'" @click="choose('jobs')">标签计算</button>
   </div>
   <div v-if="error" class="flex items-center gap-2 text-sm text-rose-700" role="alert">{{error}}<button type="button" class="minor" @click="load()">重试</button></div>
   <p v-if="notice" role="status" class="text-sm text-emerald-700">{{notice}}</p>
   <DataList v-if="view==='models'" title="物理模型" source="star-models" :items="modelRows" :columns="['模型','表名','业务域','数据域','字段数','来源状态','版本']"
    :on-open="(_,row)=>inspect(row.item)" :on-action="modelAction" :actions-for="modelActions" :creatable="false">
    <template #toolbar>
     <select v-if="page!=='domains'&&groups.length" class="control" v-choice v-model="group" aria-label="数据域">
      <option value="">全部数据域</option><option v-for="g in groups" :key="g.id" :value="g.id">{{g.business}} / {{g.domain}}</option>
     </select>
     <button class="minor" type="button" :disabled="busy" @click="load('已核对授权表和字段结构')"><i class="fa-solid fa-rotate" aria-hidden="true"></i>同步数据源表</button>
     <button v-if="candidates.length" type="button" class="primary" :disabled="busy" @click="inspect(candidates[0],true)"><i aria-hidden="true" class="fa-solid fa-plus"></i>新建模型</button>
    </template>
   </DataList>
   <DataList v-else-if="view==='tags'" title="共享标签" source="star-tags" :items="tagRows" :columns="['标签','编码','类型','来源表','口径','版本','负责人']"
    :on-open="(_,row)=>editTag({code:row.id})" :on-action="tagAction" :actions-for="tagActions" :creatable="false">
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
   @saved="saved" @close="model=null" @tag="editTag({code:$event.code})" @new-tag="newTag"/>
  <MetricWorkbench ref="workbench" headless module="pdt" @closed="load()"/>
  <MetricWorkbench v-if="query" ref="analysis" headless module="pdq" @closed="load()"/>
 </main>
</template>
<style scoped>
.live-catalog{font-size:13px;min-width:0;max-width:100%}
.live-catalog .domain-groups button{max-width:100%;overflow-wrap:anywhere;white-space:normal;height:auto;min-height:32px}
.live-catalog .domain-groups [aria-pressed=true]{color:white;background:#4c4edb}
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
