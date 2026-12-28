<!--
[INPUT]: 查询结果、v-tip 操作提示和 resultCopy 剪贴板工具。
[OUTPUT]: 用图标复制字段名、本页列值、单元格或整行。悬停和键盘聚焦显示范围。
[POS]: 即席查询和历史详情共用。父级通过 copyPage 复制含表头的当前页。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref,watch} from 'vue'
import {toTSV,useCopyFeedback} from './resultCopy.js'

const props=defineProps({result:{type:Object,required:true}})
const page=ref(1),size=ref(10),table=ref()
const offset=computed(()=>(page.value-1)*size.value)
const rows=computed(()=>props.result.rows.slice(offset.value,offset.value+size.value))
const numeric=computed(()=>props.result.columns.map((_,j)=>rows.value.every(row=>/^-?[\d,]+(\.\d+)?$/.test(row[j])||!row[j])))
watch(()=>props.result,()=>page.value=1)
const {copy,notice,failed,reset}=useCopyFeedback()
watch([page,size,()=>props.result],()=>{
 reset()
 table.value?.parentElement.scrollTo({top:0})
},{flush:'post'})

function copyPage(){
 return copy(toTSV([props.result.columns,...rows.value]),'本页 '+rows.value.length+' 行（含字段名）')
}
defineExpose({copyPage})
</script>
<template>
 <table ref="table" class="semi-table result-table text-sm" @click.stop>
  <thead>
   <tr>
    <th scope="col" class="w-10">#</th>
    <th v-for="(name,j) in result.columns" :key="j" scope="col" :class="{'text-right':numeric[j]}">
     <div class="field-copy" :class="{'flex-row-reverse':numeric[j]}">
      <code>{{name}}</code>
      <button type="button" class="op-icon" v-tip.top="'复制字段名'" :aria-label="'复制字段名 '+name" @click="copy(name,'字段名')"><i class="fa-regular fa-copy" aria-hidden="true"></i></button>
      <button type="button" class="op-icon" v-tip.top="'复制本页该列'" :aria-label="'复制本页该列 '+name" @click="copy(toTSV(rows.map(r=>[r[j]])),'本页该列')"><i class="fa-solid fa-table-columns" aria-hidden="true"></i></button>
     </div>
    </th>
    <th scope="col" class="row-action">操作</th>
   </tr>
  </thead>
  <tbody>
   <tr v-for="(row,i) in rows" :key="offset+i">
    <td class="text-slate-400 tabular-nums">{{offset+i+1}}</td>
    <td v-for="(value,j) in row" :key="j" class="whitespace-nowrap">
     <div class="field-copy" :class="{'flex-row-reverse tabular-nums':numeric[j]}">
      <span>{{value===''||value==null?'—':value}}</span>
      <button type="button" class="op-icon" v-tip.top="'复制单元格'" :aria-label="'复制第 '+(offset+i+1)+' 行 '+result.columns[j]+' 的值'" @click="copy(value,'单元格')"><i class="fa-regular fa-copy" aria-hidden="true"></i></button>
     </div>
    </td>
    <td class="row-action">
     <button type="button" class="op-icon row-copy" v-tip.top="'复制本行'" :aria-label="'复制本行，第 '+(offset+i+1)+' 行'" @click="copy(toTSV([row]),'第 '+(offset+i+1)+' 行')">
      <i class="fa-regular fa-copy" aria-hidden="true"></i>
     </button>
    </td>
   </tr>
  </tbody>
 </table>
 <Pager v-if="result.rows.length>5" class="result-pages" v-model:page="page" v-model:size="size" :total="result.rows.length" unit="行"/>
 <Teleport to="body">
  <div v-if="notice" role="status" class="copy-notice" :class="{'is-error':failed}">
   <i aria-hidden="true" class="fa-solid" :class="failed?'fa-circle-exclamation':'fa-circle-check'"></i>{{failed?'复制失败，请检查浏览器剪贴板权限':notice}}
  </div>
 </Teleport>
</template>
<style scoped>
.result-table thead{position:sticky;top:0;z-index:2}
.result-table :is(td,th){padding-block:.55rem}
.field-copy{display:flex;align-items:center;gap:.25rem}
.result-table .op-icon{flex:none;width:24px;height:24px;font-size:12px;vertical-align:middle}
.field-copy .op-icon{color:#5355ca;opacity:0;pointer-events:none}
.result-table :is(th,td):is(:hover,:focus-within) .op-icon{opacity:1;pointer-events:auto}
.result-table .op-icon:is(:hover,:focus-visible){background:#e8eaff;color:#4446cf}
.result-table .row-action{position:sticky;right:0;width:1%;padding-inline:.75rem;text-align:center;white-space:nowrap;box-shadow:-1px 0 #eff1f5}
td.row-action{background:white}
tr:hover td.row-action{background:#f5f5f6}
.result-pages{position:sticky;left:0;bottom:0;width:100%;z-index:1;border-top:1px solid #eef0f4;padding:.35rem .75rem}
.copy-notice{position:fixed;bottom:1.5rem;left:50%;transform:translateX(-50%);z-index:90;display:flex;align-items:center;gap:8px;max-width:calc(100vw - 16px);padding:9px 14px;border-radius:var(--popup-radius);background:var(--tip-bg);color:white;box-shadow:var(--popup-shadow);pointer-events:none;font-size:13px}
.copy-notice i{color:#67e8be}
.copy-notice.is-error i{color:#fda4af}
</style>
