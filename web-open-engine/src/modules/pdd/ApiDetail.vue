<!--
[INPUT]: API 行、当前环境订阅和共享的 ApiContract 接口说明。
[OUTPUT]: 按页签查阅本机接口。关闭调试后重读订阅，编辑后以稳定标识跟随新名称。
[POS]: PDD API 目录、数据资产点击 API 时打开；编辑和调试弹窗在本组件内打开。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import ApiContract from './ApiContract.vue'
import {ref,computed,onMounted,onUnmounted} from 'vue'
import {list} from '../../store/ledger'
import {resources} from '../../mock/resources'
import {apiSpecOf,subscribed,subscribe} from '../../mock/apiService'
import {paramRows} from '../../mock/apiParams'
import ApiEditor from './ApiEditor.vue'
import ApiDebug from './ApiDebug.vue'
import {ui,go} from '../../store/workspace'
const props=defineProps({row:Array})
const emit=defineEmits(['close'])
const rows=()=>list('endpoints',resources.endpoints.seed)
const rowId=ref(rows().find(r=>r.values[0]===props.row[0])?.id)
const full=computed(()=>rows().find(r=>r.id===rowId.value)||{id:0,values:props.row})
const v=computed(()=>full.value.values)
const spec=computed(()=>apiSpecOf(full.value))
const SRC={tag:['数据标签','fa-tags'],model:['数据模型','fa-table'],sql:['自定义 SQL','fa-code']}
const sub=ref(subscribed(spec.value.id))
function toggleSub(){subscribe(spec.value.id,!sub.value);sub.value=!sub.value}
const editing=ref(false),debugging=ref(false)
function docs(){emit('close');ui.endpoint=v.value;ui.path=v.value[1];ui.method=v.value[2];go('documentation')}
function afterDebug(){
 debugging.value=false
 sub.value=subscribed(spec.value.id)
}
const esc=e=>{if(e.key==='Escape'&&!editing.value&&!debugging.value)emit('close')}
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
   <div class="flex-1 min-h-0 overflow-y-auto px-5 py-3">
    <ApiContract :spec="spec" :path="v[1]"/>
   </div>
   <footer class="flex flex-wrap gap-2 p-4 border-t border-slate-100">
    <button class="primary" @click="editing=true">编辑配置</button>
    <button class="minor" @click="debugging=true"><i aria-hidden="true" class="fa-solid fa-bug text-xs"></i>调试</button>
    <button v-if="v[4]==='已发布'" class="minor" @click="toggleSub">{{sub?'取消订阅':'订阅'}}</button>
    <button class="minor ml-auto" @click="docs">接口文档</button>
   </footer>
  </aside>
 </div>
 <ApiEditor v-if="editing" :row="full" @saved="rowId=$event.id" @close="editing=false"/>
 <ApiDebug v-if="debugging" :row="full" @close="afterDebug"/>
</Teleport>
</template>
