<!--
[INPUT]: v-model 当前节点（"b:业务域"、"d:数据域" 或 "m:模型"）、是否可编辑、节点计数函数、是否下钻到模型（models）与模型筛选词（filter）；本地业务域 / 数据域 / 模型列表。
[OUTPUT]: 业务域 → 数据域两级树（models 为真时数据域可展开到已确认的模型，点数据域展开并选中第一个模型；filter 只显示命中的模型并自动展开）：折叠、选中、计数；可编辑时支持新建业务域、在业务域下新建数据域（行内输入，回车确认，Esc 取消）和删除（业务域须先清空数据域；删除数据域后其模型回到「未划分」）。
[POS]: 数据领域页管理目录，标签目录页浏览目录；add() 由父组件标题栏的「+」调用。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,nextTick,watch} from 'vue'
import {domainTree,models,modelsIn,M} from '../../mock/catalog'
import {list,commit} from '../../store/ledger'
import {resources} from '../../mock/resources'
const props=defineProps({modelValue:String,editable:Boolean,count:Function,models:Boolean,filter:String,modelCount:Function,mark:Function})
const emit=defineEmits(['update:modelValue'])
const tree=computed(()=>domainTree())
const folded=ref([]),adding=ref(null),draft=ref(''),error=ref(''),input=ref()
const pick=k=>emit('update:modelValue',k)
// 下钻到模型：展开的数据域；选中模型时自动展开它所在的数据域
const opened=ref([])
const q=computed(()=>(props.filter||'').trim().toLowerCase())
const modelsOf=d=>modelsIn(d).filter(m=>!q.value||[m.values[0],m.values[M.table]].join(' ').toLowerCase().includes(q.value))
const domainOf=k=>k?.startsWith('m:')?models().find(m=>m.values[0]===k.slice(2))?.values[M.domain]:k?.startsWith('d:')?k.slice(2):''
watch(()=>props.modelValue,k=>{const d=domainOf(k);if(props.models&&d&&!opened.value.includes(d))opened.value=[...opened.value,d]},{immediate:true})
const isOpen=d=>!!q.value||opened.value.includes(d)
function pickDomain(d){
 if(!props.models)return pick('d:'+d)
 if(isOpen(d)&&domainOf(props.modelValue)===d){opened.value=opened.value.filter(x=>x!==d);return}
 if(!opened.value.includes(d))opened.value=[...opened.value,d]
 const first=modelsOf(d)[0]
 pick(first?'m:'+first.values[0]:'d:'+d)
}
const visibleDomains=b=>q.value?b.children.filter(d=>modelsOf(d.name).length):b.children
const shown=computed(()=>q.value?tree.value.filter(b=>visibleDomains(b).length):tree.value)
const toggle=n=>folded.value=folded.value.includes(n)?folded.value.filter(x=>x!==n):[...folded.value,n]
async function add(business=''){
 adding.value={business};draft.value='';error.value=''
 if(business)folded.value=folded.value.filter(x=>x!==business)
 await nextTick();[].concat(input.value)[0]?.focus()
}
function confirm(){
 const name=draft.value.trim(),b=adding.value.business
 if(!name)return error.value='请输入名称'
 const all=tree.value.flatMap(x=>[x.name,...x.children.map(c=>c.name)])
 if(all.includes(name))return error.value='名称已存在'
 const id=Date.now()
 if(b)commit('domains',{id,values:[name,'D_'+id.toString(36).toUpperCase().slice(-5),b,'林晓','','']})
 else commit('business',{id,values:[name,'B_'+id.toString(36).toUpperCase().slice(-5),'林晓','']})
 adding.value=null;pick((b?'d:':'b:')+name)
}
function blur(){if(!draft.value.trim())adding.value=null}
function remove(node,business){
 if(!business){
  if(node.children.length)return alert(`「${node.name}」下还有 ${node.children.length} 个数据域，请先删除或移走数据域`)
  if(!window.confirm(`删除业务域「${node.name}」？`))return
  commit('business',list('business',resources.business.seed).find(r=>r.id===node.id),true);pick('');return
 }
 const ms=models().filter(m=>m.values[M.domain]===node.name)
 if(!window.confirm(`删除数据域「${node.name}」？${ms.length?`其中 ${ms.length} 个模型将回到「未划分」。`:''}`))return
 for(const m of ms)commit('models',{...m,values:m.values.map((v,i)=>i===M.domain||i===M.business?'':i===M.assign?'未划分':v)})
 commit('domains',list('domains',resources.domains.seed).find(r=>r.id===node.id),true);pick('b:'+business)
}
defineExpose({add})
</script>
<template>
<nav class="-mx-2 space-y-0.5" aria-label="业务域与数据域" @click.stop>
 <template v-for="b in shown" :key="b.id">
  <div class="dir-row group" :class="{on:modelValue==='b:'+b.name}" style="--d:0">
   <button class="dir-caret" :aria-label="(folded.includes(b.name)?'展开':'折叠')+' '+b.name" :aria-expanded="!folded.includes(b.name)" @click="toggle(b.name)"><i aria-hidden="true" class="fa-solid fa-caret-right transition-transform" :class="{'rotate-90':!folded.includes(b.name)}"></i></button>
   <button class="dir-name font-medium" @click="pick('b:'+b.name)"><i aria-hidden="true" class="fa-solid fa-briefcase text-brand-500"></i><span class="truncate">{{b.name}}</span></button>
   <small :class="{'group-hover:hidden group-focus-within:hidden':editable}">{{count?count('b',b):b.children.length}}</small>
   <span v-if="editable" class="dir-ops">
    <button class="op-icon" :title="'在「'+b.name+'」下新建数据域'" :aria-label="'新建数据域 '+b.name" @click="add(b.name)"><i aria-hidden="true" class="fa-solid fa-plus"></i></button>
    <button class="op-icon hover:!text-coral-500" :title="'删除业务域 '+b.name" :aria-label="'删除业务域 '+b.name" @click="remove(b)"><i aria-hidden="true" class="fa-regular fa-trash-can"></i></button>
   </span>
  </div>
  <template v-if="!folded.includes(b.name)||q">
   <template v-for="d in visibleDomains(b)" :key="d.id">
   <div class="dir-row group" :class="{on:modelValue==='d:'+d.name,'is-path':models&&domainOf(modelValue)===d.name&&modelValue!=='d:'+d.name}" style="--d:1">
    <button v-if="models" class="dir-caret" :aria-label="(isOpen(d.name)?'折叠':'展开')+' '+d.name" :aria-expanded="isOpen(d.name)" @click="opened=isOpen(d.name)?opened.filter(x=>x!==d.name):[...opened,d.name]"><i aria-hidden="true" class="fa-solid fa-caret-right transition-transform" :class="{'rotate-90':isOpen(d.name)}"></i></button>
    <span v-else class="dir-caret"></span>
    <button class="dir-name" @click="pickDomain(d.name)"><i aria-hidden="true" :class="(models?isOpen(d.name):modelValue==='d:'+d.name)?'fa-solid fa-folder-open':'fa-regular fa-folder'"></i><span class="truncate">{{d.name}}</span></button>
    <small :class="{'group-hover:hidden group-focus-within:hidden':editable}">{{count?count('d',d):''}}</small>
    <span v-if="editable" class="dir-ops"><button class="op-icon hover:!text-coral-500" :title="'删除数据域 '+d.name" :aria-label="'删除数据域 '+d.name" @click="remove(d,b.name)"><i aria-hidden="true" class="fa-regular fa-trash-can"></i></button></span>
   </div>
   <template v-if="models&&isOpen(d.name)">
    <div v-for="m in modelsOf(d.name)" :key="m.id" class="dir-row" :class="{on:modelValue==='m:'+m.values[0]}" style="--d:2">
     <span class="dir-caret"></span>
     <button class="dir-name" :title="m.values[0]+' · '+m.values[M.table]" @click="pick('m:'+m.values[0])"><i aria-hidden="true" class="fa-solid fa-table text-sky-500"></i><span class="truncate">{{m.values[0]}}</span><i v-if="mark?.(m)" aria-hidden="true" class="fa-solid fa-triangle-exclamation text-rose-500 !w-auto" :title="mark(m)"></i></button>
     <small>{{modelCount?modelCount(m):''}}</small>
    </div>
    <p v-if="!modelsOf(d.name).length" class="dir-empty" style="--d:2">暂无模型</p>
   </template>
   </template>
   <form v-if="adding&&adding.business===b.name" class="dir-add" style="--d:1" @submit.prevent="confirm">
    <input ref="input" v-model="draft" placeholder="数据域名称，回车确认" maxlength="20" aria-label="新数据域名称" @keydown.esc="adding=null" @blur="blur" @input="error=''">
    <p v-if="error" role="alert">{{error}}</p>
   </form>
  </template>
 </template>
 <form v-if="adding&&adding.business===''" class="dir-add" style="--d:0" @submit.prevent="confirm">
  <input ref="input" v-model="draft" placeholder="业务域名称，回车确认" maxlength="20" aria-label="新业务域名称" @keydown.esc="adding=null" @blur="blur" @input="error=''">
  <p v-if="error" role="alert">{{error}}</p>
 </form>
 <slot/>
</nav>
</template>
