<!--
[INPUT]: 工作区筛选条件。。v-choice 选择条件关系、字段和运算符。
[OUTPUT]: 编辑条件、逻辑组与字段值。。
[POS]: 模型、可视化和标签模式共用筛选表达式。。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ui} from '../../store/workspace'
const fields={store_id:'门店',city:'城市',channel:'渠道',pay_date:'支付日期',pay_amount:'实付金额'}
const rule=()=>({field:'city',op:'=',value:'上海'})
function add(){ui.filters.push({logic:'AND',rules:[rule()]})}
</script>
<template>
<div class="space-y-3" @click.stop>
 <section v-for="(group,i) in ui.filters" :key="i" class="bg-slate-50 rounded-xl p-3 space-y-2">
  <div class="flex flex-wrap items-center gap-2">
   <select v-choice v-model="group.logic" aria-label="组内关系" class="control"><option value="AND">全部满足</option><option value="OR">任一满足</option></select>
   <button class="minor" @click="group.rules.push(rule())">＋ 添加条件</button>
   <button class="ml-auto text-xs text-rose-600" @click="ui.filters.splice(i,1)">移除条件组</button>
  </div>
  <div v-for="(r,j) in group.rules" :key="j" class="flex flex-wrap gap-2 items-center">
   <select v-choice class="control" aria-label="筛选字段" v-model="r.field"><option v-for="(label,key) in fields" :key="key" :value="key">{{label}}</option></select>
   <select v-choice class="control" aria-label="运算符" v-model="r.op"><option v-for="op in ['=','!=','>','<','>=','<=']" :key="op">{{op}}</option></select>
   <input class="control flex-1 min-w-24" v-model="r.value" aria-label="条件值">
   <button class="text-sm text-rose-600" @click="group.rules.length===1?ui.filters.splice(i,1):group.rules.splice(j,1)">删除</button>
  </div>
 </section>
 <button class="minor" @click="add">＋ 添加条件组</button>
</div>
</template>
