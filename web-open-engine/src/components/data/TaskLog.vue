<!--
[INPUT]: CopyButton 复制按钮、任务名称、类型、状态与传入的运行日志行。
[OUTPUT]: 每条日志占一行。正文独立横向滚动，新增日志时滚到底部。嵌入页签保留复制，隐藏独立窗口控件。
[POS]: 任务中心、标签计算在列表右侧打开。即席查询、查询历史及数据开发传入 lines。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,watch,nextTick} from 'vue'
import CopyButton from './CopyButton.vue'
// 只展示执行器返回的日志。
const props=defineProps({name:String,kind:String,status:String,lines:Array,embedded:Boolean})
const emit=defineEmits(['close'])
const lines=computed(()=>props.lines||[]),box=ref()
watch(()=>[props.name,lines.value.length,props.lines],()=>nextTick(()=>{
 if(box.value)box.value.scrollTop=box.value.scrollHeight
}),{immediate:true})
const logText=()=>lines.value.map(l=>`${l.time} ${l.level} ${l.text}`).join('\n')
</script>
<template>
<section class="task-log flex flex-col min-h-[320px] rounded-card bg-[#1e1f24] text-slate-200 shadow-lg overflow-hidden" :aria-label="name+' 日志'">
 <header class="flex items-center gap-2 px-4 py-2.5 bg-[#26272d] text-xs">
  <span v-if="!embedded" aria-hidden="true" class="flex gap-1.5"><i class="w-2.5 h-2.5 rounded-full bg-[#ff5f57]"></i><i class="w-2.5 h-2.5 rounded-full bg-[#febc2e]"></i><i class="w-2.5 h-2.5 rounded-full bg-[#28c840]"></i></span>
  <b class="text-slate-100 truncate" :class="{'ml-2':!embedded}">{{name}} · 执行日志</b>
  <span class="ml-auto shrink-0 whitespace-nowrap text-slate-500">{{lines.length}} 行</span>
  <CopyButton v-if="lines.length" class="px-1.5 text-slate-400 hover:text-white" hint="复制日志" :text="logText"/>
  <button v-if="!embedded" class="px-1.5 text-slate-400 hover:text-white" aria-label="关闭日志" v-tip.top="'关闭日志'" @click.stop="emit('close')"><i aria-hidden="true" class="fa-solid fa-xmark"></i></button>
 </header>
 <div ref="box" tabindex="0" class="flex-1 min-w-0 overflow-auto px-4 py-3 font-mono text-[max(11px,.75rem)] leading-6">
  <p v-if="!lines.length" class="text-slate-400">暂无执行日志</p>
  <div v-for="(l,i) in lines" :key="i" class="log-line flex min-w-max gap-3 whitespace-nowrap">
   <span class="text-slate-500 select-none">{{l.time}}</span>
   <span class="w-11 shrink-0 font-semibold" :class="{INFO:'text-sky-400',WARN:'text-amber-400',ERROR:'text-rose-400'}[l.level]">{{l.level}}</span>
   <span :class="{WARN:'text-amber-200',ERROR:'text-rose-300'}[l.level]||'text-slate-200'">{{l.text}}</span>
  </div>
 </div>
</section>
</template>
