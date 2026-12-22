<!--
[INPUT]: 面板标题（只用于收起后的竖条和读屏）、展开宽度、计数，顶行插槽（head，如搜索框）、顶行操作插槽（actions）、侧栏插槽和主内容插槽。
[OUTPUT]: 左侧面板加主内容的两栏布局：展开时不显示标题文字，顶行为 head 插槽 + 操作按钮，内容区单独滚动；「收起」固定在面板底部，与左侧导航的「收起侧栏」对齐；收起为竖排窄条（标题竖排整体阅读，底部为展开按钮）。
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
 <button v-if="!open" v-fill type="button" class="side-panel fill-panel group self-start flex lg:flex-col items-center gap-2.5 lg:gap-0 rounded-card bg-white shadow-sm ring-1 ring-slate-900/5 px-3 py-3 lg:p-0 text-sm text-slate-600 hover:text-brand-600 lg:!overflow-hidden"
  :title="'展开'+title" :aria-label="'展开'+title" :aria-expanded="false" @click.stop="open=true">
  <span class="side-vtitle lg:mt-3 font-medium text-slate-700 group-hover:text-brand-600"><span v-for="(t,i) in tokens" :key="i" :class="{'side-vword':/\w/.test(t)}">{{t}}</span></span>
  <span v-if="count!=null" class="pill lg:mt-2.5">{{count}}</span>
  <span class="ml-auto lg:ml-0 lg:mt-auto grid place-items-center lg:w-full lg:h-11 lg:shrink-0 lg:border-t lg:border-slate-100 text-xs text-slate-500 group-hover:text-brand-600 group-hover:lg:bg-slate-50"><i aria-hidden="true" class="fa-solid fa-angles-right"></i></span>
 </button>
 <aside v-else v-fill class="panel side-panel fill-panel min-w-0 self-start text-sm !p-0 flex flex-col lg:!overflow-hidden">
  <div class="flex-1 min-h-0 overflow-y-auto [scrollbar-width:thin] p-4">
   <div v-if="$slots.head||$slots.actions" class="flex items-center gap-1.5 mb-3" :class="{'justify-end':!$slots.head}" :aria-label="title" role="group">
    <div v-if="$slots.head" class="flex-1 min-w-0"><slot name="head"/></div>
    <slot name="actions"/>
   </div>
   <slot name="side"/>
  </div>
  <button type="button" class="flex items-center gap-2.5 h-11 shrink-0 px-5 rounded-b-card border-t border-slate-100 text-xs text-slate-500 hover:text-slate-800 hover:bg-slate-50" :title="'收起'+title" :aria-label="'收起'+title" :aria-expanded="true" @click.stop="open=false"><i aria-hidden="true" class="fa-solid fa-angles-left"></i><span>收起</span></button>
 </aside>
 <div class="min-w-0"><slot/></div>
</div>
</template>
