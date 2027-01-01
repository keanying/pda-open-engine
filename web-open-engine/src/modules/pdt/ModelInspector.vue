<!--
[INPUT]: 服务端返回的可见字段、模型版本、业务域和真实预览。
[OUTPUT]: 从授权物理表创建或同步模型，浏览字段和样例，按来源进入指标口径与模型血缘。
[POS]: 采集和读取分开。切换表或关闭弹窗后丢弃过期的请求结果。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,onMounted,ref,watch} from 'vue'
import {metricRequest} from '../../api/metrics.js'
import {modelStatus,groupDomains} from './pdtAssets.js'
import {matchDomain} from '../../mock/catalog.js'
import {ui,go} from '../../store/workspace.js'
import {canModule} from '../../store/identity.js'

const props=defineProps({models:Array,initial:Object,editing:Boolean,tags:Array,createTag:Boolean})
const emit=defineEmits(['close','saved','new-tag','tag','lineage'])
const dialog=ref(),code=ref(props.initial.code),business=ref(''),domain=ref(''),sample=ref(),error=ref(''),loading=ref(false),saving=ref(false)
const model=computed(()=>props.models.find(m=>m.code===code.value))
const choices=computed(()=>props.models.filter(m=>m.editable&&!m.revision))
const groups=computed(()=>groupDomains(props.models))
const businesses=computed(()=>[...new Set(groups.value.map(g=>g.business))])
const domains=computed(()=>groups.value.filter(g=>g.business===business.value))
const suggested=computed(()=>matchDomain(code.value))
const related=computed(()=>props.tags.filter(t=>t.sources.includes(code.value)))
const tab=ref('字段结构')
const title=computed(()=>props.editing?model.value?.revision?'同步模型':'新建模型':model.value?.name)
const changed=computed(()=>model.value?.status!=='registered'||business.value!==model.value.business||domain.value!==model.value.domain)
const disabled=computed(()=>!model.value?.editable||!business.value||!domain.value||!changed.value||saving.value)
let serial=0
watch(code,()=>{
  serial++
  error.value=''
  loading.value=false
  sample.value=null
  tab.value='字段结构'
  business.value=model.value?.business||suggested.value?.business||''
  domain.value=model.value?.domain||suggested.value?.domain||''
},{immediate:true})
onMounted(()=>dialog.value.showModal())
async function browse(){
  tab.value='数据预览'
  if(sample.value||loading.value)return
  const request=++serial
  error.value=''
  loading.value=true
  try{
    const response=await metricRequest('pdt','/models/preview',{code:code.value})
    if(request===serial)sample.value=response
  }catch(e){if(request===serial)error.value=e.message}
  finally{if(request===serial)loading.value=false}
}
async function save(){
  if(!props.editing||disabled.value)return
  saving.value=true
  error.value=''
  const {code,revision,stamp}=model.value
  try{
    const result=await metricRequest('pdt','/models',{code,revision,stamp,business:business.value,domain:domain.value})
    emit('saved',result)
  }catch(e){error.value=e.message}
  finally{saving.value=false}
}
function query(){
  ui.asset=model.value.name
  ui.sql='SELECT '+model.value.columns.map(c=>c.name).join(', ')+'\nFROM '+code.value+'\nLIMIT 100'
  go('query')
}
</script>
<template>
 <dialog ref="dialog" class="semi-modal model-inspect" :aria-label="title" @click.stop @cancel="saving&&$event.preventDefault()" @close="serial++;emit('close')">
  <form v-if="model" @submit.prevent="save">
   <header class="semi-modal-h">
    <h2>{{title}}</h2>
    <span v-if="!editing" class="pill font-mono">{{code}}</span>
    <button type="button" class="op-icon ml-auto" aria-label="关闭" :disabled="saving" @click="dialog.close()"><i class="fa-solid fa-xmark"></i></button>
   </header>
   <div class="semi-modal-b space-y-4">
    <fieldset v-if="editing" class="min-w-0 grid gap-3 sm:grid-cols-2" :disabled="saving">
     <label class="sm:col-span-2">StarRocks 物理表
      <select v-if="!model.revision" class="field" aria-label="物理表" v-choice v-model="code">
       <option v-for="m in choices" :key="m.code" :value="m.code">{{m.name}} · {{m.code}}</option>
      </select>
      <p v-else class="mt-1 font-medium">{{model.name}} · {{code}} · v{{model.revision}}</p>
     </label>
     <label>业务域<input v-model.trim="business" list="pdt-business" class="field" aria-label="业务域" maxlength="64" placeholder="如 景区经营" required></label>
     <datalist id="pdt-business"><option v-for="v in businesses" :key="v" :value="v"/></datalist>
     <label>数据域<input v-model.trim="domain" list="pdt-domain" class="field" aria-label="数据域" maxlength="64" placeholder="如 交易分析" required></label>
     <datalist id="pdt-domain"><option v-for="v in domains" :key="v.id" :value="v.domain"/></datalist>
    </fieldset>
    <div v-else class="flex flex-wrap items-center gap-2 text-xs text-slate-500">
     <span>{{model.revision?model.business+' / '+model.domain:'未划分'}}</span>
     <span v-if="model.revision">v{{model.revision}} · {{model.owner}}</span>
     <span class="pill">{{model.level}}</span><span>{{modelStatus[model.status]}}</span>
    </div>
    <p v-if="model.differences?.length" class="text-amber-800 text-xs break-words">{{model.differences.join('、')}}。请复核引用这些字段的标签。</p>
    <div class="semi-tabs">
     <button v-for="t in ['字段结构','数据预览','关联标签']" :key="t" type="button" :class="{on:tab===t}" :aria-pressed="tab===t" @click="t==='数据预览'?browse():tab=t">
      {{t}} {{t==='字段结构'?model.columns.length:t==='关联标签'?related.length:''}}
     </button>
    </div>
    <div class="overflow-auto max-h-[42vh]">
     <table v-if="tab==='字段结构'" class="semi-table">
      <thead><tr><th>字段名</th><th>类型</th><th>允许空值</th><th>说明</th></tr></thead>
      <tbody><tr v-for="col in model.columns" :key="col.name"><td><code>{{col.name}}</code></td><td>{{col.type}}</td><td>{{col.nullable?'是':'否'}}</td><td>{{col.comment||'—'}}</td></tr></tbody>
     </table>
     <template v-else-if="tab==='数据预览'">
      <p v-if="loading" role="status">读取中…</p>
      <template v-else-if="sample">
       <p class="text-xs text-slate-500 mb-2">{{sample.truncated?'仅展示前 20 行':sample.rows.length+' 行'}}</p>
       <table class="semi-table"><thead><tr><th v-for="k in sample.columns" :key="k">{{k}}</th></tr></thead>
        <tbody><tr v-for="(row,i) in sample.rows" :key="i"><td v-for="(v,j) in row" :key="j"><span v-if="v===null" class="text-slate-400">NULL</span><span v-else>{{v}}</span></td></tr></tbody>
       </table>
       <p v-if="!sample.rows.length" class="muted">当前授权范围内没有数据</p>
      </template>
     </template>
     <template v-else>
      <p v-if="!related.length" class="muted">暂无可见标签</p>
      <div v-for="t in related" :key="t.code" class="flex flex-wrap gap-3 p-2">
       <button class="op" type="button" @click="emit('tag',t)">{{t.name}}</button>
       <span>v{{t.revision}} · {{t.expression}}</span>
      </div>
     </template>
    </div>
   </div>
   <footer class="semi-modal-f flex-wrap">
    <p v-if="error" role="alert" class="text-rose-600 mr-auto text-xs">{{error}}</p>
    <button type="button" class="minor" :disabled="saving" @click="dialog.close()">{{editing?'取消':'关闭'}}</button>
    <button v-if="editing" type="submit" class="primary" :disabled="disabled">{{saving?'保存中…':model.revision?'确认同步':'创建模型'}}</button>
    <template v-else-if="model.status!=='missing'">
     <button type="button" class="minor" @click="emit('lineage',model)">查看血缘</button>
      <button v-if="canModule('PDQ')" type="button" class="minor" @click="query">即席查询</button>
     <button v-if="model.status==='registered'&&createTag" type="button" class="primary" @click="emit('new-tag',model)">新建标签</button>
    </template>
   </footer>
  </form>
 </dialog>
</template>
<style scoped>
.model-inspect{width:780px;font-size:13px;color:#29354a}
.model-inspect .field{display:block;width:100%;margin-top:6px;font-size:13px}
.model-inspect th,.model-inspect td{font-size:13px;white-space:nowrap}
.model-inspect .muted{padding:24px;text-align:center;color:#64748b}
.model-inspect .semi-modal-f{gap:10px}
.model-inspect h2{min-width:0;overflow-wrap:anywhere}
</style>
