<!--
[INPUT]: store/queries 的文件夹与查询任务；mock/sqlrun 的 runSql / assist；ledger 的执行记录（history）；从其他页面带来的 ui.asset / ui.sql。
[OUTPUT]: 即席查询：左侧文件夹导航（最多 3 层，在文件夹里建查询任务，右键更名 / 删除）；中间语法着色的 SQL 编辑器，高度随底部结果窗口展开、收起变化；「转为 API」带当前 SQL 打开 PDD 新建 API（自定义 SQL）；右侧可唤起 AI 辅助查询（输入需求 → AI 写出查询逻辑 → 写入编辑器并运行，需求不清楚时追问，可连续修改）；点「运行」后底部结果窗口左边是结果表、右边是查询日志，同时写入查询历史；结果可申请导出。
[POS]: PDQ 的主入口；原 SQL 工作台、模型查询、标签查询、可视化 / 聚合 / 结果分析、查询方案和成果复用都并到这里（旧路由跳到本页）。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,watch,nextTick,onMounted} from 'vue'
import QueryTree from '../../components/business/QueryTree.vue'
import SqlEditor from '../../components/business/SqlEditor.vue'
import TaskLog from '../../components/business/TaskLog.vue'
import {tasks,addTask,saveTask} from '../../store/queries'
import {runSql,assist,highlight} from '../../mock/sqlrun'
import {models,tags,tagSpec,specSql,M} from '../../mock/catalog'
import {commit} from '../../store/ledger'
import {resources} from '../../mock/resources'
import {list} from '../../store/ledger'
import {ui,go,startFlow} from '../../store/workspace'
const tree=ref()
const current=ref(tasks()[0]?.id||0)
const task=computed(()=>tasks().find(t=>t.id===current.value))
const sql=ref(task.value?.values[2]||'')
const dirty=computed(()=>task.value&&sql.value!==task.value.values[2])
watch(current,()=>{sql.value=task.value?.values[2]||'';result.value=null})
// 从模型 / 标签 / 其他页面带过来的查询：建在「临时查询」里
onMounted(()=>{
 let pre=ui.sql&&ui.asset?ui.sql:'',name=ui.asset
 if(name&&!pre){
  const m=models().find(r=>r.values[0]===name)
  const t=tags().find(r=>r.values[0]===name)
  if(m)pre=`SELECT *\nFROM ${m.values[M.table]}\nLIMIT 100`
  else if(t)pre=`-- 标签「${name}」的定义\n`+specSql(tagSpec(name),t.values[3])
 }
 if(pre){const r=addTask('临时查询',name+' · 查询',pre);current.value=r.id}
 ui.asset='';ui.sql=''
})
// 运行
const result=ref(null),running=ref(false)
async function run(){
 if(!sql.value.trim())return
 running.value=true;result.value=null
 await new Promise(r=>setTimeout(r,280))
 const r=runSql(sql.value)
 running.value=false;result.value=r
 if(task.value)saveTask(task.value.id,sql.value)
 list('history',resources.history.seed)
 commit('history',{id:Date.now(),values:[task.value?.values[0]||'未命名查询','SQL',r.ms+'ms',String(r.rows.length),r.ok?'成功':'失败'],sql:sql.value,log:r.log,at:new Date().toLocaleString('zh-CN',{hour12:false}).replace(/^\d+\//,'')})
}
function save(){if(task.value)saveTask(task.value.id,sql.value)}
// 转为 API：带上当前 SQL，到 API 目录打开自定义 SQL 来源的新建弹窗
function toApi(){ui.sql=sql.value;startFlow('new',{source:'自定义 SQL',asset:task.value?.values[0]||''})}
// AI 辅助
const ai=ref(false),ask=ref(''),chat=ref([]),ctx=ref(null),box=ref()
const scroll=()=>nextTick(()=>{if(box.value)box.value.scrollTop=box.value.scrollHeight})
function send(text){
 const s=(text??ask.value).trim();if(!s)return
 chat.value.push({role:'me',text:s});ask.value=''
 const r=assist(s,ctx.value);ctx.value=r.ctx
 chat.value.push(r.ask?{role:'ai',text:r.ask,options:r.options}:{role:'ai',text:r.reply,sql:r.sql})
 scroll()
}
function apply(s,andRun){sql.value=s;if(andRun)run()}
function resetAi(){chat.value=[];ctx.value=null}
// 导出：带上当前结果去导出记录页发起申请
function exportResult(){ui.asset=task.value?.values[0]||'即席查询结果';ui.exportDraft={columns:result.value.columns,rows:result.value.rows.length,sql:sql.value};go('export')}
const status=computed(()=>running.value?'运行中':result.value?(result.value.ok?'成功':'失败'):'')
</script>
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-1">
 <SideLayout title="查询" width="220px" :count="tasks().length">
  <template #actions><button class="op-icon" v-tip="'新建文件夹'" aria-label="新建文件夹" @click.stop="tree.add('','dir')"><i aria-hidden="true" class="fa-solid fa-folder-plus text-xs"></i></button></template>
  <template #side><QueryTree ref="tree" v-model="current"/></template>

  <div class="query-main grid gap-4 min-w-0" :class="ai?'xl:grid-cols-[minmax(0,1fr)_22rem]':''">
   <section id="editor" class="panel !p-3 flex flex-col min-w-0" @click.stop>
    <div class="flex flex-wrap items-center gap-2 mb-2.5">
     <i aria-hidden="true" class="fa-solid fa-file-code text-brand-400"></i>
     <h2 class="font-semibold truncate max-w-[20rem]">{{task?.values[0]||'未选择查询'}}</h2>
     <span v-if="task" class="text-xs text-slate-400 truncate">{{task.values[1]}} · 更新于 {{task.values[3]}}</span>
     <span v-if="dirty" class="pill !bg-amber-50 !text-amber-700">未保存</span>
     <div class="ml-auto flex items-center gap-2">
      <button class="minor !h-8" :class="{'!bg-brand-50':ai}" :aria-pressed="ai" @click="ai=!ai"><i aria-hidden="true" class="fa-solid fa-wand-magic-sparkles text-xs"></i>AI 辅助</button>
      <button class="minor !h-8" :disabled="!task||!sql.trim()" title="把当前 SQL 作为自定义 SQL 来源新建 API" @click="toApi"><i aria-hidden="true" class="fa-solid fa-plug text-xs"></i>转为 API</button>
      <button class="minor !h-8" :disabled="!dirty" @click="save"><i aria-hidden="true" class="fa-regular fa-floppy-disk text-xs"></i>保存</button>
      <button class="primary !h-8" :disabled="running||!task" @click="run"><i aria-hidden="true" class="fa-solid text-xs" :class="running?'fa-spinner fa-spin':'fa-play'"></i>运行<kbd class="ml-1 text-10 opacity-70 font-sans">Ctrl ↵</kbd></button>
     </div>
    </div>
    <div class="sql-box">
     <SqlEditor v-if="task" v-model="sql" @run="run"/>
     <EmptyState v-else text="还没有查询" hint="在左侧文件夹悬停点「+」新建查询"/>
    </div>
   </section>

   <aside v-if="ai" id="ai-panel" class="panel !p-0 flex flex-col min-w-0 sql-box-h" aria-label="AI 辅助查询" @click.stop>
    <header class="flex items-center gap-2 px-4 py-3 border-b border-slate-100">
     <span class="grid place-items-center w-7 h-7 rounded-md bg-gradient-to-br from-brand-500 to-violet-500 text-white text-xs"><i aria-hidden="true" class="fa-solid fa-wand-magic-sparkles"></i></span>
     <b class="text-sm">AI 辅助查询</b>
     <button class="op ml-auto text-xs" @click="resetAi">新对话</button>
     <button class="op-icon" aria-label="关闭 AI 辅助" @click="ai=false"><i aria-hidden="true" class="fa-solid fa-xmark"></i></button>
    </header>
    <div ref="box" class="flex-1 min-h-0 overflow-y-auto p-3 space-y-3 text-sm">
     <div v-if="!chat.length" class="text-xs text-slate-500 space-y-2">
      <p>用一句话描述想查的数据，AI 写出查询逻辑；不清楚的地方会先问你。</p>
      <div class="flex flex-wrap gap-1.5"><button v-for="s in ['各门店支付成功的实付金额','各渠道的会员数','实付金额前 3 的门店','帮我查一下数据']" :key="s" class="chip-btn text-xs" @click="send(s)">{{s}}</button></div>
     </div>
     <div v-for="(m,i) in chat" :key="i" :class="m.role==='me'?'flex justify-end':''">
      <p v-if="m.role==='me'" class="max-w-[85%] rounded-lg bg-brand-500 text-white px-3 py-2">{{m.text}}</p>
      <div v-else class="max-w-[95%] rounded-lg bg-slate-50 px-3 py-2 space-y-2">
       <p class="text-slate-700"><i v-if="m.options" aria-hidden="true" class="fa-regular fa-circle-question text-amber-500 mr-1"></i>{{m.text}}</p>
       <div v-if="m.options" class="flex flex-wrap gap-1.5"><button v-for="o in m.options" :key="o" class="chip-btn text-xs" @click="send(o)">{{o}}</button></div>
       <template v-if="m.sql">
        <pre class="ai-sql" v-html="highlight(m.sql)"></pre>
        <div class="flex gap-2"><button class="minor !h-7 !text-xs" @click="apply(m.sql,false)">写入编辑器</button><button class="primary !h-7 !text-xs" @click="apply(m.sql,true)"><i aria-hidden="true" class="fa-solid fa-play text-10"></i>写入并运行</button></div>
       </template>
      </div>
     </div>
    </div>
    <form class="flex items-end gap-2 p-3 border-t border-slate-100" @submit.prevent="send()">
     <textarea v-model="ask" rows="2" class="field !mt-0 flex-1 resize-none" placeholder="描述需求，如「各门店支付成功的实付金额」；可接着说「改成按渠道」" aria-label="描述查询需求" @keydown.enter.exact.prevent="send()"></textarea>
     <button class="primary !h-9" :disabled="!ask.trim()" aria-label="发送"><i aria-hidden="true" class="fa-solid fa-paper-plane text-xs"></i></button>
    </form>
   </aside>
  </div>

  <ResultDock title="查询结果">
   <template #meta>
    <StatusTag v-if="status" :text="status"/>
    <span v-if="result?.ok" class="hidden md:inline">{{result.rows.length}} 行 · {{result.ms}}ms · {{result.table}}</span>
    <span v-else-if="!result&&!running">点「运行」或 Ctrl + Enter 执行查询</span>
   </template>
   <template #actions>
    <button v-if="result?.ok&&result.rows.length" class="primary danger !h-7 !text-xs" @click.stop="exportResult"><i aria-hidden="true" class="fa-solid fa-file-export"></i><span class="hidden sm:inline">申请导出</span></button>
   </template>
   <div class="grid h-full min-h-0 lg:grid-cols-[minmax(0,1fr)_24rem]">
    <div class="min-w-0 overflow-auto">
     <table v-if="result?.ok&&result.rows.length" class="semi-table w-full text-sm">
      <thead><tr><th class="text-left w-10">#</th><th v-for="c in result.columns" :key="c" class="text-left whitespace-nowrap font-mono">{{c}}</th></tr></thead>
      <tbody><tr v-for="(r,i) in result.rows" :key="i"><td class="text-slate-400">{{i+1}}</td><td v-for="(v,j) in r" :key="j" class="whitespace-nowrap" :class="{'text-right tabular-nums':/^-?[\d,]+(\.\d+)?$/.test(v)}">{{v===''?'—':v}}</td></tr></tbody>
     </table>
     <EmptyState v-else-if="result&&!result.ok" text="查询失败" :hint="result.error"/>
     <EmptyState v-else-if="result" text="查询成功，没有返回行" hint="调整过滤条件后再运行"/>
     <EmptyState v-else :text="running?'正在执行…':'还没有结果'" hint="结果和查询日志会显示在这里"/>
    </div>
    <TaskLog v-if="result" class="query-log !min-h-0 !rounded-none" :name="task?.values[0]||'查询'" :lines="result.log"/>
   </div>
  </ResultDock>
 </SideLayout>
</main>
</template>
