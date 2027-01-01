<!--
[INPUT]: 已确认本体、指标依赖、上次冻结的版本、当前查询草稿和共同维度。
[OUTPUT]: 选择指标、分组与筛选。按共同粒度提示时间筛选和分组，区分层级筛选与普通分组。按需展开公式和映射路径，保留不兼容条件。
[POS]: PDQ 查询、PDT 计算任务和 PDD 发布共用。只编辑当前弹窗草稿。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref} from 'vue'
import {labels} from '../../store/catalog.js'
import {periods,timeLimit,periodOptions,samplePeriod} from './ontology.js'
const props=defineProps({book:Object,draft:Object,keys:Array,concepts:{type:Object,default:()=>({})},conflicts:Array,
  dependencies:Array,selectedConcepts:Array,previous:Object,hasHierarchy:Boolean,selection:Object,filterKeys:Array})
const concept=key=>Object.hasOwn(props.concepts,key)?props.concepts[key].body:null
const limit=key=>timeLimit(concept(key))
const options=key=>periodOptions(limit(key))
const unsupported=key=>props.draft.periods[key]&&!options(key).some(([k])=>k===props.draft.periods[key])
function filterHint(key){
  const grain=limit(key)
  if(!grain)return '每行一个值'
  const selected=props.draft.group.includes(key)&&props.draft.periods[key]
  return '按'+periods[selected||grain]+'筛选，每行一个值，如 '+samplePeriod(selected||grain)
}
const filterable=computed(()=>props.filterKeys||props.keys)
const display=key=>concept(key)?concept(key).name+' · '+key:props.selection?.levels?.find(l=>l.code===key)?.name||key
const previousVersion=k=>Object.hasOwn(props.previous||{},k)?props.previous[k]:null
const keywords=ref('')
const name=k=>labels.find(([,c])=>c===k)?.[0]||k
const visible=computed(()=>props.book.metrics.filter(m=>(name(m.code)+' '+m.code+' '+(m.body.model||'')).toLowerCase().includes(keywords.value.trim().toLowerCase())))
const absent=computed(()=>props.draft.metrics.filter(code=>!props.book.metrics.some(m=>m.code===code)))
const invalid=computed(()=>props.draft.group.filter(k=>!props.keys.includes(k)))
function addFilter(){
  const key=filterable.value.find(k=>!props.draft.filters.some(f=>f.key===k))
  if(key)props.draft.filters.push({key,value:''})
}
</script>
<template>
 <div class="space-y-3 min-w-0">
  <div class="flex flex-wrap gap-2 items-center">
   <strong>输出指标</strong><span class="text-xs text-slate-500">已选 {{draft.metrics.length}} 项</span>
   <input v-model="keywords" type="search" aria-label="查找指标" class="field !w-56 ml-auto max-w-full" placeholder="搜索名称、编码或模型">
  </div>
  <div class="grid sm:grid-cols-2 lg:grid-cols-3 gap-2 max-h-52 overflow-auto">
   <label v-for="m in visible" :key="m.code" class="flex min-w-0 gap-2 border rounded-md p-2 items-center cursor-pointer" :class="draft.metrics.includes(m.code)?'bg-brand-50 border-brand-300':'border-slate-200'">
    <input v-model="draft.metrics" type="checkbox" :value="m.code" :aria-label="name(m.code)">
    <span class="min-w-0">
     <span class="block truncate" :title="name(m.code)">{{name(m.code)}} <span class="text-xs text-slate-400">v{{m.revision}}</span></span>
     <code class="block text-xs truncate text-slate-500" :title="m.code">{{m.code}} · {{m.body.model||'组合公式'}} {{m.body.unit||''}}</code>
    </span>
   </label>
   <span v-if="!visible.length" class="col-span-full text-slate-500 text-center py-3">{{book.metrics.length?'未找到匹配的指标':'暂无指标，请先在标签中心登记并申请权限。'}}</span>
  </div>
  <button v-for="k in absent" :key="k" type="button" class="op-danger" @click="draft.metrics.splice(draft.metrics.indexOf(k),1)">移除不可用指标 {{k}}</button>
  <template v-if="draft.metrics.length">
   <slot/>
   <template v-if="!selection||keys.length||invalid.length||conflicts?.length">
   <div class="flex flex-wrap gap-2 items-center">
    <strong>{{selection?'附加分组':'结果分组'}}</strong>
    <InfoTip text="仅显示所有指标均支持的额外维度。每层都从明细重算去重计数和均值。"/>
    <span class="text-xs text-slate-500">{{draft.group.length?'按 '+draft.group.join(' × ')+' 分组':selection?'按所选层级汇总':'总计一行'}}</span>
   </div>
   <div class="flex flex-wrap gap-3 items-center">
    <div v-for="k in keys" :key="k" class="flex flex-wrap gap-2 items-center">
     <label class="inline-flex gap-1.5 items-center break-all"><input v-model="draft.group" type="checkbox" :value="k">{{display(k)}}</label>
     <InfoTip v-if="concept(k)" :text="concept(k).meaning+' · '+concept(k).space+' · v'+concepts[k].revision"/>
     <select v-if="draft.group.includes(k)&&(!concept(k)||concept(k).kind==='time')" v-choice class="field !w-28" :aria-label="k+' 时间粒度'" :value="draft.periods[k]||''" @change="draft.periods[k]=$event.target.value">
      <option v-if="unsupported(k)" :value="draft.periods[k]" disabled>请调整粒度</option>
      <option value="">{{limit(k)?'自动 · 按'+periods[limit(k)]:'原值'}}</option>
      <option v-for="[value,title] in options(k)" :key="value" :value="value">按{{title}}</option>
     </select>
     <button v-else-if="draft.group.includes(k)&&draft.periods[k]" type="button" class="op-danger" @click="delete draft.periods[k]">移除不兼容的时间粒度</button>
     <span v-if="draft.group.includes(k)&&limit(k)" class="text-xs" :class="unsupported(k)?'text-rose-600':'text-slate-500'">
      {{unsupported(k)?'请调整时间粒度，':''}}最细按{{periods[limit(k)]}}统计
     </span>
    </div>
    <span v-if="!keys.length&&!selection" class="text-xs text-amber-700">{{hasHierarchy?'可选择关系层级汇总，留空则计算总值。':'没有共同维度。仅可计算总值，或调整所选指标。'}}</span>
    <span v-if="conflicts?.length" class="text-xs text-amber-700">{{conflicts.join('、')}} 来自不同模型。请在 PDT 确认业务本体映射。</span>
    <button v-for="k in invalid" :key="k" type="button" class="op-danger" @click="draft.group.splice(draft.group.indexOf(k),1)">移除不兼容维度 {{k}}</button>
   </div>
   </template>
   <div class="flex flex-wrap items-center gap-2">
    <strong>固定筛选</strong>
    <InfoTip text="已声明粒度的时间概念按共同周期筛选，其他字段按原值筛选。每行一个值，不同维度需同时满足。"/>
    <button type="button" class="minor ml-auto" :disabled="!filterable.some(k=>!draft.filters.some(f=>f.key===k))" @click="addFilter">添加筛选</button>
   </div>
   <div v-for="(f,i) in draft.filters" :key="i" class="flex flex-wrap gap-2 items-center">
    <div class="max-w-full min-w-32"><select v-model="f.key" v-choice class="field" aria-label="筛选维度">
     <option v-if="!filterable.includes(f.key)" :value="f.key">{{f.key}}（不兼容）</option>
     <option v-for="k in filterable" :key="k" :value="k">{{display(k)}}</option></select></div>
    <textarea v-model="f.value" rows="2" class="field flex-1 min-w-36" aria-label="筛选值" :placeholder="filterHint(f.key)"></textarea>
    <button type="button" class="op" @click="draft.filters.splice(i,1)">移除</button>
   </div>
   <details v-if="dependencies?.length" class="rounded-lg bg-slate-50 px-3 py-2 text-xs text-slate-600">
    <summary class="cursor-pointer font-medium text-brand-700">查看计算口径 · {{dependencies.length}} 个指标及依赖 · {{selectedConcepts.length+(selection?.levels?.length||0)}} 个业务概念</summary>
    <div class="mt-2 divide-y divide-slate-200 break-all">
     <div v-for="m in dependencies" :key="m.code" class="py-2 space-y-1">
      <strong class="text-slate-800">{{name(m.code)}} · {{m.code}} v{{m.revision}}</strong>
      <p v-if="m.body.formula">
       <code>{{m.body.formula.left}} {{m.body.formula.op}} {{m.body.formula.right}}</code>
       <span v-if="m.body.formula.zeroMissing"> · 仅一侧缺行时按零计算</span>
      </p>
      <template v-else>
       <p><code>{{m.body.aggregate}}({{m.body.model}}.{{m.body.field}})</code> {{m.body.unit||''}}</p>
       <p v-if="m.body.filters?.length">固定条件 · {{m.body.filters.map(f=>f.field+' '+f.op+' '+JSON.stringify(f.value)).join(' AND ')}}</p>
      </template>
     </div>
     <div v-if="selection?.levels" class="py-2 space-y-1">
      <strong>{{selection.name}} · {{selection.code}} v{{selection.revision}}</strong>
      <p v-for="(l,i) in selection.levels.slice(0,-1)" :key="l.code">{{l.name}} → {{selection.levels[i+1].name}}　<code>{{l.via.model}}（{{l.via.from}} → {{l.via.to}}）</code></p>
     </div>
     <div v-for="m in selectedConcepts" :key="'concept:'+m.code" class="py-2 space-y-1">
      <strong class="text-slate-800">{{m.body.name}} · {{m.code}}
       <span v-if="previousVersion(m.code)&&previousVersion(m.code)!==m.revision" class="text-amber-700">v{{previousVersion(m.code)}} → </span>v{{m.revision}}
      </strong>
      <p>{{m.body.meaning}}</p>
      <p v-for="b in m.body.bindings" :key="b.model">
       <code>{{b.model}}.{{b.field}}</code><span v-if="b.grain"> · 按{{periods[b.grain]}}</span>
       <span v-if="b.via"> → {{b.via.model}}（{{b.via.from}} → {{b.via.to}}）</span>
       → {{m.body.space}}
      </p>
     </div>
    </div>
   </details>
  </template>
 </div>
</template>
