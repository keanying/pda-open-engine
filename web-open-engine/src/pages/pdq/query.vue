<!--
[INPUT]: store/queries 读写查询任务。editorSave 合并修改并处理 Ctrl+S。sqlFile 维护文件头。mock/sqlrun 提供模拟查询。
[OUTPUT]: 保存 SQL、文件注释和编辑器写入的脚本。文件注释菜单控制折叠与定位。切换查询前保存当前文件。运行时显示日志和结果。
[POS]: PDQ 即席查询入口。AI小数写入正文。转为 API 和申请导出只传本次 SQL 正文。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,watch,nextTick,onMounted,onUnmounted} from 'vue'
import QueryTree from '../../components/business/QueryTree.vue'
import SqlEditor from '../../components/business/SqlEditor.vue'
import QueryResults from '../../components/business/QueryResults.vue'
import CodeBlock from '../../components/business/CodeBlock.vue'
import TaskLog from '../../components/business/TaskLog.vue'
import {tasks,addTask,saveTask,activeTaskId,rememberTask} from '../../store/queries'
import {useEditorSave} from '../../store/editorSave'
import {sqlHeader,sqlBody,renameSQLFile,withSQLBody} from '../../store/sqlFile'
import VanishingInput from '../../components/base/VanishingInput.vue'
import Dropdown from '../../components/base/dropdown/Dropdown.vue'
import DropdownItem from '../../components/base/dropdown/DropdownItem.vue'
import {runSql,assist} from '../../mock/sqlrun'
import {models,tags,tagSpec,specSql,M} from '../../mock/catalog'
import {commit,list} from '../../store/ledger'
import {resources} from '../../mock/resources'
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
},target=>!!task.value&&!target.closest?.('dialog,input,select,[contenteditable=true],textarea:not(.sql-input)'))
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
// 从模型 / 标签 / 其他页面带过来的查询：建在「临时查询」里
onMounted(()=>{
 let pre=ui.sql&&ui.asset?ui.sql:'',name=ui.asset
 if(name&&!pre){
  const m=models().find(r=>r.values[0]===name)
  const t=tags().find(r=>r.values[0]===name)
  if(m)pre=`SELECT *\nFROM ${m.values[M.table]}\nLIMIT 100`
  else if(t)pre=`-- 标签「${name}」的定义\n`+specSql(tagSpec(name),t.values[3])
 }
 if(pre){const r=addTask('临时查询',name+' · 查询',pre);selectTask(r.id)}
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

// 本地 SQL 同步执行。按顺序播放本次日志，切换查询时停止播放。
let timer
function resetOutput(){
 clearInterval(timer)
 running.value=false
 tab.value='result'
 logs.value=[]
 result.value=null
}
onUnmounted(()=>clearInterval(timer))
function run(){
 if(running.value||!task.value||!body.value.trim())return
 if(!fileSave.flush())return
 const text=sql.value,name=task.value.values[0]
 const r=runSql(text)
 list('history',resources.history.seed)
 commit('history',{id:Date.now(),values:[name,'SQL',r.ms+'ms',String(r.rows.length),r.ok?'成功':'失败'],sql:text,log:r.log,at:new Date().toLocaleString('zh-CN',{hour12:false}).replace(/^\d+\//,'')})

 running.value=true
 result.value=null
 logs.value=r.log.slice(0,1)
 selectTab('log')
 timer=setInterval(()=>{
  logs.value=r.log.slice(0,logs.value.length+1)
  if(logs.value.length<r.log.length)return
  clearInterval(timer)
  running.value=false
  result.value={...r,sql:text}
  tab.value=r.ok?'result':'log'
 },140)
}
// 转为 API：只带 SQL 正文，到 API 目录打开自定义 SQL 来源的新建弹窗
function toApi(){if(!fileSave.flush())return;ui.sql=body.value;startFlow('new',{source:'自定义 SQL',asset:task.value?.values[0]||''})}
// ---------- AI小数 ----------
const ai=ref(false),ask=ref(''),chat=ref([]),ctx=ref(null),box=ref()
const aiToggle=ref(),promptInput=ref()
const promptHints=computed(()=>chat.value.length
 ?['继续补充查询条件','试试：改成按渠道','试试：只看小程序']
 :['描述想查询的数据','试试：各门店实付金额','试试：各渠道会员数'])
function focusPrompt(){
 promptInput.value?.focus()
 if(box.value)box.value.scrollTop=box.value.scrollHeight
}
watch(ai,open=>{if(open)focusPrompt();else aiToggle.value?.focus()},{flush:'post'})
function send(s){
 chat.value.push({role:'me',text:s});ask.value=''
 const r=assist(s,ctx.value);ctx.value=r.ctx
 chat.value.push(r.ask?{role:'ai',text:r.ask,options:r.options}:{role:'ai',text:r.reply,sql:r.sql})
 nextTick(focusPrompt)
}
function apply(s,andRun){sql.value=withSQLBody(header.value,s);if(andRun)run()}
function resetAi(){chat.value=[];ctx.value=null;ask.value='';nextTick(focusPrompt)}
// 导出：带上当前结果去导出记录页发起申请
function exportResult(){ui.asset=task.value?.values[0]||'即席查询结果';ui.exportDraft={columns:result.value.columns,rows:result.value.rows.length,sql:sqlBody(result.value.sql)};go('export')}
const status=computed(()=>running.value?'运行中':result.value?(result.value.ok?'成功':'失败'):'')
</script>
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-1">
 <SideLayout title="查询" width="220px" :count="tasks().length">
  <template #actions><button class="op-icon" v-tip="'新建文件夹'" aria-label="新建文件夹" @click.stop="tree.add('','dir')"><i aria-hidden="true" class="fa-solid fa-folder-plus text-xs"></i></button></template>
  <template #side><QueryTree ref="tree" :model-value="current" @update:model-value="selectTask"/></template>

  <div v-fill class="query-workspace">
   <div class="query-main grid gap-4 min-w-0" :class="ai?'lg:grid-cols-[minmax(0,1fr)_min(22rem,40%)]':''">
   <section id="editor" class="panel !p-3 flex flex-col min-w-0" @click.stop>
    <div class="flex flex-wrap items-center gap-2 mb-2.5">
     <i aria-hidden="true" class="fa-solid fa-file-code text-brand-400"></i>
     <h2 class="font-semibold truncate max-w-[20rem]">{{task?.values[0]||'未选择查询'}}</h2>
     <span v-if="task" class="text-xs text-slate-400 truncate">{{task.values[1]}} · 更新于 {{task.values[3]}}</span>
     <span v-if="task&&saveState" role="status" class="text-xs whitespace-nowrap" :class="saveState==='failed'?'text-rose-600':saveState==='pending'?'text-amber-600':'text-slate-500'">{{saveText[saveState]}}</span>
     <button v-if="saveState==='failed'" type="button" class="op" @click="revert" @blur="confirmRevert=false" @keydown.esc="confirmRevert=false">
      {{confirmRevert?'确认放弃未保存内容':'恢复上次保存'}}
     </button>
     <div class="query-tools ml-auto flex flex-wrap items-center justify-end gap-2">
      <Dropdown v-if="header" class="[&_.dd-trigger]:!h-8">
       <template #label><i aria-hidden="true" class="fa-regular fa-file-lines text-xs"></i>文件注释</template>
       <DropdownItem @click="editor?.toggleHeader()">{{editor?.foldLabel}}</DropdownItem>
       <DropdownItem @click="editor?.focusField('purpose')">填写用途</DropdownItem>
       <DropdownItem @click="editor?.focusField('note')">填写说明</DropdownItem>
       <DropdownItem @click="editor?.focusField('change')">填写变更记录</DropdownItem>
       <DropdownItem @click="editor?.addChange()">新增变更记录</DropdownItem>
       <DropdownItem @click="editor?.focusField('body')">跳到 SQL 正文</DropdownItem>
      </Dropdown>
      <button type="button" class="minor !h-8" aria-label="格式化 SQL" v-tip="'格式化所选 SQL 或全文 (Shift + Alt + F)'" :disabled="!task||!body.trim()||editor?.formatting" @mousedown.prevent @click="editor?.format()"><i aria-hidden="true" class="fa-solid text-xs" :class="editor?.formatting?'fa-spinner fa-spin':'fa-align-left'"></i>格式化</button>
      <button ref="aiToggle" class="minor !h-8" :class="{'!bg-brand-50':ai}" :aria-expanded="ai" :aria-controls="ai?'ai-panel':undefined" @click="ai=!ai"><i aria-hidden="true" class="fa-solid fa-wand-magic-sparkles text-xs"></i>AI小数</button>
      <button class="minor !h-8" :disabled="!task||!body.trim()" v-tip="'把当前 SQL 作为自定义 SQL 来源新建 API'" @click="toApi"><i aria-hidden="true" class="fa-solid fa-plug text-xs"></i>转为 API</button>
      <button type="button" class="minor !h-8" :disabled="!dirty" v-tip="'立即保存文件（Ctrl + S）'" aria-keyshortcuts="Control+s Meta+s" @click="fileSave.save"><i aria-hidden="true" class="fa-regular fa-floppy-disk text-xs"></i>保存</button>
      <button class="primary !h-8" :disabled="running||!task||!body.trim()" @click="run"><i aria-hidden="true" class="fa-solid text-xs" :class="running?'fa-spinner fa-spin':'fa-play'"></i>运行<kbd class="hidden sm:inline ml-1 text-10 opacity-70 font-sans">Ctrl ↵</kbd></button>
     </div>
    </div>
    <div class="sql-box">
     <SqlEditor v-if="task" ref="editor" :key="current" v-model="sql" :file-header="header" @run="run"/>
     <EmptyState v-else text="还没有查询" hint="在左侧文件夹悬停点「+」新建查询"/>
    </div>
   </section>

   <aside v-if="ai" id="ai-panel" class="panel !p-0 flex flex-col min-w-0 min-h-0 sql-box-h" aria-labelledby="ai-title" @click.stop>
    <header class="flex items-center gap-2 px-4 py-3 border-b border-slate-100">
     <span class="grid place-items-center w-7 h-7 rounded-md bg-gradient-to-br from-brand-500 to-violet-500 text-white text-xs"><i aria-hidden="true" class="fa-solid fa-wand-magic-sparkles"></i></span>
     <b id="ai-title" class="text-sm">AI小数协助</b>
     <button class="op ml-auto text-xs" @click="resetAi">新对话</button>
     <button class="op-icon" aria-label="关闭AI小数协助" v-tip="'关闭AI小数协助'" @click="ai=false"><i aria-hidden="true" class="fa-solid fa-xmark"></i></button>
    </header>
    <div ref="box" role="log" aria-label="AI小数对话" class="flex-1 min-h-0 overflow-y-auto p-3 space-y-3 text-sm">
     <div v-if="!chat.length" class="text-xs text-slate-500 space-y-2">
      <p>告诉我想查什么，我来写 SQL。缺少条件时，我会先问你。</p>
      <div class="flex flex-wrap gap-1.5"><button v-for="s in ['各门店支付成功的实付金额','各渠道的会员数','实付金额前 3 的门店','帮我查一下数据']" :key="s" class="chip-btn text-xs" @click="send(s)">{{s}}</button></div>
     </div>
     <div v-for="(m,i) in chat" :key="i" :class="m.role==='me'?'flex justify-end':''">
      <p v-if="m.role==='me'" class="max-w-[85%] whitespace-pre-wrap break-words rounded-lg bg-brand-500 text-white px-3 py-2">{{m.text}}</p>
      <div v-else class="max-w-[95%] rounded-lg bg-slate-50 px-3 py-2 space-y-2">
       <p class="text-slate-700"><i v-if="m.options" aria-hidden="true" class="fa-regular fa-circle-question text-amber-500 mr-1"></i>{{m.text}}</p>
       <div v-if="m.options" class="flex flex-wrap gap-1.5"><button v-for="o in m.options" :key="o" class="chip-btn text-xs" @click="send(o)">{{o}}</button></div>
       <template v-if="m.sql">
        <CodeBlock class="ai-sql" :text="m.sql"/>
        <div class="flex flex-wrap gap-2"><button class="minor !h-7 !text-xs" @click="apply(m.sql,false)">写入编辑器</button><button class="primary !h-7 !text-xs" :disabled="running||!task" @click="apply(m.sql,true)"><i aria-hidden="true" class="fa-solid fa-play text-10"></i>写入并运行</button></div>
       </template>
      </div>
     </div>
    </div>
    <footer class="shrink-0 p-3 border-t border-slate-100">
     <VanishingInput ref="promptInput" v-model="ask" multiline label="描述查询需求" :placeholders="promptHints" @submit="send"/>
    </footer>
   </aside>
  </div>

   <ResultDock ref="dock" title="查询输出">
    <template #title>
     <div class="semi-tabs query-tabs" role="tablist" aria-label="查询输出" @keydown="navigateTabs">
      <button v-for="[key,label] in tabs" :id="'tab-'+key" :key="key" type="button" role="tab" :aria-selected="tab===key" :aria-controls="'query-'+key" :tabindex="tab===key?0:-1" :class="{on:tab===key}" @click.stop="selectTab(key)">{{label}}</button>
     </div>
    </template>
    <template #meta>
     <StatusTag v-if="status" :text="status"/>
     <span v-if="result?.ok" class="hidden md:inline truncate">{{result.rows.length}} 行 · {{result.ms}}ms · {{result.table}}</span>
    </template>
    <template #actions>
     <template v-if="tab==='result'&&result?.ok&&result.rows.length">
      <button class="minor !h-7 !text-xs !px-2 sm:!px-3" type="button" v-tip.top="'复制本页（含字段名）'" aria-label="复制本页" @click.stop="grid?.copyPage()"><i aria-hidden="true" class="fa-regular fa-copy"></i><span class="hidden sm:inline">复制本页</span></button>
      <button class="primary danger !h-7 !text-xs !px-2 sm:!px-3" aria-label="申请导出" @click.stop="exportResult"><i aria-hidden="true" class="fa-solid fa-file-export"></i><span class="hidden sm:inline">申请导出</span></button>
     </template>
    </template>
    <div v-show="tab==='result'" id="query-result" role="tabpanel" aria-labelledby="tab-result" class="h-full overflow-auto" tabindex="0">
     <QueryResults v-if="result?.ok&&result.rows.length" ref="grid" :result="result"/>
     <EmptyState v-else-if="result&&!result.ok" text="查询失败" :hint="result.error"/>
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
