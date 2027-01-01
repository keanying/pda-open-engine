<!--
[INPUT]: 按 PDA 传入的编码打开授权模型，重连保留原目标。ModelQuery 与侧栏复用授权模型。MetricWorkbench 连接服务端指标查询与发布。store/queries 读写查询任务。editorSave 合并修改并处理 Ctrl+S。QueryEditor 共享开发快捷键和文件头。QueryAssistant 按文件协助编辑。StarRocks 使用服务端 AI 草稿。
[OUTPUT]: 同一侧栏就地标记已分享模型。空目录可直接新建根查询。收起后显示即席目录。在编辑器内填写文件注释并与 SQL 一起保存。切换查询前保存当前文件。AI 修改后清除旧结果。运行光标所在的语句。可停止、查看日志和分页结果。
[POS]: PDQ 即席查询入口。queryRun 跟踪服务端只读查询。按授权展示转为 API 与申请导出。转为 API 只传本次成功语句或模型选列。导出只传快照编号和列信息。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import MetricWorkbench from "../../components/data/MetricWorkbench.vue"
import {ref,computed,watch,onMounted,onUnmounted,nextTick} from 'vue'
import ModelQuery from '../../modules/pdq/ModelQuery.vue'
import {chooseModel,modelQuery} from '../../modules/pdq/modelQuery.js'
import QueryTree from '../../modules/pdq/QueryTree.vue'
import QueryEditor from '../../modules/pdq/QueryEditor.vue'
import QueryResults from '../../modules/pdq/QueryResults.vue'
import QueryAssistant from '../../modules/pdq/QueryAssistant.vue'
import TaskLog from '../../components/data/TaskLog.vue'
import {tasks,addTask,saveTask,activeTaskId,rememberTask} from '../../store/queries'
import {useEditorSave} from '../../store/editorSave'
import {sqlHeader,renameSQLFile,withSQLBody} from '../../store/sqlFile'
import {statementAt} from '../../components/editor/sqlLanguage.js'
import {cancelQuery,engineName,failure,queryMode} from '../../api/queryExecution'
import {followQuery,submitQuery} from '../../modules/pdq/queryRun'
import {models,tags,tagSpec,specSql,modelSQL} from '../../mock/catalog'
import {can,mayApply,canCreateApi,canExport} from '../../store/identity'
import {ui,go,startFlow} from '../../store/workspace'
const tree=ref(),editor=ref(),grid=ref()
const current=ref(activeTaskId())
const task=computed(()=>tasks().find(t=>t.id===current.value))
const sql=ref(task.value?.values[2]||'')
const dirty=computed(()=>!!task.value&&sql.value!==task.value.values[2])
const fileSave=useEditorSave(()=>{
 if(!dirty.value)return
 const saved=saveTask(current.value,sql.value)
 if(saved&&saved.id!==current.value)openTask(saved.id)
},target=>!!task.value&&!target.closest?.('dialog,input,select,[contenteditable=true]:not(.cm-content),textarea'))
const saveState=fileSave.state
const confirmRevert=ref(false)
function revert(){
 if(!confirmRevert.value){confirmRevert.value=true;return}
 sql.value=task.value.values[2]
 confirmRevert.value=false
}
const saveText={pending:'待保存',auto:'已自动保存',manual:'已保存',failed:'保存失败，请重试'}
watch(sql,()=>{if(dirty.value)fileSave.schedule();else fileSave.reset()},{flush:'sync'})

function selectTask(id){
 if(modelMode.value)setMode(false)
 if(current.value===id||!fileSave.flush())return
 openTask(id)
}
function openTask(id){
 current.value=id
 sql.value=task.value?.values[2]??''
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
const modelSearch=ref('')
const matchingModels=computed(()=>Object.entries(catalog.value).filter(([code,model])=>
 (model.name+' '+code).toLowerCase().includes(modelSearch.value.trim().toLowerCase())))
function openModel(code){
 if(!fileSave.flush())return
 if(code!==selection.value.code)selection.value=chooseModel(code,catalog.value)
 setMode(true)
}
const hasModels=computed(()=>Object.keys(catalog.value).length>0)
const nameOfQuery=computed(()=>modelMode.value?plan.value.name+' · 模型查询':task.value?.values[0])
const input=computed(()=>modelMode.value?plan.value.sql:body.value.trim())
const lastRun=ref(null)
const stale=computed(()=>!!result.value?.ok&&lastRun.value?.input!==input.value)
const canTransfer=computed(()=>!!input.value&&!running.value&&!!mode.value&&
 (mode.value!=='starrocks'||(result.value?.ok&&!stale.value)))
const transferTip=computed(()=>{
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
const requested=ui.queryModel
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
  if(requested){
   if(mode.value==='starrocks'&&Object.hasOwn(catalog.value,requested))openModel(requested)
   else connectionIssue.value='该模型当前不可用，请核对数据权限'
  }
 }catch(e){connectionIssue.value=e.message}
 finally{connecting.value=false}
}
onMounted(connect)
function resetOutput(){
 generation++
 queryId.value=''
 lastRun.value=null
 canceling.value=false
 running.value=false
 tab.value='result'
 logs.value=[]
 result.value=null
}
onUnmounted(()=>generation++)
async function stopQuery(){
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
 if(!can('query')||running.value)return
 if(!mode.value)return connect()
 if(!input.value||!modelMode.value&&!task.value)return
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
  if(!attached())return
  result.value=out
  logs.value=out.log
  tab.value=out.ok?'result':'log'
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
// 当前结果对应一条语句。移动光标不会把另一条未执行的语句带到 PDD。
function toApi(){
 if(!canCreateApi()||!canTransfer.value||!fileSave.flush())return
 const remote=mode.value==='starrocks'
 const model=modelMode.value&&plan.value.model
 ui.sql=remote?lastRun.value.sql:statementAt(body.value,editor.value?.bodyCaret()??0).sql
 if(!ui.sql)return
 startFlow('new',{
  source:model?'数据模型':'自定义 SQL',asset:modelMode.value?plan.value.name:nameOfQuery.value,
  model:model||undefined,fields:model?plan.value.fields:undefined,queryId:remote?queryId.value:undefined
 })
}
// ---------- AI小数 ----------
const ai=ref(false),aiToggle=ref()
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
  <template #head><span class="font-medium">SQL 文件</span></template>
  <template #actions>
   <button class="op-icon" v-tip="'新建查询'" aria-label="新建查询" @click.stop="tree.add('','task')"><i aria-hidden="true" class="fa-solid fa-plus text-xs"></i></button>
   <button class="op-icon" v-tip="'新建文件夹'" aria-label="新建文件夹" @click.stop="tree.add('','dir')"><i aria-hidden="true" class="fa-solid fa-folder-plus text-xs"></i></button></template>
  <template #side>
   <QueryTree ref="tree" :model-value="modelMode?0:current" @update:model-value="selectTask"/>
   <nav v-if="hasModels" class="model-links hidden lg:block" aria-label="可查询的模型">
    <div class="flex items-center justify-between mb-2"><span class="font-medium">数据模型</span><span class="text-xs text-slate-500">StarRocks</span></div>
    <input v-if="Object.keys(catalog).length>7" class="field mb-2" v-model="modelSearch" type="search" aria-label="搜索模型" placeholder="名称或表名"/>
    <button v-for="[code,model] of matchingModels" :key="code" type="button" class="model-link"
     :aria-pressed="modelMode&&selection.code===code" :title="model.name+' · '+code" @click="openModel(code)">
     <i class="fa-solid fa-table text-xs" aria-hidden="true"></i>
     <span class="min-w-0"><span class="block truncate">{{model.name}}</span><code class="block truncate text-xs text-slate-500">{{code}}</code></span>
     <small v-if="model.shared" class="pill shrink-0 ml-auto">已分享</small>
    </button>
    <p v-if="!matchingModels.length" class="text-xs text-slate-500">未找到模型</p>
   </nav>
  </template>

  <div v-fill class="query-workspace" :class="{modelMode}">
   <div class="query-main grid gap-4 min-w-0">
   <section id="editor" class="panel !p-3 flex flex-col min-w-0" @click.stop>
    <div class="flex flex-wrap items-center gap-2 mb-2.5">
     <div v-if="mode==='starrocks'" class="semi-tabs" role="group" aria-label="查询方式">
      <button type="button" :class="{on:!modelMode}" :aria-pressed="!modelMode" @click="setMode(false)">SQL 查询</button>
      <button type="button" :class="{on:modelMode}" :aria-pressed="modelMode" :disabled="!hasModels" v-tip="hasModels?'按模型选择字段与条件':'暂无已授权模型'" @click="setMode(true)">模型查询</button>
     </div>
     <template v-if="!modelMode">
     <i v-if="mode!=='starrocks'" aria-hidden="true" class="fa-solid fa-file-code text-brand-400"></i>
     <h2 class="font-semibold truncate max-w-[20rem]">{{task?.values[0]||'未选择查询'}}</h2>
     <span v-if="task" class="query-file-meta text-xs text-slate-400 truncate">{{task.values[1]}} · 更新于 {{task.values[3]}}</span>
     <span v-if="task&&saveState" role="status" class="text-xs whitespace-nowrap" :class="saveState==='failed'?'text-rose-600':saveState==='pending'?'text-amber-600':'text-slate-500'">{{saveText[saveState]}}</span>
     <button v-if="saveState==='failed'" type="button" class="op" @click="revert" @blur="confirmRevert=false" @keydown.esc="confirmRevert=false">
      {{confirmRevert?'确认放弃未保存内容':'恢复上次保存'}}
     </button>
     </template>
     <div class="query-tools ml-auto flex flex-wrap items-center justify-end gap-2">
      <MetricWorkbench module="pdq"/>
      <a v-if="mayApply() && (mode==='starrocks'?!hasModels:!models().length)" href="#/apply" class="minor !h-8">申请数据权限</a>
      <button v-if="modelMode" class="minor !h-8" :disabled="!plan.sql||running" v-tip="'用生成的语句新建 SQL 文件'" @click="openSQL"><i class="fa-solid fa-code" aria-hidden="true"></i>转 SQL</button>
      <button v-else type="button" class="minor !h-8" aria-label="格式化 SQL" v-tip="'单选格式化所选 SQL，多选或无选区时格式化全文 (Shift + Alt + F)'" :disabled="!task||!body.trim()||editor?.formatting" @mousedown.prevent @click="editor?.format()"><i aria-hidden="true" class="fa-solid text-xs" :class="editor?.formatting?'fa-spinner fa-spin':'fa-align-left'"></i>格式化</button>
      <button v-if="!modelMode" ref="aiToggle" :disabled="!task" class="minor !h-8" :class="{'!bg-brand-50':ai}" :aria-expanded="ai" :aria-controls="ai?'ai-panel':undefined" @click="ai=!ai"><i aria-hidden="true" class="fa-solid fa-wand-magic-sparkles text-xs"></i>AI小数</button>
      <button v-if="canCreateApi()" class="minor !h-8" :disabled="!canTransfer" v-tip="transferTip" @click="toApi"><i aria-hidden="true" class="fa-solid fa-plug text-xs"></i>转为 API</button>
      <button v-if="!modelMode" type="button" class="minor !h-8" :disabled="!dirty" v-tip="'立即保存文件（Ctrl + S）'" aria-keyshortcuts="Control+s Meta+s" @click="fileSave.save"><i aria-hidden="true" class="fa-regular fa-floppy-disk text-xs"></i>保存</button>
      <button v-if="running" type="button" class="primary danger !h-8" :disabled="!queryId||canceling" @click="stopQuery"><i aria-hidden="true" class="fa-solid fa-stop text-xs"></i>{{canceling?'取消中':'停止'}}</button>
      <button v-else-if="!can('query')" class="minor !h-8" disabled>未获查询执行权限</button>
      <button v-else class="primary !h-8" :disabled="connecting||!!mode&&!input" v-tip="!mode?'重新读取查询选项':modelMode?'执行模型查询（Ctrl + Enter）':'运行光标所在的 SQL（Ctrl + Enter）'" @click="run"><i aria-hidden="true" class="fa-solid text-xs fa-play"></i>{{connecting?'连接中…':mode==='dlc'?'运行 DLC':mode?'运行':'重新连接'}}<kbd class="hidden sm:inline ml-1 text-10 opacity-70 font-sans">Ctrl ↵</kbd></button>
     </div>
    </div>
    <p v-if="connectionIssue" role="alert" class="mb-2 break-words text-xs text-rose-600">{{connectionIssue}}</p>
    <ModelQuery v-if="modelMode" :key="selection.code" v-model="selection" :models="catalog" :plan="plan" @run="run"/>
    <div v-show="!modelMode" class="sql-box">
     <QueryEditor v-if="task" ref="editor" :key="current" :models="catalog" v-model="sql" @run="run"/>
     <EmptyState v-else text="还没有查询">
       <button class="primary" @click.stop="selectTask(addTask().id)"><i class="fa-solid fa-plus" aria-hidden="true"></i>新建查询</button>
      </EmptyState>
    </div>
   </section>

   <QueryAssistant v-if="task&&!modelMode" :key="current" :open="ai" :live="mode==='starrocks'" :models="catalog" :name="task.values[0]" :body="body" :editor="editor"
    @close="ai=false" @changed="resetOutput"/>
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
     <span v-if="result?.ok" class="hidden md:inline truncate">{{result.truncated?'仅预览 ':''}}{{result.total}} 行 · {{result.ms}}ms · {{result.table}}</span>
     <span v-else-if="!connectionIssue" class="hidden md:inline text-slate-400">{{engine}}</span>
    </template>
    <template #actions>
     <template v-if="tab==='result'&&result?.ok&&result.rows.length">
      <button class="minor !h-7 !text-xs !px-2 sm:!px-3" type="button" v-tip.top="'复制本页（含字段名）'" aria-label="复制本页" :disabled="grid?.loading||!!grid?.error" @click.stop="grid?.copyPage()"><i aria-hidden="true" class="fa-regular fa-copy"></i><span class="hidden sm:inline">复制本页</span></button>
      <button v-if="canExport() && !stale && result?.total" class="primary danger !h-7 !text-xs !px-2 sm:!px-3" aria-label="申请导出" @click.stop="exportResult"><i aria-hidden="true" class="fa-solid fa-file-export"></i><span class="hidden sm:inline">申请导出</span></button>
     </template>
    </template>
    <div v-show="tab==='result'" id="query-result" role="tabpanel" aria-labelledby="tab-result" class="h-full overflow-auto" tabindex="0">
     <QueryResults v-if="result?.ok&&result.rows.length" ref="grid" :result="result"/>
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
</main>
</template>

<style scoped>
.model-links{margin-top:1rem;border-top:1px solid #edf0f6;padding-top:1rem}
.model-link{display:flex;align-items:center;gap:.65rem;text-align:left;width:100%;padding:.45rem .6rem;border-radius:.5rem}
.model-link i{color:#8e9bb3}
.model-link:hover{background:#f6f7fb}
.model-link[aria-pressed=true]{background:#eef0ff;color:#494acb}
.model-link[aria-pressed=true] i{color:inherit}
@media(min-width:1024px){
 .query-workspace.modelMode{--initial-dock-height:clamp(14rem,calc(100% - 28rem),64%)}
}
</style>
