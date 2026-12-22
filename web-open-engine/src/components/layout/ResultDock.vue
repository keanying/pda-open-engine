<!--
[INPUT]: 标题、表头信息插槽、操作插槽和结果内容。
[OUTPUT]: 桌面端固定在页面底部、横向铺满内容区的结果窗口，可拖动调整高度、收起或最大化；窄屏回到文档流，排在内容之后。
[POS]: 查询类页面共用，窗口状态在浏览器存储中跨页面保持。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script>
let mounted=0
</script>
<script setup>
import {ref,computed,watch,onMounted,onUnmounted} from 'vue'
defineProps({title:{type:String,default:'查询结果'}})
const root=document.documentElement
const state=ref(localStorage.getItem('pda.dock.state')||'open')
const height=ref(Number(localStorage.getItem('pda.dock.height'))||300)
watch(state,v=>localStorage.setItem('pda.dock.state',v))
watch(height,v=>localStorage.setItem('pda.dock.height',v))
const bar=44
const size=computed(()=>state.value==='min'?bar+'px':state.value==='max'?'calc(100dvh - 5.75rem)':height.value+'px')
const reserve=computed(()=>(state.value==='open'?height.value:bar)+24+'px')
const apply=()=>root.style.setProperty('--dock-reserve',reserve.value)
watch(reserve,apply)
onMounted(()=>{mounted++;root.classList.add('has-dock');apply()})
onUnmounted(()=>{if(--mounted)return;root.classList.remove('has-dock');root.style.removeProperty('--dock-reserve')})
function resize(){
 state.value='open'
 const move=e=>{height.value=Math.round(Math.min(innerHeight-180,Math.max(160,innerHeight-e.clientY-12)))}
 const up=()=>{removeEventListener('pointermove',move);removeEventListener('pointerup',up);document.body.style.userSelect=''}
 document.body.style.userSelect='none'
 addEventListener('pointermove',move);addEventListener('pointerup',up)
}
const icon='grid place-items-center w-7 h-7 rounded-md text-slate-400 hover:bg-slate-100 hover:text-slate-700'
</script>
<template>
<section id="result" class="dock relative lg:fixed z-10 flex flex-col rounded-card bg-white shadow-[0_-6px_24px_-8px_rgba(15,23,41,.18)] ring-1 ring-slate-900/5" :style="{height:size}" :aria-label="title+'窗口'">
 <div v-if="state!=='min'" class="absolute -top-1.5 inset-x-6 h-3 cursor-row-resize group" title="拖动调整高度" @pointerdown.prevent="resize"><div class="mx-auto mt-1 h-1 w-10 rounded-full bg-slate-200 group-hover:bg-brand-200"></div></div>
 <div class="flex shrink-0 items-center gap-2 sm:gap-3 h-11 px-3 sm:px-4 border-b border-slate-100 whitespace-nowrap">
  <h2 class="font-semibold text-slate-900">{{title}}</h2>
  <div class="flex min-w-0 items-center gap-x-3 text-xs text-slate-500 overflow-hidden"><slot name="meta"/></div>
  <div class="ml-auto flex items-center gap-1.5 sm:gap-2">
   <slot name="actions"/>
   <span class="mx-0.5 sm:mx-1 h-5 w-px bg-slate-200"></span>
   <button type="button" :class="icon" :title="state==='min'?'展开结果窗口':'收起结果窗口'" :aria-label="state==='min'?'展开结果窗口':'收起结果窗口'" @click.stop="state=state==='min'?'open':'min'"><i aria-hidden="true" class="fa-solid text-xs" :class="state==='min'?'fa-chevron-up':'fa-chevron-down'"></i></button>
   <button type="button" :class="icon" :title="state==='max'?'还原结果窗口':'最大化结果窗口'" :aria-label="state==='max'?'还原结果窗口':'最大化结果窗口'" @click.stop="state=state==='max'?'open':'max'"><i aria-hidden="true" class="fa-solid text-xs" :class="state==='max'?'fa-down-left-and-up-right-to-center':'fa-up-right-and-down-left-from-center'"></i></button>
  </div>
 </div>
 <div v-show="state!=='min'" class="min-h-0 flex-1 overflow-auto"><slot/></div>
</section>
</template>
