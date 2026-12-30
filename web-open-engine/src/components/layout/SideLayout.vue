<!--
[INPUT]: 面板标题、目录图标、展开宽度、计数，顶行插槽（head，如搜索框）、顶行操作插槽（actions）、侧栏插槽和主内容插槽。
[OUTPUT]: 左侧面板和主内容分栏。顶部显示 head 与 actions 插槽，中间内容滚动，底部圆角收展按钮与主导航对齐。指定图标时收起显示竖排目录名。其他侧栏保留计数。
[POS]: 查询类页面、数据领域和标签目录共用，收起状态在浏览器存储中跨页面保持。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,watch} from 'vue'
const props=defineProps({title:String,icon:String,width:{type:String,default:'260px'},count:Number})
const open=ref(localStorage.getItem('pda.sidepanel')!=='closed')
watch(open,v=>localStorage.setItem('pda.sidepanel',v?'open':'closed'))
</script>
<template>
<div class="side-layout grid grid-cols-1 gap-4" :style="{'--side-w':open?width:icon?'2.15rem':'44px'}">
 <button v-if="!open" v-fill :class="{directory:icon}" type="button" class="side-panel fill-panel group self-start flex lg:flex-col items-center gap-2.5 lg:gap-0 rounded-card bg-white shadow-sm ring-1 ring-slate-900/5 px-3 py-3 lg:p-0 text-sm text-slate-600 hover:text-brand-600 lg:!overflow-hidden"
  v-tip.top="'展开'+title" :aria-label="'展开'+title" :aria-expanded="false" @click.stop="open=true">
  <span v-if="icon" class="directory-label"><i aria-hidden="true" class="fa-solid" :class="icon"></i><span>{{title}}</span></span>
  <span v-else-if="count!=null" class="pill lg:mt-3">{{count}}</span>
  <span class="panel-toggle icon-only flex ml-auto lg:ml-0 lg:mt-auto"><i aria-hidden="true" class="fa-solid fa-angles-right"></i></span>
 </button>
 <aside v-else v-fill class="panel side-panel fill-panel min-w-0 self-start text-sm !p-0 flex flex-col lg:!overflow-hidden">
  <div class="flex-1 min-h-0 overflow-y-auto [scrollbar-width:thin] p-4">
   <div v-if="$slots.head||$slots.actions" class="flex items-center gap-1.5 mb-3" :class="{'justify-end':!$slots.head}" :aria-label="title" role="group">
    <div v-if="$slots.head" class="flex-1 min-w-0"><slot name="head"/></div>
    <slot name="actions"/>
   </div>
   <slot name="side"/>
  </div>
  <button type="button" class="panel-toggle flex" v-tip.top="'收起'+title" :aria-label="'收起'+title" :aria-expanded="true" @click.stop="open=false"><i aria-hidden="true" class="fa-solid fa-angles-left"></i><span>收起</span></button>
 </aside>
 <div class="min-w-0"><slot/></div>
</div>
</template>
<style scoped>
.directory-label {
 display:flex;
 align-items:center;
 gap:.5rem;
 border-radius:7px;
}
@media(min-width:1024px){
 .directory.side-panel {
  padding:.35rem .22rem;
  gap:.55rem;
  font-size:max(11px,.84rem);
 }
 .directory-label {
  width:100%;
  flex:1;
  flex-direction:column;
  padding-top:.55rem;
 }
 .directory-label span {
  writing-mode:vertical-lr;
  letter-spacing:.12em;
 }
 .directory:is(:hover,:focus-visible) .directory-label {background:#edefff}
 .directory>.panel-toggle.icon-only {
  margin:0;
  width:100%;
  height:2rem;
  border-radius:7px;
 }
}
</style>
