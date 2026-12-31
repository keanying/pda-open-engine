<!--
[INPUT]: 已登记指标、当前查询草稿、各模型的共同维度。
[OUTPUT]: 选择输出列、时间粒度与固定筛选。切换指标时保留不兼容条件供用户确认。
[POS]: PDQ 查询、PDT 计算任务和 PDD 发布共用。只编辑当前弹窗草稿。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref} from 'vue'
import {labels} from '../../store/catalog.js'
const props=defineProps({book:Object,draft:Object,keys:Array})
const keywords=ref('')
const name=k=>labels.find(([,c])=>c===k)?.[0]||k
const visible=computed(()=>props.book.metrics.filter(m=>(name(m.code)+' '+m.code+' '+(m.body.model||'')).toLowerCase().includes(keywords.value.trim().toLowerCase())))
const absent=computed(()=>props.draft.metrics.filter(code=>!props.book.metrics.some(m=>m.code===code)))
const invalid=computed(()=>props.draft.group.filter(k=>!props.keys.includes(k)))
function addFilter(){
  const key=props.keys.find(k=>!props.draft.filters.some(f=>f.key===k))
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
     <code class="block text-xs truncate text-slate-500" :title="m.code">{{m.code}} · {{m.body.model||'组合公式'}}</code>
    </span>
   </label>
   <span v-if="!visible.length" class="col-span-full text-slate-500 text-center py-3">{{book.metrics.length?'未找到匹配的指标':'暂无指标，请先在标签中心登记并申请权限。'}}</span>
  </div>
  <button v-for="k in absent" :key="k" type="button" class="op-danger" @click="draft.metrics.splice(draft.metrics.indexOf(k),1)">移除不可用指标 {{k}}</button>
  <template v-if="draft.metrics.length">
   <div class="flex flex-wrap gap-2 items-center">
    <strong>结果分组</strong>
    <InfoTip text="仅显示所有指标均支持的维度。勾选顺序就是输出顺序。不选分组时从明细重算总值，去重计数和均值不会累加。"/>
    <span class="text-xs text-slate-500">{{draft.group.length?'按 '+draft.group.join(' × ')+' 分组':'总计一行'}}</span>
   </div>
   <div class="flex flex-wrap gap-3 items-center">
    <div v-for="k in keys" :key="k" class="flex gap-2 items-center">
     <label class="inline-flex gap-1.5 items-center break-all"><input v-model="draft.group" type="checkbox" :value="k">{{k}}</label>
     <select v-if="draft.group.includes(k)" v-choice class="field !w-28" :aria-label="k+' 时间粒度'" :value="draft.periods[k]||''" @change="draft.periods[k]=$event.target.value">
      <option value="">原值</option><option value="day">按日</option><option value="month">按月</option><option value="year">按年</option>
     </select>
    </div>
    <span v-if="!keys.length" class="text-xs text-amber-700">没有共同维度。仅可计算总值，或调整所选指标。</span>
    <button v-for="k in invalid" :key="k" type="button" class="op-danger" @click="draft.group.splice(draft.group.indexOf(k),1)">移除不兼容维度 {{k}}</button>
   </div>
   <div class="flex flex-wrap items-center gap-2">
    <strong>固定筛选</strong>
    <InfoTip text="按原始字段筛选后再聚合。每行输入一个可选值，不同维度需同时满足。"/>
    <button type="button" class="minor ml-auto" :disabled="!keys.some(k=>!draft.filters.some(f=>f.key===k))" @click="addFilter">添加筛选</button>
   </div>
   <div v-for="(f,i) in draft.filters" :key="i" class="flex flex-wrap gap-2 items-center">
    <div class="max-w-full min-w-32"><select v-model="f.key" v-choice class="field" aria-label="筛选维度">
     <option v-if="!keys.includes(f.key)" :value="f.key">{{f.key}}（不兼容）</option>
     <option v-for="k in keys" :key="k">{{k}}</option></select></div>
    <textarea v-model="f.value" rows="2" class="field flex-1 min-w-36" aria-label="筛选值" placeholder="每行一个值"></textarea>
    <button type="button" class="op" @click="draft.filters.splice(i,1)">移除</button>
   </div>
  </template>
 </div>
</template>
