<!--
[INPUT]: 调用方指定的列顺序、已授权的单页数据、单位与层级。金额使用服务端原始数字文本。
[OUTPUT]: 表头显示业务名和单位。数值右对齐。点击层级值交回完整祖先路径。
[POS]: PDT 试算、PDQ 查询与 PDD 预览的共用表格。翻页和批次归调用方。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref,watch} from 'vue'
import {labels} from '../../store/catalog.js'
import {metricCell} from './metricPlan.js'
import {goToLevel,hierarchyColumns} from './hierarchyQuery.js'

const props=defineProps({data:Object,columns:Array,headers:Object,metrics:Array,fullPath:Boolean})
const emit=defineEmits(['navigate'])
const viewport=ref()
const view=computed(()=>props.data?.hierarchy)
const levelName=k=>view.value?.levels.find(l=>l.code===k)?.name||k
const names=computed(()=>new Map(labels.map(([name,code])=>[code,name])))
const headings=computed(()=>props.columns.map(code=>{
  const unit=Object.hasOwn(props.data.units||{},code)?props.data.units[code].replace(/^\((.*)\)$/,'$1'):''
  const metric=props.metrics?.includes(code)||!!unit
  const title=Object.hasOwn(props.headers||{},code)?props.headers[code]:
    view.value?.levels.find(l=>l.code===code)?.name||((metric||view.value)&&names.value.get(code))||code
  return {code,unit,metric,title}
}))
watch(()=>props.data,()=>viewport.value?.scrollTo(0,0),{flush:'post'})
const drillKeys=computed(()=>hierarchyColumns(view.value))
function canDrill(row){
  return drillKeys.value.every(k=>typeof row[k]==='string'&&row[k].trim())
}
function drillName(row){
  const label=props.fullPath?drillKeys.value.map(k=>row[k]).join(' / '):row[view.value.level]
  return '下钻 '+label+' 的'+levelName(view.value.down)
}
</script>
<template>
 <div ref="viewport" class="metrics-grid">
  <table>
   <thead><tr>
    <th v-for="h in headings" :key="h.code" scope="col" :class="{numeric:h.metric}" v-tip.top="h.title===h.code?'':h.code">
     {{h.title}}<span v-if="h.unit">（{{h.unit}}）</span>
    </th>
   </tr></thead>
   <tbody><tr v-for="(row,index) in data.data" :key="index">
    <td v-for="h in headings" :key="h.code" :class="{numeric:h.metric,empty:row[h.code]==null}">
     <button v-if="view?.down&&view.level===h.code&&canDrill(row)" type="button" :aria-label="drillName(row)" class="drill-link"
       @click="emit('navigate',goToLevel(view,view.down,row))">
      {{row[h.code]}} <i aria-hidden="true" class="fa-solid fa-arrow-down"></i>
     </button>
     <template v-else>{{metricCell(row[h.code],h.unit)}}</template>
    </td>
   </tr></tbody>
  </table>
 </div>
</template>

<style scoped>
.metrics-grid{overflow:auto;max-height:22rem;min-width:0;overscroll-behavior:contain;border:1px solid #e6e9f0;border-radius:8px;background:white}
table{width:100%;font-size:13px;line-height:20px;white-space:nowrap;text-align:left}
thead{position:sticky;top:0;background:#f5f7fb;color:#52617a;z-index:1}
th,td{padding:10px 13px}
th{font-size:12px;font-weight:500}
td{border-top:1px solid #edf0f5;color:#202942}
.numeric{text-align:right;font-variant-numeric:tabular-nums}
td.numeric{font-family:'JetBrains Mono',monospace;font-size:12px}
.empty{color:#728199}
tbody tr:hover{background:#f8f9ff}
.drill-link{display:inline-flex;align-items:center;gap:7px;color:#484acb;font-weight:600}
.drill-link i{font-size:10px}
.drill-link:hover{text-decoration:underline}
.drill-link:focus-visible{outline:2px solid #5558dc;outline-offset:2px}
</style>
