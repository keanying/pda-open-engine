<!--
[INPUT]: v-model 当前节点（"b:业务域"、"d:数据域" 或 "m:模型"）、模型筛选词；本地业务域 / 数据域 / 已确认模型与标签。
[OUTPUT]: 标签目录用的浏览树：业务域为分组标题（可折叠，右侧模型总数），数据域为可展开的文件夹（右侧模型数），模型为叶子（标签数大于 0 时显示标签徽标，来源异常标红）。点数据域展开并选中第一个模型；筛选时只显示命中的模型并自动展开（仍可单独收起）；点业务域或数据域的文字也可展开 / 收起（折叠时展开并选中，已展开且选中在其中时收起）。不出现横向滚动。
[POS]: 标签目录左侧面板；管理业务域 / 数据域用 DomainTree。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,watch} from 'vue'
import {domainTree,models,modelsIn,tagsOf,SRC_BAD,M} from '../../mock/catalog'
const props=defineProps({modelValue:String,filter:String})
const emit=defineEmits(['update:modelValue'])
const pick=k=>emit('update:modelValue',k)
const q=computed(()=>(props.filter||'').trim().toLowerCase())
const modelsOf=d=>modelsIn(d).filter(m=>!q.value||[m.values[0],m.values[M.table]].join(' ').toLowerCase().includes(q.value))
const groups=computed(()=>domainTree().map(b=>({...b,domains:q.value?b.children.filter(d=>modelsOf(d.name).length):b.children})).filter(b=>!q.value||b.domains.length))
const total=b=>b.children.reduce((n,d)=>n+modelsIn(d.name).length,0)
// 折叠的业务域、展开的数据域；选中模型时自动展开它所在的数据域
const folded=ref([]),opened=ref([])
const domainOf=k=>k?.startsWith('m:')?models().find(m=>m.values[0]===k.slice(2))?.values[M.domain]:k?.startsWith('d:')?k.slice(2):''
watch(()=>props.modelValue,k=>{const d=domainOf(k);if(d&&!opened.value.includes(d))opened.value=[...opened.value,d]},{immediate:true})
// 搜索时默认全部展开，但仍可单独收起（shut），换关键词后重置
const shut=ref([])
watch(q,()=>shut.value=[])
const isOpen=d=>q.value?!shut.value.includes(d):opened.value.includes(d)
// 模板里 ref 会被自动解包，所以折叠 / 展开只能通过这两个函数改，不能把 ref 传进模板调用
const toggle=(list,x)=>list.value=list.value.includes(x)?list.value.filter(y=>y!==x):[...list.value,x]
const foldBiz=b=>toggle(folded,b)
// 点业务域文字：折叠时展开并选中；已展开且当前选中在这一支里时收起；否则只选中
const bizOf=k=>k?.startsWith('b:')?k.slice(2):domainTree().find(b=>b.children.some(c=>c.name===domainOf(k)))?.name
function pickBiz(b){
 if(folded.value.includes(b)){foldBiz(b);return pick('b:'+b)}
 if(props.modelValue==='b:'+b||bizOf(props.modelValue)===b)return foldBiz(b)
 pick('b:'+b)
}
const flip=d=>toggle(q.value?shut:opened,d)
function pickDomain(d){
 if(isOpen(d)&&domainOf(props.modelValue)===d)return flip(d)
 if(!opened.value.includes(d))opened.value=[...opened.value,d]
 const first=modelsOf(d)[0]
 pick(first?'m:'+first.values[0]:'d:'+d)
}
const bad=m=>SRC_BAD.includes(m.values[M.src])?m.values[M.src]:''
</script>
<template>
<nav class="cat-tree" aria-label="数据目录" @click.stop>
 <section v-for="b in groups" :key="b.id" class="cat-group">
  <div class="cat-head" :class="{on:modelValue==='b:'+b.name}">
   <button class="cat-fold" :aria-label="(folded.includes(b.name)?'展开':'折叠')+' '+b.name" :aria-expanded="!folded.includes(b.name)" @click="foldBiz(b.name)"><i aria-hidden="true" class="fa-solid fa-chevron-right" :class="{'rotate-90':!folded.includes(b.name)}"></i></button>
   <button class="cat-head-name" :title="'展开 / 收起「'+b.name+'」'" @click="pickBiz(b.name)">{{b.name}}</button>
   <span class="cat-num" :title="'模型 '+total(b)">{{total(b)}}</span>
  </div>
  <template v-if="!folded.includes(b.name)">
   <div v-for="d in b.domains" :key="d.id">
    <div class="cat-row" :class="{on:modelValue==='d:'+d.name,'is-path':domainOf(modelValue)===d.name&&modelValue!=='d:'+d.name}">
     <button class="cat-caret" :aria-label="(isOpen(d.name)?'折叠':'展开')+' '+d.name" :aria-expanded="isOpen(d.name)" @click="flip(d.name)"><i aria-hidden="true" class="fa-solid fa-caret-right" :class="{'rotate-90':isOpen(d.name)}"></i></button>
     <button class="cat-name" @click="pickDomain(d.name)"><i aria-hidden="true" :class="isOpen(d.name)?'fa-solid fa-folder-open text-amber-400':'fa-solid fa-folder text-amber-300'"></i><span class="truncate">{{d.name}}</span></button>
     <span class="cat-num" :title="'模型 '+modelsIn(d.name).length">{{modelsIn(d.name).length}}</span>
    </div>
    <div v-if="isOpen(d.name)" class="cat-leaves">
     <button v-for="m in modelsOf(d.name)" :key="m.id" class="cat-leaf" :class="{on:modelValue==='m:'+m.values[0]}" :title="m.values[0]+' · '+m.values[M.table]+(bad(m)?' · '+bad(m):'')" @click="pick('m:'+m.values[0])">
      <i aria-hidden="true" class="fa-solid fa-table text-sky-500"></i><span class="truncate">{{m.values[0]}}</span>
      <i v-if="bad(m)" aria-hidden="true" class="fa-solid fa-triangle-exclamation text-rose-500"></i>
      <span v-if="tagsOf(m.values[0]).length" class="cat-tag" :title="'标签 '+tagsOf(m.values[0]).length"><i aria-hidden="true" class="fa-solid fa-tag"></i>{{tagsOf(m.values[0]).length}}</span>
     </button>
     <p v-if="!modelsOf(d.name).length" class="cat-empty">暂无模型</p>
    </div>
   </div>
   <p v-if="!b.domains.length" class="cat-empty !pl-6">暂无数据域</p>
  </template>
 </section>
</nav>
</template>
