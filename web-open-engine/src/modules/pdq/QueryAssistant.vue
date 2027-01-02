<!--
[INPUT]: PDT 预选指标、当前查询名、SQL 正文、QueryEditor 的主光标和编辑接口。StarRocks 使用 SqlAssistant 多轮选取授权来源，离线仅对可见订单模型提供规则建议。
[OUTPUT]: 展示当前文件。本地优先用当前语句中的授权模型生成可编辑示例。转交确认后的指标提案或新文件草稿。无匹配模型时保留原文。有可用模型时追问缺少的条件，直接更新当前语句。修改或撤销后通知页面清除旧结果。
[POS]: 按查询文件恢复和保存对话。关闭服务端面板时取消生成。重开文件不执行查询。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,shallowRef,computed,watch,nextTick,onMounted} from 'vue'
import SqlAssistant from '../../components/data/SqlAssistant.vue'
import {conversation,restoreChat} from '../../components/data/queryChat.js'
import VanishingInput from '../../components/base/VanishingInput.vue'
import {firstSQLSource,statementAt} from '../../components/editor/sqlLanguage.js'
import {assist,orderModel} from '../../mock/sqlrun.js'

const props=defineProps({initialMetric:Object,open:Boolean,name:String,body:String,editor:Object,live:Boolean,models:Object,running:Boolean,chat:Object})
const assistant=ref(),opened=ref(props.open)
const emit=defineEmits(['close','changed','query','create','chat'])
const saved=restoreChat(props.chat,'local'),startAt=ref(saved.start),earlier=ref(false)
const draft=ref(''),messages=ref(saved.turns.map(t=>({question:t.question,text:t.ask}))),box=ref(),prompt=ref()
function remember(){
 if(messages.value.length)emit('chat',conversation(messages.value,startAt.value,'','local'))
}
const context=shallowRef(null),lastEdit=shallowRef(null)
const available=computed(()=>orderModel(props.body))
const examples=[
 ['fa-chart-column','各门店支付成功的实付金额'],
 ['fa-users','各渠道的会员数'],
 ['fa-arrow-down-wide-short','实付金额前 3 的门店'],
 ['fa-wrench','检查并修正当前 SQL']
]
// 示例只在本地查看授权模型名。选择示例不会附带 SQL 或更改查询范围。
function prompts(scope){
 const models=props.models||{}
 const source=scope||firstSQLSource(statementAt(props.body||'',props.editor?.bodyCaret()??0).sql)
 const code=models[source]?.fields?.length?source:Object.keys(models).find(k=>models[k].fields?.length)
 if(!code)return []
 const {name=code,fields:[field]}=models[code]
 const options=[
  ['fa-table','查看'+name+'的前 10 条记录'],
  ['fa-chart-column',name+'按 '+field+' 分组计数'],
  ['fa-arrow-down-wide-short',name+'的 '+field+' 去重数']
 ]
 if(props.body?.trim())options.push(['fa-wrench','检查并修正当前 SQL',true])
 return options
}
const hints=computed(()=>!available.value?['描述查询需求']:messages.value.length>startAt.value
 ?['继续补充查询条件','试试：改成按渠道','试试：只看小程序']
 :['描述查询需求','输入指标、分组和筛选条件'])
function focusPrompt(){
 prompt.value?.focus()
 if(box.value)box.value.scrollTop=box.value.scrollHeight
}
onMounted(focusPrompt)
watch(()=>props.open,open=>{
 if(open){opened.value=true;nextTick(focusPrompt)}
},{flush:'post'})
// 用户手动编辑正文后，不再用旧对话或旧快照覆盖新代码。
watch(()=>props.body,body=>{
 if(context.value?.body!==body)context.value=null
 if(lastEdit.value?.body!==body)lastEdit.value=null
})
function reset(){
 if(props.live){assistant.value?.reset();return}
 startAt.value=messages.value.length
 earlier.value=false
 remember()
 draft.value=''
 context.value=lastEdit.value=null
 nextTick(focusPrompt)
}
function send(text){
 if(!props.editor||!text.trim())return
 const {start,sql}=statementAt(props.body,props.editor.bodyCaret())
 const previous=context.value?.start===start?context.value:null
 const answer=assist(text,previous?.ctx,sql)
 const message={question:text,text:answer.ask||answer.reply,options:answer.options}
 let body=props.body
 if(answer.sql&&answer.sql!==sql){
  const insert=!sql&&body.trim()&&!body.endsWith('\n')?'\n'+answer.sql:answer.sql
  if(!props.editor.editBody(start,sql.length,insert))return
  body=body.slice(0,start)+insert+body.slice(start+sql.length)
  lastEdit.value={body,previous,start,sql,length:insert.length,index:messages.value.length}
  message.status='已更新 SQL'
  emit('changed')
 }else if(answer.sql)message.status='代码已符合要求'
 context.value={body,start:body===props.body?start:statementAt(body,start).start,ctx:answer.ctx}
 messages.value.push(message)
 remember()
 draft.value=''
 nextTick(focusPrompt)
}
function undo(){
 const edit=lastEdit.value
 if(!edit||props.body!==edit.body||!props.editor?.editBody(edit.start,edit.length,edit.sql))return
 messages.value[edit.index].status='已撤销'
 context.value=edit.previous
 lastEdit.value=null
 emit('changed')
 nextTick(focusPrompt)
}
</script>

<template>
<aside v-if="opened" v-show="open" :id="open?'ai-panel':undefined" class="panel !p-0 flex flex-col min-w-0 min-h-0 sql-box-h overflow-hidden"
 aria-labelledby="ai-title" @click.stop @keydown.esc.stop="emit('close')">
 <header class="flex items-center gap-2 px-3 py-2.5 border-b border-slate-100 shrink-0">
  <span class="grid place-items-center w-7 h-7 rounded-md bg-gradient-to-br from-brand-500 to-violet-500 text-white text-xs">
   <i aria-hidden="true" class="fa-solid fa-wand-magic-sparkles"></i>
  </span>
  <b id="ai-title" class="text-sm whitespace-nowrap">AI小数协助</b>
  <button type="button" class="op ml-auto text-xs whitespace-nowrap" @click="reset"><i aria-hidden="true" class="fa-solid fa-plus mr-1"></i>新对话</button>
  <button type="button" class="op-icon" aria-label="关闭AI小数协助" v-tip="'关闭AI小数协助'" @click="emit('close')"><i aria-hidden="true" class="fa-solid fa-xmark"></i></button>
 </header>
 <div class="flex items-center gap-2 px-4 py-2 bg-slate-50 text-xs text-slate-500 shrink-0">
  <i aria-hidden="true" class="fa-regular fa-file-code text-brand-500"></i>
  <span class="truncate">{{name||'临时查询'}}</span>
  <span class="ml-auto whitespace-nowrap">{{live?'智能问数':'本地规则'}}</span>
 </div>
 <SqlAssistant v-if="live" ref="assistant" :active="open" module="pdq" :initial-metric="initialMetric" :body="body" :editor="editor" :models="models" :running="running" :chat="chat"
   @changed="emit('changed')" @query="emit('query',$event)" @create="emit('create',$event)" @chat="emit('chat',$event)">
  <template #suggestions="{scope,fill}">
   <div v-if="Object.keys(models||{}).length" class="grid gap-2 mt-4">
    <p class="text-xs text-slate-500">试试这样问</p>
    <button v-for="[icon,label,attach] in prompts(scope)" :key="label" type="button" class="example"
      @click="fill(label,attach)">
     <i aria-hidden="true" class="fa-solid text-brand-500" :class="icon"></i>
     <span>{{label}}</span>
     <i aria-hidden="true" class="fa-solid fa-arrow-right text-10 text-slate-400"></i>
    </button>
   </div>
  </template>
 </SqlAssistant>
 <template v-else>
 <div ref="box" role="log" aria-label="AI小数对话" class="conversation flex-1 min-h-0 overflow-y-auto p-4">
  <button v-if="startAt" class="op text-xs mb-3" type="button" @click="earlier=!earlier">{{earlier?'收起历史对话':'查看之前的 '+startAt+' 条对话'}}</button>
  <div v-if="messages.length===startAt&&!earlier">
   <h3 class="font-semibold text-slate-900 mb-1">想查什么数据？</h3>
   <p class="text-slate-500">我会直接修改光标所在的语句。点击「运行」后才会查询。</p>
   <p v-if="!available" class="mt-4 text-xs text-slate-500">当前语句未匹配到可用的订单模型，暂不提供自动改写。</p>
   <h4 v-else class="mt-5 mb-2 text-xs font-medium text-slate-500">{{available}}</h4>
   <div v-if="available" class="grid gap-2">
    <button v-for="[icon,label] in examples" :key="label" type="button" class="example" @click="send(label)">
     <i aria-hidden="true" class="fa-solid text-brand-500" :class="icon"></i>
     <span>{{label}}</span>
     <i aria-hidden="true" class="fa-solid fa-arrow-right text-10 text-slate-400"></i>
    </button>
   </div>
  </div>
  <div v-for="(m,i) in messages" v-show="earlier||i>=startAt" :key="i" class="mb-5 last:mb-0">
   <p class="ml-auto w-fit max-w-[92%] whitespace-pre-wrap rounded-xl rounded-tr-sm bg-brand-500 text-white px-3 py-2">{{m.question}}</p>
   <div class="flex items-center gap-1.5 mt-3 mb-1 font-semibold text-xs">
    <i aria-hidden="true" class="fa-solid" :class="m.status==='已更新 SQL'?'fa-circle-check text-emerald-600':'fa-wand-magic-sparkles text-brand-500'"></i>
    {{m.status||'AI小数'}}
    <button v-if="lastEdit?.index===i" type="button" class="op ml-auto text-xs" @click="undo">
     <i aria-hidden="true" class="fa-solid fa-rotate-left mr-1"></i>撤销本次修改
    </button>
   </div>
   <p class="text-slate-600 whitespace-pre-wrap">{{m.text}}</p>
   <div v-if="i>=startAt&&i===messages.length-1&&m.options&&m.status!=='已撤销'" class="flex flex-wrap gap-1.5 mt-2">
    <button v-for="o in m.options" :key="o" type="button" class="chip-btn text-xs" @click="send(o)">{{o}}</button>
   </div>
  </div>
 </div>
 <footer class="shrink-0 p-3 border-t border-slate-100">
  <VanishingInput ref="prompt" v-model="draft" multiline label="描述查询需求" :placeholders="hints" @submit="send"/>
 </footer>
 </template>
</aside>
</template>

<style scoped>
.conversation{font-size:max(12px,.875rem);line-height:1.65;overflow-wrap:anywhere;scrollbar-width:thin;overscroll-behavior:contain}
.example{min-width:0;overflow-wrap:anywhere;display:grid;grid-template-columns:1rem minmax(0,1fr) auto;align-items:center;gap:.65rem;text-align:left;padding:.68rem .8rem;border:1px solid #e2e8f0;border-radius:.65rem;color:#334155}
.example:hover,.example:focus-visible{background:#f6f6ff;border-color:#c7d2fe}
#ai-panel{container:assistant / inline-size}
@container assistant (max-width:21rem){
 .conversation{padding:.8rem}
 .conversation h4{margin-top:.8rem}
 .example{grid-template-columns:1rem minmax(0,1fr);gap:.5rem;padding:.5rem .6rem}
 .example i:last-child{display:none}
}
</style>
