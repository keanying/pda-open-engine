<!--
[INPUT]: 面板标题、展开宽度、计数，侧栏插槽、标题操作插槽和主内容插槽。
[OUTPUT]: 左侧面板加主内容的两栏布局，面板贴底并可收起为竖排窄条。
[POS]: 查询类页面共用，收起状态在浏览器存储中跨页面保持。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,watch} from 'vue'
defineProps({title:String,width:{type:String,default:'260px'},count:Number})
const open=ref(localStorage.getItem('pda.sidepanel')!=='closed')
watch(open,v=>localStorage.setItem('pda.sidepanel',v?'open':'closed'))
</script>
<template>
<div class="side-layout grid grid-cols-1 gap-4" :style="{'--side-w':open?width:'44px'}">
 <button v-if="!open" v-fill type="button" class="side-panel fill-panel self-start lg:justify-start flex lg:flex-col items-center gap-2 rounded-card bg-white shadow-sm ring-1 ring-slate-900/5 px-3 py-3 text-sm text-slate-600 hover:text-brand-600"
  :title="'展开'+title" :aria-label="'展开'+title" :aria-expanded="false" @click.stop="open=true">
  <i aria-hidden="true" class="fa-solid fa-angles-right text-xs"></i>
  <span class="flex lg:flex-col items-center lg:leading-[1.35]"><span v-for="(c,i) in title" :key="i">{{c}}</span></span>
  <span v-if="count!=null" class="pill">{{count}}</span>
 </button>
 <aside v-else v-fill class="side-panel fill-panel min-w-0 self-start rounded-card bg-white shadow-sm ring-1 ring-slate-900/5 p-4 text-sm">
  <div class="flex items-center justify-between gap-2 mb-3">
   <h2 class="font-semibold text-slate-900 mr-auto">{{title}}</h2>
   <slot name="actions"/>
   <button type="button" class="grid place-items-center w-7 h-7 rounded-md text-slate-400 hover:bg-slate-100 hover:text-slate-700" :title="'收起'+title" :aria-label="'收起'+title" :aria-expanded="true" @click.stop="open=false"><i aria-hidden="true" class="fa-solid fa-angles-left text-xs"></i></button>
  </div>
  <slot name="side"/>
 </aside>
 <div class="min-w-0"><slot/></div>
</div>
</template>
