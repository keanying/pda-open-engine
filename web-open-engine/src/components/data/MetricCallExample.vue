<!--
[INPUT]: 服务版本、可见本体、订阅权限、层级、上级编码、开放筛选、共同时间粒度、分页和批次。
[OUTPUT]: 只展示当前层级所需的条件，向结果区提供原文、精确表格与请求。按当前页编码下钻。翻页和上卷沿用已读批次，允许保留路径重读。
[POS]: PDD 指标 API 详情。用登录会话预览。正式调用仍由服务端持密钥发起。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,nextTick,ref,shallowRef,watch} from 'vue'
import {invocationExample,metricRequest} from '../../api/metrics.js'
import {examplePosition,exampleRequest,previewNavigation} from './hierarchyQuery.js'
import {batchNotice} from './metricPlan.js'
import {periods,samplePeriod} from './ontology.js'
import MetricCallOutput from './MetricCallOutput.vue'
import {parseJsonNumbersAsText} from '../editor/highlightJson.js'

const props=defineProps({item:Object,levels:Array,previewable:Boolean,act:Function,book:Object})
const pane=ref('table')
const titleFor=code=>props.book.concepts.find(c=>c.code===code)?.body?.name||code
const grain=code=>Object.hasOwn(props.item.timeGrains||{},code)?props.item.timeGrains[code]:''
const defaultLevel=computed(()=>props.item.query.hierarchy?.level||'')
const valuesFor=key=>Object.hasOwn(props.item.query.where||{},key)?props.item.query.where[key]:null
const filters=ref(Object.create(null)),response=ref(null)
const missing=computed(()=>limitScope.value?parents.value.filter(l=>!l.fixed&&!values.value[l.code]):[])
const level=ref(''),scoped=ref(true),values=ref(Object.create(null))
// 接口可默认从城市等中间层开始。未指定路径时仍展示上级筛选入口。
const limitScope=computed({
  get:()=>!!level.value&&scoped.value,
  set:enabled=>{level.value||=defaultLevel.value;scoped.value=enabled}
})
const sample=ref(null),error=ref('')
const parents=computed(()=>{
  const i=props.levels.findIndex(l=>l.code===(level.value||defaultLevel.value))
  if(i<1)return []
  return props.levels.slice(0,i).map(l=>({...l,fixed:valuesFor(l.code)}))
})
const position=computed(()=>level.value&&!scoped.value?{level:level.value}
  :examplePosition(props.item.query,props.levels,level.value,values.value))

const page=ref(1),size=ref(50)
const pinned=ref(''),request=shallowRef()
watch(()=>props.item,()=>{pinned.value='';page.value=1;pane.value='table'})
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

function reset(){
  filters.value=Object.create(null)
  values.value=Object.create(null)
  level.value=pinned.value=''
  scoped.value=true
  page.value=1
  size.value=50
  pane.value='table'
}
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
    if(pane.value==='request')pane.value='table'
    const {revision,method}=props.item
    const result=await metricRequest('pdd','/preview',{revision,method,request:selected})
    if(request.value!==selected)return
    // 业务数值不转浮点数。只有页码和行数参与浏览器算术。
    const body=parseJsonNumbersAsText(result.json)
    const {batch,batchState,page:current,pageSize,total,hierarchy,data}=body
    if(batch)pinned.value=batch
    if([4031,4041].includes(result.code))pinned.value=''
    response.value={
      ...result,body,...previewNavigation(hierarchy,data),page:Number(current),total:Number(total),
      pages:pageSize?Math.max(1,Math.ceil(total/pageSize)):0,warning:batchNotice(batchState,batch)
    }
  })
}
</script>
<template>
 <div class="call-workspace">
  <section class="call-conditions" aria-label="调用条件">
   <div class="condition-body">
    <header><strong>请求参数</strong>
     <button type="button" class="reset" aria-label="重置条件" @click="reset"><i class="fa-solid fa-rotate-left" aria-hidden="true"></i>重置</button>
    </header>
    <div v-if="levels.length">
     <div class="call-label">查询层级</div>
     <div class="level-pick" role="group" aria-label="查询层级">
      <button v-for="l in levels" :key="l.code" type="button" :aria-label="'按'+l.name+'查询'"
        :aria-pressed="(level||defaultLevel)===l.code" @click="level=l.code">{{l.name}}</button>
     </div>
    </div>
    <template v-if="parents.length">
     <label class="scope"><input v-model="limitScope" type="checkbox">限定上级
      <InfoTip text="取消勾选后，查询授权范围内的全部分组，固定条件仍生效。"/>
     </label>
     <template v-if="limitScope">
      <label v-for="l in parents" :key="l.code">
       <span class="call-label">{{l.name}}编码</span>
       <span v-if="l.fixed?.length===1" class="constant">{{l.fixed[0]}}（固定）</span>
       <select v-else-if="l.fixed" v-choice class="field" :value="values[l.code]||l.fixed[0]"
         :aria-label="l.name+'编码'" @change="values[l.code]=$event.target.value;clearChildren(l.code)">
        <option v-for="v in l.fixed" :key="v" :value="v">{{v}}</option>
       </select>
       <input v-else v-model.trim="values[l.code]" @input="clearChildren(l.code)" class="field" :aria-label="l.name+'编码'"
         :placeholder="'请输入'+l.name+'编码'" maxlength="256">
      </label>
     </template>
    </template>
    <div v-for="k in item.parameters" :key="k">
     <label class="call-label">
      {{titleFor(k)}}{{grain(k)?'（'+periods[grain(k)]+'）':''}}
      <InfoTip :text="k+' · 每行一个值，留空不筛选。GET 重复传参，POST 使用数组。'"/>
     </label>
     <textarea v-model="filters[k]" :aria-label="'筛选参数 '+k" :rows="Math.max(1,Math.min(4,filters[k]?.split('\n').length||1))" class="field"
       :placeholder="grain(k)?'例如 '+samplePeriod(grain(k)):'可选，每行一个值'"></textarea>
    </div>
    <div v-if="Object.keys(item.query.where||{}).length" class="fixed">
     <span v-for="(list,k) in item.query.where" :key="k" v-tip="list.join('、')">
      <i class="fa-solid fa-lock" aria-hidden="true"></i>{{titleFor(k)}}　{{list.length>2?list.length+' 个固定值':list.join('、')}}
     </span>
    </div>
    <details class="call-pages">
     <summary>分页参数<span>每页 {{size||'—'}} 行</span></summary>
     <div>
      <label>页码<input v-model.number="page" type="number" min="1" max="10000" class="field" aria-label="示例页码"></label>
      <label>每页行数<input v-model.number="size" type="number" min="1" max="500" class="field" aria-label="示例每页行数"></label>
     </div>
     <p>{{item.mode==='realtime'?'每次翻页会重新计算。':'翻页使用相同批次。换批后请从第一页重读。'}}</p>
    </details>
   </div>
   <div class="run-actions">
    <p v-if="error" role="alert">{{error}}</p>
    <template v-if="previewable">
     <p v-if="missing.length">请填写{{missing.map(l=>l.name).join('、')}}编码或取消限定上级。</p>
     <button type="button" class="primary" :disabled="!!error||!request||!!missing.length" @click="preview()">
      <i class="fa-solid fa-play" aria-hidden="true"></i>预览响应
     </button>
    </template>
    <span v-else>{{item.subscribed?'当前账号只能查看请求示例。':'联系权限管理员订阅当前版本后，可由开发人员预览。'}}</span>
   </div>
  </section>
  <MetricCallOutput v-model:pane="pane" :sample="sample" :response="response" :item="item" :book="book"
    :previewable="previewable" :pinned="pinned" :can-reload="!missing.length&&!error"
    @visit="visit" @page="preview" @latest="preview(1,true)"/>
 </div>
</template>

<style scoped>
.call-workspace{
 --call-height:clamp(350px,calc(var(--dialog-limit) - 110px),535px);
 display:grid;grid-template-columns:clamp(244px,26%,296px) minmax(0,1fr);height:var(--call-height);
 color:var(--metric-ink);font-size:13px;line-height:1.5;overflow-wrap:anywhere
}
.call-conditions{background:var(--metric-surface);border-right:1px solid var(--metric-line);display:flex;flex-direction:column;min-width:0;min-height:0}
.condition-body{flex:1;overflow:auto;padding:22px;display:flex;flex-direction:column;gap:20px;overscroll-behavior:contain}
.condition-body>*{flex:none;min-width:0}
header,.call-label,.scope,.level-pick,.reset,.fixed span{display:flex;align-items:center;gap:7px}
header{justify-content:space-between}
header strong{font-weight:600;font-size:14px}
.reset{font-size:12px;color:var(--metric-muted);gap:5px}
.reset:hover{color:var(--metric-accent)}
.reset i{font-size:11px}
.call-label{font-weight:500;margin-bottom:7px;color:#39465f}
.level-pick{gap:3px;flex-wrap:wrap;border-radius:8px;padding:3px;background:#e9ecf3}
.level-pick button{flex:auto;min-height:30px;max-width:100%;border-radius:6px;padding:3px 6px;color:#53617b}
.level-pick button[aria-pressed="true"]{background:white;color:var(--metric-accent);font-weight:600}
.level-pick button:hover{color:var(--metric-accent)}
.field,.constant{display:block;width:100%;min-height:36px;margin:0;background:#fff;border:1px solid #dce1ec;border-radius:7px;font-size:13px;line-height:20px;padding:7px 10px}
.field:focus{border-color:var(--metric-accent)}
.field::placeholder{color:#7b879e}
textarea.field{resize:vertical;max-height:164px}
.constant{background:#eceff5;color:#5e6c82}
.fixed{display:grid;gap:8px;font-size:12px;color:var(--metric-muted)}
.fixed span{min-width:0}
.fixed i{font-size:10px}
.call-pages{border-top:1px solid var(--metric-line);padding-top:15px;color:#4f6079;font-size:12px}
.call-pages summary{cursor:pointer}
.call-pages summary span{float:right;color:var(--metric-muted)}
.call-pages>div{margin:12px 0 8px;display:grid;grid-template-columns:1fr 1fr;gap:10px}
.call-pages input{margin-top:6px;min-width:0}
.call-pages p{color:var(--metric-muted)}
.run-actions{flex:none;padding:14px 22px 21px;color:var(--metric-muted);font-size:12px}
.run-actions p{color:#9b4713;margin-bottom:9px;max-height:5rem;overflow:auto}
.run-actions .primary{width:100%;background:var(--metric-accent);border-radius:8px;height:38px;font-size:14px;font-weight:500;gap:9px}
.run-actions .primary:hover{background:#3d3fbd}
.run-actions i{font-size:11px}
@media(max-width:740px){
 .call-workspace{display:block;height:auto}
 .call-conditions{border-right:0;border-bottom:1px solid var(--metric-line)}
 .condition-body{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(200px,100%),1fr));align-items:start;padding:16px;gap:14px;overflow:visible}
 header,.call-pages{grid-column:1/-1}
 .run-actions{padding:0 16px 16px}
}
</style>
