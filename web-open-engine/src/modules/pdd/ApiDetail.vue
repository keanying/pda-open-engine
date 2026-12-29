<!--
[INPUT]: CodeBlock 渲染代码。API 行、apiService 的多条件关联和订阅信息、apiParams 的嵌套参数路径。
[OUTPUT]: API 详情展示每组关联条件、各级参数及其字段映射、返回结构和错误码，提供订阅、编辑、调试和文档入口。
[POS]: PDD API 目录、数据资产点击 API 时打开；编辑和调试弹窗在本组件内打开。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import CodeBlock from '../../components/editor/CodeBlock.vue'
import {ref,computed,onMounted,onUnmounted} from 'vue'
import {list} from '../../store/ledger'
import {resources} from '../../mock/resources'
import {apiSpecOf,sampleArgs,subscribed,subscribe,DEFAULT_PARAMS,CODES,SCHEMA_VERSION,joinText} from '../../mock/apiService'
import {paramRows} from '../../mock/apiParams'
import ApiEditor from './ApiEditor.vue'
import ApiDebug from './ApiDebug.vue'
import {ui,go} from '../../store/workspace'
const props=defineProps({row:Array})
const emit=defineEmits(['close'])
const full=computed(()=>list('endpoints',resources.endpoints.seed).find(r=>r.values[0]===props.row[0])||{id:0,values:props.row})
const v=computed(()=>full.value.values)
const spec=computed(()=>apiSpecOf(full.value))
const SRC={tag:['数据标签','fa-tags'],model:['数据模型','fa-table'],sql:['自定义 SQL','fa-code']}
const sub=ref(subscribed(spec.value.id))
function toggleSub(){subscribe(spec.value.id,!sub.value);sub.value=!sub.value}
const editing=ref(false),debugging=ref(false)
function docs(){ui.endpoint=v.value;ui.path=v.value[1];ui.method=v.value[2];go('documentation')}
const fixed=computed(()=>DEFAULT_PARAMS.filter(p=>!p.paging||spec.value.paging))
const params=computed(()=>paramRows(spec.value.params))
const envelope=computed(()=>JSON.stringify({traceId:'weq3qw3r32ff32e321de32d32d',code:0,msg:'成功',schemaVersion:SCHEMA_VERSION,data:[Object.fromEntries(spec.value.fields.slice(0,3).map(f=>[f.name,'…']))],...(spec.value.paging?{page:1,pageSize:50}:{})},null,2))
const esc=e=>{if(e.key==='Escape'&&!editing.value&&!debugging.value)emit('close')}
onMounted(()=>addEventListener('keydown',esc))
onUnmounted(()=>removeEventListener('keydown',esc))
</script>
<template>
<Teleport to="body">
 <div class="fixed inset-0 z-50" @click.stop>
  <button class="absolute inset-0 bg-slate-900/30" aria-label="关闭详情" @click="emit('close')"></button>
  <aside role="dialog" aria-modal="true" :aria-label="v[0]+' 详情'" class="absolute right-0 top-0 h-full w-[44rem] max-w-full bg-white shadow-2xl flex flex-col">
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
   <div class="flex-1 overflow-y-auto p-5 space-y-6 text-sm">
    <section>
     <h3 class="drawer-h">数据来源</h3>
     <p v-if="spec.source.kind==='tag'">标签 <b>{{spec.source.tags.join('、')}}</b>，主模型「{{spec.source.models[0]}}」<template v-for="j in spec.source.joins" :key="j.model">；关联「{{j.model}}」ON {{joinText(j)}}</template></p>
     <p v-else-if="spec.source.kind==='model'">模型「{{spec.source.models[0]}}」<template v-for="j in spec.source.joins" :key="j.model"> LEFT JOIN「{{j.model}}」ON {{joinText(j)}}</template></p>
     <CodeBlock v-else class="sql-block !text-xs" :text="spec.source.sql"/>
    </section>
    <section class="overflow-x-auto">
     <h3 class="drawer-h">请求参数 <span class="font-normal text-slate-400">{{spec.method==='POST'?'JSON 请求体':'查询字符串'}}</span></h3>
     <table class="semi-table w-full"><thead><tr><th class="text-left">参数名</th><th class="text-left">类型</th><th class="text-left">可为空</th><th class="text-left">映射</th><th class="text-left">说明</th></tr></thead>
      <tbody>
       <tr v-for="p in fixed" :key="p.name" class="text-slate-500"><td class="font-mono">{{p.name}}</td><td class="font-mono">{{p.type}}</td><td>{{p.nullable?'是':'否'}}</td><td>—</td><td>{{p.desc}}</td></tr>
       <tr v-for="p in params" :key="p.path">
        <td class="font-mono break-all text-slate-900">{{p.path}}</td>
        <td><span class="pill font-mono">{{p.label}}</span></td>
        <td :class="p.nullable?'text-slate-400':'text-coral-500'">{{p.nullable?'是':'否'}}</td>
        <td class="font-mono text-xs">{{spec.source.kind==='sql'?':'+p.path:p.field?p.field+' '+(p.type==='array'?(p.op==='!='?'NOT IN':'IN'):p.op):'—'}}</td>
        <td>{{p.desc}}</td>
       </tr>
      </tbody>
     </table>
     <details v-if="spec.method==='POST'" class="mt-2">
      <summary class="cursor-pointer text-brand-600 text-xs">请求体示例</summary>
      <CodeBlock language="json" class="sql-block mt-2 !text-xs" :text="JSON.stringify(sampleArgs(spec),null,2)"/>
     </details>
    </section>
    <section>
     <h3 class="drawer-h">返回字段 <span class="font-normal text-slate-400">{{spec.fields.length}} · {{spec.paging?'分页':'不分页'}}</span></h3>
     <ul class="flex flex-wrap gap-1.5"><li v-for="f in spec.fields" :key="f.name" class="px-2 py-1 rounded-md bg-slate-50 font-mono text-xs">{{f.name}}<span class="ml-1.5 font-sans text-slate-400">{{f.from}}</span></li></ul>
    </section>
    <section>
     <h3 class="drawer-h">标准输出</h3>
     <CodeBlock class="sql-block !text-xs" language="json" :text="envelope"/>
     <div class="mt-2 grid grid-cols-2 gap-x-4 gap-y-1 text-xs text-slate-500"><span v-for="(m,c) in CODES" :key="c"><code class="text-slate-700">{{c}}</code> {{m}}</span></div>
    </section>
   </div>
   <footer class="flex flex-wrap gap-2 p-4 border-t border-slate-100">
    <button class="primary" @click="editing=true">编辑配置</button>
    <button class="minor" @click="debugging=true"><i aria-hidden="true" class="fa-solid fa-bug text-xs"></i>调试</button>
    <button v-if="v[4]==='已发布'" class="minor" @click="toggleSub">{{sub?'取消订阅':'订阅'}}</button>
    <button class="minor ml-auto" @click="docs">接口文档</button>
   </footer>
  </aside>
 </div>
 <ApiEditor v-if="editing" :row="full" @close="editing=false"/>
 <ApiDebug v-if="debugging" :row="full" @close="debugging=false"/>
</Teleport>
</template>
