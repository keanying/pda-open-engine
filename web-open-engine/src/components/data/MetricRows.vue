<!--
[INPUT]: MetricResultTable 的分组表格、指标列、上级路径和当前查询分页。
[OUTPUT]: 按行下钻，按祖先路径上卷。展示分组名称、时间粒度、精确金额、指标单位、批次状态与分页。
[POS]: PDT 展示最多 20 条预览。PDQ 按当前查询或固定批次翻页。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed} from 'vue'
import MetricResultTable from './MetricResultTable.vue'
import {batchNotice} from './metricPlan.js'
import {goToLevel} from './hierarchyQuery.js'
const props=defineProps({data:Object,columns:Array,headers:Object,metrics:Array,preview:Boolean})
const emit=defineEmits(['page','navigate'])
const view=computed(()=>props.data?.hierarchy)
const levelName=k=>view.value?.levels.find(l=>l.code===k)?.name||k
const batchWarning=computed(()=>batchNotice(props.data?.batchState,props.data?.batch))
const ancestors=computed(()=>view.value?.levels.flatMap((l,i,levels)=>
  Object.hasOwn(view.value.path||{},l.code)?[{...l,child:levels[i+1].code}]:[])||[])
function visit(level,row){
  emit('navigate',goToLevel(view.value,level,row))
}
</script>
<template>
 <section v-if="data" class="metric-rows">
  <header class="flex flex-wrap items-center gap-2 text-xs text-slate-500">
   <strong class="rows-heading">{{preview?'样例预览':'查询结果'}}</strong>
   <span>共 {{data.total}} 行</span><time class="ml-auto">{{new Date(data.asOf).toLocaleString('zh-CN',{hour12:false})}}</time>
   <span v-if="data.batch" :title="data.batch">批次 {{data.batch.slice(0,10)}}</span>
   <InfoTip v-else-if="!preview" text="实时读取，翻页会重新计算。"/>
   <span v-if="preview && data.total>data.pageSize">仅显示前 {{data.pageSize}} 行</span>
  </header>
  <p v-if="batchWarning" role="status" class="text-xs text-amber-800">{{batchWarning}}</p>
  <div v-if="view" class="flex flex-wrap items-center gap-2">
   <button v-if="view.up" type="button" class="op" @click="visit(view.up)"><i aria-hidden="true" class="fa-solid fa-arrow-up"></i> 上卷到{{levelName(view.up)}}</button>
   <nav class="flex flex-wrap items-center gap-2 min-w-0" aria-label="下钻路径">
    <button v-if="view.up" type="button" class="op" @click="visit(view.levels[0].code)">全部{{view.levels[0].name}}</button>
    <template v-for="l in ancestors" :key="l.code">
     <i aria-hidden="true" class="fa-solid fa-angle-right text-xs text-slate-400"></i>
     <span v-if="l.child===view.level" class="break-all">{{view.path[l.code]}}</span>
     <button v-else type="button" class="op break-all" :title="'查看'+view.path[l.code]+'的'+levelName(l.child)" @click="visit(l.child)">{{view.path[l.code]}}</button>
    </template>
    <span v-if="view.up" class="text-slate-400">/</span>
    <strong>{{levelName(view.level)}}汇总</strong>
   </nav>
   <span v-if="!view.down" class="ml-auto text-xs text-slate-500">已到最细开放层级</span>
  </div>
  <MetricResultTable v-if="data.data.length" :data="data" :columns="columns" :headers="headers" :metrics="metrics" @navigate="emit('navigate',$event)"/>
  <p v-else class="py-5 text-slate-500 text-center">当前范围没有符合条件的记录</p>
  <div v-if="!preview && (data.total>data.pageSize||data.page>1)" class="flex flex-wrap gap-3 items-center justify-end">
   <button type="button" class="minor" :disabled="data.page<=1" @click="$emit('page',data.page-1)">上一页</button>
   <span>{{data.page}} / {{Math.max(1,Math.ceil(data.total/data.pageSize))}}</span>
   <button type="button" class="minor" :disabled="data.page*data.pageSize>=data.total" @click="$emit('page',data.page+1)">下一页</button>
  </div>
 </section>
</template>

<style scoped>
.metric-rows{display:flex;flex-direction:column;gap:16px;min-width:0;overflow-wrap:anywhere}
.rows-heading{color:var(--metric-ink);font-size:14px}
.metric-rows>.metrics-grid{max-height:min(42dvh,325px)}
</style>
