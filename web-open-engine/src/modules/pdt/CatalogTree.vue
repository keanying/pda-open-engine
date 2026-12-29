<!--
[INPUT]: v-model 当前节点（"b:业务域"、"d:数据域" 或 "m:模型"）、模型筛选词；mock/catalog 的业务域 / 多级数据域文件夹 / 已确认模型与标签。
[OUTPUT]: 标签目录用的浏览树：业务域为分组标题（可折叠，右侧为其下模型总数）；数据域为可展开的文件夹，可多层嵌套（最多 5 层，按层级缩进，右侧为含下级的模型数）；模型为叶子，挂在所在文件夹的下级文件夹之后（标签数大于 0 时显示标签徽标，来源异常标红）。点文件夹文字：折叠时展开并选中第一个模型，已展开且选中在其中时收起；筛选时只显示命中的模型及其路径并自动展开（仍可单独收起）。不出现横向滚动。
[POS]: 标签目录左侧面板；管理文件夹用 DomainTree。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,watch} from 'vue'
import {domainTree,models,modelsIn,tagsOf,domainPath,subtree,SRC_BAD,M} from '../../mock/catalog'
const props=defineProps({modelValue:String,filter:String})
const emit=defineEmits(['update:modelValue'])
const pick=k=>emit('update:modelValue',k)
const q=computed(()=>(props.filter||'').trim().toLowerCase())
const hit=m=>!q.value||[m.values[0],m.values[M.table]].join(' ').toLowerCase().includes(q.value)
const modelsOf=d=>modelsIn(d).filter(hit)
// 含下级的模型数；筛选时只看命中的
const deep=d=>subtree(d).reduce((n,x)=>n+modelsOf(x).length,0)
const total=b=>b.children.reduce((n,d)=>n+deep(d.name),0)
// 折叠的业务域、展开的数据域；选中模型时自动展开它所在的文件夹路径
const folded=ref([]),opened=ref([])
const domainOf=k=>k?.startsWith('m:')?models().find(m=>m.values[0]===k.slice(2))?.values[M.domain]:k?.startsWith('d:')?k.slice(2):''
watch(()=>props.modelValue,k=>{const d=domainOf(k);if(!d)return;const p=domainPath(d).slice(1);opened.value=[...new Set([...opened.value,...p])]},{immediate:true})
// 搜索时默认全部展开，但仍可单独收起（shut），换关键词后重置
const shut=ref([])
watch(q,()=>shut.value=[])
const isOpen=d=>q.value?!shut.value.includes(d):opened.value.includes(d)
// 模板里 ref 会被自动解包，所以折叠 / 展开只能通过函数改
const toggle=(list,x)=>list.value=list.value.includes(x)?list.value.filter(y=>y!==x):[...list.value,x]
const foldBiz=b=>toggle(folded,b)
const flip=d=>toggle(q.value?shut:opened,d)
const onPath=(k,d)=>domainPath(domainOf(k)||'').includes(d)
function pickBiz(b){
 if(folded.value.includes(b)){foldBiz(b);return pick('b:'+b)}
 if(props.modelValue==='b:'+b||(domainOf(props.modelValue)&&domainPath(domainOf(props.modelValue))[0]===b))return foldBiz(b)
 pick('b:'+b)
}
function pickDomain(d){
 if(isOpen(d)&&onPath(props.modelValue,d))return flip(d)
 if(!opened.value.includes(d))opened.value=[...opened.value,d]
 const first=modelsOf(d)[0]
 pick(first?'m:'+first.values[0]:'d:'+d)
}
// 每个业务域展开成行：文件夹行 {type:'d',node,depth} 与模型行 {type:'m',m,depth}；筛选时隐藏没有命中的文件夹
const groups=computed(()=>domainTree().map(b=>{
 const rows=[]
 const walk=(d)=>{
  if(q.value&&!deep(d.name))return
  rows.push({type:'d',node:d,depth:d.depth-2})
  if(!isOpen(d.name))return
  d.children.forEach(walk)
  modelsOf(d.name).forEach(m=>rows.push({type:'m',m,depth:d.depth-1}))
  if(!d.children.length&&!modelsOf(d.name).length)rows.push({type:'e',depth:d.depth-1,key:d.name})
 }
 b.children.forEach(walk)
 return {...b,rows}
}).filter(b=>!q.value||b.rows.length))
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
   <template v-for="r in b.rows" :key="r.type+(r.node?.name||r.m?.values[0]||r.key)">
    <div v-if="r.type==='d'" class="cat-row" :style="{'--d':r.depth}" :class="{on:modelValue==='d:'+r.node.name,'is-path':modelValue!=='d:'+r.node.name&&onPath(modelValue,r.node.name)}">
     <button class="cat-caret" :aria-label="(isOpen(r.node.name)?'折叠':'展开')+' '+r.node.name" :aria-expanded="isOpen(r.node.name)" @click="flip(r.node.name)"><i aria-hidden="true" class="fa-solid fa-caret-right" :class="{'rotate-90':isOpen(r.node.name)}"></i></button>
     <button class="cat-name" @click="pickDomain(r.node.name)"><i aria-hidden="true" :class="isOpen(r.node.name)?'fa-solid fa-folder-open text-amber-400':'fa-solid fa-folder text-amber-300'"></i><span class="truncate">{{r.node.name}}</span></button>
     <span class="cat-num" :title="'模型 '+deep(r.node.name)">{{deep(r.node.name)}}</span>
    </div>
    <button v-else-if="r.type==='m'" class="cat-leaf" :style="{'--d':r.depth}" :class="{on:modelValue==='m:'+r.m.values[0]}" :title="r.m.values[0]+' · '+r.m.values[M.table]+(bad(r.m)?' · '+bad(r.m):'')" @click="pick('m:'+r.m.values[0])">
     <i aria-hidden="true" class="fa-solid fa-table text-sky-500"></i><span class="truncate">{{r.m.values[0]}}</span>
     <i v-if="bad(r.m)" aria-hidden="true" class="fa-solid fa-triangle-exclamation text-rose-500"></i>
     <span v-if="tagsOf(r.m.values[0]).length" class="cat-tag" :title="'标签 '+tagsOf(r.m.values[0]).length"><i aria-hidden="true" class="fa-solid fa-tag"></i>{{tagsOf(r.m.values[0]).length}}</span>
    </button>
    <p v-else class="cat-empty" :style="{'--d':r.depth}">暂无内容</p>
   </template>
   <p v-if="!b.rows.length" class="cat-empty" style="--d:0">暂无数据域</p>
  </template>
 </section>
</nav>
</template>
