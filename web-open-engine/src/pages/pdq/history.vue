<!--
[INPUT]: ledger 中本人的 SQL 与模型查询执行快照、sqlFile 文件头和只读视图、queryRun 的状态与快照接口。旧记录缺少 SQL 时保留原始摘要。v-choice 选择执行状态。
[OUTPUT]: 无记录时单栏展示入口。筛选无匹配时保留筛选器。选中记录后预览 SQL 正文并按需展开原文件头。日志与结果沿用即席查询的复制提示。切换记录时停止旧轮询。结果失效时保留执行摘要。
[POS]: PDQ 查询历史。另开文件时从历史正文创建新任务，保留原快照。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,watch} from 'vue'
import SqlEditor from '../../components/editor/SqlEditor.vue'
import TaskLog from '../../components/data/TaskLog.vue'
import QueryResults from '../../modules/pdq/QueryResults.vue'
import {list} from '../../store/ledger'
import {resources} from '../../mock/resources'
import {cancelQuery,failure} from '../../api/queryExecution'
import {followQuery} from '../../modules/pdq/queryRun'
import {addTask} from '../../store/queries'
import {sqlHeader,fileView} from '../../store/sqlFile'
import {ui,go} from '../../store/workspace'
const grid=ref()
const rows=list('history',resources.history.seed)
const keyword=ref(''),state=ref(''),page=ref(1),size=ref(10)
const filtered=computed(()=>rows.filter(r=>(!keyword.value||r.values[0].includes(keyword.value.trim()))&&(!state.value||r.values[4]===state.value)))
const visible=computed(()=>filtered.value.slice((page.value-1)*size.value,page.value*size.value))
watch([keyword,state],()=>page.value=1)
const pickedId=ref(filtered.value[0]?.id)
const picked=computed(()=>visible.value.find(r=>r.id===pickedId.value))
watch(visible,items=>{
 if(!items.some(r=>r.id===pickedId.value))pickedId.value=items[0]?.id
})
const snapshot=computed(()=>picked.value?.sql||'')
const header=computed(()=>sqlHeader(snapshot.value))
const expanded=ref(false)
const preview=computed(()=>fileView(snapshot.value,header.value,!expanded.value).text)
watch(pickedId,()=>expanded.value=false)
// 查询历史不重放。仅查看原快照。
const run=ref({}),busy=ref(false),stopping=ref(false)
const log=computed(()=>run.value.log||picked.value?.log||[])
watch(pickedId,async(id,_,cleanup)=>{
 let live=true
 cleanup(()=>live=false)
 const entry=picked.value
 stopping.value=false
 busy.value=false
 run.value={}
 if(!entry)return
 if(!entry.queryId){
  run.value=entry.sql
   ? {status:'旧版记录未保留结果快照',error:'可以在即席查询中打开原语句重新运行'}
   : {status:'未保留查询快照',error:'此记录没有 SQL 原文或结果快照'}
  return
 }
 if(['failed','canceled','unknown','expired'].includes(entry.status)){
  run.value={status:entry.values[4],error:entry.error}
  return
 }
 busy.value=true
 run.value={status:'正在读取历史结果'}
 try{
  const out=await followQuery(entry,()=>live,v=>{
   run.value={status:'运行中',log:v.log}
   if(v.status==='canceling')stopping.value=true
  })
  if(live)run.value=out
 }catch(e){
  if(live){
   run.value=failure(e)
   run.value.log=[...(entry.log||[]),...run.value.log]
  }
 }finally{if(live)busy.value=false}
},{immediate:true})
async function stop(){
 const id=picked.value?.queryId
 if(!id||stopping.value)return
 stopping.value=true
 try{await cancelQuery(id)}
 catch(e){
  if(picked.value?.queryId===id){
   stopping.value=false
   run.value={...run.value,log:[...log.value,...failure(e).log]}
  }
 }
}
function reopen(){
 if(!snapshot.value)return
 addTask('',picked.value.values[0]+' · 历史',snapshot.value)
 ui.asset=''
 go('query')
}
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="查询历史" desc="这里记录你在当前环境运行的 SQL 和模型查询。指标问数结果在即席查询页查看。"/>
 <div class="history-layout" :class="{split:picked}">
  <section class="panel flex flex-col min-w-0" @click.stop>
   <div class="flex flex-wrap items-center gap-2 mb-3">
    <h2 class="font-semibold mr-auto">执行记录 <small class="text-xs text-slate-400 font-normal">{{filtered.length}}</small></h2>
    <label v-if="rows.length" class="search-box !w-36"><i aria-hidden="true" class="fa-solid fa-magnifying-glass"></i><input v-model="keyword" type="search" placeholder="查询名称" aria-label="搜索查询历史"></label>
    <select v-if="rows.length" v-choice v-model="state" class="control" aria-label="状态"><option value="">全部状态</option><option>成功</option><option>失败</option><option>运行中</option><option>已取消</option><option>待核对</option><option>已失效</option></select>
   </div>
   <div v-if="visible.length" class="overflow-x-auto">
    <table class="semi-table w-full text-sm history-table">
    <thead><tr><th class="text-left">查询</th><th class="text-right">耗时</th><th class="text-right">行数</th><th class="text-left">状态</th></tr></thead>
    <tbody><tr v-for="r in visible" :key="r.id" class="cursor-pointer" :class="{'is-active':r.id===pickedId}" tabindex="0" @click="pickedId=r.id" @keydown.enter="pickedId=r.id">
     <td><b class="cell-link block font-medium !whitespace-normal [overflow-wrap:anywhere]" :class="{'!text-brand-700':r.id===pickedId}">{{r.values[0]}}</b><small class="text-11 text-slate-400">{{r.values[1]}}<template v-if="r.at"> · {{r.at}}</template></small></td>
     <td class="text-right tabular-nums">{{r.values[2]}}</td><td class="text-right tabular-nums">{{r.values[3]}}</td><td class="whitespace-nowrap"><StatusTag :text="r.values[4]"/></td>
    </tr></tbody>
    </table>
   </div>
   <EmptyState v-else-if="rows.length" text="没有匹配的查询记录" hint="调整查询名称或执行状态后重试">
    <button type="button" class="minor" @click="keyword='';state=''">清空筛选</button>
   </EmptyState>
   <EmptyState v-else text="没有查询历史" hint="运行 SQL 或模型查询后，可在这里查看结果和日志">
    <a class="minor" href="#/query">前往即席查询</a>
   </EmptyState>
   <Pager v-if="filtered.length" v-model:page="page" v-model:size="size" :total="filtered.length" :sizes="[10,20,50]"/>
  </section>

  <section v-if="picked" id="history-detail" class="panel min-w-0 space-y-4" @click.stop>
   <div class="flex flex-wrap items-center gap-2">
    <h2 class="font-semibold min-w-0 [overflow-wrap:anywhere]">{{picked.values[0]}}</h2><StatusTag :text="picked.values[4]"/>
    <span class="text-xs text-slate-400">{{picked.values[1]}} · {{picked.values[2]}} · {{picked.values[3]}} 行</span>
    <div class="ml-auto flex flex-wrap gap-2">
     <button v-if="header" class="minor !h-8" :aria-expanded="expanded" aria-controls="history-sql" @click="expanded=!expanded">
      <i aria-hidden="true" class="fa-regular fa-file-lines text-xs"></i>{{expanded?'收起文件注释':'显示文件注释'}}
     </button>
     <button v-if="snapshot" class="minor !h-8" @click="reopen"><i aria-hidden="true" class="fa-solid fa-terminal text-xs"></i>在即席查询中打开</button>
    </div>
   </div>
   <div id="history-sql" :class="expanded?'h-[min(28rem,55vh)]':'h-40'">
    <p v-if="!snapshot" class="text-xs text-slate-500">未记录 SQL 原文</p>
     <SqlEditor v-else :key="picked.id+'-'+expanded" :model-value="preview" readonly label="历史 SQL"/>
   </div>
   <div class="grid gap-4 2xl:grid-cols-[minmax(0,1fr)_24rem]">
    <div class="min-w-0">
     <h3 class="drawer-h flex items-center">查询结果<span v-if="run.ok" class="ml-2 font-normal text-slate-400">{{run.truncated?'仅预览 ':''}}{{run.total??run.rows.length}} 行</span>
      <button v-if="busy&&run.status==='运行中'" type="button" class="ml-auto minor !h-7" :disabled="stopping" @click="stop">{{stopping?'取消中':'停止'}}</button>
      <button v-if="run.ok&&run.rows.length" class="ml-auto minor !h-7 !text-xs" type="button" v-tip.top="'复制本页（含字段名）'" :disabled="grid?.loading||!!grid?.error" @click="grid?.copyPage()"><i aria-hidden="true" class="fa-regular fa-copy"></i>复制本页</button>
     </h3>
     <div v-if="run.ok&&run.rows.length" class="overflow-auto max-h-80 rounded-lg border border-slate-100">
      <QueryResults ref="grid" :result="run"/>
     </div>
     <EmptyState v-else :text="run.ok?'没有返回行':run.status||'查询失败'" :hint="run.error||''"/>
    </div>
    <TaskLog :key="picked.id" class="!min-h-[16rem]" :name="picked.values[0]" :lines="log"/>
   </div>
  </section>
 </div>
</main>
</template>
<style scoped>
.history-layout{display:grid;grid-template-columns:minmax(0,1fr);align-items:start;gap:1rem}
@media(min-width:1280px){
 .history-layout.split{grid-template-columns:clamp(26rem,28%,38rem) minmax(0,1fr)}
}
.history-table :is(td,th){padding-inline:clamp(.25rem,1.15vw,.65rem)}
</style>
