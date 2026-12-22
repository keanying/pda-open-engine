<!--
[INPUT]: v-model 选中值、可选项、占位文字。
[OUTPUT]: 带搜索的下拉选择：输入过滤选项，键盘上下选择、回车确认、Esc 关闭，可清除；选项可带头像。
[POS]: 统一搜索「负责人」等需要从较多人员或对象中选一个的筛选项。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,watch} from 'vue'
const props=defineProps({modelValue:String,options:Array,placeholder:{type:String,default:'请选择'},people:Boolean})
const emit=defineEmits(['update:modelValue'])
const open=ref(false),term=ref(''),active=ref(0),input=ref()
const shown=computed(()=>props.options.filter(o=>o.toLowerCase().includes(term.value.trim().toLowerCase())))
watch(term,()=>active.value=0)
function pick(o){emit('update:modelValue',o);open.value=false;term.value=''}
function show(){open.value=true;setTimeout(()=>input.value?.focus())}
function key(e){
 if(e.key==='ArrowDown'){e.preventDefault();active.value=Math.min(shown.value.length-1,active.value+1)}
 else if(e.key==='ArrowUp'){e.preventDefault();active.value=Math.max(0,active.value-1)}
 else if(e.key==='Enter'){e.preventDefault();if(shown.value[active.value])pick(shown.value[active.value])}
 else if(e.key==='Escape'){open.value=false}
}
</script>
<template>
<div class="relative" @focusout="e=>{if(!e.currentTarget.contains(e.relatedTarget))open=false}">
 <button type="button" class="field !mt-0 flex items-center gap-2 text-left" :aria-expanded="open" aria-haspopup="listbox" @click.stop="open?open=false:show()">
  <UserCell v-if="people&&modelValue" :name="modelValue"/><span v-else :class="modelValue?'text-slate-800':'text-slate-400'">{{modelValue||placeholder}}</span>
  <i v-if="modelValue" role="button" tabindex="0" aria-label="清除" class="fa-solid fa-circle-xmark ml-auto text-slate-300 hover:text-slate-500" @click.stop="emit('update:modelValue','')" @keydown.enter.stop="emit('update:modelValue','')"></i>
  <i v-else aria-hidden="true" class="fa-solid fa-chevron-down ml-auto text-10 text-slate-400"></i>
 </button>
 <div v-if="open" class="absolute z-30 mt-1 w-full rounded-lg bg-white p-1 shadow-lg ring-1 ring-slate-200" @click.stop>
  <label class="flex items-center gap-2 px-2 py-1.5 border-b border-slate-100"><i aria-hidden="true" class="fa-solid fa-magnifying-glass text-11 text-slate-400"></i><input ref="input" v-model="term" class="w-full bg-transparent outline-none text-sm" placeholder="搜索" aria-label="搜索选项" @keydown="key"></label>
  <ul role="listbox" class="max-h-56 overflow-y-auto py-1">
   <li v-for="(o,i) in shown" :key="o" role="option" :aria-selected="o===modelValue" tabindex="-1" class="flex items-center gap-2 px-2 py-1.5 rounded-md cursor-pointer text-sm" :class="i===active?'bg-brand-50 text-brand-700':'text-slate-700'" @mouseenter="active=i" @mousedown.prevent="pick(o)">
    <UserCell v-if="people" :name="o"/><span v-else>{{o}}</span><i v-if="o===modelValue" aria-hidden="true" class="fa-solid fa-check ml-auto text-brand-500 text-xs"></i>
   </li>
   <li v-if="!shown.length" class="px-2 py-3 text-center text-xs text-slate-400">没有匹配的选项</li>
  </ul>
 </div>
</div>
</template>
