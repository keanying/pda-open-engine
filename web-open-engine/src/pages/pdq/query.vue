<!--
[INPUT]: 查询文件、记录同步状态与环境执行结果。PDA 带入模型或文件编号，PDT 预填问数。AI 小数提供草稿或指标方案。
[OUTPUT]: 文件和对话同步保存。重开有对话的文件时展开 AI 小数。写入时禁用执行。按光标运行 SQL 或按方案查询和钻取。SQL 缺权时原页申请。
[POS]: PDQ 即席查询入口。PDS 受理申请。PDD 接收成功语句、模型选列或当前钻取范围对应的 SQL。导出只传快照编号和列信息。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import MetricWorkbench from '../../components/data/MetricWorkbench.vue'
import MetricRows from '../../components/data/MetricRows.vue'
import {hierarchyColumns,resultPage} from '../../components/data/hierarchyQuery.js'
import {metricRequest} from '../../api/metrics.js'
import {ref,computed,watch,onMounted,onUnmounted,nextTick,inject} from 'vue'
import ModelQuery from '../../modules/pdq/ModelQuery.vue'
import {chooseModel,modelQuery} from '../../modules/pdq/modelQuery.js'
import QueryTree from '../../modules/pdq/QueryTree.vue'
import QueryEditor from '../../modules/pdq/QueryEditor.vue'
import QueryResults from '../../modules/pdq/QueryResults.vue'
import QueryAssistant from '../../modules/pdq/QueryAssistant.vue'
import QueryAccessDialog from '../../modules/pds/QueryAccessDialog.vue'
import {loadRequests} from '../../api/pds.js'
import {queryGrant,queryGrantNotice} from '../../modules/pds/requests.js'
import TaskLog from '../../components/data/TaskLog.vue'
import {tasks,addTask,saveTask,activeTaskId,rememberTask} from '../../store/queries'
import {useEditorSave} from '../../store/editorSave'
import {recordIssue} from '../../store/records'
import {sqlHeader,renameSQLFile,withSQLBody} from '../../store/sqlFile'
import {statementAt} from '../../components/editor/sqlLanguage.js'
import {cancelQuery,engineName,failure,queryMode} from '../../api/queryExecution'
import {followQuery,submitQuery} from '../../modules/pdq/queryRun'
import {models,tags,tagSpec,specSql,modelSQL} from '../../mock/catalog'
import {can,canCreateApi,canExport} from '../../store/identity'
import {ui,go,startFlow} from '../../store/workspace'
const tree=ref(),editor=ref(),grid=ref(),workbench=ref()
if(ui.queryTask){rememberTask(ui.queryTask);ui.queryTask=null}
const current=ref(activeTaskId())
const task=computed(()=>tasks().find(t=>t.id===current.value))
const sql=ref(task.value?.values[2]||'')
const chatDraft=ref(null)
const dirty=computed(()=>!!task.value&&(!!chatDraft.value||sql.value!==task.value.values[2]))
const fileSave=useEditorSave(()=>{
 if(!dirty.value)return
 const saved=saveTask(current.value,sql.value,chatDraft.value)
 chatDraft.value=null
 if(saved&&saved.id!==current.value)openTask(saved.id)
},target=>!!task.value&&!target.closest?.('dialog,input,select,[contenteditable=true]:not(.cm-content),textarea'))
const saveState=computed(()=>recordIssue.value&&['auto','manual'].includes(fileSave.state.value)?'unsynced':fileSave.state.value)
function saveChat(chat){
 if(!task.value)return
 chatDraft.value=chat
 fileSave.schedule()
 fileSave.flush()
}
const confirmRevert=ref(false)
function revert(){
 if(!confirmRevert.value){confirmRevert.value=true;return}
 chatDraft.value=null
 sql.value=task.value.values[2]
 confirmRevert.value=false
}
const saveText={pending:'待保存',auto:'已自动保存',manual:'已保存',unsynced:'待同步',failed:'保存失败，请重试'}
watch(sql,()=>{if(dirty.value)fileSave.schedule();else fileSave.reset()},{flush:'sync'})

function selectTask(id){
 if(modelMode.value)setMode(false)
 if(current.value===id||!fileSave.flush())return
 openTask(id)
}
function openTask(id,keepChat=false){
 if(!keepChat){chatKey.value++;metricQuestion.value=null}
 current.value=id
 sql.value=task.value?.values[2]??''
 if(!keepChat&&task.value?.chat?.turns?.length)ai.value=true
 fileSave.reset()
 rememberTask(id)
 resetOutput()
}
const header=computed(()=>sqlHeader(sql.value))
const body=computed(()=>sql.value.slice(header.value.length))
// 重命名时只更新文件名，保留编辑器尚未保存的修订。
watch(task,(next,prev)=>{
 if(next&&next.id===prev?.id&&next.values[0]!==prev.values[0])sql.value=renameSQLFile(sql.value,next.values[0])
},{flush:'sync'})
// 从模型 / 标签 / 其他页面带过来的查询：新建到根目录
onMounted(()=>{
 let pre=ui.sql&&ui.asset?ui.sql:'',name=ui.asset
 if(name&&!pre){
  const m=models().find(r=>r.values[0]===name)
  const t=tags().find(r=>r.values[0]===name)
  if(m)pre=modelSQL(name)
  else if(t&&tagSpec(name))pre=`-- 标签「${name}」的定义\n`+specSql(tagSpec(name),t.values[3])
 }
 if(pre){const r=addTask('',name+' · 查询',pre);selectTask(r.id)}
 ui.asset='';ui.sql=''
})
// --- 查询输出 ---
const dock=ref(),tab=ref('result'),result=ref(null),logs=ref([]),running=ref(false)
const tabs=[['result','查询结果'],['log','查询日志']]
function selectTab(key){
 tab.value=key
 dock.value?.reveal()
}
function navigateTabs(event){
 const other=tab.value==='result'?1:0
 const index={ArrowLeft:other,ArrowRight:other,Home:0,End:1}[event.key]
 if(index===undefined)return
 event.preventDefault()
 selectTab(tabs[index][0])
 event.currentTarget.children[index].focus()
}

// 切换文档只解除当前视图绑定。执行实例仍能从查询历史查看和取消。
const queryId=ref(''),canceling=ref(false),engine=ref('正在连接'),mode=ref('')
const modelMode=ref(false),catalog=ref({}),selection=ref(chooseModel('',{}))
const plan=computed(()=>modelQuery(catalog.value,selection.value))
function openModel(code){
 if(!fileSave.flush())return
 if(code!==selection.value.code)selection.value=chooseModel(code,catalog.value)
 setMode(true)
}
const hasModels=computed(()=>Object.keys(catalog.value).length>0)
const nameOfQuery=computed(()=>modelMode.value?plan.value.name+' · 模型查询':task.value?.values[0])
const input=computed(()=>modelMode.value?plan.value.sql:body.value.trim())
const lastRun=ref(null),analysis=ref(null)
let metricController
const stale=computed(()=>analysis.value?analysis.value.input!==input.value:!!result.value?.ok&&lastRun.value?.input!==input.value)
const apiSQL=computed(()=>analysis.value?.data.apiSQL)
const canTransfer=computed(()=>{
 if(!input.value||!mode.value||running.value||editor.value?.writing)return false
 if(analysis.value)return !stale.value&&!!apiSQL.value
 return mode.value!=='starrocks'||!!result.value?.ok&&!stale.value
})
const transferTip=computed(()=>{
 if(analysis.value&&!stale.value)return apiSQL.value?'用当前层级和筛选范围创建 SQL 接口':'当前方案无法转为 SQL 接口'
 if(!canTransfer.value&&mode.value==='starrocks')return '请先成功运行当前查询'
 if(modelMode.value)return plan.value.model?'沿用数据模型和选中的返回字段':'用 SQL 保留当前字段、筛选和排序'
 return mode.value==='starrocks'?'仅带入最近一次成功执行的语句':'使用光标所在的语句新建 API'
})
function setMode(model){
 if(modelMode.value===model||!fileSave.flush())return
 modelMode.value=model
 connectionIssue.value=''
 ai.value=false
 resetOutput()
}
async function openSQL(){
 if(!plan.value.sql||!fileSave.flush())return
 const created=addTask('',plan.value.name+' · 查询',plan.value.sql)
 setMode(false)
 openTask(created.id)
 await nextTick()
 editor.value?.focus?.()
}
let generation=0
// 目标只属于本页。选项请求失败时允许重试，连接成功也不自动执行。
const requested=ui.queryModel,metricQuestion=ref(ui.metricQuestion)
ui.metricQuestion=null
ui.queryModel=''
const connecting=ref(false),connectionIssue=ref('')
async function connect(){
 if(connecting.value)return
 if(!can('query')){engine.value='未获查询执行权限';return}
 connecting.value=true
 connectionIssue.value=''
 try {
  const options=await queryMode()
  mode.value=options.mode
  catalog.value=options.models||{}
  if(!Object.hasOwn(catalog.value,selection.value.code)){
   selection.value=chooseModel(Object.keys(catalog.value)[0]||'',catalog.value)
  }
  if(modelMode.value&&!hasModels.value)setMode(false)
  engine.value=engineName(mode.value)
  if(mode.value==='starrocks'&&metricQuestion.value)ai.value=true
  if(requested){
   if(mode.value==='starrocks'&&Object.hasOwn(catalog.value,requested))openModel(requested)
   else connectionIssue.value='该模型当前不可用，请核对数据权限'
  }
 }catch(e){connectionIssue.value=e.message}
 finally{connecting.value=false}
}
onMounted(connect)
const sessionAccess=inject('sessionAccess')
const access=ref(null),grantNotice=ref('')
watch(input,()=>{grantNotice.value=''})
// 仅等待补权的原文件接受增量，补全词表不重建编辑器。
async function receiveGrant(){
 const seq=generation
 const options=await queryMode()
 if(seq!==generation||!grantNotice.value)return
 if(options.mode!==mode.value)throw new Error('查询模式已变更，请重新连接')
 catalog.value=options.models||{}
 grantNotice.value='权限已更新，请重新运行。'
}
watch(grantNotice,notice=>{
 sessionAccess.onGrant=notice?receiveGrant:null
},{flush:'sync'})
function closeAccess(sent){
 access.value=null
 if(sent)grantNotice.value='申请已提交，审批通过后请重新运行。'
 nextTick(()=>editor.value?.focus())
}
function resetOutput(){
 access.value=null
 grantNotice.value=''
 generation++
 metricController?.abort()
 metricController=undefined
 analysis.value=null
 queryId.value=''
 lastRun.value=null
 canceling.value=false
 running.value=false
 tab.value='result'
 logs.value=[]
 result.value=null
}
onUnmounted(()=>{
 if(sessionAccess.onGrant===receiveGrant)sessionAccess.onGrant=null
 generation++
 metricController?.abort()
})
async function stopQuery(){
 if(metricController){metricController.abort();return}
 if(!queryId.value||canceling.value)return
 const id=queryId.value
 canceling.value=true
 try{await cancelQuery(id)}
 catch(e){
  if(queryId.value===id){
   canceling.value=false
   logs.value=[...logs.value,...failure(e).log]
  }
 }
}
async function run(){
 if(!can('query')||running.value||editor.value?.writing)return
 if(!mode.value)return connect()
 if(!input.value||!modelMode.value&&!task.value)return
 if(grantNotice.value){
  const seq=generation,original=input.value
  running.value=true
  const ready=await sessionAccess.check()
  if(seq!==generation)return
  running.value=false
  if(!ready){connectionIssue.value='未能核对最新权限，请稍后重新运行';return}
  connectionIssue.value=''
  if(original!==input.value)return
 }
 const active=modelMode.value?{sql:plan.value.sql}:statementAt(body.value,editor.value?.bodyCaret()??0)
 if(!active.sql||!fileSave.flush())return
 const text=modelMode.value?active.sql:active.multiple?withSQLBody(header.value,active.sql):sql.value
 const name=nameOfQuery.value
 resetOutput()
 lastRun.value={input:input.value,sql:active.sql,name}
 const seq=generation
 const attached=()=>generation===seq
 running.value=true
 logs.value=[{level:'INFO',time:'',text:'正在提交只读查询'}]
 selectTab('log')
 try{
  const entry=await submitQuery(name,text,mode.value)
  if(!attached())return
  engine.value=engineName(entry.mode)
  queryId.value=entry.queryId
  logs.value=entry.log
  const out=await followQuery(entry,attached,v=>{
   logs.value=v.log
   if(v.status==='canceling')canceling.value=true
  })
  if(!attached()||!out)return
  result.value=out
  logs.value=out.log
  tab.value=out.ok?'result':'log'
  // 其他文件、过期语句、模型选列和非权限错误都不打断编辑。
  if(!out.ok&&out.access&&!modelMode.value&&lastRun.value?.input===input.value){
   const target=queryGrant(out.access)
   if(target){
    // 已在审批中的同一模型不能重复申请。失败时保留常规申请入口，由服务端防重。
    const orders=await loadRequests().catch(()=>[])
    if(!attached()||lastRun.value?.input!==input.value)return
    grantNotice.value=queryGrantNotice(orders,target.asset)
    if(!grantNotice.value)access.value=target
   }
  }
 }catch(e){
  if(!attached())return
  if(e.status===409)mode.value=''
  result.value=failure(e)
  logs.value=[...logs.value,...result.value.log]
  tab.value='log'
 }finally{
  if(attached()){running.value=false;canceling.value=false}
 }
}
// 首次确认从默认层级开始。翻页沿用当前路径，上卷和下钻回到第一页。
async function runAnalysis(plan,page,position){
 if(!can('query')||running.value||!fileSave.flush())return
 if(plan.draft&&input.value!==plan.draft)return
 const view=resultPage(analysis.value?.data,page,position)
 resetOutput()
 const token=generation
 const ac=metricController=new AbortController()
 const {query,measures,columns}=plan
 running.value=true
 selectTab('result')
 try{
  const prepareAPI=plan.draft&&canCreateApi()?true:undefined
  const data=await metricRequest('pdq','/query',{query,measures,columns,...view,pageSize:50,prepareAPI},ac.signal)
  if(token!==generation)return
  analysis.value={plan,data,input:plan.draft??input.value,columns:[...hierarchyColumns(data.hierarchy),...query.group,...columns]}
  logs.value=[{level:'INFO',text:'查询成功，共 '+data.total+' 行'}]
 }catch(e){
  if(token!==generation)return
  result.value=failure(ac.signal.aborted?new Error('已停止查询'):e)
  logs.value=result.value.log
 }finally{
  if(token===generation){running.value=false;metricController=undefined}
 }
}
// 对话结果使用服务端按当前钻取路径重新生成的 SQL。手写查询固定最近一次执行的语句。
function toApi(){
 if(!canCreateApi()||!canTransfer.value||!fileSave.flush())return
 const remote=mode.value==='starrocks'
 const model=modelMode.value&&plan.value.model
 ui.sql=remote?(apiSQL.value||lastRun.value?.sql):statementAt(body.value,editor.value?.bodyCaret()??0).sql
 if(!ui.sql)return
 startFlow('new',{
  source:model?'数据模型':'自定义 SQL',asset:modelMode.value?plan.value.name:nameOfQuery.value,
  model:model||undefined,fields:model?plan.value.fields:undefined,queryId:remote?(analysis.value?.data.traceId||queryId.value):undefined
 })
}
// ---------- AI小数 ----------
const ai=ref(!!task.value?.chat?.turns?.length),aiToggle=ref(),chatKey=ref(0)
function acceptNewQuery(draft){
 if(!fileSave.flush())return
 openTask(addTask('','未命名查询',draft).id,true)
}
watch(ai,open=>{if(!open)aiToggle.value?.focus()},{flush:'post'})
watch(task,value=>{if(!value)ai.value=false})
// 导出：带上当前结果去导出记录页发起申请
function exportResult(){
 if(!canExport()||stale.value||!result.value?.total)return
 const {columns,total,truncated}=result.value
 ui.exportDraft={id:queryId.value,columns,rows:total,truncated,name:lastRun.value?.name||'即席查询结果'}
 go('export')
}
const status=computed(()=>running.value?(canceling.value?'取消中':'运行中'):result.value?.status||'')
</script>
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-1">
 <SideLayout title="即席目录" icon="fa-folder-tree" width="220px">
  <template #actions>
   <button class="op-icon" v-tip="'新建查询'" aria-label="新建查询" @click.stop="tree.add('','task')"><i aria-hidden="true" class="fa-solid fa-plus text-xs"></i></button>
   <button class="op-icon" v-tip="'新建文件夹'" aria-label="新建文件夹" @click.stop="tree.add('','dir')"><i aria-hidden="true" class="fa-solid fa-folder-plus text-xs"></i></button></template>
  <template #side>
   <QueryTree ref="tree" :model-value="modelMode?0:current" @update:model-value="selectTask"/>
  </template>

  <div v-fill class="query-workspace" :class="{modelMode}">
   <div class="query-main grid gap-4 min-w-0">
   <section id="editor" class="panel !p-3 flex flex-col min-w-0" @click.stop>
    <div class="flex flex-wrap items-center gap-2 mb-2.5">
     <button v-if="modelMode" type="button" class="op" @click="setMode(false)"><i aria-hidden="true" class="fa-solid fa-arrow-left mr-1"></i>SQL 查询</button>
     <template v-else>
      <i aria-hidden="true" class="fa-solid fa-file-code text-brand-400"></i>
      <h2 class="font-semibold truncate max-w-[min(20rem,84%)]" :title="task?.values[0]">{{task?.values[0]||'未选择查询'}}</h2>
      <span v-if="task" class="query-file-meta text-xs text-slate-400 truncate">{{task.values[1]||'根目录'}}<template v-if="task.values[3]"> · 更新于 {{task.values[3]}}</template></span>
     <span v-if="task&&saveState" role="status" class="text-xs whitespace-nowrap" :class="saveState==='failed'?'text-rose-600':['pending','unsynced'].includes(saveState)?'text-amber-600':'text-slate-500'">{{saveText[saveState]}}</span>
     <button v-if="saveState==='failed'" type="button" class="op" @click="revert" @blur="confirmRevert=false" @keydown.esc="confirmRevert=false">
      {{confirmRevert?'确认放弃未保存内容':'恢复上次保存'}}
     </button>
     </template>
     <div class="query-tools ml-auto flex flex-wrap items-center justify-end gap-2">
      <button v-if="mode==='starrocks'" type="button" class="op-icon" aria-label="模型查询" :aria-pressed="modelMode" :disabled="!hasModels" v-tip="hasModels?'模型查询':'暂无已授权模型'" @click="setMode(true)"><i aria-hidden="true" class="fa-solid fa-table"></i></button>
      <button type="button" class="op-icon" aria-label="指标查询" v-tip="'指标查询'" @click="workbench.open()"><i aria-hidden="true" class="fa-solid fa-chart-column"></i></button>
      <MetricWorkbench headless ref="workbench" module="pdq"/>
      <button v-if="modelMode" class="minor !h-8" :disabled="!plan.sql||running" v-tip="'用生成的语句新建 SQL 文件'" @click="openSQL"><i class="fa-solid fa-code" aria-hidden="true"></i>转 SQL</button>
      <button v-else type="button" class="minor !h-8" aria-label="格式化 SQL" v-tip="'单选格式化所选 SQL，多选或无选区时格式化全文 (Shift + Alt + F)'" :disabled="!task||!body.trim()||editor?.formatting||editor?.writing" @mousedown.prevent @click="editor?.format()"><i aria-hidden="true" class="fa-solid text-xs" :class="editor?.formatting?'fa-spinner fa-spin':'fa-align-left'"></i>格式化</button>
      <button v-if="!modelMode" ref="aiToggle" :disabled="!mode||!task&&mode!=='starrocks'" class="minor !h-8" :class="{'!bg-brand-50':ai}" :aria-expanded="ai" :aria-controls="ai?'ai-panel':undefined" @click="ai=!ai"><i aria-hidden="true" class="fa-solid fa-wand-magic-sparkles text-xs"></i>AI小数</button>
      <button v-if="canCreateApi()" class="minor !h-8" :disabled="!canTransfer" v-tip="transferTip" @click="toApi"><i aria-hidden="true" class="fa-solid fa-plug text-xs"></i>转为 API</button>
      <button v-if="!modelMode" type="button" class="minor !h-8" :disabled="!dirty" v-tip="'立即保存文件（Ctrl + S）'" aria-keyshortcuts="Control+s Meta+s" @click="fileSave.save"><i aria-hidden="true" class="fa-regular fa-floppy-disk text-xs"></i>保存</button>
      <button v-if="running" type="button" class="primary danger !h-8" :disabled="(!queryId&&!metricController)||canceling" @click="stopQuery"><i aria-hidden="true" class="fa-solid fa-stop text-xs"></i>{{canceling?'取消中':'停止'}}</button>
      <button v-else-if="!can('query')" class="minor !h-8" disabled>未获查询执行权限</button>
      <button v-else class="primary !h-8" :disabled="connecting||editor?.writing||!!mode&&!input" v-tip="!mode?'重新读取查询选项':modelMode?'执行模型查询（Ctrl + Enter）':'运行光标所在的 SQL（Ctrl + Enter）'" @click="run"><i aria-hidden="true" class="fa-solid text-xs fa-play"></i>{{connecting?'连接中…':mode==='dlc'?'运行 DLC':mode?'运行':'重新连接'}}<kbd class="hidden sm:inline ml-1 text-10 opacity-70 font-sans">Ctrl ↵</kbd></button>
     </div>
    </div>
    <p v-if="grantNotice" role="status" class="mb-2 text-xs text-emerald-700">{{grantNotice}}</p>
    <p v-if="connectionIssue" role="alert" class="mb-2 break-words text-xs text-rose-600">{{connectionIssue}}</p>
    <ModelQuery v-if="modelMode" :key="selection.code" v-model="selection" :models="catalog" :plan="plan" @run="run"/>
    <div v-show="!modelMode" class="sql-box">
     <QueryEditor v-if="task" ref="editor" :key="current" :models="catalog" v-model="sql" @run="run"/>
     <EmptyState v-else text="还没有查询">
       <button class="primary" @click.stop="selectTask(addTask().id)"><i class="fa-solid fa-plus" aria-hidden="true"></i>新建查询</button>
      </EmptyState>
    </div>
   </section>

   <QueryAssistant v-if="mode&&!modelMode&&(task||mode==='starrocks')" :key="chatKey" :initial-metric="metricQuestion" :open="ai" :live="mode==='starrocks'" :models="catalog" :name="task?.values[0]" :body="body" :editor="editor" :running="running" :chat="task?.chat"
    @close="ai=false" @changed="resetOutput" @query="runAnalysis" @create="acceptNewQuery" @chat="saveChat"/>
  </div>

   <ResultDock ref="dock" title="查询输出">
    <template #title>
     <div class="semi-tabs query-tabs" role="tablist" aria-label="查询输出" @keydown="navigateTabs">
      <button v-for="[key,label] in tabs" :id="'tab-'+key" :key="key" type="button" role="tab" :aria-selected="tab===key" :aria-controls="'query-'+key" :tabindex="tab===key?0:-1" :class="{on:tab===key}" @click.stop="selectTab(key)">{{label}}</button>
     </div>
    </template>
    <template #meta>
     <span v-if="stale" class="text-xs text-amber-700">条件已更改，请重新运行</span>
     <StatusTag v-else-if="status" :text="status"/>
     <span v-if="result?.ok" class="hidden md:inline truncate">{{result.truncated?'仅预览 ':''}}{{result.total}} 行 · {{result.ms}}ms<template v-if="mode!=='starrocks'"> · {{result.table}}</template></span>
     <span v-else-if="!connectionIssue&&mode!=='starrocks'" class="hidden md:inline text-slate-400">{{engine}}</span>
    </template>
    <template #actions>
     <template v-if="tab==='result'&&result?.ok&&result.rows.length">
      <button class="minor !h-7 !text-xs !px-2 sm:!px-3" type="button" v-tip.top="'复制本页（含字段名）'" aria-label="复制本页" :disabled="grid?.loading||!!grid?.error" @click.stop="grid?.copyPage()"><i aria-hidden="true" class="fa-regular fa-copy"></i><span class="hidden sm:inline">复制本页</span></button>
      <button v-if="canExport() && !stale && result?.total" class="primary danger !h-7 !text-xs !px-2 sm:!px-3" aria-label="申请导出" @click.stop="exportResult"><i aria-hidden="true" class="fa-solid fa-file-export"></i><span class="hidden sm:inline">申请导出</span></button>
     </template>
    </template>
    <div v-show="tab==='result'" id="query-result" role="tabpanel" aria-labelledby="tab-result" class="h-full overflow-auto" tabindex="0">
     <div v-if="analysis" class="p-3">
      <MetricRows :data="analysis.data" :columns="analysis.columns" :metrics="analysis.plan.columns" :headers="analysis.plan.headers" @page="runAnalysis(analysis.plan,$event)" @navigate="runAnalysis(analysis.plan,1,$event)"/>
     </div>
     <QueryResults v-else-if="result?.ok&&result.rows.length" ref="grid" :result="result"/>
     <EmptyState v-else-if="result&&!result.ok" :text="status" :hint="result.error"/>
     <EmptyState v-else-if="result" text="查询成功，没有返回行" hint="调整过滤条件后再运行"/>
     <EmptyState v-else :text="running?'正在执行…':'还没有结果'" :hint="running?'切到「查询日志」查看进度':'点「运行」或按 Ctrl + Enter 执行查询'"/>
    </div>
    <div v-show="tab==='log'" id="query-log" role="tabpanel" aria-labelledby="tab-log" class="h-full overflow-auto" tabindex="0">
     <TaskLog v-if="logs.length" embedded class="query-log h-full !min-h-0 !rounded-none" :name="lastRun?.name||'查询'" :lines="logs"/>
     <EmptyState v-else text="还没有查询日志" hint="运行查询后可查看执行过程"/>
    </div>
   </ResultDock>
  </div>
 </SideLayout>
 <QueryAccessDialog v-if="access" :target="access" @close="closeAccess"/>
</main>
</template>

<style scoped>
.query-tools .op-icon[aria-pressed=true]{background:#eef0ff;color:#494acb}
@media(min-width:1024px){
 .query-workspace.modelMode{--initial-dock-height:clamp(14rem,calc(100% - 28rem),64%)}
}
</style>
