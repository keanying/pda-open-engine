<!--
[INPUT]: 当前文件对话、已授权目录和服务端校验的查询方案。PDQ 定位语句。PDT 传入单表 SQL。
[OUTPUT]: PDQ 按文件保存对话。检索只显示本轮命中项。PDT 暴露待确认草稿和字段依据。手写 SQL 由用户勾选。
[POS]: PDT 和 PDQ 共享的 AI 小数面板。拆分草稿确认与执行，结果和发布归所属页面。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,onMounted,onBeforeUnmount,watch,nextTick} from 'vue'
import {metricRequest} from '../../api/metrics.js'
import {statementAt} from '../editor/sqlLanguage.js'
import MetricLineage from './MetricLineage.vue'
import ToolFindings from './ToolFindings.vue'
import {checkIntent,followMetric,summary} from './metricLineage.js'
import {conversation,restoreChat,followUp} from './queryChat.js'
import CodeBlock from '../editor/CodeBlock.vue'

const props=defineProps({
  module:{type:String,required:true},body:{type:String,default:''},initialMetric:Object,model:String,models:Object,editor:Object,running:Boolean,active:{type:Boolean,default:true},chat:Object
})
const emit=defineEmits(['update:body','changed','query','create','chat'])
const tag=props.module==='pdt'
const saved=restoreChat(props.chat,'assistant')
const trace=ref(),intent=ref(props.initialMetric)
const status=ref(),question=ref(intent.value?'查看'+intent.value.name:''),selected=ref(!intent.value&&props.models?.[saved.scope]?saved.scope:''),attach=ref(false)
const model=computed(()=>props.model||selected.value)
const current=computed(()=>!!props.body.trim())
const turns=ref(saved.turns),settings=ref(false),log=ref()
const startAt=ref(intent.value||saved.scope&&!selected.value?saved.turns.length:saved.start)
const earlier=ref(false),writing=ref(false)
const activeTurns=computed(()=>turns.value.slice(startAt.value))
const pending=ref(false),notice=ref(''),error=ref(''),proposal=ref(),edit=ref(),input=ref()
let request,loading,incoming
function remember(){
  if(!tag&&turns.value.length)emit('chat',conversation(turns.value,startAt.value,selected.value))
}
function cancel(){
  request?.abort()
  if(incoming&&turns.value.at(-1)===incoming)turns.value.pop()
  incoming=undefined
  request=undefined
  pending.value=false
}
function reset(clearScope=true){
  cancel()
  startAt.value=turns.value.length
  earlier.value=false
  intent.value=trace.value=undefined
  settings.value=false
  if(clearScope)selected.value=''
  question.value=error.value=notice.value=''
  proposal.value=edit.value=undefined
  attach.value=false
  remember()
  input.value?.focus()
}
const awaitingDraft=computed(()=>pending.value||!!proposal.value)
defineExpose({reset,awaitingDraft})
onMounted(async()=>{
  loading=new AbortController()
  try{
    status.value=await metricRequest(props.module,'/assist',undefined,loading.signal)
    if(!tag&&props.active&&status.value.enabled)await nextTick(()=>input.value?.focus({preventScroll:true}))
    bottom()
  }catch(e){if(!loading.signal.aborted)error.value=e.message}
})
onBeforeUnmount(()=>{loading?.abort();cancel()})
watch(()=>props.model,()=>reset())
watch(()=>props.active,open=>{
  if(!open&&pending.value)stop()
  if(open)nextTick(()=>{input.value?.focus();bottom()})
})
watch([error,notice,settings],bottom)
watch(()=>props.running,active=>{if(active&&props.active)bottom()},{flush:'post'})
watch(()=>props.body,body=>{
  if(writing.value)return
  if(edit.value && edit.value.body!==body){edit.value=undefined;notice.value=''}
  if(!body.trim()||tag&&edit.value?.body!==body)attach.value=false
  if(pending.value||proposal.value){
    cancel()
    proposal.value=undefined
    notice.value='语句已变更，请重新生成。'
  }
})
function target(){
  return tag?{start:0,sql:props.body}:statementAt(props.body,props.editor?.bodyCaret()??0)
}
function last(i){return i>=startAt.value&&i===turns.value.length-1}
function bottom(){
  nextTick(()=>{if(log.value)log.value.scrollTop=log.value.scrollHeight})
}
function fill(text,withStatement=false){
  intent.value=undefined
  question.value=text
  attach.value=withStatement&&current.value
  settings.value=attach.value
  nextTick(()=>input.value?.focus())
}
function enter(event){
  if(event.isComposing||event.keyCode===229||event.shiftKey)return
  event.preventDefault()
  generate()
}
function scopeChanged(){
  // 切换范围后旧记录仍可回看，下一问不携带原范围。
  const text=question.value
  reset(false)
  question.value=text
}
function stop(){
  const text=turns.value.at(-1)?.question||''
  cancel()
  question.value=text
  input.value?.focus()
}
async function generate(){
  const text=question.value.trim()
  if(!text||pending.value||!status.value?.enabled)return
  const ac=request=new AbortController()
  const {start,sql}=target()
  const message={question:text,model:model.value||'',current:attach.value?sql:''}
  pending.value=true
  error.value=notice.value=''
  proposal.value=undefined
  let turn
  if(!tag){
    message.chat=true
    const source=intent.value
    if(source&&!message.model&&!message.current&&text==='查看'+source.name){
      message.selected={kind:'metric',code:source.code,versions:source.versions}
    }
    const body=status.value.local&&!message.current?props.body:''
    const {history,previous,priorSQL}=followUp(turns.value,startAt.value,body)
    message.history=history
    if(priorSQL&&!message.selected)message.priorSQL=priorSQL
    if(!message.model&&!message.current)message.previous=previous
    turns.value.push({question:text})
    incoming=turn=turns.value.at(-1)
    settings.value=false
    question.value=''
    attach.value=false
    bottom()
  }
  try{
    const result=await metricRequest(props.module,'/assist',message,ac.signal)
    if(ac.signal.aborted)return
    if(turn){
      const from=intent.value
      if(from&&!message.current&&!message.model&&(text.includes(from.name)||text.includes(from.code)))checkIntent(from,result)
      intent.value=undefined
      Object.assign(turn,result)
      if(result.lineage)turn.context=followMetric(result.lineage,message.previous)
    }
    if(turn&&result.draft){
      if(props.body.trim()===turn.draft)turn.written=true
      else if(!props.running&&(!current.value||props.body.trim()===historyDraft()))await writeQuery(turn,ac)
      else if(!turn.query)proposal.value={start,sql,draft:result.draft}
    }else if(result.draft)proposal.value={start,sql,draft:result.draft,tools:result.tools}
    else if(tag)notice.value=result.ask||'请补充需求后重试。'
    if(!ac.signal.aborted)remember()
  }catch(e){
    if(!ac.signal.aborted){
      if(turn){turn.error=e.message;question.value=text}
      else error.value=e.message
    }
  }finally{
    if(request===ac){incoming=undefined;cancel();bottom()}
  }
}
// 追问只更新本轮对话中仍未改动的正文。已有手写 SQL 时，确认后另开文件。
function historyDraft(){
  return activeTurns.value.slice(0,-1).findLast(t=>t.written)?.draft
}
async function writeQuery(turn,ac){
  if(props.running||!turn.draft||writing.value)return
  if(!props.editor||current.value&&props.body.trim()!==historyDraft()){
    emit('create','')
    await nextTick()
    if(!props.editor||current.value||ac?.signal.aborted)return
    // 新文件仅带入这次对话。
    turns.value=activeTurns.value
    startAt.value=0
    edit.value=undefined
  }
  await writeSQL(0,props.body,turn.draft,ac)
}
async function writeSQL(start,sql,draft,ac){
  const own=!ac
  if(own)ac=request=new AbortController()
  writing.value=pending.value=true
  bottom()
  const before=props.body,turn=turns.value.at(-1)
  try{
    if(!await props.editor?.writeBody(start,sql.length,draft,ac.signal)){
      if(!ac.signal.aborted)error.value='文件已变更，请重新生成。'
      return false
    }
    const body=before.slice(0,start)+draft+before.slice(start+sql.length)
    edit.value={index:turns.value.length-1,body,start,length:draft.length,sql}
    turn.written=true
    emit('changed')
    if(own)remember()
    await nextTick()
    return true
  }finally{
    writing.value=false
    if(own&&request===ac)cancel()
    bottom()
  }
}
async function runQuery(turn){
  if(turn.draft&&!turn.written){
    await writeQuery(turn)
    await nextTick()
  }
  if(turn.draft&&props.body.trim()!==turn.draft)return
  emit('query',turn)
}
function replace(start,length,value){
  if(tag)emit('update:body',value)
  else if(!props.editor?.editBody(start,length,value)){
    error.value='文件已变更，请重新生成。'
    return false
  }
  emit('changed')
  return true
}
async function apply(){
  const {start,sql,draft}=proposal.value
  if(!tag&&!props.editor){
    proposal.value=undefined
    emit('create',draft)
    notice.value='查询已创建，点击运行查看结果。'
    return
  }
  const active=target()
  if(active.start!==start||active.sql!==sql){
    error.value='光标已移到另一条语句，请返回原语句或重新生成。'
    return
  }
  const next=!sql&&props.body.trim()&&!props.body.endsWith('\n')?'\n'+draft:draft
  if(tag){
    if(!replace(start,sql.length,next))return
    edit.value={index:turns.value.length-1,body:props.body.slice(0,start)+next+props.body.slice(start+sql.length),start,length:next.length,sql}
  }else if(!await writeSQL(start,sql,next))return
  proposal.value=undefined
  question.value=error.value=''
  notice.value=tag?'已采用，预览后再登记。':'已采用，点击运行查看结果。'
  // 只给本机模型续用刚采用的草稿。取消勾选、手工改写或撤销均终止续用。
  attach.value=tag&&!!status.value?.local
}
function undo(){
  const {body,start,length,sql,index}=edit.value
  if(body!==props.body||!replace(start,length,sql))return
  if(!tag){
    turns.value[index].written=false
    remember()
  }
  edit.value=undefined
  if(tag)attach.value=false
  error.value=''
  notice.value='已撤销本次修改。'
}
</script>

<template>
 <section v-if="!tag" class="ai-chat" aria-label="AI 小数查询助手">
  <div ref="log" role="log" aria-label="AI小数对话" class="chat-log">
   <p v-if="!status" role="status">{{error||'正在连接 AI 小数…'}}</p>
   <p v-else-if="!status.enabled" role="status">当前环境未启用 AI 小数。请联系管理员配置模型。</p>
   <button v-if="startAt" class="op text-xs mb-3" type="button" @click="earlier=!earlier">{{earlier?'收起历史对话':'查看之前的 '+startAt+' 条对话'}}</button>
   <div v-if="status?.enabled&&!activeTurns.length&&!earlier" class="greeting">
    <b>想查什么数据？</b>
    <p v-if="status.toolCalling">可以查授权范围内的模型、字段、标签、血缘和 API。需要统计时，先生成方案，确认后再运行。</p>
    <p v-else>我会按问题选择指标和模型。可以追问口径和来源，确认后再运行。</p>
    <slot name="suggestions" :scope="selected" :fill="fill"/>
   </div>
   <template v-for="(turn,i) in turns" :key="i">
   <p v-if="earlier&&i===startAt" class="text-xs text-center text-slate-400 my-3">新对话</p>
   <article v-if="earlier||i>=startAt" class="turn">
    <p class="user-bubble">{{turn.question}}</p>
    <div class="reply">
     <i aria-hidden="true" class="fa-solid fa-wand-magic-sparkles"></i>
     <div class="min-w-0">
      <p v-if="turn.error" role="alert" class="text-rose-600">{{turn.error}}</p>
      <p v-else-if="turn.ask">{{turn.ask}}</p>
      <template v-else-if="turn.catalog">
       <ToolFindings v-if="turn.tools?.length" :tools="turn.tools" catalog @trace="trace=$event"/>
       <button v-else type="button" class="op" :disabled="pending" @click="fill(turn.question)">按当前权限重新提问</button>
      </template>
      <template v-else-if="turn.explanation">
       <p v-for="(line,j) in turn.explanation" :key="j" :class="{'font-semibold':!j}">{{line}}</p>
      </template>
      <template v-else-if="turn.lineage">
       <p v-for="(line,j) in summary(turn.lineage)" :key="j" :class="{'font-semibold':!j}">{{line}}</p>
       <button type="button" class="op mt-1" @click="trace={...turn.lineage.focus,versions:turn.lineage.versions}">查看血缘</button>
      </template>
      <template v-else-if="turn.query||turn.draft">
       <template v-if="turn.query">
       <b>{{turn.measures?.length?'标签与模型组合查询':'标签查询'}}</b>
       <p>指标　<template v-for="(k,j) in turn.query.metrics" :key="k">{{j?'、':''}}<button
         type="button" class="op" :aria-label="'查看'+(turn.headers[k]||k)+'的口径与血缘'" title="查看口径与血缘"
         @click="trace={kind:'metric',code:k,versions:turn.query.versions}">{{turn.headers[k]||k}}</button></template></p>
       <p v-for="m in turn.measures" :key="m.model+'.'+m.aggregate+'.'+m.field">模型　<button type="button" class="op" title="查看模型血缘" @click="trace={kind:'model',code:m.model}">{{models[m.model]?.name||m.model}}</button> · {{m.field==='*'?'记录数':m.aggregate+'('+m.field+')'}}</p>
       <p>分组　{{turn.groups.map(k=>turn.headers[k]||k).join('、')||'汇总'}}</p>
       <p v-for="(values,key) in turn.query.where" :key="key">筛选　{{turn.headers[key]||key}}为{{values.join('、')}}</p>
       </template>
       <template v-else>
        <b>模型查询</b><template v-if="turn.model"> · <button type="button" class="op" title="查看模型血缘" @click="trace={kind:'model',code:turn.model}">{{models[turn.model]?.name||turn.model}}</button></template>
       </template>
       <details v-if="turn.steps?.length" class="steps" :open="last(i)&&turn.steps.length<=4">
        <summary>{{turn.query?'计算过程':'查询步骤'}}</summary>
        <ol><li v-for="(step,j) in turn.steps" :key="j">{{step}}</li></ol>
       </details>
       <template v-if="turn.query">
       <details v-if="turn.draft&&!last(i)" class="steps"><summary>查看 SQL</summary><CodeBlock :text="turn.draft"/></details>
       <p v-if="turn.sqlNotice" class="text-xs text-amber-700">{{turn.sqlNotice}}</p>
       <template v-if="last(i)&&!writing">
        <p v-if="turn.written&&body.trim()!==turn.draft" class="text-xs">SQL 已变更，请在编辑器运行。</p>
        <template v-else>
         <button type="button" class="primary mt-2" :disabled="running||pending" @click="runQuery(turn)">运行查询</button>
         <button v-if="turn.draft&&!turn.written" type="button" class="op ml-2" :disabled="running||pending" @click="writeQuery(turn)">写入新查询</button>
        </template>
       </template>
       </template>
       <template v-else>
       <CodeBlock v-if="last(i)&&proposal" :text="turn.draft"/>
       <details v-else-if="!last(i)||!writing&&body.trim()!==turn.draft" class="steps"><summary>查看 SQL</summary><CodeBlock :text="turn.draft"/></details>
       <button v-if="last(i)&&proposal&&!writing" type="button" class="primary mt-2" @click="apply">{{editor?'采用草稿':'新建查询并采用'}}</button>
       <button v-else-if="last(i)&&!writing&&!turn.written" type="button" class="op mt-1" :disabled="running||pending" @click="writeQuery(turn)">写入查询</button>
       <p v-else-if="last(i)&&!writing&&body.trim()===turn.draft" class="text-xs mt-1">SQL 已写入编辑器</p>
       </template>
      </template>
      <p v-else-if="pending&&last(i)" role="status"><i class="fa-solid fa-circle-notch fa-spin mr-1" aria-hidden="true"></i>正在核对授权范围与查询条件…</p>
      <p v-else>已停止生成</p>
      <ToolFindings v-if="!turn.catalog&&turn.tools?.length" :tools="turn.tools"/>
      <p v-if="writing&&last(i)" role="status" class="mt-2 text-xs text-brand-600">正在写入 SQL…</p>
      <button v-if="edit?.index===i&&!pending" type="button" class="op mt-1" :class="{'ml-2':turn.query&&last(i)}" @click="undo">撤销本次修改</button>
     </div>
    </div>
   </article>
   </template>
   <p v-if="notice" role="status" class="feedback">{{notice}}</p>
   <p v-if="status&&error" role="alert" class="feedback text-rose-600">{{error}}</p>
  </div>
  <footer v-if="status?.enabled" class="composer">
   <div v-if="settings" class="scope">
    <span class="truncate text-xs">{{status.local?'本机':'远程'}} · {{status.model}}</span>
    <InfoTip :text="status.toolCalling?'发送问题、最近两次提问与授权目录摘要，含命中的字段、血缘或接口。勾选后附带当前语句。检索清单不随文件保存。请勿输入敏感信息。':'对话随查询文件保存。发送当前问题和最近两次提问，以及有权查看的指标、维度、模型和列名。勾选后附带光标所在的语句。请勿输入密钥和敏感信息。'"/>
    <select v-model="selected" aria-label="AI 模型范围" v-choice class="field" :disabled="pending" @change="scopeChanged">
     <option value="">自动选择指标或模型</option>
     <option v-for="(item,code) in models" :key="code" :value="code">{{item.name}} · {{code}}</option>
    </select>
    <label v-if="current" class="flex items-center gap-1.5 text-xs"><input type="checkbox" v-model="attach" :disabled="pending">附带当前语句</label>
   </div>
   <button v-if="!settings&&(selected||attach)" class="op text-xs mb-1 max-w-full" type="button" :disabled="pending" @click="settings=true">
    <span class="truncate">{{[selected&&(models[selected]?.name||selected),attach&&'附带当前语句'].filter(Boolean).join(' · ')}}</span>
   </button>
   <div class="vanish-input vi-multiline">
    <button type="button" class="scope-btn" aria-label="查询范围" v-tip="'查询范围与当前语句'" :aria-expanded="settings" :disabled="pending" @click="settings=!settings">
     <i class="fa-solid" :class="settings||selected||attach?'fa-sliders':'fa-magnifying-glass'" aria-hidden="true"></i>
    </button>
    <textarea v-model="question" ref="input" class="vi-field" aria-label="描述查询需求" maxlength="600" rows="1" :readonly="pending" enterkeyhint="send"
      :placeholder="activeTurns.length?'继续提问或补充条件…':'描述查询需求'" @keydown.enter.stop="enter"/>
    <button v-if="pending" class="vi-submit ready" type="button" aria-label="停止生成" title="停止生成" @click="stop"><i class="fa-solid fa-stop" aria-hidden="true"></i></button>
    <button v-else class="vi-submit" :class="{ready:question.trim()}" type="button" aria-label="发送" v-tip="'发送（Enter），换行（Shift + Enter）'" :disabled="!question.trim()" @click="generate"><i class="fa-solid fa-arrow-right" aria-hidden="true"></i></button>
   </div>
  </footer>
  <MetricLineage v-if="trace" module="pdq" :target="trace" @close="trace=null"/>
 </section>
 <section v-else class="ai-draft inline" aria-label="AI 小数 SQL 助手">
  <div v-if="status?.enabled" class="flex flex-wrap items-center gap-2 text-xs">
   <span class="inline-flex items-center gap-1.5 min-w-0 text-slate-600">
    <i class="fa-solid fa-wand-magic-sparkles text-brand-500" aria-hidden="true"></i>
    <span class="truncate">{{status.local?'本机':'远程'}} · {{status.model}}</span>
   </span>
   <InfoTip text="发送需求和授权表名、字段名。本机采用草稿后自动勾选附带语句，手动修改或撤销会取消。请勿输入密钥和敏感信息。"/>
   <label v-if="current" class="ml-auto flex items-center gap-1.5"><input type="checkbox" v-model="attach" :disabled="awaitingDraft">附带当前语句</label>
  </div>
  <template v-if="status?.enabled">
   <p v-if="proposal" class="question">{{question}}</p>
   <textarea v-else v-model="question" ref="input" class="field" aria-label="描述查询需求" maxlength="600" rows="2" :readonly="pending"
    :placeholder="attach?'继续修改分组、统计方式或筛选条件':'描述统计字段、分组和筛选条件'" @keydown.ctrl.enter.prevent.stop="generate" @keydown.meta.enter.prevent.stop="generate" @input="proposal=undefined;notice=error=''"/>
   <div v-if="!proposal" class="flex flex-wrap items-center gap-2">
    <button v-if="pending" type="button" class="minor ml-auto" @click="cancel">停止生成</button>
    <template v-else>
     <button type="button" v-if="edit" class="op" @click="undo">撤销本次修改</button>
     <button type="button" class="minor ml-auto" :disabled="!question.trim()" @click="generate">生成 SQL</button>
    </template>
   </div>
   <div v-if="proposal" class="grid gap-2 min-w-0">
    <ToolFindings v-if="proposal.tools?.length" :tools="proposal.tools"/>
    <CodeBlock :text="proposal.draft"/>
    <div class="flex flex-wrap justify-end gap-2">
     <button type="button" class="op" @click="proposal=undefined;error=''">修改需求</button>
     <button type="button" class="primary" @click="apply">采用草稿</button>
    </div>
   </div>
   <p v-else-if="pending" role="status"><i class="fa-solid fa-circle-notch fa-spin mr-1"></i>正在生成并校验 SQL…</p>
  </template>
  <p v-else-if="status" role="status">当前环境未启用 AI 小数。请在后端配置模型地址和名称。</p>
  <p v-else-if="!error" role="status">正在连接 AI 小数…</p>
  <p v-if="notice" role="status">{{notice}}</p>
  <p v-if="error" role="alert" class="text-rose-600">{{error}}</p>
 </section>
</template>

<style scoped>
.ai-chat{display:flex;flex:1;flex-direction:column;min-height:0;min-width:0;font-size:max(13px,.875rem);line-height:1.6;color:#344258;overflow-wrap:anywhere}
.chat-log{background:white;flex:1;min-height:0;overflow-y:auto;padding:16px;scrollbar-width:thin;overscroll-behavior:contain}
.greeting{margin:0}
.greeting b{font-size:1.12em;color:#1d2941}
.greeting p{margin-top:6px;color:#68758a}
.turn+.turn{margin-top:20px}
.user-bubble{margin-left:auto;width:fit-content;max-width:90%;white-space:pre-wrap;background:linear-gradient(115deg,#5859ed,#417cf4);color:white;border-radius:14px 14px 4px;padding:8px 12px}
.reply{display:grid;grid-template-columns:24px minmax(0,1fr);gap:9px;margin-top:14px}
.reply>i{display:grid;place-items:center;width:24px;height:24px;border-radius:8px;background:#f0efff;color:#6355da;font-size:12px}
.reply>div{background:white;border:1px solid #eef1f8;border-radius:4px 14px 14px;padding:10px 12px}
.reply b{color:#17233e}
.steps{margin-top:7px;font-size:12px;color:#4e607a}
.steps summary{cursor:pointer;font-weight:600;color:#475675;width:fit-content}
.steps ol{list-style:decimal;margin:4px 0 0 1.2em;padding-left:3px}
.steps li+li{margin-top:3px}
.steps li::marker{color:#6663df;font-weight:600}
.reply p+p,.reply b+p{margin-top:4px}
.reply :deep(.code-block){margin-top:7px;background:#f5f7fc;padding:10px;border-radius:8px;font-size:12px;line-height:1.6;white-space:pre-wrap;overflow-wrap:anywhere;overflow:auto;max-height:240px}
.feedback{margin:8px 0 0 33px;font-size:12px}
.composer{flex:none;padding:12px;border-top:1px solid #f1f5f9;max-height:65%;overflow:auto}
.scope{display:flex;align-items:center;gap:8px;flex-wrap:wrap;margin:0 2px 9px}
.scope :deep(.choice),.scope .field{width:100%;min-width:0}
.scope-btn{position:absolute;left:.18rem;top:.15rem;height:1.95rem;width:1.95rem;border-radius:50%;color:#8191aa}
.scope-btn:hover,.scope-btn[aria-expanded=true]{background:#f0f1ff;color:#504add}
.vi-submit.ready{background:#5859ed}
@container assistant (max-width:21rem){.chat-log{padding:12px}.composer{padding:6px 9px 9px}.reply{grid-template-columns:minmax(0,1fr);margin-top:10px}.reply>i{display:none}.reply>div{padding:9px}.greeting{margin-top:4px}.feedback{margin-left:0}}
.ai-draft{display:grid;grid-template-columns:minmax(0,1fr);align-content:start;gap:12px;padding:14px;min-height:0;overflow:auto;font-size:.875rem;line-height:1.55;color:#475569;overflow-wrap:anywhere}
.ai-draft.inline{padding:12px;background:#f8faff;border:1px solid #e0e7ff;border-radius:9px;gap:9px}
.ai-draft .question{overflow:auto;max-height:65px;color:#364064}
.ai-draft textarea{height:auto;resize:vertical;min-height:58px;padding:9px 10px;line-height:1.5}
.ai-draft :deep(.code-block){background:#f3f5fa;padding:12px;max-height:225px;white-space:pre-wrap;overflow-wrap:anywhere;overflow:auto;border-radius:7px;font-size:12px;line-height:1.65}
</style>
