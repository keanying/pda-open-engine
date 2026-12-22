<!--
[INPUT]: 面板标题（只用于收起后的竖条和读屏）、展开宽度、计数，顶行插槽（head，如搜索框）、顶行操作插槽、侧栏插槽和主内容插槽。
[OUTPUT]: 左侧面板加主内容的两栏布局：展开时不显示标题文字，顶行为 head 插槽 + 操作 + 收起按钮；面板贴底并可收起为竖排窄条（标题竖排整体阅读，点击展开）。
[POS]: 查询类页面、数据领域和标签目录共用，收起状态在浏览器存储中跨页面保持。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,watch,computed} from 'vue'
const props=defineProps({title:String,width:{type:String,default:'260px'},count:Number})
const tokens=computed(()=>(props.title||'').match(/[A-Za-z0-9]+|\S/g)||[])
// 收起后竖排：中文逐字直立，英文和数字按词整体旋转，避免「API」被拆成单个字母
const open=ref(localStorage.getItem('pda.sidepanel')!=='closed')
watch(open,v=>localStorage.setItem('pda.sidepanel',v?'open':'closed'))
</script>
<template>
<div class="side-layout grid grid-cols-1 gap-4" :style="{'--side-w':open?width:'44px'}">
 <button v-if="!open" v-fill type="button" class="side-panel fill-panel group self-start lg:justify-start flex lg:flex-col items-center gap-2.5 rounded-card bg-white shadow-sm ring-1 ring-slate-900/5 px-3 py-3 text-sm text-slate-600 hover:text-brand-600"
  :title="'展开'+title" :aria-label="'展开'+title" :aria-expanded="false" @click.stop="open=true">
  <span class="grid place-items-center w-7 h-7 rounded-md bg-slate-100 text-slate-500 group-hover:bg-brand-50 group-hover:text-brand-600"><i aria-hidden="true" class="fa-solid fa-angles-right text-xs"></i></span>
  <span class="side-vtitle font-medium text-slate-700 group-hover:text-brand-600"><span v-for="(t,i) in tokens" :key="i" :class="{'side-vword':/\w/.test(t)}">{{t}}</span></span>
  <span v-if="count!=null" class="pill">{{count}}</span>
 </button>
 <aside v-else v-fill class="panel side-panel fill-panel min-w-0 self-start text-sm">
  <div class="flex items-center gap-1.5" :class="$slots.head?'mb-3':'-mt-1 mb-1 justify-end'" :aria-label="title" role="group">
   <div v-if="$slots.head" class="flex-1 min-w-0"><slot name="head"/></div>
   <slot name="actions"/>
   <button type="button" class="grid place-items-center w-7 h-7 rounded-md text-slate-400 hover:bg-slate-100 hover:text-slate-700" :title="'收起'+title" :aria-label="'收起'+title" :aria-expanded="true" @click.stop="open=false"><i aria-hidden="true" class="fa-solid fa-angles-left text-xs"></i></button>
  </div>
  <slot name="side"/>
 </aside>
 <div class="min-w-0"><slot/></div>
</div>
</template>
