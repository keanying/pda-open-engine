<!--
[INPUT]: MetricWorkbench 连接服务端指标查询与发布。store/queries 读写查询任务。editorSave 合并修改并处理 Ctrl+S。QueryEditor 共享开发快捷键和文件头。QueryAssistant 按文件协助编辑。
[OUTPUT]: 空目录可直接新建根查询。收起后显示即席目录。在编辑器内填写文件注释并与 SQL 一起保存。切换查询前保存当前文件。AI 修改后清除旧结果。运行光标所在的语句。可停止、查看日志和分页结果。
[POS]: PDQ 即席查询入口。queryRun 跟踪服务端只读查询。按授权展示转为 API 与申请导出。转为 API 只传 SQL 正文。导出只传快照编号和列信息。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import MetricWorkbench from "../../components/data/MetricWorkbench.vue"
import {ref,computed,watch,onMounted,onUnmounted} from 'vue'
import QueryTree from '../../modules/pdq/QueryTree.vue'
import QueryEditor from '../../modules/pdq/QueryEditor.vue'
import QueryResults from '../../modules/pdq/QueryResults.vue'
import QueryAssistant from '../../modules/pdq/QueryAssistant.vue'
import TaskLog from '../../components/data/TaskLog.vue'
import {tasks,addTask,saveTask,activeTaskId,rememberTask} from '../../store/queries'
import {useEditorSave} from '../../store/editorSave'
import {sqlHeader,sqlBody,renameSQLFile,withSQLBody} from '../../store/sqlFile'
import {statementAt} from '../../components/editor/sqlLanguage.js'
import {cancelQuery,engineName,failure,queryMode} from '../../api/queryExecution'
import {followQuery,submitQuery} from '../../modules/pdq/queryRun'
import {models,tags,tagSpec,specSql,modelSQL} from '../../mock/catalog'
import {can,mayApply,canModule,canExport} from '../../store/identity'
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
let generation=0
async function connect(){
 if(!can('query')){engine.value='未获查询执行权限';return}
 try {
  mode.value=(await queryMode()).mode
  engine.value=engineName(mode.value)
 }catch(e){engine.value=e.message}
}
onMounted(connect)
function resetOutput(){
 generation++
 queryId.value=''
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
 if(!can('query'))return
 if(running.value||!task.value||!body.value.trim())return
 if(!mode.value)return connect()
 const active=statementAt(body.value,editor.value?.bodyCaret()??0)
 const text=active.multiple?withSQLBody(header.value,active.sql):sql.value
 if(!fileSave.flush())return
 const name=task.value.values[0]
 resetOutput()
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
// 转为 API：只带 SQL 正文，到 API 目录打开自定义 SQL 来源的新建弹窗
function toApi(){if(!fileSave.flush())return;ui.sql=body.value;startFlow('new',{source:'自定义 SQL',asset:task.value?.values[0]||''})}
// ---------- AI小数 ----------
const ai=ref(false),aiToggle=ref()
watch(ai,open=>{if(!open)aiToggle.value?.focus()},{flush:'post'})
watch(task,value=>{if(!value)ai.value=false})
// 导出：带上当前结果去导出记录页发起申请
function exportResult(){
 if(!canExport()||!result.value?.total)return
 const {columns,total,truncated}=result.value
 ui.exportDraft={id:queryId.value,columns,rows:total,truncated,name:task.value?.values[0]||'即席查询结果'}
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
  <template #side><QueryTree ref="tree" :model-value="current" @update:model-value="selectTask"/></template>

  <div v-fill class="query-workspace">
   <div class="query-main grid gap-4 min-w-0">
   <section id="editor" class="panel !p-3 flex flex-col min-w-0" @click.stop>
    <div class="flex flex-wrap items-center gap-2 mb-2.5">
     <i aria-hidden="true" class="fa-solid fa-file-code text-brand-400"></i>
     <h2 class="font-semibold truncate max-w-[20rem]">{{task?.values[0]||'未选择查询'}}</h2>
     <span v-if="task" class="query-file-meta text-xs text-slate-400 truncate">{{task.values[1]}} · 更新于 {{task.values[3]}}</span>
     <span v-if="task&&saveState" role="status" class="text-xs whitespace-nowrap" :class="saveState==='failed'?'text-rose-600':saveState==='pending'?'text-amber-600':'text-slate-500'">{{saveText[saveState]}}</span>
     <button v-if="saveState==='failed'" type="button" class="op" @click="revert" @blur="confirmRevert=false" @keydown.esc="confirmRevert=false">
      {{confirmRevert?'确认放弃未保存内容':'恢复上次保存'}}
     </button>
     <div class="query-tools ml-auto flex flex-wrap items-center justify-end gap-2">
      <MetricWorkbench module="pdq"/>
      <a v-if="mayApply() && !models().length" href="#/apply" class="minor !h-8">申请数据权限</a>
      <button type="button" class="minor !h-8" aria-label="格式化 SQL" v-tip="'单选格式化所选 SQL，多选或无选区时格式化全文 (Shift + Alt + F)'" :disabled="!task||!body.trim()||editor?.formatting" @mousedown.prevent @click="editor?.format()"><i aria-hidden="true" class="fa-solid text-xs" :class="editor?.formatting?'fa-spinner fa-spin':'fa-align-left'"></i>格式化</button>
      <button ref="aiToggle" :disabled="!task" class="minor !h-8" :class="{'!bg-brand-50':ai}" :aria-expanded="ai" :aria-controls="ai?'ai-panel':undefined" @click="ai=!ai"><i aria-hidden="true" class="fa-solid fa-wand-magic-sparkles text-xs"></i>AI小数</button>
      <button v-if="canModule('PDD')" class="minor !h-8" :disabled="!task||!body.trim()" v-tip="'把当前 SQL 作为自定义 SQL 来源新建 API'" @click="toApi"><i aria-hidden="true" class="fa-solid fa-plug text-xs"></i>转为 API</button>
      <button type="button" class="minor !h-8" :disabled="!dirty" v-tip="'立即保存文件（Ctrl + S）'" aria-keyshortcuts="Control+s Meta+s" @click="fileSave.save"><i aria-hidden="true" class="fa-regular fa-floppy-disk text-xs"></i>保存</button>
      <button v-if="running" type="button" class="primary danger !h-8" :disabled="!queryId||canceling" @click="stopQuery"><i aria-hidden="true" class="fa-solid fa-stop text-xs"></i>{{canceling?'取消中':'停止'}}</button>
      <button v-else-if="!can('query')" class="minor !h-8" disabled>未获查询执行权限</button>
      <button v-else class="primary !h-8" :disabled="!task||!body.trim()" v-tip="'运行光标所在的 SQL（Ctrl + Enter）'" @click="run"><i aria-hidden="true" class="fa-solid text-xs fa-play"></i>{{mode==='dlc'?'运行 DLC':mode?'运行':'重新连接'}}<kbd class="hidden sm:inline ml-1 text-10 opacity-70 font-sans">Ctrl ↵</kbd></button>
     </div>
    </div>
    <div class="sql-box">
     <QueryEditor v-if="task" ref="editor" :key="current" v-model="sql" @run="run"/>
     <EmptyState v-else text="还没有查询">
       <button class="primary" @click.stop="selectTask(addTask().id)"><i class="fa-solid fa-plus" aria-hidden="true"></i>新建查询</button>
      </EmptyState>
    </div>
   </section>

   <QueryAssistant v-if="task" :key="current" :open="ai" :name="task.values[0]" :body="body" :editor="editor"
    @close="ai=false" @changed="resetOutput"/>
  </div>

   <ResultDock ref="dock" title="查询输出">
    <template #title>
     <div class="semi-tabs query-tabs" role="tablist" aria-label="查询输出" @keydown="navigateTabs">
      <button v-for="[key,label] in tabs" :id="'tab-'+key" :key="key" type="button" role="tab" :aria-selected="tab===key" :aria-controls="'query-'+key" :tabindex="tab===key?0:-1" :class="{on:tab===key}" @click.stop="selectTab(key)">{{label}}</button>
     </div>
    </template>
    <template #meta>
     <StatusTag v-if="status" :text="status"/>
     <span v-if="result?.ok" class="hidden md:inline truncate">{{result.truncated?'仅预览 ':''}}{{result.total}} 行 · {{result.ms}}ms · {{result.table}}</span>
     <span v-else class="hidden lg:inline text-slate-400">{{engine}}</span>
    </template>
    <template #actions>
     <template v-if="tab==='result'&&result?.ok&&result.rows.length">
      <button class="minor !h-7 !text-xs !px-2 sm:!px-3" type="button" v-tip.top="'复制本页（含字段名）'" aria-label="复制本页" :disabled="grid?.loading||!!grid?.error" @click.stop="grid?.copyPage()"><i aria-hidden="true" class="fa-regular fa-copy"></i><span class="hidden sm:inline">复制本页</span></button>
      <button v-if="canExport() && result?.total" class="primary danger !h-7 !text-xs !px-2 sm:!px-3" aria-label="申请导出" @click.stop="exportResult"><i aria-hidden="true" class="fa-solid fa-file-export"></i><span class="hidden sm:inline">申请导出</span></button>
     </template>
    </template>
    <div v-show="tab==='result'" id="query-result" role="tabpanel" aria-labelledby="tab-result" class="h-full overflow-auto" tabindex="0">
     <QueryResults v-if="result?.ok&&result.rows.length" ref="grid" :result="result"/>
     <EmptyState v-else-if="result&&!result.ok" :text="status" :hint="result.error"/>
     <EmptyState v-else-if="result" text="查询成功，没有返回行" hint="调整过滤条件后再运行"/>
     <EmptyState v-else :text="running?'正在执行…':'还没有结果'" :hint="running?'切到「查询日志」查看进度':'点「运行」或按 Ctrl + Enter 执行查询'"/>
    </div>
    <div v-show="tab==='log'" id="query-log" role="tabpanel" aria-labelledby="tab-log" class="h-full overflow-auto" tabindex="0">
     <TaskLog v-if="logs.length" embedded class="query-log h-full !min-h-0 !rounded-none" :name="task?.values[0]||'查询'" :lines="logs"/>
     <EmptyState v-else text="还没有查询日志" hint="运行查询后可查看执行过程"/>
    </div>
   </ResultDock>
  </div>
 </SideLayout>
</main>
</template>
