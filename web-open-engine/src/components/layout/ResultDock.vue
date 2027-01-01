<!--
[INPUT]: 标题、标题插槽、状态、操作和结果内容。v-tip 说明窗口操作。父容器划定窗口范围。
[OUTPUT]: 结果窗口在当前栏内拖动、收起和最大化。reveal 展开收起的窗口并滚到可见位置。
[POS]: 即席查询的右栏下半区。优先使用用户拖动高度。初始高度可按查询方式调整。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,watch,nextTick} from 'vue'
defineProps({title:{type:String,default:'查询结果'}})
const dock=ref()
const state=ref(localStorage.getItem('pda.dock.state')||'open')
const height=ref(Number(localStorage.getItem('pda.dock.height'))||0)
watch(state,v=>localStorage.setItem('pda.dock.state',v))
function toggle(mode){
 state.value=state.value===mode?'open':mode
 if(state.value!=='min')reveal()
}

async function reveal(){
 if(state.value==='min')state.value='open'
 await nextTick()
 dock.value?.scrollIntoView({block:'nearest'})
}
defineExpose({reveal})

// 指针由拖动条捕获。松开或取消时浏览器自动释放。
let offset=0
function startResize(e){
 if(e.button!==0)return
 offset=e.clientY-dock.value.getBoundingClientRect().top
 e.currentTarget.setPointerCapture(e.pointerId)
}
function resize(e){
 if(!e.currentTarget.hasPointerCapture(e.pointerId))return
 const size=dock.value.getBoundingClientRect().bottom-e.clientY+offset
 height.value=Math.round(Math.min(dock.value.parentElement.clientHeight,Math.max(160,size)))
}
function saveHeight(){
 height.value=Math.round(dock.value.getBoundingClientRect().height)
 localStorage.setItem('pda.dock.height',height.value)
}
const icon='grid place-items-center w-7 h-7 rounded-md text-slate-400 hover:bg-slate-100 hover:text-slate-700'
</script>
<template>
<section id="result" ref="dock" class="dock relative flex flex-col rounded-card bg-white shadow-sm ring-1 ring-slate-900/5" :class="'is-'+state" :style="{'--dock-height':height?height+'px':'var(--initial-dock-height,300px)'}" :aria-label="title+'窗口'">
 <div v-if="state==='open'" class="absolute -top-2 inset-x-6 hidden lg:grid place-items-center h-3 cursor-row-resize touch-none group" title="拖动调整高度" @pointerdown.prevent="startResize" @pointermove="resize" @lostpointercapture="saveHeight">
  <div class="h-1 w-10 rounded-full bg-slate-300 group-hover:bg-brand-400"></div>
 </div>
 <header class="flex shrink-0 items-center gap-1 sm:gap-3 h-11 px-2 sm:px-4 border-b border-slate-100 whitespace-nowrap">
  <slot name="title"><h2 class="font-semibold text-slate-900">{{title}}</h2></slot>
  <div class="flex min-w-0 items-center gap-x-3 text-xs text-slate-500 overflow-hidden" role="status"><slot name="meta"/></div>
  <div class="ml-auto flex shrink-0 items-center gap-0.5 sm:gap-2">
   <slot name="actions"/>
   <span class="hidden sm:block mx-1 h-5 w-px bg-slate-200"></span>
   <button type="button" :class="icon" v-tip.top="state==='min'?'展开结果窗口':'收起结果窗口'" :aria-label="state==='min'?'展开结果窗口':'收起结果窗口'" @click.stop="toggle('min')"><i aria-hidden="true" class="fa-solid text-xs" :class="state==='min'?'fa-chevron-up':'fa-chevron-down'"></i></button>
   <button type="button" :class="icon" v-tip.top="state==='max'?'还原结果窗口':'最大化结果窗口'" :aria-label="state==='max'?'还原结果窗口':'最大化结果窗口'" @click.stop="toggle('max')"><i aria-hidden="true" class="fa-solid text-xs" :class="state==='max'?'fa-down-left-and-up-right-to-center':'fa-up-right-and-down-left-from-center'"></i></button>
  </div>
 </header>
 <div v-show="state!=='min'" class="min-h-0 flex-1 overflow-auto rounded-b-card"><slot/></div>
</section>
</template>
