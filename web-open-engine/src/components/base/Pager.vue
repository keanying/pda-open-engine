<!--
[INPUT]: 总条数、当前页、每页条数和可选条数。v-choice 选择每页条数。
[OUTPUT]: Semi 风格分页条：总数、页码、上下页和每页条数，位于所在面板底部（面板撑满时贴底）。
[POS]: 列表、记录表和资产表格共用的分页。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,watch} from 'vue'
const props=defineProps({total:Number,sizes:{type:Array,default:()=>[5,10,20,50]},unit:{type:String,default:'条'}})
const page=defineModel('page',{default:1}),size=defineModel('size',{default:10})
const last=computed(()=>Math.max(1,Math.ceil(props.total/size.value)))
watch(last,n=>{if(page.value>n)page.value=n})
watch(size,()=>page.value=1)
const items=computed(()=>{
 const n=last.value,p=page.value
 if(n<=7)return Array.from({length:n},(_,i)=>i+1)
 const mid=[p-1,p,p+1].filter(x=>x>1&&x<n)
 return [1,...(mid[0]>2?['…']:[]),...mid,...(mid.at(-1)<n-1?['…']:[]),n]
})
</script>
<template>
<nav class="pager" aria-label="分页">
 <span class="mr-auto text-slate-500">共 {{total}} {{unit}}</span>
 <button type="button" class="pager-btn" :disabled="page===1" aria-label="上一页" @click.stop="page--"><i aria-hidden="true" class="fa-solid fa-chevron-left text-10"></i></button>
 <template v-for="(x,i) in items" :key="i">
  <span v-if="x==='…'" class="px-1 text-slate-400">…</span>
  <button v-else type="button" class="pager-btn" :class="{active:x===page}" :aria-current="x===page?'page':undefined" @click.stop="page=x">{{x}}</button>
 </template>
 <button type="button" class="pager-btn" :disabled="page===last" aria-label="下一页" @click.stop="page++"><i aria-hidden="true" class="fa-solid fa-chevron-right text-10"></i></button>
 <select v-choice v-if="sizes?.length" v-model.number="size" aria-label="每页条数" class="control !h-8 ml-2"><option v-for="n in sizes" :key="n" :value="n">{{n}} {{unit}}/页</option></select>
</nav>
</template>
