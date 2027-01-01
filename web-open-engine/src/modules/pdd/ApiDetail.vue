<!--
[INPUT]: 环境目录行、发布状态和共享的 ApiContract 说明。
[OUTPUT]: 按 ID 切换草稿与线上版本。按版本订阅。按修订号发布和调试。
[POS]: PDD API 目录、数据资产点击 API 时打开；编辑和调试弹窗在本组件内打开。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import ApiContract from './ApiContract.vue'
import {ref,computed,onMounted,onUnmounted} from 'vue'
import {endpointRows,onlineRows,isSubscribed,setSubscription,changeEndpoint} from '../../store/endpoints.js'
import {apiSpecOf} from '../../mock/apiService'
import FormDialog from '../../components/base/FormDialog.vue'
import ApiEditor from './ApiEditor.vue'
import ApiDebug from './ApiDebug.vue'
import {ui,go} from '../../store/workspace'
const props=defineProps({row:[Array,Object]})
const emit=defineEmits(['close'])
const rowId=ref(Array.isArray(props.row)?endpointRows.value.find(r=>r.values[0]===props.row[0])?.id:props.row.id)
const editing=ref(false),debugging=ref(false),publishing=ref(false),published=ref(!!props.row.published)
const draft=computed(()=>endpointRows.value.find(r=>r.id===rowId.value))
const current=computed(()=>onlineRows.value.find(r=>r.id===rowId.value))
const full=computed(()=>published.value&&current.value||draft.value||(!Array.isArray(props.row)?props.row:{id:0,values:props.row}))
const v=computed(()=>full.value.values)
const entry=computed(()=>full.value.endpoint)
const spec=computed(()=>apiSpecOf(full.value))
const SRC={tag:['数据标签','fa-tags'],model:['数据模型','fa-table'],sql:['自定义 SQL','fa-code']}
const sub=computed(()=>isSubscribed(full.value))
const busy=ref(false),error=ref('')
async function run(action){
 if(busy.value)return
 busy.value=true
 error.value=''
 try{await action()}
 catch(e){error.value=e.message}
 finally{busy.value=false}
}
function toggleSub(){run(()=>setSubscription(full.value,!sub.value))}
function publish(){
 run(async()=>{
  await changeEndpoint('publish',full.value)
  publishing.value=false
  published.value=true
 })
}
function saved(row){
 if(!row){emit('close');return}
 rowId.value=row.id;published.value=!!row.published
}
function docs(){
 emit('close')
 ui.endpoint=v.value;ui.endpointId=rowId.value;ui.path=v.value[1];ui.method=v.value[2]
 go('documentation')
}
const esc=e=>{if(e.key==='Escape'&&!editing.value&&!debugging.value&&!publishing.value)emit('close')}
onMounted(()=>addEventListener('keydown',esc))
onUnmounted(()=>removeEventListener('keydown',esc))
</script>
<template>
<Teleport to="body">
 <div class="fixed inset-0 z-50" @click.stop>
  <button class="absolute inset-0 bg-slate-900/30" aria-label="关闭详情" @click="emit('close')"></button>
  <aside role="dialog" aria-modal="true" :aria-label="v[0]+' 详情'" class="absolute right-0 top-0 h-full w-[min(680px,100%)] max-w-full bg-white shadow-2xl flex flex-col">
   <header class="p-5 border-b border-slate-100">
    <div class="flex items-start gap-3">
     <span class="mt-0.5 px-2 py-1 rounded-md text-11 font-bold font-mono text-white" :class="v[2]==='GET'?'bg-aqua-500':'bg-coral-500'">{{v[2]}}</span>
     <div class="min-w-0 flex-1"><h2 class="text-lg font-semibold text-slate-900 break-words">{{v[0]}}</h2><code class="text-xs text-slate-500 break-all">{{v[1]}}</code></div>
     <button class="op-icon" aria-label="关闭" @click="emit('close')"><i aria-hidden="true" class="fa-solid fa-xmark"></i></button>
    </div>
    <div class="mt-3 flex flex-wrap items-center gap-3 text-xs text-slate-500">
     <span class="pill font-mono !bg-slate-100 !text-slate-700">{{spec.id}}</span><span class="pill">{{v[3]}}</span><StatusTag :text="v[4]"/><UserCell :name="v[5]"/>
     <span><i aria-hidden="true" class="fa-solid mr-1" :class="SRC[spec.source.kind][1]"></i>{{SRC[spec.source.kind][0]}}</span>
     <span v-if="v[4]==='已发布'" :class="sub?'text-emerald-600':'text-slate-400'"><i aria-hidden="true" class="fa-solid mr-1" :class="sub?'fa-circle-check':'fa-circle-minus'"></i>{{sub?'已订阅':'未订阅'}}</span>
    </div>
   </header>
   <nav v-if="entry?.draft&&current" class="seg mx-5 mt-4 self-start" aria-label="接口版本">
    <button :aria-pressed="!published" :class="{on:!published}" @click="published=false">草稿</button>
    <button :aria-pressed="published" :class="{on:published}" @click="published=true">线上 v{{entry.version}}</button>
   </nav>
   <div class="flex-1 min-h-0 overflow-y-auto px-5 py-3">
    <ApiContract :key="rowId+v[3]" :spec="spec" :path="v[1]"/>
   </div>
   <footer class="flex flex-wrap gap-2 p-4 border-t border-slate-100">
    <p v-if="error&&!publishing" role="alert" class="w-full text-sm text-rose-600">{{error}}</p>
    <button v-if="entry?.editable&&(!entry.online||!full.published)" class="primary" @click="error='';publishing=true">发布</button>
    <button v-if="!entry||entry.editable" class="minor" @click="editing=true">编辑配置</button>
    <button :class="entry?.online&&full.published?'primary':'minor'" @click="debugging=true"><i aria-hidden="true" class="fa-solid fa-play text-xs"></i>{{entry&&!entry.editable?'调用':'调试'}}</button>
    <button v-if="v[4]==='已发布'" class="minor" :disabled="busy" @click="toggleSub">{{sub?'取消订阅':'订阅'}}</button>
    <button v-if="!entry||(entry.online&&full.published)" class="minor ml-auto" @click="docs">接口文档</button>
   </footer>
  </aside>
 </div>
 <FormDialog v-if="publishing" title="发布 API" ok="确认发布" :busy="busy" :error="error" @close="publishing=false;error=''" @submit="publish">
  <p class="break-all">{{v[0]}} · v{{entry.version+1}}<br>{{v[2]}} {{v[1]}}</p>
  <p>{{entry.version?'发布新版本后需重新订阅。':'上线后请先订阅，再使用 API Key 调用。'}}</p>
 </FormDialog>
 <ApiEditor v-if="editing" :row="draft||full" @saved="saved" @close="editing=false"/>
 <ApiDebug v-if="debugging" :row="full" @close="debugging=false"/>
</Teleport>
</template>
