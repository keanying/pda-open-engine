<!--
[INPUT]: ledger 的执行快照、sqlFile 文件头和只读视图、queryRun 的状态与快照接口。静态演示记录沿用 runSql。v-choice 选择执行状态。
[OUTPUT]: 预览 SQL 正文并按需展开原文件头。日志与结果沿用即席查询的复制提示。切换记录时停止旧轮询。结果失效时保留执行摘要。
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
import {runSql} from '../../mock/sqlrun'
import {cancelQuery,failure} from '../../api/queryExecution'
import {followQuery} from '../../modules/pdq/queryRun'
import {addTask} from '../../store/queries'
import {sqlHeader,fileView} from '../../store/sqlFile'
import {ui,go} from '../../store/workspace'
const grid=ref()
const rows=list('history',resources.history.seed)
// 早期样例没有保存 SQL，按名称给一段示例
const SAMPLE={门店日报:"SELECT store_id, COUNT(order_id) AS order_cnt\nFROM dwd_order_detail\nGROUP BY store_id",复购统计:"SELECT member_id, COUNT(order_id) AS order_cnt\nFROM dwd_order_detail\nWHERE pay_status = 'SUCCESS'\nGROUP BY member_id\nHAVING order_cnt > 1",订单分析:"SELECT channel, SUM(pay_amt) AS pay_amt_sum\nFROM dwd_order_detail\nGROUP BY channel",销售趋势:"SELECT pay_time, SUM(pay_amt) AS pay_amt_sum\nFROM dwd_order_detail\nGROUP BY pay_time\nORDER BY pay_time",会员明细:"SELECT member_id, buyer_mobile\nFROM dim_member_x\nLIMIT 50",验证SQL:"SELECT *\nFROM dwd_order_detail\nLIMIT 5"}
const sqlOf=r=>r.sql||SAMPLE[r.values[0]]||'SELECT *\nFROM dwd_order_detail\nLIMIT 20'
const keyword=ref(''),state=ref(''),page=ref(1),size=ref(10)
const filtered=computed(()=>rows.filter(r=>(!keyword.value||r.values[0].includes(keyword.value.trim()))&&(!state.value||r.values[4]===state.value)))
const visible=computed(()=>filtered.value.slice((page.value-1)*size.value,page.value*size.value))
watch([keyword,state],()=>page.value=1)
const pickedId=ref(filtered.value[0]?.id)
const picked=computed(()=>visible.value.find(r=>r.id===pickedId.value))
watch(visible,items=>{
 if(!items.some(r=>r.id===pickedId.value))pickedId.value=items[0]?.id
})
const snapshot=computed(()=>picked.value?sqlOf(picked.value):'')
const header=computed(()=>sqlHeader(snapshot.value))
const expanded=ref(false)
const preview=computed(()=>fileView(snapshot.value,header.value,!expanded.value).text)
watch(pickedId,()=>expanded.value=false)
// 只有系统预置的无 SQL 样例需要生成演示结果。实际历史禁止重放查询。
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
   : runSql(snapshot.value)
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
 addTask('临时查询',picked.value.values[0]+' · 历史',snapshot.value)
 ui.asset=''
 go('query')
}
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="查询历史" desc="即席查询每次运行都会记在这里。点一条查看它的 SQL、查询日志和结果。"/>
 <div class="grid gap-4 xl:grid-cols-[minmax(0,26rem)_minmax(0,1fr)] items-start">
  <section class="panel flex flex-col min-w-0" @click.stop>
   <div class="flex flex-wrap items-center gap-2 mb-3">
    <h2 class="font-semibold mr-auto">执行记录 <small class="text-xs text-slate-400 font-normal">{{filtered.length}}</small></h2>
    <label class="search-box !w-36"><i aria-hidden="true" class="fa-solid fa-magnifying-glass"></i><input v-model="keyword" type="search" placeholder="查询名称" aria-label="搜索查询历史"></label>
    <select v-choice v-model="state" class="control" aria-label="状态"><option value="">全部状态</option><option>成功</option><option>失败</option><option>运行中</option><option>已取消</option><option>待核对</option><option>已失效</option></select>
   </div>
   <div class="overflow-x-auto">
    <table class="semi-table w-full text-sm history-table">
    <thead><tr><th class="text-left">查询</th><th class="text-right">耗时</th><th class="text-right">行数</th><th class="text-left">状态</th></tr></thead>
    <tbody><tr v-for="r in visible" :key="r.id" class="cursor-pointer" :class="{'is-active':r.id===pickedId}" tabindex="0" @click="pickedId=r.id" @keydown.enter="pickedId=r.id">
     <td><b class="cell-link block font-medium !whitespace-normal [overflow-wrap:anywhere]" :class="{'!text-brand-700':r.id===pickedId}">{{r.values[0]}}</b><small class="text-11 text-slate-400">{{r.values[1]}}<template v-if="r.at"> · {{r.at}}</template></small></td>
     <td class="text-right tabular-nums">{{r.values[2]}}</td><td class="text-right tabular-nums">{{r.values[3]}}</td><td class="whitespace-nowrap"><StatusTag :text="r.values[4]"/></td>
    </tr></tbody>
    </table>
   </div>
   <EmptyState v-if="!filtered.length" text="没有查询历史" hint="在即席查询里运行一次就会出现"/>
   <Pager v-model:page="page" v-model:size="size" :total="filtered.length" :sizes="[10,20,50]"/>
  </section>

  <section v-if="picked" id="history-detail" class="panel min-w-0 space-y-4" @click.stop>
   <div class="flex flex-wrap items-center gap-2">
    <h2 class="font-semibold">{{picked.values[0]}}</h2><StatusTag :text="picked.values[4]"/>
    <span class="text-xs text-slate-400">{{picked.values[1]}} · {{picked.values[2]}} · {{picked.values[3]}} 行</span>
    <div class="ml-auto flex flex-wrap gap-2">
     <button v-if="header" class="minor !h-8" :aria-expanded="expanded" aria-controls="history-sql" @click="expanded=!expanded">
      <i aria-hidden="true" class="fa-regular fa-file-lines text-xs"></i>{{expanded?'收起文件注释':'显示文件注释'}}
     </button>
     <button class="minor !h-8" @click="reopen"><i aria-hidden="true" class="fa-solid fa-terminal text-xs"></i>在即席查询中打开</button>
    </div>
   </div>
   <div id="history-sql" :class="expanded?'h-[min(28rem,55vh)]':'h-40'">
    <SqlEditor :key="picked.id+'-'+expanded" :model-value="preview" readonly label="历史 SQL"/>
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
.history-table :is(td,th){padding-inline:clamp(.25rem,1.15vw,.65rem)}
</style>
