<!--
[INPUT]: 服务版本、可下钻的层级、固定筛选和调用方填写的上级编码、分页和可用批次。
[OUTPUT]: 展示当前层级与页码的 cURL 和 POST 请求体。只生成示例，不调用数据服务。
[POS]: PDD 指标 API 详情。复用运行时前缀、复制控件和 JSON 高亮。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref,watch} from 'vue'
import {invocationExample} from '../../api/metrics.js'
import {examplePosition,examplePage} from './hierarchyQuery.js'
import CopyButton from './CopyButton.vue'
import CodeBlock from '../editor/CodeBlock.vue'

const props=defineProps({item:Object,levels:Array})
const level=ref(''),scoped=ref(true),values=ref(Object.create(null))
const json=ref(false),sample=ref(null),error=ref('')
const parents=computed(()=>{
  const i=props.levels.findIndex(l=>l.code===level.value)
  if(i<1)return []
  const where=props.item.query.where||{}
  return props.levels.slice(0,i).map(l=>({...l,fixed:Object.hasOwn(where,l.code)?where[l.code]:null}))
})
const position=computed(()=>level.value&&!scoped.value?{level:level.value}
  :examplePosition(props.item.query,props.levels,level.value,values.value))

const page=ref(1),size=ref(50)
watch([position,size,()=>props.item.refresh?.batch],()=>{page.value=1})
watch([position,page,size,()=>props.item],async([nav],_,cleanup)=>{
  let active=true
  cleanup(()=>{active=false})
  error.value=''
  try{
    const paging=examplePage(props.item,page.value,size.value)
    const example=await invocationExample(props.item,{...nav,...paging})
    if(active)sample.value=example
  }catch(e){
    if(active){error.value=e.message||'调用地址不可用';sample.value=null}
  }
},{immediate:true})
</script>
<template>
 <section class="space-y-2">
  <div v-if="levels.length" class="flex flex-wrap items-center gap-2">
   <strong>调用示例</strong>
   <button type="button" :aria-pressed="!level" :class="level?'minor':'primary'" @click="level=''">默认请求</button>
   <button v-for="l in levels" :key="l.code" type="button" :aria-pressed="level===l.code"
     :class="level===l.code?'primary':'minor'" @click="level=l.code">按{{l.name}}查询</button>
  </div>
  <div v-if="parents.length" class="flex flex-wrap items-center gap-3 text-xs">
   <label class="flex gap-1.5 items-center"><input v-model="scoped" type="checkbox">限定上级</label>
   <template v-if="scoped">
    <label v-for="l in parents" :key="l.code" class="flex flex-wrap items-center gap-1.5 min-w-0 max-w-full">
     <span class="break-all">{{l.name}}编码</span>
     <span v-if="l.fixed?.length===1" class="break-all">{{l.fixed[0]}}（固定）</span>
     <select v-else-if="l.fixed" v-choice class="field !max-w-full" :value="values[l.code]||l.fixed[0]"
       :aria-label="l.name+'编码'" @change="values[l.code]=$event.target.value">
      <option v-for="v in l.fixed" :key="v" :value="v">{{v}}</option>
     </select>
     <input v-else v-model.trim="values[l.code]" class="field !w-36 !max-w-full" :aria-label="l.name+'编码'"
       :placeholder="l.code.toUpperCase()+'_CODE'" maxlength="256">
    </label>
   </template>
   <span v-else class="text-slate-500">查询授权范围内的全部分组，保留固定筛选。</span>
  </div>
  <details class="text-xs text-slate-600">
   <summary class="cursor-pointer">分页参数 · 第 {{page||'—'}} 页，每页 {{size||'—'}} 行</summary>
   <div class="mt-2 flex flex-wrap gap-3 items-center">
    <label>每页行数 <input v-model.number="size" type="number" min="1" max="500" class="field !w-24" aria-label="示例每页行数"></label>
    <label>页码 <input v-model.number="page" type="number" min="1" max="10000" class="field !w-24" aria-label="示例页码"></label>
    <span v-if="item.mode!=='realtime'">翻页时传回第一页的 batch。批次已更新时，从第一页重查。</span>
    <span v-else>实时接口每页重新计算。</span>
   </div>
  </details>
  <p v-if="error" role="alert" class="text-rose-600">{{error}}</p>
  <div v-else-if="sample" class="flex gap-2 items-start">
   <div class="min-w-0 flex-1">
    <CodeBlock v-if="json" class="sql-block !text-xs max-h-52 overflow-auto" language="json" aria-label="请求体 JSON" :text="sample.body"/>
    <pre v-else class="whitespace-pre-wrap break-all font-mono text-xs">{{sample.curl}}</pre>
   </div>
   <div class="flex shrink-0 flex-col gap-1 items-end">
    <CopyButton class="minor" :text="json?sample.body:sample.curl" hint="复制调用示例"/>
    <button v-if="sample.body" type="button" class="op text-xs" @click="json=!json">{{json?'看 cURL':'看 JSON'}}</button>
   </div>
  </div>
 </section>
</template>
