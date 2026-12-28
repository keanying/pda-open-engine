<!--
[INPUT]: 任务名称、类型、状态与 mock/catalog 日志，或传入的查询日志行。
[OUTPUT]: 按时间、级别、内容展示日志。运行时自动滚到底部。嵌入页签时保留复制，隐藏独立窗口控件。
[POS]: 任务中心、标签计算点击任务时在列表右侧打开；即席查询、查询历史用它显示查询日志（lines）。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,watch,nextTick,onUnmounted} from 'vue'
import {taskLog} from '../../mock/catalog'
// lines：直接给出日志行（即席查询的查询日志），不给时按任务生成
const props=defineProps({name:String,kind:String,status:String,lines:Array,embedded:Boolean})
const emit=defineEmits(['close'])
const lines=ref([]),box=ref(),copied=ref(false)
let timer=0
const bottom=()=>nextTick(()=>{if(box.value)box.value.scrollTop=box.value.scrollHeight})
watch(()=>[props.name,props.status,props.lines],()=>{
 clearInterval(timer)
 lines.value=props.lines?[...props.lines]:taskLog(props.name,props.kind,props.status)
 bottom()
 // 运行中：模拟持续输出
 if(!props.lines&&/运行|排队/.test(props.status||'')){let p=62;timer=setInterval(()=>{p=Math.min(99,p+7);const t=new Date().toTimeString().slice(0,8);lines.value.push({time:t,level:'INFO',text:`执行中… 已完成 ${p}%`});bottom();if(p>=99)clearInterval(timer)},1800)}
},{immediate:true})
onUnmounted(()=>clearInterval(timer))
function copy(){navigator.clipboard?.writeText(lines.value.map(l=>`${l.time} ${l.level} ${l.text}`).join('\n'));copied.value=true;setTimeout(()=>copied.value=false,1200)}
</script>
<template>
<section class="task-log flex flex-col min-h-[320px] rounded-card bg-[#1e1f24] text-slate-200 shadow-lg overflow-hidden" :aria-label="name+' 日志'">
 <header class="flex items-center gap-2 px-4 py-2.5 bg-[#26272d] text-xs">
  <span v-if="!embedded" aria-hidden="true" class="flex gap-1.5"><i class="w-2.5 h-2.5 rounded-full bg-[#ff5f57]"></i><i class="w-2.5 h-2.5 rounded-full bg-[#febc2e]"></i><i class="w-2.5 h-2.5 rounded-full bg-[#28c840]"></i></span>
  <b class="text-slate-100 truncate" :class="{'ml-2':!embedded}">{{name}} · 执行日志</b>
  <span class="ml-auto text-slate-500">{{lines.length}} 行</span>
  <button class="px-1.5 text-slate-400 hover:text-white" :aria-label="copied?'已复制':'复制日志'" :title="copied?'已复制':'复制日志'" @click.stop="copy"><i aria-hidden="true" class="fa-regular" :class="copied?'fa-circle-check':'fa-copy'"></i></button>
  <button v-if="!embedded" class="px-1.5 text-slate-400 hover:text-white" aria-label="关闭日志" title="关闭日志" @click.stop="emit('close')"><i aria-hidden="true" class="fa-solid fa-xmark"></i></button>
 </header>
 <div ref="box" class="flex-1 overflow-auto px-4 py-3 font-mono text-[max(11px,.75rem)] leading-6">
  <div v-for="(l,i) in lines" :key="i" class="log-line flex gap-3 whitespace-nowrap">
   <span class="text-slate-500 select-none">{{l.time}}</span>
   <span class="w-11 shrink-0 font-semibold" :class="{INFO:'text-sky-400',WARN:'text-amber-400',ERROR:'text-rose-400'}[l.level]">{{l.level}}</span>
   <span :class="{WARN:'text-amber-200',ERROR:'text-rose-300'}[l.level]||'text-slate-200'">{{l.text}}</span>
  </div>
 </div>
</section>
</template>
