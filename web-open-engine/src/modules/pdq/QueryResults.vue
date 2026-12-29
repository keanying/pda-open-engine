<!--
[INPUT]: 服务端按页快照或本地样例、v-tip 操作提示和 resultCopy 剪贴板工具。
[OUTPUT]: 按需读取当前页。仅允许复制已加载的本页。悬停和键盘聚焦显示范围。
[POS]: 数据开发查询、即席查询和历史详情共用。父级通过 copyPage 复制含表头的当前页。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref,watch} from 'vue'
import {toTSV,useCopyFeedback} from '../../components/data/resultCopy.js'

const props=defineProps({result:{type:Object,required:true}})
const page=ref(1),size=ref(10),table=ref()
const offset=computed(()=>(page.value-1)*size.value)
const total=computed(()=>props.result.total??props.result.rows.length)
const loading=ref(false),error=ref(''),attempt=ref(0),fetched=ref([])
const rows=computed(()=>props.result.loadPage?fetched.value:props.result.rows.slice(offset.value,offset.value+size.value))
watch([()=>props.result,offset,size,attempt],async([result,start,count],_,cleanup)=>{
 if(!result.loadPage){loading.value=false;error.value='';fetched.value=[];return}
 let current=true
 cleanup(()=>current=false)
 error.value=''
 fetched.value=[]
 if(!start&&count<=10){
  fetched.value=result.rows.slice(0,count)
  loading.value=false
  return
 }
 loading.value=true
 try{
  const data=await result.loadPage(start,count)
  if(current)fetched.value=data.rows
 }catch(e){
  if(current)error.value=e.status===404?'结果已失效，请重新运行':e.message
 }finally{if(current)loading.value=false}
},{immediate:true})
const numeric=computed(()=>props.result.columns.map((_,j)=>rows.value.every(row=>/^-?[\d,]+(\.\d+)?$/.test(row[j])||!row[j])))
watch(()=>props.result,()=>page.value=1)
const {copy,notice,failed,reset}=useCopyFeedback()
watch([page,size,()=>props.result],()=>{
 reset()
 table.value?.parentElement.scrollTo({top:0})
},{flush:'post'})

function copyPage(){
 if(loading.value||error.value||!rows.value.length)return
 return copy(toTSV([props.result.columns,...rows.value]),'本页 '+rows.value.length+' 行（含字段名）')
}
defineExpose({copyPage,loading,error})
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
   <tr v-if="loading||error"><td :colspan="result.columns.length+2" class="text-slate-500"><span role="status">{{error||'正在读取结果…'}}</span> <button v-if="error" type="button" class="op" @click="attempt++">重试</button></td></tr>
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
 <Pager v-if="total>5" class="result-pages" v-model:page="page" v-model:size="size" :total="total" unit="行"/>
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
