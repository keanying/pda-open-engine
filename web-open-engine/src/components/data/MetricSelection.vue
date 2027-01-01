<!--
[INPUT]: groupsOnly 只配置输出分组，普通 API 另行映射动态参数。由指标选择栏确定的已选指标、已确认本体、指标依赖、上次冻结的版本、当前查询草稿和共同维度。
[OUTPUT]: 按已选指标配置分组与筛选。按共同粒度提示时间筛选和分组，区分层级筛选与普通分组。按需展开公式和映射路径，保留不兼容条件。
[POS]: PDQ 查询、PDT 计算任务和 PDD 发布共用。只编辑当前弹窗草稿。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed} from 'vue'
import {labels} from '../../store/catalog.js'
import {periods,timeLimit,periodOptions,samplePeriod} from './ontology.js'
const props=defineProps({groupsOnly:Boolean,draft:Object,keys:Array,concepts:{type:Object,default:()=>({})},conflicts:Array,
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
const name=k=>labels.find(([,c])=>c===k)?.[0]||k
const invalid=computed(()=>props.draft.group.filter(k=>!props.keys.includes(k)))
function addFilter(){
  const key=filterable.value.find(k=>!props.draft.filters.some(f=>f.key===k))
  if(key)props.draft.filters.push({key,value:''})
}
</script>
<template>
 <div v-if="draft.metrics.length" class="metric-conditions">
   <slot/>
   <template v-if="!selection||keys.length||invalid.length||conflicts?.length">
   <div class="flex flex-wrap gap-2 items-center">
    <strong>{{selection?'附加分组':'结果分组'}}</strong>
    <InfoTip text="仅显示所有指标均支持的额外维度。每层都从明细重算去重计数和均值。"/>
    <span v-if="!draft.group.length" class="quiet">{{selection?'按所选层级汇总':'总计一行'}}</span>
   </div>
   <div class="flex flex-wrap gap-4 items-center">
    <div v-for="k in keys" :key="k" class="flex flex-wrap gap-2 items-center">
     <label class="inline-flex gap-2 items-center break-all"><input v-model="draft.group" type="checkbox" :value="k" :aria-label="display(k)">{{concept(k)?.name||display(k)}}</label>
     <InfoTip v-if="concept(k)" :text="k+' · '+concept(k).meaning+' · '+concept(k).space+' · v'+concepts[k].revision"/>
     <select v-if="draft.group.includes(k)&&(!concept(k)||concept(k).kind==='time')" v-choice class="field !w-36" :aria-label="k+' 时间粒度'" :value="draft.periods[k]||''" @change="draft.periods[k]=$event.target.value">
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
   <template v-if="!groupsOnly">
   <div class="flex flex-wrap items-center gap-2">
    <strong>固定筛选</strong>
    <InfoTip text="已声明粒度的时间概念按共同周期筛选，其他字段按原值筛选。每行一个值，不同维度需同时满足。"/>
    <button type="button" class="op ml-auto" :disabled="!filterable.some(k=>!draft.filters.some(f=>f.key===k))" @click="addFilter"><i aria-hidden="true" class="fa-solid fa-plus"></i> 添加筛选</button>
   </div>
   <div v-for="(f,i) in draft.filters" :key="i" class="flex flex-wrap gap-2 items-center">
    <div class="max-w-full min-w-32"><select v-model="f.key" v-choice class="field" aria-label="筛选维度">
     <option v-if="!filterable.includes(f.key)" :value="f.key">{{f.key}}（不兼容）</option>
     <option v-for="k in filterable" :key="k" :value="k">{{display(k)}}</option></select></div>
    <textarea v-model="f.value" rows="1" class="field flex-1 min-w-36 !h-auto" aria-label="筛选值" :placeholder="filterHint(f.key)"></textarea>
    <button type="button" class="op" @click="draft.filters.splice(i,1)">移除</button>
   </div>
   </template>
   <details v-if="dependencies?.length" class="plan-details">
    <summary class="cursor-pointer">查看计算口径</summary>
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
 </div>
</template>

<style scoped>
.metric-conditions{display:flex;flex-direction:column;gap:13px;min-width:0}
.quiet{color:var(--metric-muted);font-size:12px}
.plan-details{font-size:12px;color:#4b5970}
summary{color:var(--metric-muted);width:fit-content}
summary:hover{color:var(--metric-accent)}
textarea{min-height:34px;resize:vertical}
</style>
