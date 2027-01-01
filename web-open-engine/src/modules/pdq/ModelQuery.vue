<!--
[INPUT]: PDQ 查询选项中的授权模型与分享标识、当前选择和 modelQuery 生成的语句。
[OUTPUT]: 选择返回字段、筛选条件与排序。预览高亮 SQL。运行和另存 SQL 由父页触发。
[POS]: 与 SQL 编辑器共享查询输出。模型选择只保留在当前页面，不改动原文件。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, watch } from 'vue'
import { chooseModel, operators, isUnary } from './modelQuery.js'
import CodeSample from '../../components/data/CodeSample.vue'

const props = defineProps({ models: Object, plan: Object })
const emit = defineEmits(['run'])
const draft = defineModel({ required: true })
const keyword = ref('')
const fields = computed(() => props.models[draft.value.code]?.fields || [])
const visible = computed(() => fields.value.filter(f => f.toLowerCase().includes(keyword.value.trim().toLowerCase())))
watch(() => draft.value.selected, selected => {
  if (!selected.includes(draft.value.order)) draft.value.order = ''
})
function switchModel(event) {
  keyword.value = ''
  draft.value = chooseModel(event.target.value, props.models)
}
function addFilter() {
  draft.value.filters.push({field: fields.value[0], op: '=', type: 'text', value: ''})
}
</script>
<template>
 <div class="model-builder" @keydown.ctrl.enter.stop.prevent="emit('run')" @keydown.meta.enter.stop.prevent="emit('run')">
  <section class="projection">
   <label>数据模型
    <select class="field w-full mt-1" :value="draft.code" @change="switchModel">
     <option v-for="(model,code) of models" :value="code" :key="code">{{model.name}} · {{code}}{{model.shared?' · 已分享':''}}</option>
    </select>
   </label>
   <div class="flex items-center gap-2 mt-4">
    <span class="font-medium">返回字段</span><small class="text-slate-500">{{ draft.selected.length }} / {{ fields.length }}</small>
    <button type="button" class="op ml-auto" @click="draft.selected=draft.selected.length?[]:fields.slice(0,128)">{{draft.selected.length?'清空':'全选'}}</button>
   </div>
   <input v-if="fields.length>8" v-model="keyword" class="field w-full mt-2" aria-label="搜索返回字段" placeholder="搜索字段"/>
   <div class="fields" role="group" aria-label="返回字段">
    <label v-for="field of visible" :key="field" class="flex items-center gap-2 min-w-0">
     <input v-model="draft.selected" type="checkbox" :value="field" :disabled="draft.selected.length>=128&&!draft.selected.includes(field)">
     <span class="truncate font-mono" :title="field">{{field}}</span>
    </label>
    <p v-if="!visible.length" class="text-slate-500 text-xs">没有匹配的字段</p>
   </div>
  </section>
  <section class="min-w-0">
   <div class="flex items-center gap-2">
    <span class="font-medium">筛选条件</span>
    <small v-if="draft.filters.length>1" class="text-slate-500">同时满足</small>
    <button class="op ml-auto" type="button" :disabled="draft.filters.length>=16" @click="addFilter"><i class="fa-solid fa-plus" aria-hidden="true"></i>添加条件</button>
   </div>
   <p v-if="!draft.filters.length" class="text-slate-500 text-xs py-2">查询授权范围内的全部记录</p>
   <div class="filter-row" v-for="(rule,i) of draft.filters" :key="i">
    <select class="field" v-model="rule.field" :aria-label="'筛选字段 '+(i+1)">
     <option v-for="f of fields" :key="f" :value="f">{{f}}</option>
    </select>
    <select class="field" v-model="rule.op" :aria-label="'运算符 '+(i+1)">
     <option v-for="op of operators" :key="op">{{op}}</option>
    </select>
    <div class="flex items-center gap-1">
     <template v-if="!isUnary(rule.op)">
      <select v-if="rule.op!=='LIKE'" class="field value-type" v-model="rule.type" :aria-label="'值类型 '+(i+1)">
       <option value="text">文本</option><option value="number">数字</option>
      </select>
      <input class="field flex-1" v-model="rule.value" :aria-label="'筛选值 '+(i+1)" :placeholder="rule.op==='LIKE'?'如 贵%':'输入值'"/>
     </template>
    </div>
    <button type="button" class="op-icon" :aria-label="'移除条件 '+(i+1)" @click="draft.filters.splice(i,1)"><i aria-hidden="true" class="fa-solid fa-xmark"></i></button>
   </div>
   <div class="order-line mt-4 mb-3">
    <label for="model-order" class="font-medium">排序</label>
    <select id="model-order" class="field" v-model="draft.order">
     <option value="">默认顺序</option>
     <option v-for="f of draft.selected" :key="f">{{f}}</option>
    </select>
    <select v-if="draft.order" class="field" v-model="draft.desc" aria-label="排序方向">
     <option :value="false">升序</option><option :value="true">降序</option>
    </select>
   </div>
   <p v-if="plan.error" role="status" class="text-amber-700 text-xs">{{plan.error}}</p>
   <CodeSample v-else label="模型查询预览" :items="[{name:'生成的 SQL',language:'sql',text:plan.sql}]"/>
  </section>
 </div>
</template>
<style scoped>
.model-builder{display:grid;grid-template-columns:minmax(13rem,30%) minmax(0,1fr);gap:1.25rem;align-items:start;padding:.5rem .5rem 1rem;overflow:auto;min-height:0;font-size:.875rem}
.projection{border-right:1px solid #e2e8f0;padding-right:1rem;min-width:0}
.fields{display:grid;gap:.65rem;margin-top:.7rem}
.field{min-width:0;max-width:100%}
.order-line{display:flex;align-items:center;gap:.6rem}
.order-line select{width:auto;min-width:0;max-width:48%}
.order-line label{flex:none}
.order-line select:last-of-type:not(#model-order){max-width:34%}
.filter-row{display:grid;grid-template-columns:minmax(5em,1fr) minmax(5em,8rem) minmax(10em,1.6fr) auto;align-items:center;gap:.4rem;margin-top:.5rem}
.value-type{width:5rem;flex-shrink:0}
@container query-editor (max-width: 48rem){
 .model-builder{grid-template-columns:minmax(0,1fr);gap:1rem}
 .projection{padding-right:0;border-right:none}
 .fields{grid-template-columns:repeat(auto-fill,minmax(min(10rem,100%),1fr));max-height:10rem;overflow:auto}
}
@container query-editor (max-width: 32rem){
 .filter-row{grid-template-columns:minmax(0,1fr) minmax(0,1fr) auto}
 .filter-row div{grid-column:1/3;grid-row:2}
 .filter-row button{grid-column:3;grid-row:1}
}
</style>
