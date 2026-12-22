<!--
[INPUT]: 标题、副标题、宽度；插槽 icon / meta / 默认内容 / footer。
[OUTPUT]: 右侧抽屉：遮罩、标题栏、可滚动内容和底部操作，Esc 或遮罩关闭。
[POS]: 模型、标签、数据源详情与审批流程等共用的抽屉外框。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {onMounted,onUnmounted} from 'vue'
defineProps({title:String,subtitle:String,width:{type:String,default:'40rem'}})
const emit=defineEmits(['close'])
const esc=e=>{if(e.key==='Escape')emit('close')}
onMounted(()=>addEventListener('keydown',esc))
onUnmounted(()=>removeEventListener('keydown',esc))
</script>
<template>
<Teleport to="body">
 <div class="fixed inset-0 z-50" @click.stop>
  <button class="absolute inset-0 bg-slate-900/30" :aria-label="'关闭'+title" @click="emit('close')"></button>
  <aside role="dialog" aria-modal="true" :aria-label="title" class="absolute right-0 top-0 h-full max-w-full bg-white shadow-2xl flex flex-col" :style="{width}">
   <header class="p-5 border-b border-slate-100">
    <div class="flex items-start gap-3">
     <slot name="icon"/>
     <div class="min-w-0 flex-1"><h2 class="text-lg font-semibold text-slate-900 break-words">{{title}}</h2><code v-if="subtitle" class="text-xs text-slate-500 break-all">{{subtitle}}</code></div>
     <button class="op-icon" aria-label="关闭" @click="emit('close')"><i aria-hidden="true" class="fa-solid fa-xmark"></i></button>
    </div>
    <div v-if="$slots.meta" class="mt-3 flex flex-wrap items-center gap-2 text-xs text-slate-500"><slot name="meta"/></div>
   </header>
   <div class="flex-1 overflow-y-auto p-5 text-sm"><slot/></div>
   <footer v-if="$slots.footer" class="flex flex-wrap gap-2 p-4 border-t border-slate-100"><slot name="footer"/></footer>
  </aside>
 </div>
</Teleport>
</template>
