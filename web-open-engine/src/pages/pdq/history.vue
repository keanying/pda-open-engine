<!--
[INPUT]: ledger 的执行记录、mock/sqlrun 的 runSql 和 QueryResults 结果表。
[OUTPUT]: 按关键词和状态筛选执行记录。详情展示 SQL、日志和结果，支持复制结果和继续编辑。窄屏将列表移到详情上方，宽表在各自区域滚动。
[POS]: PDQ 路由内容；记录来自即席查询的运行。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,watch} from 'vue'
import SqlEditor from '../../components/business/SqlEditor.vue'
import TaskLog from '../../components/business/TaskLog.vue'
import QueryResults from '../../components/business/QueryResults.vue'
import {list} from '../../store/ledger'
import {resources} from '../../mock/resources'
import {runSql} from '../../mock/sqlrun'
import {addTask} from '../../store/queries'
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
const picked=computed(()=>rows.find(r=>r.id===pickedId.value))
// 结果：重新在样例上执行一次（与运行时一致）；日志优先用运行时保存的
const run=computed(()=>picked.value?runSql(sqlOf(picked.value)):null)
const log=computed(()=>picked.value?.log||run.value?.log||[])
function reopen(){const r=addTask('临时查询',picked.value.values[0]+' · 历史',sqlOf(picked.value));ui.asset='';go('query')}
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="查询历史" desc="即席查询每次运行都会记在这里。点一条查看它的 SQL、查询日志和结果。"/>
 <div class="grid gap-4 xl:grid-cols-[minmax(0,26rem)_minmax(0,1fr)] items-start">
  <section class="panel flex flex-col min-w-0" @click.stop>
   <div class="flex flex-wrap items-center gap-2 mb-3">
    <h2 class="font-semibold mr-auto">执行记录 <small class="text-xs text-slate-400 font-normal">{{filtered.length}}</small></h2>
    <label class="search-box !w-36"><i aria-hidden="true" class="fa-solid fa-magnifying-glass"></i><input v-model="keyword" type="search" placeholder="查询名称" aria-label="搜索查询历史"></label>
    <select v-model="state" class="control" aria-label="状态"><option value="">全部状态</option><option>成功</option><option>失败</option><option>运行中</option></select>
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
    <button class="minor !h-8 ml-auto" @click="reopen"><i aria-hidden="true" class="fa-solid fa-terminal text-xs"></i>在即席查询中打开</button>
   </div>
   <div class="h-40"><SqlEditor :model-value="sqlOf(picked)" readonly label="历史 SQL"/></div>
   <div class="grid gap-4 2xl:grid-cols-[minmax(0,1fr)_24rem]">
    <div class="min-w-0">
     <h3 class="drawer-h flex items-center">查询结果<span v-if="run.ok" class="ml-2 font-normal text-slate-400">{{run.rows.length}} 行</span>
      <button v-if="run.ok&&run.rows.length" class="ml-auto minor !h-7 !text-xs" type="button" title="复制本页（含字段名）" @click="grid?.copyPage()"><i aria-hidden="true" class="fa-regular fa-copy"></i>复制本页</button>
     </h3>
     <div v-if="run.ok&&run.rows.length" class="overflow-auto max-h-80 rounded-lg border border-slate-100">
      <QueryResults ref="grid" :result="run"/>
     </div>
     <EmptyState v-else :text="run.ok?'没有返回行':'查询失败'" :hint="run.error||''"/>
    </div>
    <TaskLog class="!min-h-[16rem]" :name="picked.values[0]" :lines="log"/>
   </div>
  </section>
 </div>
</main>
</template>
<style scoped>
.history-table :is(td,th){padding-inline:clamp(.25rem,1.15vw,.65rem)}
</style>
