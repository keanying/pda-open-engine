<!--
[INPUT]: 标签查看、创建 API 与来源模型授权相互独立。CodeSample 按需渲染计算规则。标签名称；已授权标签、保存的计算规则和当前环境按标签编码关联的 API 引用。
[OUTPUT]: 标签详情抽屉：「编辑定义」就地弹出 TagEditor；来源模型异常时顶部提示暂停计算原因；口径、计算规则、引用字段与下游 API；按状态提供提交审核 / 发布 / 停用 / 重新启用，以及用标签分析、创建 API、编辑定义。
[POS]: 标签目录、标签定义、模型详情和数据资产点击标签时打开；标签状态变更（原生命周期）在这里完成。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import CodeSample from '../../components/data/CodeSample.vue'
import {computed,ref} from 'vue'
import {commit} from '../../store/ledger'
import {endpointAssets} from '../../store/endpointIndex.js'
import TagEditor from './TagEditor.vue'
import {tags,tagFields,modelRow,M,tagIssue,specSql} from '../../mock/catalog'
import {canModule,mayApply,canCreateApi} from '../../store/identity'
import {ui,go,startFlow} from '../../store/workspace'
const props=defineProps({name:String})
const emit=defineEmits(['close','open-model'])
const issue=computed(()=>tagIssue(props.name))
const row=computed(()=>tags().find(r=>r.values[0]===props.name))
const v=computed(()=>row.value?.values||[props.name,'','','','','',''])
const model=computed(()=>modelRow(v.value[3])?.values||[])
const fields=computed(()=>tagFields(props.name))
const sql=computed(()=>row.value?.spec?specSql(row.value.spec,v.value[3]):'')
const consumers=computed(()=>canModule('PDD')?endpointAssets()
 .filter(api=>api.spec?.source?.tags?.includes(api.endpoint?v.value[1]:props.name))
 .map(api=>api.values[0]):[])
// 状态流转：草稿 → 审核中 → 已发布 → 已停用（可重新启用）
const flow={草稿:[['提交审核','审核中']],审核中:[['通过并发布','已发布'],['退回草稿','草稿']],已发布:[['停用','已停用']],已停用:[['重新启用','已发布']]}
function change(to){commit('definition',{...row.value,values:v.value.map((x,i)=>i===6?to:x)})}
function analyse(){ui.sql='';ui.metrics=[props.name];ui.asset=props.name;go('analysis')}
// 编辑定义：就地弹出 TagEditor，不跳转标签定义页
const editing=ref(false)
function edit(){editing.value=true}
</script>
<template>
<Drawer :title="v[0]" :subtitle="v[1]" width="44rem" @close="emit('close')">
 <template #icon><span aria-hidden="true" class="grid place-items-center w-10 h-10 shrink-0 rounded-lg bg-brand-500 text-white"><i class="fa-solid fa-tag"></i></span></template>
 <template #meta><span class="pill">{{v[2]}}标签</span><span class="pill !bg-slate-100 !text-slate-600">{{v[4]}}</span><StatusTag :text="v[6]"/></template>
 <div class="space-y-5">
  <p v-if="issue && model.length" id="tag-issue" class="rounded-lg border border-rose-200 bg-rose-50/70 px-3 py-2 text-xs text-rose-700"><i aria-hidden="true" class="fa-solid fa-triangle-exclamation mr-1"></i>{{issue}}<button class="ml-2 underline" @click="emit('open-model',v[3])">查看来源模型</button></p>
  <section><h3 class="drawer-h">业务口径</h3><p class="text-slate-700 leading-relaxed">{{v[5]}}</p></section>
  <details v-if="model.length && sql">
   <summary class="cursor-pointer text-sm text-slate-600">计算规则</summary>
   <CodeSample :items="[{name:'标签 SQL',language:'sql',text:sql}]"/>
  </details>
  <section>
   <div class="rounded-lg bg-slate-50 p-3"><div class="text-11 text-slate-500">来源模型</div><span v-if="!model.length" class="block text-slate-500 mt-1">未开通模型权限</span><button v-else class="cell-link text-sm mt-0.5" @click="emit('open-model',v[3])">{{v[3]||'—'}}</button><div class="text-11 text-slate-400">{{model[M.business]}} › {{model[M.domain]}}</div></div>
  </section>
  <section v-if="model.length"><h3 class="drawer-h">血缘</h3>
   <div class="rounded-xl border border-slate-100 p-4 grid grid-cols-[1fr_auto_1fr_auto_1fr] items-center gap-2">
    <div class="space-y-1.5"><div class="text-10 text-slate-400">引用字段</div><div v-for="f in fields" :key="f" class="text-11 font-mono px-2 py-1.5 rounded-lg bg-indigo-50 text-indigo-700 truncate">{{f}}</div><div v-if="!fields.length" class="text-11 text-slate-400">引用其他标签</div></div>
    <i aria-hidden="true" class="fa-solid fa-arrow-right text-slate-300 text-xs"></i>
    <div class="rounded-xl bg-brand-500 text-white px-2 py-3 text-center shadow-md shadow-brand-500/30"><i aria-hidden="true" class="fa-solid fa-tag text-xs"></i><div class="text-xs font-semibold mt-1">{{v[0]}}</div></div>
    <i aria-hidden="true" class="fa-solid fa-arrow-right text-slate-300 text-xs"></i>
    <div class="space-y-1.5"><div class="text-10 text-slate-400">下游引用</div>
     <div v-for="item in consumers" :key="item" class="text-11 px-2 py-1.5 rounded-lg bg-emerald-50 text-emerald-700 truncate">API · {{item}}</div>
     <span v-if="!consumers.length" class="text-xs text-slate-400">暂无可见 API 引用</span>
    </div>
   </div>
  </section>
 </div>
 <template #footer>
  <a v-if="!model.length && mayApply()" href="#/apply" class="minor" @click="ui.asset=v[3]">申请模型权限</a>
  <template v-if="model.length">
  <button v-for="[label,to] in flow[v[6]]||[]" :key="label" :class="to==='已停用'?'minor !text-coral-500':'primary'" @click="change(to)">{{label}}</button>
  <button v-if="v[6]==='已发布' && canModule('PDQ')" class="minor" @click="analyse">用标签分析</button>
  <button v-if="v[6]==='已发布' && canCreateApi()" class="minor" @click="startFlow('new',{source:'标签',name:v[0]+' 接口',asset:v[0]})">创建 API</button>
  <button class="minor ml-auto" @click="edit">编辑定义</button>
  </template>
 </template>
</Drawer>
<TagEditor v-if="editing" :name="v[0]" @close="editing=false"/>
</template>
