<!--
[INPUT]: API 目录行（接口、路径、方法、版本、状态、负责人）与 mock/apis 规格。
[OUTPUT]: 右侧 API 详情抽屉：请求参数、请求头、返回字段（含来源指标），可进入编辑配置、调试、文档和版本管理。
[POS]: PDD API 目录点击接口名称时打开；Esc 或遮罩关闭。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,onMounted,onUnmounted} from 'vue'
import {apiSpec} from '../../mock/apis'
import {ui,go,startFlow} from '../../store/workspace'
const props=defineProps({row:Array})
const emit=defineEmits(['close'])
const spec=computed(()=>apiSpec(props.row[1]))
function select(){ui.endpoint=props.row;ui.path=props.row[1];ui.method=props.row[2];ui.asset=props.row[0]}
function edit(step){select();startFlow('edit',{name:props.row[0],source:'标签',step})}
function docs(){select();go('documentation')}
const esc=e=>{if(e.key==='Escape')emit('close')}
onMounted(()=>addEventListener('keydown',esc))
onUnmounted(()=>removeEventListener('keydown',esc))
</script>
<template>
<Teleport to="body">
 <div class="fixed inset-0 z-50" @click.stop>
  <button class="absolute inset-0 bg-slate-900/30" aria-label="关闭详情" @click="emit('close')"></button>
  <aside role="dialog" aria-modal="true" :aria-label="row[0]+' 详情'" class="absolute right-0 top-0 h-full w-[40rem] max-w-full bg-white shadow-2xl flex flex-col">
   <header class="p-5 border-b border-slate-100">
    <div class="flex items-start gap-3">
     <span class="mt-0.5 px-2 py-1 rounded-md text-11 font-bold font-mono text-white" :class="row[2]==='GET'?'bg-aqua-500':'bg-coral-500'">{{row[2]}}</span>
     <div class="min-w-0 flex-1"><h2 class="text-lg font-semibold text-slate-900 break-words">{{row[0]}}</h2><code class="text-xs text-slate-500 break-all">{{row[1]}}</code></div>
     <button class="op-icon" aria-label="关闭" @click="emit('close')"><i aria-hidden="true" class="fa-solid fa-xmark"></i></button>
    </div>
    <div class="mt-3 flex flex-wrap items-center gap-3 text-xs text-slate-500"><span class="pill">{{row[3]}}</span><StatusTag :text="row[4]"/><UserCell :name="row[5]"/><span>内网服务 · application/json · 应用凭证认证</span></div>
   </header>
   <div class="flex-1 overflow-y-auto p-5 space-y-6 text-sm">
    <section>
     <h3 class="mb-2 flex items-center gap-2 font-semibold text-slate-900"><i aria-hidden="true" class="fa-solid fa-arrow-right-to-bracket text-brand-500"></i>请求参数<small class="font-normal text-slate-400">{{spec.params.length}}</small></h3>
     <table class="semi-table w-full"><thead><tr><th class="text-left">参数名</th><th class="text-left">位置</th><th class="text-left">类型</th><th class="text-left">必填</th><th class="text-left">说明</th></tr></thead>
      <tbody><tr v-for="p in spec.params" :key="p[0]"><td class="font-mono text-slate-900">{{p[0]}}</td><td>{{p[1]}}</td><td><span class="pill font-mono">{{p[2]}}</span></td><td :class="p[3]==='是'?'text-coral-500':'text-slate-400'">{{p[3]}}</td><td class="text-slate-600">{{p[4]}}</td></tr></tbody>
     </table>
    </section>
    <section>
     <h3 class="mb-2 flex items-center gap-2 font-semibold text-slate-900"><i aria-hidden="true" class="fa-solid fa-arrow-right-from-bracket text-emerald-500"></i>返回字段<small class="font-normal text-slate-400">{{spec.response.length}}</small></h3>
     <table class="semi-table w-full"><thead><tr><th class="text-left">字段</th><th class="text-left">来源指标</th><th class="text-left">类型</th><th class="text-left">展示方式</th></tr></thead>
      <tbody><tr v-for="f in spec.response" :key="f[0]"><td class="font-mono text-slate-900">{{f[0]}}</td><td>{{f[1]}}</td><td><span class="pill font-mono">{{f[2]}}</span></td><td><span :class="f[3]==='脱敏'?'text-violet-600':'text-slate-600'"><i v-if="f[3]==='脱敏'" aria-hidden="true" class="fa-solid fa-eye-slash mr-1"></i>{{f[3]}}</span></td></tr></tbody>
     </table>
    </section>
    <section>
     <h3 class="mb-2 font-semibold text-slate-900">请求头</h3>
     <ul class="flex flex-wrap gap-2"><li v-for="h in spec.headers" :key="h[0]" class="px-2.5 py-1 rounded-md bg-slate-50 font-mono text-xs text-slate-700">{{h[0]}}<span class="ml-1.5 text-slate-400">{{h[3]==='是'?'必填':'选填'}}</span></li></ul>
    </section>
   </div>
   <footer class="flex flex-wrap gap-2 p-4 border-t border-slate-100">
    <button class="primary" @click="edit('request')">编辑配置</button>
    <button class="minor" @click="edit('debug')">调试</button>
    <button class="minor" @click="docs">接口文档</button>
    <button class="minor ml-auto" @click="edit('release')">版本管理</button>
   </footer>
  </aside>
 </div>
</Teleport>
</template>
