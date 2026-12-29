<!--
[INPUT]: 标签查看与来源模型授权相互独立。CodeBlock 渲染代码。标签名称；已授权标签列表与 mock/catalog 的引用字段。
[OUTPUT]: 标签详情抽屉：「编辑定义」就地弹出 TagEditor；来源模型异常时顶部提示暂停计算原因；口径、计算规则、引用字段、血缘、版本记录；按状态提供提交审核 / 发布 / 停用 / 重新启用，以及用标签分析、创建 API、编辑定义。
[POS]: 标签目录、标签定义、模型详情和数据资产点击标签时打开；标签状态变更（原生命周期）在这里完成。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import CodeBlock from '../../components/editor/CodeBlock.vue'
import {computed,ref} from 'vue'
import {commit} from '../../store/ledger'
import TagEditor from './TagEditor.vue'
import {tags,tagFields,modelRow,M,tagIssue} from '../../mock/catalog'
import {canModule,mayApply} from '../../store/identity'
import {ui,go,startFlow} from '../../store/workspace'
const props=defineProps({name:String})
const emit=defineEmits(['close','open-model'])
const issue=computed(()=>tagIssue(props.name))
const row=computed(()=>tags().find(r=>r.values[0]===props.name))
const v=computed(()=>row.value?.values||[props.name,'','','','','',''])
const model=computed(()=>modelRow(v.value[3])?.values||[])
const fields=computed(()=>tagFields(props.name))
const version=computed(()=>row.value?.id===1?'v3':'v1')
const owner=computed(()=>row.value?.id===1?'王振宇':'林晓')
const sql=computed(()=>{
 const t=model.value[M.table]||'model'
 const f=fields.value
 return {统计:`SUM(o.${f[0]||'value'})\nFROM  ${t} o\nWHERE o.pay_status = 'SUCCESS'`,组合:'[支付金额合计] / NULLIF([支付人数], 0)',规则:`CASE WHEN o.${f[0]||'value'} >= 1000 THEN 1 ELSE 0 END\nFROM  ${t} o`,基础:`o.${f[0]||'value'}\nFROM  ${t} o`,SQL:`SELECT COUNT(DISTINCT member_id)\nFROM  ${t}\nWHERE DATEDIFF(pay_time, first_pay_time) BETWEEN 1 AND 30`}[v.value[2]]||v.value[5]
})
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
 <template #meta><span class="pill">{{v[2]}}标签</span><span class="pill !bg-slate-100 !text-slate-600">{{v[4]}}</span><span class="pill !bg-slate-100 !text-slate-600">{{version}}</span><StatusTag :text="v[6]"/><UserCell :name="owner"/></template>
 <div class="space-y-5">
  <p v-if="issue && model.length" id="tag-issue" class="rounded-lg border border-rose-200 bg-rose-50/70 px-3 py-2 text-xs text-rose-700"><i aria-hidden="true" class="fa-solid fa-triangle-exclamation mr-1"></i>{{issue}}<button class="ml-2 underline" @click="emit('open-model',v[3])">查看来源模型</button></p>
  <section><h3 class="drawer-h">业务口径</h3><p class="text-slate-700 leading-relaxed">{{v[5]}}<template v-if="v[0]==='支付金额合计'">。统计周期内<b>支付成功订单</b>的实付金额合计，不含退款冲减；支付成功为固定口径，PDQ 查询与 PDD 接口均不可通过参数修改。</template></p></section>
  <section v-if="model.length"><h3 class="drawer-h">计算规则</h3><CodeBlock class="sql-block !text-xs" :text="sql"/></section>
  <section class="grid grid-cols-2 gap-3">
   <div class="rounded-lg bg-slate-50 p-3"><div class="text-11 text-slate-500">来源模型</div><span v-if="!model.length" class="block text-slate-500 mt-1">未开通模型权限</span><button v-else class="cell-link text-sm mt-0.5" @click="emit('open-model',v[3])">{{v[3]||'—'}}</button><div class="text-11 text-slate-400">{{model[M.business]}} › {{model[M.domain]}}</div></div>
   <div class="rounded-lg bg-slate-50 p-3"><div class="text-11 text-slate-500">更新周期</div><div class="text-sm font-medium text-slate-800 mt-0.5">每日 06:00 · 增量</div><div class="text-11 text-slate-400">在「标签计算」查看执行日志</div></div>
  </section>
  <section v-if="model.length"><h3 class="drawer-h">血缘</h3>
   <div class="rounded-xl border border-slate-100 p-4 grid grid-cols-[1fr_auto_1fr_auto_1fr] items-center gap-2">
    <div class="space-y-1.5"><div class="text-10 text-slate-400">引用字段</div><div v-for="f in fields" :key="f" class="text-11 font-mono px-2 py-1.5 rounded-lg bg-indigo-50 text-indigo-700 truncate">{{f}}</div><div v-if="!fields.length" class="text-11 text-slate-400">引用其他标签</div></div>
    <i aria-hidden="true" class="fa-solid fa-arrow-right text-slate-300 text-xs"></i>
    <div class="rounded-xl bg-brand-500 text-white px-2 py-3 text-center shadow-md shadow-brand-500/30"><i aria-hidden="true" class="fa-solid fa-tag text-xs"></i><div class="text-xs font-semibold mt-1">{{v[0]}}</div><div class="text-10 text-white/70">{{version}}</div></div>
    <i aria-hidden="true" class="fa-solid fa-arrow-right text-slate-300 text-xs"></i>
    <div class="space-y-1.5"><div class="text-10 text-slate-400">下游引用</div>
     <div v-if="v[0]!=='客单价'&&/金额|人数/.test(v[0])" class="text-11 px-2 py-1.5 rounded-lg bg-aqua-50 text-aqua-500 truncate"><i aria-hidden="true" class="fa-solid fa-tag mr-1"></i>客单价</div>
     <div class="text-11 px-2 py-1.5 rounded-lg bg-sky-50 text-sky-700 truncate"><i aria-hidden="true" class="fa-solid fa-magnifying-glass-chart mr-1"></i>查询方案 ×{{row?.id===1?14:2}}</div>
     <div v-if="v[6]==='已发布'" class="text-11 px-2 py-1.5 rounded-lg bg-emerald-50 text-emerald-700 truncate"><i aria-hidden="true" class="fa-solid fa-plug mr-1"></i>API ×{{row?.id===1?2:1}}</div>
    </div>
   </div>
  </section>
  <section><h3 class="drawer-h">版本记录</h3>
   <ul class="space-y-2 text-xs">
    <li class="flex items-center gap-2"><span class="w-2 h-2 rounded-full bg-emerald-500"></span><span class="font-mono text-slate-700">{{version}}</span><span class="text-slate-500 truncate">{{row?.id===1?'剔除退款冲减订单':'首次发布'}} · {{owner}}</span><span class="ml-auto text-slate-400">06-17</span></li>
    <li v-if="row?.id===1" class="flex items-center gap-2"><span class="w-2 h-2 rounded-full bg-slate-300"></span><span class="font-mono text-slate-700">v2</span><span class="text-slate-500 truncate">时间口径改为支付时间</span><span class="ml-auto text-slate-400">05-20</span></li>
   </ul>
  </section>
 </div>
 <template #footer>
  <a v-if="!model.length && mayApply()" href="#/apply" class="minor" @click="ui.asset=v[3]">申请模型权限</a>
  <template v-if="model.length">
  <button v-for="[label,to] in flow[v[6]]||[]" :key="label" :class="to==='已停用'?'minor !text-coral-500':'primary'" @click="change(to)">{{label}}</button>
  <button v-if="v[6]==='已发布' && canModule('PDQ')" class="minor" @click="analyse">用标签分析</button>
  <button v-if="v[6]==='已发布' && canModule('PDD')" class="minor" @click="startFlow('new',{source:'标签',name:v[0]+' 接口',asset:v[0]})">创建 API</button>
  <button class="minor ml-auto" @click="edit">编辑定义</button>
  </template>
 </template>
</Drawer>
<TagEditor v-if="editing" :name="v[0]" @close="editing=false"/>
</template>
