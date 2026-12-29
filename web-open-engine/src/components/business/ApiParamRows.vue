<!--
[INPUT]: ApiEditor 的可编辑参数列表、请求方法、可映射字段和上级路径。SQL 来源不传字段。v-choice 选择参数类型、映射字段和运算符。
[OUTPUT]: 编辑同级参数和数组元素类型，递归展示对象与对象数组的子参数。叶子字段可独立映射。
[POS]: API 请求参数表的业务行。只修改当前表单，保存、校验和示例由上层统一处理。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {reactive} from 'vue'
import {PARAM_TYPES,ITEM_TYPES,isObjectParam,newParam} from '../../mock/apiParams'
const props=defineProps({params:Array,method:String,fields:Array,parent:{type:String,default:''},depth:{type:Number,default:0}})
const folded=reactive(new Set())
const examples={string:'["A", "B"]',number:'[1, 2, 3]',bool:'[true, false]'}
const path=(p,i)=>props.parent+(p.name.trim()||i+1)
const childPrefix=(p,i)=>path(p,i)+(p.type==='array'?'[]':'')+'.'
function changeType(p,type){
 if(type==='array'){
  p.itemType||=p.type==='array'?'string':p.type
  if(p.op!=='!=')p.op='='
 }
 p.type=type
 p.field??=''
 p.op??='='
 if(isObjectParam(p))p.children??=[]
 folded.delete(p)
}
function autoMap(p){
 const name=p.name.trim().replace(/[A-Z]/g,c=>'_'+c.toLowerCase())
 if(props.fields?.includes(name))p.field=name
}
function addChild(p){
 folded.delete(p)
 p.children.push(newParam())
}
</script>
<template>
 <template v-for="(p,i) in params" :key="i">
  <tr class="param-row" :class="{'has-structure':p.type==='array'||p.type==='object','child-row':depth}">
   <td data-label="参数名">
    <div class="flex items-center gap-1" :style="{paddingLeft:Math.min(depth,3)*0.65+'rem'}">
     <i v-if="depth" aria-hidden="true" class="fa-solid fa-turn-up rotate-90 text-10 text-slate-400"></i>
     <input v-model="p.name" class="field font-mono" :placeholder="depth?'子参数名':'参数名'" :aria-label="'参数名 '+parent+(i+1)" :title="path(p,i)" @change="autoMap(p)">
    </div>
   </td>
   <td data-label="类型">
    <select v-choice class="field font-mono" :value="p.type" :aria-label="'参数类型 '+parent+(i+1)" @change="changeType(p,$event.target.value)">
     <option v-for="t in PARAM_TYPES" :key="t">{{t}}</option>
     <template v-if="method==='POST'"><option>array</option><option>object</option></template>
     <option v-else-if="!PARAM_TYPES.includes(p.type)" disabled :value="p.type">{{p.type}} · 需 POST</option>
    </select>
   </td>
   <td data-label="可为空">
    <label class="switch"><input v-model="p.nullable" type="checkbox" :aria-label="'参数 '+path(p,i)+' 可为空'"><span></span></label>
   </td>
   <td v-if="fields" data-label="映射字段" class="mapping">
    <span v-if="isObjectParam(p)" class="text-xs text-slate-400">在子参数中映射</span>
    <div v-else class="flex items-center gap-1.5">
     <select v-choice v-model="p.field" class="field font-mono" :aria-label="'映射字段 '+parent+(i+1)">
      <option value="">不映射</option>
      <option v-if="p.field&&!fields.includes(p.field)" disabled :value="p.field">{{p.field}}（已失效）</option>
      <option v-for="f in fields" :key="f">{{f}}</option>
     </select>
     <select v-choice v-model="p.op" class="field font-mono !w-[6.5rem] shrink-0" :disabled="!p.field" :aria-label="'运算符 '+parent+(i+1)">
      <template v-if="p.type==='array'"><option value="=">IN</option><option value="!=">NOT IN</option></template>
      <template v-else><option v-for="o in ['=','!=','>','>=','<','<=']" :key="o">{{o}}</option></template>
     </select>
    </div>
   </td>
   <td data-label="说明" class="description"><input v-model="p.desc" class="field" placeholder="说明" :aria-label="'参数说明 '+parent+(i+1)"></td>
   <td class="remove"><button type="button" class="op-icon" :aria-label="'删除参数 '+path(p,i)" title="删除参数" @click="params.splice(i,1)"><i aria-hidden="true" class="fa-regular fa-trash-can"></i></button></td>
  </tr>
  <tr v-if="p.type==='array'||p.type==='object'" class="structure">
   <td :colspan="fields?6:5">
    <div class="flex flex-wrap items-center gap-x-3 gap-y-1.5 text-xs text-slate-500" :style="{paddingLeft:Math.min(depth,3)*0.65+'rem'}">
     <label v-if="p.type==='array'" class="flex items-center gap-2">元素类型
      <select v-choice :value="p.itemType||''" class="field font-mono !w-28" :aria-label="path(p,i)+' 元素类型'" @change="p.itemType=$event.target.value;changeType(p,'array')">
       <option v-if="!p.itemType" value="">不限（旧版）</option>
       <option v-for="t in ITEM_TYPES" :key="t">{{t}}</option>
      </select>
     </label>
     <template v-if="isObjectParam(p)">
      <button type="button" class="flex items-center gap-1.5" :aria-expanded="!folded.has(p)" @click="folded.has(p)?folded.delete(p):folded.add(p)">
       <i aria-hidden="true" class="fa-solid fa-chevron-down text-10" :class="{'-rotate-90':folded.has(p)}"></i>
       <code class="break-all">{{childPrefix(p,i).slice(0,-1)}}</code> · {{p.children.length}} 个子参数
      </button>
      <button type="button" class="op" :aria-label="path(p,i)+' 添加子参数'" @click="addChild(p)"><i class="fa-solid fa-plus mr-1" aria-hidden="true"></i>添加子参数</button>
     </template>
     <code v-else-if="examples[p.itemType]" class="text-slate-500">{{examples[p.itemType]}}</code>
    </div>
   </td>
  </tr>
  <ApiParamRows v-if="isObjectParam(p)&&!folded.has(p)" :params="p.children" :fields="fields" :method="method" :parent="childPrefix(p,i)" :depth="depth+1"/>
 </template>
</template>
<style scoped>
.param-row td,.structure td{padding:.6rem .75rem}
.field{margin:0;min-width:0;padding-left:.65rem;padding-right:.45rem}
.has-structure td{border-bottom:0}
.structure td{padding-top:0;white-space:normal}
.child-row,.structure{background:#f8faff}
.child-row td:first-child,.structure td{box-shadow:inset 2px 0 #c7d2fe}
@media(min-width:801px) and (max-width:1023px){
 .param-row td,.structure td{padding:.5rem .35rem}
 .field{font-size:12px;padding-left:.35rem}
 .mapping select:last-child{width:5rem!important}
}
@media(max-width:800px){
 .param-row{display:grid;grid-template-columns:minmax(0,1.2fr) minmax(0,1fr) auto;gap:.65rem;padding:.75rem .5rem;align-items:center;border-top:1px solid #e2e8f0}
 .param-row td,.structure td{display:block;width:auto;padding:0;border:0}
 .param-row td:first-child{box-shadow:none}
 .param-row td[data-label]::before{content:attr(data-label);display:block;margin-bottom:.25rem;font-size:11px;color:#64748b}
 .mapping{grid-column:1/-1}
 .description{grid-column:1/3}
 .remove{justify-self:end;align-self:end}
 .structure td{padding:.5rem}
}
</style>
