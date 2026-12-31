<!--
[INPUT]: InfoTip 展示操作说明。positionPopup 定位 popup-panel 字段浮层。modelServices 提供当前模型的下游服务。模型名称、可选的聚焦字段；mock/catalog 的字段、已有记录、标签与血缘。
[OUTPUT]: 模型内容四个页签：数据阅览（字段列之后附加挂在模型上的标签列，按标签定义用已有记录算出值；列头悬停弹窗展示字段描述和关联标签，来源有变化的列加圆点）、字段（来源新增 / 删除 / 改类型的字段标出，改类型显示原类型）、标签、血缘（可按字段过滤）；可从字段新建标签（TagEditor 弹窗，不跳转）。
[POS]: 标签目录内嵌展示，ModelDetail 抽屉、数据资产与模型管理点击模型时复用。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,watch,nextTick,onMounted,onUnmounted} from 'vue'
import {positionPopup} from '../../components/base/floating'
import {modelRow,modelSpec,tagsOf,fieldTags,tagFields,tagValues,M,UNASSIGNED,modelServices} from '../../mock/catalog'
import TagEditor from './TagEditor.vue'
import {ui,go} from '../../store/workspace'
const props=defineProps({model:String,field:String,tab:{type:String,default:'data'}})
const emit=defineEmits(['open-tag'])
const row=computed(()=>modelRow(props.model)?.values||[])
const spec=computed(()=>modelSpec(props.model))
const tags=computed(()=>tagsOf(props.model))
const current=ref(props.tab),focus=ref(props.field||'')
watch(()=>[props.model,props.field,props.tab],()=>{current.value=props.tab;focus.value=props.field||''})
const tabs=computed(()=>[['data','数据阅览'],['fields','字段 '+spec.value.fields.length],['tags','标签 '+tags.value.length],['lineage','血缘']])
// 新建标签：在弹窗中填写（带上模型和字段），不跳转标签定义页
const editor=ref(null)
function create(field){tip.value=null;editor.value={model:props.model,field:field?.field||''}}
// 数据阅览：挂在模型上的标签作为附加列，按定义用已有记录算出值
const tagCols=computed(()=>tags.value.map(t=>({name:t.values[0],code:t.values[1],values:tagValues(t.values[0],props.model)})).filter(t=>t.values))
defineExpose({create})
function lineage(f){focus.value=f;current.value='lineage'}
const downstream=computed(()=>tags.value.filter(t=>!focus.value||tagFields(t.values[0]).includes(focus.value)))
const services=computed(()=>modelServices(props.model))
// 滚动和聚焦可能在同一帧发生。等列头停稳后再读取位置。
const tip=ref(null),tipEl=ref()
let timer=0
function enter(f,e){
 clearTimeout(timer)
 const anchor=e.currentTarget
 timer=setTimeout(async()=>{
  if(!anchor.matches(':hover,:focus'))return
  tip.value={anchor,f,tags:fieldTags(props.model,f.field)}
  await nextTick()
  position()
 },180)
}
function leave(){clearTimeout(timer);timer=setTimeout(()=>tip.value=null,160)}
function stay(){clearTimeout(timer)}
function position(e){
 if(!tip.value||!tipEl.value)return
 if(e?.type==='scroll'&&tipEl.value.contains(e.target))return
 const {anchor}=tip.value
 const rect=anchor.getBoundingClientRect()
 if(!anchor.matches(':hover,:focus')||rect.bottom<=0||rect.top>=innerHeight||rect.right<=0||rect.left>=innerWidth){
  tip.value=null
  return
 }
 positionPopup(tipEl.value,rect,{gap:6})
}
onMounted(()=>{
 addEventListener('scroll',position,true)
 addEventListener('resize',position)
})
onUnmounted(()=>{
 clearTimeout(timer)
 removeEventListener('scroll',position,true)
 removeEventListener('resize',position)
})
</script>
<template>
<div class="model-view min-w-0">
 <div class="flex flex-wrap items-center gap-2 mb-3">
  <div role="tablist" class="flex gap-1 rounded-lg bg-slate-100 p-1">
   <button v-for="[k,label] in tabs" :key="k" role="tab" :aria-selected="current===k" class="px-3 py-1 rounded-md text-xs" :class="current===k?'bg-white text-brand-600 font-semibold shadow-sm':'text-slate-500 hover:text-slate-800'" @click.stop="current=k">{{label}}</button>
  </div>
  <span v-if="current==='data'" class="text-xs text-slate-400">{{spec.rows.length}} 行<template v-if="tagCols.length"> · 含 {{tagCols.length}} 个标签列</template><InfoTip text="悬停列名查看字段说明。"/></span>
  <slot name="actions"/>
 </div>

 <!-- 数据阅览：每一列是模型字段，基础标签直接对应字段 -->
 <div v-if="current==='data'" class="overflow-x-auto rounded-lg border border-slate-100">
  <table class="semi-table w-full text-sm">
   <thead><tr><th v-for="f in spec.fields" :key="f.field" class="text-left whitespace-nowrap" :class="{'!bg-brand-50':focus===f.field}" tabindex="0" @mouseenter="enter(f,$event)" @mouseleave="leave" @focus="enter(f,$event)" @blur="leave">
    <span class="inline-flex items-center gap-1 cursor-help border-b border-dashed border-slate-300">{{f.cn}}<i v-if="f.tag" aria-hidden="true" class="fa-solid fa-tag text-10 text-brand-500" title="已有基础标签"></i><i v-if="f.change" aria-hidden="true" class="fa-solid fa-circle text-[6px]" :class="f.change==='新增'?'text-emerald-500':'text-rose-500'" :title="'来源字段'+f.change"></i></span>
    <code class="block text-10 font-normal text-slate-400">{{f.field}}</code>
   </th><th v-for="t in tagCols" :key="'t'+t.name" class="tag-col text-left whitespace-nowrap cursor-pointer" :title="'标签 '+t.name+'，点击查看'" @click.stop="emit('open-tag',t.name)">
    <span class="inline-flex items-center gap-1 text-brand-700"><i aria-hidden="true" class="fa-solid fa-tag text-10"></i>{{t.name}}</span><code class="block text-10 font-normal text-brand-400">{{t.code}}</code>
   </th></tr></thead>
   <tbody><tr v-if="!spec.rows.length"><td :colspan="spec.fields.length+tagCols.length||1" class="py-5 text-center text-slate-500">暂无可预览的数据</td></tr><tr v-for="(r,i) in spec.rows" :key="i"><td v-for="(v,j) in r" :key="j" class="whitespace-nowrap" :class="{'font-mono text-xs':/^[A-Z]{1,2}\d/.test(v),'text-right tabular-nums':/^[\d,.]+$/.test(v)}">{{v||'—'}}</td><td v-for="t in tagCols" :key="'t'+t.name" class="tag-col whitespace-nowrap text-right tabular-nums">{{t.values[i]}}</td></tr></tbody>
  </table>
 </div>

 <div v-else-if="current==='fields'" class="overflow-x-auto rounded-lg border border-slate-100">
  <table class="semi-table w-full text-sm">
   <thead><tr><th class="text-left">字段</th><th class="text-left">中文名</th><th class="text-left">类型</th><th class="text-left">说明</th><th class="text-left">关联标签</th><th class="text-right">操作</th></tr></thead>
   <tbody><tr v-for="f in spec.fields" :key="f.field" :class="{'bg-brand-50':focus===f.field}">
    <td class="font-mono text-slate-900" :class="{'line-through !text-slate-400':f.change==='已删除'}">{{f.field}}<span v-if="f.change" class="ml-1 pill no-underline" :class="f.change==='新增'?'!bg-emerald-50 !text-emerald-700':'!bg-rose-50 !text-rose-600'">{{f.change}}</span></td><td class="whitespace-nowrap">{{f.cn}}</td><td><span class="pill font-mono">{{f.type}}</span><span v-if="f.was" class="block text-11 text-slate-400 mt-0.5">原 {{f.was}}</span></td>
    <td class="text-slate-600 min-w-[12rem]">{{f.desc}}</td>
    <td><span v-for="t in fieldTags(model,f.field)" :key="t.id" class="pill mr-1 mb-1 cursor-pointer" @click.stop="emit('open-tag',t.values[0])">{{t.values[0]}}</span><span v-if="!fieldTags(model,f.field).length" class="text-slate-300">—</span></td>
    <td class="text-right whitespace-nowrap"><button class="op" @click.stop="lineage(f.field)">血缘</button><button class="op ml-3" @click.stop="create(f)">新建标签</button></td>
   </tr></tbody>
  </table>
 </div>

 <div v-else-if="current==='tags'">
  <EmptyState v-if="!tags.length" text="这个模型还没有标签" hint="模型的每一列都可以定义为基础标签，也可以按规则、统计、组合或 SQL 定义"><button class="primary" @click.stop="create()"><i aria-hidden="true" class="fa-solid fa-plus text-xs"></i>新建标签</button></EmptyState>
  <div v-else class="overflow-x-auto rounded-lg border border-slate-100">
   <table class="semi-table w-full text-sm">
    <thead><tr><th class="text-left">标签</th><th class="text-left">类型</th><th class="text-left">等级</th><th class="text-left">口径</th><th class="text-left">引用字段</th><th class="text-left">状态</th></tr></thead>
    <tbody><tr v-for="t in tags" :key="t.id" class="cursor-pointer" tabindex="0" @click="emit('open-tag',t.values[0])" @keydown.enter="emit('open-tag',t.values[0])">
     <td><b class="cell-link">{{t.values[0]}}</b><code class="block text-11 text-slate-400">{{t.values[1]}}</code></td>
     <td><span class="pill">{{t.values[2]}}</span></td><td>{{t.values[4]}}</td><td class="text-slate-600">{{t.values[5]}}</td>
     <td class="font-mono text-xs text-slate-500">{{tagFields(t.values[0]).join(', ')||'—'}}</td><td><StatusTag :text="t.values[6]"/></td>
    </tr></tbody>
   </table>
  </div>
 </div>

 <!-- 血缘：数据源表 → 模型字段 → 标签 / 查询方案 / API；点字段只看该字段的影响 -->
 <div v-else class="space-y-3">
  <div class="flex flex-wrap items-center gap-1.5 text-xs">
   <span class="text-slate-400 mr-1">按字段查看</span>
   <button class="chip-btn" :class="{'is-on':!focus}" @click.stop="focus=''">整个模型</button>
   <button v-for="f in spec.fields" :key="f.field" class="chip-btn font-mono" :class="{'is-on':focus===f.field}" @click.stop="focus=f.field">{{f.field}}</button>
  </div>
  <div class="grid gap-3 lg:grid-cols-[1fr_auto_1.2fr_auto_1.2fr] items-start">
   <div class="lineage-col"><div class="lineage-h">上游 · 数据源</div><div class="lineage-node bg-slate-50"><i aria-hidden="true" class="fa-solid fa-database text-slate-400"></i><span><b>{{row[M.source]||'—'}}</b><code class="block text-11 text-slate-400">{{row[M.table]}}</code></span></div></div>
   <i aria-hidden="true" class="fa-solid fa-arrow-right text-slate-300 hidden lg:block mt-10"></i>
   <div class="lineage-col"><div class="lineage-h">模型{{focus?' · 字段':''}}</div>
    <div class="lineage-node bg-brand-500 text-white"><i aria-hidden="true" class="fa-solid fa-table"></i><span><b>{{model}}</b><span class="block text-11 text-white/70">{{row[M.business]||UNASSIGNED}} › {{row[M.domain]||UNASSIGNED}}</span></span></div>
    <div v-if="focus" class="lineage-node bg-brand-50 text-brand-700 font-mono"><i aria-hidden="true" class="fa-solid fa-table-columns"></i>{{focus}}</div>
   </div>
   <i aria-hidden="true" class="fa-solid fa-arrow-right text-slate-300 hidden lg:block mt-10"></i>
   <div class="lineage-col"><div class="lineage-h">下游 · {{downstream.length}} 个标签{{focus?'':'、'+services.length+' 个服务'}}</div>
    <button v-for="t in downstream" :key="t.id" class="lineage-node bg-aqua-50 text-left hover:ring-1 hover:ring-aqua-400" @click.stop="emit('open-tag',t.values[0])"><i aria-hidden="true" class="fa-solid fa-tag text-aqua-500"></i><span><b>{{t.values[0]}}</b><span class="block text-11 text-slate-500">{{t.values[2]}}标签 · {{t.values[6]}}</span></span></button>
    <template v-if="!focus"><div v-for="s in services" :key="s.name" class="lineage-node bg-emerald-50"><i aria-hidden="true" class="fa-solid text-emerald-600" :class="s.kind==='API'?'fa-plug':'fa-magnifying-glass-chart'"></i><span><b>{{s.name}}</b><span class="block text-11 text-slate-500">{{s.detail}}</span></span></div></template>
    <p v-if="!downstream.length&&(focus||!services.length)" class="text-xs text-slate-400 px-1">暂无下游引用，修改不影响其他资产</p>
   </div>
  </div>
  <p v-if="downstream.length" class="text-11 text-amber-700 bg-amber-50 rounded-lg px-3 py-2"><i aria-hidden="true" class="fa-solid fa-circle-info mr-1"></i>变更{{focus?'字段 '+focus:'此模型'}}前将通知 {{downstream.length}} 个标签的负责人</p>
 </div>

 <Teleport to="body">
  <div v-if="tip" ref="tipEl" role="tooltip" class="fixed z-[60] w-[300px] max-w-[calc(100vw-16px)] overflow-auto popup-panel p-4 text-sm" @mouseenter="stay" @mouseleave="leave">
   <div class="flex flex-wrap items-center gap-2"><b class="text-slate-900">{{tip.f.cn}}</b><code class="text-xs text-slate-400">{{tip.f.field}}</code><span class="pill ml-auto font-mono">{{tip.f.type}}</span></div>
   <p class="mt-2 text-slate-600 leading-relaxed">{{tip.f.desc}}</p>
   <div class="mt-3 text-xs"><span class="text-slate-400">关联标签</span>
    <div v-if="tip.tags.length" class="mt-1 flex flex-wrap gap-1"><button v-for="t in tip.tags" :key="t.id" class="pill" @click.stop="tip=null;emit('open-tag',t.values[0])">{{t.values[0]}} · {{t.values[2]}}</button></div>
    <p v-else class="mt-1 text-slate-500">还没有标签引用这个字段</p>
   </div>
   <div class="mt-3 flex gap-2"><button class="minor" @click.stop="lineage(tip.f.field);tip=null">看血缘</button><button class="primary" @click.stop="create(tip.f)"><i aria-hidden="true" class="fa-solid fa-plus text-xs"></i>用此字段新建标签</button></div>
  </div>
 </Teleport>
 <TagEditor v-if="editor" v-bind="editor" @close="editor=null"/>
</div>
</template>
