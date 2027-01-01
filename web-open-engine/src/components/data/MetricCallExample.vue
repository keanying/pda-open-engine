<!--
[INPUT]: 已订阅的服务版本、层级、上级编码、开放筛选、共同时间粒度、分页和批次。
[OUTPUT]: 展示同一组参数的 cURL 和 POST 请求体。预览原始响应 JSON。按当前页编码下钻。翻页和上卷沿用已读批次，允许保留路径重读。
[POS]: PDD 指标 API 详情。用登录会话预览。正式调用仍由服务端持密钥发起。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,nextTick,ref,shallowRef,watch} from 'vue'
import {invocationExample,metricRequest} from '../../api/metrics.js'
import {examplePosition,exampleRequest,previewNavigation} from './hierarchyQuery.js'
import {batchNotice} from './metricPlan.js'
import {periods,samplePeriod} from './ontology.js'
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
const pinned=ref(''),request=shallowRef()
watch(()=>props.item,()=>{pinned.value='';page.value=1})
watch([position,size,filters],()=>{page.value=1},{deep:true})
watch([position,page,size,filters,()=>props.item],prepare,{immediate:true,deep:true})

// 只在用户修改条件时生成下一次请求。收到批次号时保留刚刚发送的请求供对照。
function prepare(){
  error.value=''
  sample.value=response.value=null
  try{
    request.value=exampleRequest(props.item,position.value,page.value,size.value,filters.value,pinned.value)
  }catch(e){
    request.value=null
    error.value=e.message
  }
}
watch(request,async selected=>{
  if(!selected)return
  try{
    const example=await invocationExample(props.item,selected)
    if(request.value===selected)sample.value=example
  }catch(e){
    if(request.value===selected)error.value=e.message||'调用地址不可用'
  }
},{immediate:true})

function clearChildren(code){
  const i=props.levels.findIndex(l=>l.code===code)
  for(const child of props.levels.slice(i+1))delete values.value[child.code]
}

async function visit(position){
  if(!position)return
  level.value=position.level
  scoped.value=!!Object.keys(position.path).length||position.level===props.levels[0]?.code
  values.value=Object.assign(Object.create(null),position.path)
  await nextTick()
  preview(1)
}

function preview(target,latest=false){
  if(!props.previewable||missing.value.length)return
  props.act(async()=>{
    if(latest)pinned.value=''
    if(target&&target!==page.value){
      page.value=target
      await nextTick()
    }else if(latest||(pinned.value&&pinned.value!==request.value?.batch))prepare()
    const selected=request.value
    if(!selected)return
    response.value=null
    const {revision,method}=props.item
    const result=await metricRequest('pdd','/preview',{revision,method,request:selected})
    if(request.value!==selected)return
    // 只提取导航和分页信息。展示原始 JSON，避免金额经双精度舍入。
    const {batch,batchState,page:current,pageSize,total,hierarchy,data}=JSON.parse(result.json)
    if(batch)pinned.value=batch
    if([4031,4041].includes(result.code))pinned.value=''
    response.value={
      ...result,...previewNavigation(hierarchy,data),page:current,total,
      pages:pageSize?Math.max(1,Math.ceil(total/pageSize)):0,warning:batchNotice(batchState,batch)
    }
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
       :aria-label="l.name+'编码'" @change="values[l.code]=$event.target.value;clearChildren(l.code)">
      <option v-for="v in l.fixed" :key="v" :value="v">{{v}}</option>
     </select>
     <input v-else v-model.trim="values[l.code]" @input="clearChildren(l.code)" class="field !w-36 !max-w-full" :aria-label="l.name+'编码'"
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
     <span v-if="item.timeGrains?.[k]"> · 按{{periods[item.timeGrains[k]]}}筛选，如 {{samplePeriod(item.timeGrains[k])}}</span>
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
  <div v-if="previewable&&(pinned||response?.code===4091&&request?.batch)" class="flex items-center flex-wrap gap-2 text-xs text-slate-600">
   <span v-if="pinned" :title="pinned">预览批次 {{pinned.slice(0,10)}}</span>
   <InfoTip text="翻页、上卷和下钻沿用这次响应的批次。重读后保留当前层级和上级范围，从第一页开始。"/>
   <button type="button" class="op" :disabled="!!missing.length||!!error" @click="preview(1,true)">重读最新批次</button>
  </div>
  <p v-if="error" role="alert" class="text-rose-600">{{error}}</p>
  <div v-else-if="sample" class="grid gap-3 border-t border-slate-200 pt-2" :class="{'md:grid-cols-2':response}">
   <section class="space-y-1.5 min-w-0">
    <div class="flex flex-wrap items-center gap-2 min-h-7 text-xs">
     <strong>请求 · {{item.method}}</strong>
     <button v-if="sample.body" type="button" class="op" @click="json=!json">{{json?'看 cURL':'看 JSON'}}</button>
     <CopyButton class="op" :text="json?sample.body:sample.curl" hint="复制调用示例"/>
     <template v-if="previewable">
      <button class="minor ml-auto" type="button" :disabled="!!missing.length" @click="preview()">预览响应</button>
      <InfoTip text="以当前账号读取已订阅的接口，结果受字段和行范围限制。预览单独审计，不验证外部应用的密钥。"/>
     </template>
    </div>
    <p v-if="previewable&&missing.length" class="text-xs text-amber-800">请填写{{missing.map(l=>l.name).join('、')}}编码或取消限定上级。</p>
    <CodeBlock v-if="json" class="metric-code sql-block !text-xs max-h-72 overflow-auto" language="json" aria-label="请求体 JSON" :text="sample.body"/>
    <pre v-else class="metric-code sql-block font-mono !text-xs max-h-72 overflow-auto">{{sample.curl}}</pre>
   </section>
   <section v-if="previewable&&response" class="space-y-1.5 min-w-0">
    <div class="flex flex-wrap items-center gap-2 min-h-7 text-xs">
     <strong>响应 · JSON</strong>
     <span :class="response.code>=4000?'text-rose-600':response.code?'text-amber-800':'text-emerald-700'" role="status">{{response.code}} · {{response.msg}}</span>
     <button type="button" class="op ml-auto" @click="response=null">收起响应</button>
    </div>
    <p v-if="response.warning" role="status" class="text-xs text-amber-800">{{response.warning}}</p>
    <nav v-if="response.up||response.options?.length" aria-label="响应层级" class="flex items-center flex-wrap gap-2 text-xs">
     <button v-if="response.up" class="op" type="button" @click="visit(response.up)">
      <i aria-hidden="true" class="fa-solid fa-arrow-up"></i> 上卷到{{response.up.name}}
     </button>
     <template v-if="response.options?.length">
      <template v-if="response.options.length<=3">
       <span class="text-slate-500">下钻到{{response.down}}</span>
       <button v-for="o in response.options" :key="o.key" class="minor !h-auto min-h-8 py-1 !text-xs !whitespace-normal max-w-full break-all text-left" type="button"
         :aria-label="'下钻 '+o.label+' 的'+response.down" @click="visit(o)">{{o.label}}</button>
      </template>
      <select v-else v-choice class="field !max-w-full" :aria-label="'按当前页下钻到'+response.down" @change="visit(response.options[$event.target.value])">
       <option value="" disabled selected>选择当前页的分组下钻到{{response.down}}</option>
       <option v-for="(o,i) in response.options" :key="o.key" :value="i">{{o.label}}</option>
      </select>
     </template>
    </nav>
    <CodeBlock v-if="response.json.length<=highlightLimit" class="metric-code sql-block !text-xs max-h-72 overflow-auto" language="json" aria-label="响应 JSON" :text="response.json"/>
    <pre v-else class="metric-code sql-block !text-xs max-h-72 overflow-auto" aria-label="响应 JSON">{{response.json}}</pre>
    <div v-if="response.pages" class="flex gap-2 items-center flex-wrap text-xs text-slate-600">
     <span class="mr-auto">共 {{response.total}} 行</span>
     <button v-if="response.page>response.pages" type="button" class="op" @click="preview(1)">超出页数，回到首页</button>
     <template v-else-if="response.pages>1">
      <button type="button" class="minor" :disabled="response.page<=1" @click="preview(response.page-1)">上一页</button>
      <span>{{response.page}} / {{response.pages}}</span>
      <button type="button" class="minor" :disabled="response.page>=response.pages" @click="preview(response.page+1)">下一页</button>
     </template>
    </div>
   </section>
  </div>
 </section>
</template>

<style scoped>
/* 保持复制内容不变，让带批次号的 URL 和 JSON 在窄栏内换行。 */
.metric-code.sql-block{white-space:pre-wrap;overflow-wrap:anywhere}
</style>
