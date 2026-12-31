<!--
[INPUT]: 已订阅的服务版本、层级、上级编码、开放筛选、分页和批次。
[OUTPUT]: 展示同一组参数的 cURL 和 POST 请求体。手动预览原始响应 JSON。更改参数时清除旧响应。
[POS]: PDD 指标 API 详情。用登录会话预览。正式调用仍由服务端持密钥发起。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref,watch} from 'vue'
import {invocationExample,metricRequest} from '../../api/metrics.js'
import {examplePosition,exampleRequest} from './hierarchyQuery.js'
import CopyButton from './CopyButton.vue'
import CodeBlock from '../editor/CodeBlock.vue'

// 大响应保留完整文本，避免创建过多着色节点。
const highlightLimit=128*1024
const props=defineProps({item:Object,levels:Array,previewable:Boolean,act:Function})
const filters=ref(Object.create(null)),response=ref(null)
const missing=computed(()=>scoped.value?parents.value.filter(l=>!l.fixed&&!values.value[l.code]):[])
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
watch([position,size,filters,()=>props.item.refresh?.batch],()=>{page.value=1},{deep:true})
watch([position,page,size,filters,()=>props.item],async([nav],_,cleanup)=>{
  let active=true
  cleanup(()=>{active=false})
  error.value=''
  sample.value=response.value=null
  try{
    const request=exampleRequest(props.item,nav,page.value,size.value,filters.value)
    const example=await invocationExample(props.item,request)
    if(active)sample.value={...example,request}
  }catch(e){
    if(active){error.value=e.message||'调用地址不可用';sample.value=null}
  }
},{immediate:true,deep:true})

function preview(){
  if(!props.previewable||!sample.value||missing.value.length)return
  const selected=sample.value
  props.act(async()=>{
    response.value=null
    const {revision,method}=props.item
    const result=await metricRequest('pdd','/preview',{revision,method,request:selected.request})
    if(sample.value===selected)response.value=result
  })
}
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
  <div v-if="item.parameters?.length" class="space-y-2">
   <div class="flex items-center gap-2">
    <strong>开放筛选</strong>
    <InfoTip text="每行填写一个值，留空不筛选。GET 重复传参，POST 使用数组。固定筛选始终有效。"/>
   </div>
   <div class="grid gap-2 sm:grid-cols-2">
    <label v-for="k in item.parameters" :key="k" class="text-xs min-w-0 break-all">{{k}}
     <textarea v-model="filters[k]" :aria-label="'筛选参数 '+k" rows="2" class="field font-mono" placeholder="可选，每行一个值"></textarea>
    </label>
   </div>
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
  <div v-else-if="sample" class="grid gap-3 border-t border-slate-200 pt-2" :class="{'md:grid-cols-2':response}">
   <section class="space-y-1.5 min-w-0">
    <div class="flex flex-wrap items-center gap-2 min-h-7 text-xs">
     <strong>请求 · {{item.method}}</strong>
     <button v-if="sample.body" type="button" class="op" @click="json=!json">{{json?'看 cURL':'看 JSON'}}</button>
     <CopyButton class="op" :text="json?sample.body:sample.curl" hint="复制调用示例"/>
     <template v-if="previewable">
      <button class="minor ml-auto" type="button" :disabled="!!missing.length" @click="preview">预览响应</button>
      <InfoTip text="以当前账号读取已订阅的接口，结果受字段和行范围限制。预览单独审计，不验证外部应用的密钥。"/>
     </template>
    </div>
    <p v-if="previewable&&missing.length" class="text-xs text-amber-800">请填写{{missing.map(l=>l.name).join('、')}}编码或取消限定上级。</p>
    <CodeBlock v-if="json" class="sql-block !text-xs max-h-72 overflow-auto" language="json" aria-label="请求体 JSON" :text="sample.body"/>
    <pre v-else class="sql-block whitespace-pre-wrap break-all font-mono !text-xs max-h-72 overflow-auto">{{sample.curl}}</pre>
   </section>
   <section v-if="previewable&&response" class="space-y-1.5 min-w-0">
    <div class="flex flex-wrap items-center gap-2 min-h-7 text-xs">
     <strong>响应 · JSON</strong>
     <span :class="response.code>=4000?'text-rose-600':response.code?'text-amber-800':'text-emerald-700'" role="status">{{response.code}} · {{response.msg}}</span>
     <button type="button" class="op ml-auto" @click="response=null">收起响应</button>
    </div>
    <CodeBlock v-if="response.json.length<=highlightLimit" class="sql-block !text-xs max-h-72 overflow-auto" language="json" aria-label="响应 JSON" :text="response.json"/>
    <pre v-else class="sql-block !text-xs max-h-72 overflow-auto" aria-label="响应 JSON">{{response.json}}</pre>
   </section>
  </div>
 </section>
</template>
