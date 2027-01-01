<!--
[INPUT]: 授权后的查询分页、当前层级、上级路径和请求确定的列顺序。
[OUTPUT]: 按行下钻，按祖先路径上卷。展示分组名称、时间粒度、精确金额、指标单位、批次状态与分页。
[POS]: PDT 展示最多 20 条预览。PDQ 按当前查询或固定批次翻页。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref,watch} from 'vue'
import {labels} from '../../store/catalog.js'
import {batchNotice,metricCell} from './metricPlan.js'
import {goToLevel} from './hierarchyQuery.js'
const props=defineProps({data:Object,columns:Array,headers:Object,preview:Boolean})
const emit=defineEmits(['page','navigate'])
const view=computed(()=>props.data?.hierarchy)
const levelName=k=>view.value?.levels.find(l=>l.code===k)?.name||k
function column(k){
  if(Object.hasOwn(props.headers||{},k))return props.headers[k]
  if(!view.value)return k
  return view.value.levels.find(l=>l.code===k)?.name||labels.find(([,code])=>code===k)?.[0]||k
}
const unit=k=>props.data.units[k].replace(/^\((.*)\)$/,'$1')
const batchWarning=computed(()=>batchNotice(props.data?.batchState,props.data?.batch))
const tableArea=ref()
watch(()=>props.data,()=>tableArea.value?.scrollTo(0,0),{flush:'post'})
const ancestors=computed(()=>view.value?.levels.flatMap((l,i,levels)=>
  Object.hasOwn(view.value.path||{},l.code)?[{...l,child:levels[i+1].code}]:[])||[])
function visit(level,row){
  emit('navigate',goToLevel(view.value,level,row))
}
</script>
<template>
 <section v-if="data" class="space-y-2 min-w-0">
  <header class="flex flex-wrap items-center gap-2 text-xs text-slate-500">
   <strong class="text-sm text-slate-800">{{preview?'样例预览':'查询结果'}}</strong>
   共 {{data.total}} 行 · {{new Date(data.asOf).toLocaleString()}}
   <span v-if="data.batch" :title="data.batch">批次 {{data.batch.slice(0,10)}}</span>
   <span v-else-if="!preview">实时读取，翻页会重新计算</span>
   <span v-if="preview && data.total>data.pageSize">仅显示前 {{data.pageSize}} 行</span>
  </header>
  <p v-if="batchWarning" role="status" class="text-xs text-amber-800">{{batchWarning}}</p>
  <div v-if="view" class="flex flex-wrap items-center gap-2 py-2 text-sm">
   <button v-if="view.up" type="button" class="minor" @click="visit(view.up)"><i aria-hidden="true" class="fa-solid fa-arrow-up"></i> 上卷到{{levelName(view.up)}}</button>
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
   <span class="ml-auto text-xs text-slate-500">{{view.down?'点击'+levelName(view.level)+'下钻到'+levelName(view.down):'已到最细开放层级'}}</span>
  </div>
  <div v-if="data.data.length" ref="tableArea" class="overflow-auto max-h-80 rounded-md border border-slate-200">
   <table class="w-full text-sm text-left whitespace-nowrap">
    <thead class="sticky top-0 bg-slate-50 text-slate-500"><tr><th v-for="k in columns" :key="k" class="font-medium px-3 py-2" :title="k">{{column(k)}}<span v-if="Object.hasOwn(data.units||{},k)">（{{unit(k)}}）</span></th></tr></thead>
    <tbody><tr v-for="(row,i) in data.data" :key="i" class="border-t border-slate-100">
     <td v-for="k in columns" :key="k" class="px-3 py-2 font-mono" :class="{'text-slate-400':row[k]==null}">
      <button v-if="view?.down&&view.level===k" type="button" class="op font-medium" :aria-label="'下钻 '+row[k]+' 的'+levelName(view.down)" @click="visit(view.down,row)">
       {{row[k]}} <i aria-hidden="true" class="fa-solid fa-arrow-down text-xs"></i>
      </button>
      <span v-else>{{metricCell(row[k],data.units?.[k])}}</span>
     </td>
    </tr></tbody>
   </table>
  </div>
  <p v-else class="py-5 text-slate-500 text-center">当前范围没有符合条件的记录</p>
  <div v-if="!preview && (data.total>data.pageSize||data.page>1)" class="flex flex-wrap gap-3 items-center justify-end">
   <button type="button" class="minor" :disabled="data.page<=1" @click="$emit('page',data.page-1)">上一页</button>
   <span>{{data.page}} / {{Math.max(1,Math.ceil(data.total/data.pageSize))}}</span>
   <button type="button" class="minor" :disabled="data.page*data.pageSize>=data.total" @click="$emit('page',data.page+1)">下一页</button>
  </div>
 </section>
</template>
