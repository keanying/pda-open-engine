<!--
[INPUT]: 服务端模型状态、授权目录与用户选定的语句。PDQ 通过编辑器定位语句，PDT 传入单表 SQL。
[OUTPUT]: 按需生成并高亮草稿。用户确认后替换原语句，可撤销。切换上下文立即取消请求。
[POS]: PDT 和 PDQ 共享的 AI 小数面板。组件只编辑草稿，不查询、登记或发布。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,onMounted,onBeforeUnmount,watch} from 'vue'
import {metricRequest} from '../../api/metrics.js'
import {statementAt} from '../editor/sqlLanguage.js'
import CodeBlock from '../editor/CodeBlock.vue'

const props=defineProps({
  module:{type:String,required:true},body:{type:String,default:''},model:String,models:Object,editor:Object
})
const emit=defineEmits(['update:body','changed'])
const tag=props.module==='pdt'
const status=ref(),question=ref(''),selected=ref(''),attach=ref(false)
const model=computed(()=>props.model||selected.value)
const current=computed(()=>!!props.body.trim())
const pending=ref(false),notice=ref(''),error=ref(''),proposal=ref(),edit=ref(),input=ref()
let request,loading
function cancel(){
  request?.abort()
  request=undefined
  pending.value=false
}
function reset(){
  cancel()
  question.value=error.value=notice.value=''
  proposal.value=edit.value=undefined
  attach.value=false
  input.value?.focus()
}
defineExpose({reset})
onMounted(async()=>{
  loading=new AbortController()
  try{
    status.value=await metricRequest(props.module,'/assist',undefined,loading.signal)
  }catch(e){if(!loading.signal.aborted)error.value=e.message}
})
onBeforeUnmount(()=>{loading?.abort();cancel()})
watch(model,reset)
watch(()=>props.body,body=>{
  if(edit.value && edit.value.body!==body){edit.value=undefined;notice.value=''}
  if(!body.trim())attach.value=false
  if(pending.value||proposal.value){
    cancel()
    proposal.value=undefined
    notice.value='语句已变更，请重新生成。'
  }
})
function target(){
  return tag?{start:0,sql:props.body}:statementAt(props.body,props.editor?.bodyCaret()??0)
}
async function generate(){
  if(!question.value.trim()||pending.value||!status.value?.enabled)return
  const ac=request=new AbortController()
  const {start,sql}=target()
  pending.value=true
  error.value=notice.value=''
  proposal.value=undefined
  try{
    const result=await metricRequest(props.module,'/assist',{
      question:question.value.trim(),model:model.value||'',current:attach.value?sql:''
    },ac.signal)
    if(ac.signal.aborted)return
    if(result.draft)proposal.value={start,sql,draft:result.draft}
    else notice.value=result.ask||'请补充需求后重试。'
  }catch(e){if(!ac.signal.aborted)error.value=e.message}
  finally{if(request===ac)cancel()}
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
function apply(){
  const {start,sql,draft}=proposal.value
  const active=target()
  if(active.start!==start||active.sql!==sql){
    error.value='光标已移到另一条语句，请返回原语句或重新生成。'
    return
  }
  const next=!sql&&props.body.trim()&&!props.body.endsWith('\n')?'\n'+draft:draft
  if(!replace(start,sql.length,next))return
  edit.value={body:props.body.slice(0,start)+next+props.body.slice(start+sql.length),start,length:next.length,sql}
  proposal.value=undefined
  question.value=error.value=''
  notice.value=tag?'已采用，预览后再登记。':'已采用，点击运行查看结果。'
  attach.value=false
}
function undo(){
  const {body,start,length,sql}=edit.value
  if(body!==props.body||!replace(start,length,sql))return
  edit.value=undefined
  error.value=''
  notice.value='已撤销本次修改。'
}
</script>

<template>
 <section class="ai-draft" :class="{inline:tag}" aria-label="AI 小数 SQL 助手">
  <div v-if="status?.enabled" class="flex flex-wrap items-center gap-2 text-xs">
   <span class="inline-flex items-center gap-1.5 min-w-0 text-slate-600">
    <i class="fa-solid fa-wand-magic-sparkles text-brand-500" aria-hidden="true"></i>
    <span class="truncate">{{status.local?'本机':'远程'}} · {{status.model}}</span>
   </span>
   <InfoTip text="向模型发送需求和已选范围内的表名、字段名。勾选后附带当前语句。请勿输入密钥和敏感信息。"/>
   <label v-if="current" class="ml-auto flex items-center gap-1.5"><input type="checkbox" v-model="attach" :disabled="pending">附带当前语句</label>
  </div>
  <template v-if="status?.enabled">
   <select v-if="!tag" v-model="selected" aria-label="AI 模型范围" v-choice class="field" :disabled="pending">
    <option value="">所有已授权模型</option>
    <option v-for="(item,code) in models" :key="code" :value="code">{{item.name}} · {{code}}</option>
   </select>
   <p v-if="proposal" class="question">{{question}}</p>
   <textarea v-else v-model="question" ref="input" class="field" aria-label="描述查询需求" maxlength="600" :rows="tag?2:3" :readonly="pending"
    :placeholder="tag?'描述统计字段、分组和筛选条件':'想查什么数据？可以指定分组和排序。'" @keydown.ctrl.enter.prevent.stop="generate" @keydown.meta.enter.prevent.stop="generate" @input="proposal=undefined;notice=error=''"/>
   <div v-if="!proposal" class="flex flex-wrap items-center gap-2">
    <button v-if="pending" type="button" class="minor ml-auto" @click="cancel">停止生成</button>
    <template v-else>
     <button type="button" v-if="edit" class="op" @click="undo">撤销本次修改</button>
     <button type="button" class="minor ml-auto" :disabled="!question.trim()" @click="generate">生成 SQL</button>
    </template>
   </div>
   <div v-if="proposal" class="grid gap-2 min-w-0">
    <CodeBlock :text="proposal.draft"/>
    <div class="flex flex-wrap justify-end gap-2">
     <button type="button" class="op" @click="proposal=undefined;error=''">修改需求</button>
     <button type="button" class="primary" @click="apply">采用草稿</button>
    </div>
   </div>
   <p v-else-if="pending" role="status"><i class="fa-solid fa-circle-notch fa-spin mr-1"></i>正在生成并校验 SQL…</p>
   <p v-else-if="!notice&&!error&&!tag">采用后只替换光标所在语句。运行前请核对口径。</p>
  </template>
  <p v-else-if="status" role="status">当前环境未启用 AI 小数。请在后端配置模型地址和名称。</p>
  <p v-else-if="!error" role="status">正在连接 AI 小数…</p>
  <p v-if="notice" role="status">{{notice}}</p>
  <p v-if="error" role="alert" class="text-rose-600">{{error}}</p>
 </section>
</template>

<style scoped>
.ai-draft{display:grid;grid-template-columns:minmax(0,1fr);align-content:start;gap:12px;padding:14px;min-height:0;overflow:auto;font-size:.875rem;line-height:1.55;color:#475569;overflow-wrap:anywhere}
.ai-draft.inline{padding:12px;background:#f8faff;border:1px solid #e0e7ff;border-radius:9px;gap:9px}
.ai-draft .question{overflow:auto;max-height:65px;color:#364064}
.ai-draft textarea{height:auto;resize:vertical;min-height:58px;padding:9px 10px;line-height:1.5}
.ai-draft :deep(.code-block){background:#f3f5fa;padding:12px;max-height:225px;white-space:pre-wrap;overflow-wrap:anywhere;overflow:auto;border-radius:7px;font-size:12px;line-height:1.65}
</style>
