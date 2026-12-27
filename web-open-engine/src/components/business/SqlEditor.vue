<!--
[INPUT]: v-model 代码文本、language 与 CodeBlock 着色层。
[OUTPUT]: 带语法着色的 SQL 和 JSON 编辑器：行号、关键字 / 函数 / 字符串 / 数字 / 注释着色（透明输入框叠在着色层上，滚动同步）；Tab 缩进两格，Ctrl / ⌘ + Enter 触发 run；高度由父容器决定（随结果窗口展开、收起变化）。
[POS]: 即席查询、标签定义与 API 编辑和调试共用。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,onUpdated} from 'vue'
import CodeBlock from './CodeBlock.vue'
const props=defineProps({modelValue:String,language:String,readonly:Boolean,label:{type:String,default:'SQL'}})
const emit=defineEmits(['update:modelValue','run'])
const code=ref(),ta=ref(),gutter=ref()
const html=computed(()=>highlight(props.modelValue))
const lines=computed(()=>Math.max(1,(props.modelValue||'').split('\n').length))
function sync(){code.value.$el.scrollTop=ta.value.scrollTop;code.value.$el.scrollLeft=ta.value.scrollLeft;gutter.value.scrollTop=ta.value.scrollTop}
function key(e){
 if((e.ctrlKey||e.metaKey)&&e.key==='Enter'){e.preventDefault();emit('run');return}
 if(!e.shiftKey&&e.key==='Tab'&&!props.readonly){
  e.preventDefault()
  const el=e.target,{selectionStart:a,selectionEnd:b}=el,v=props.modelValue||''
  emit('update:modelValue',v.slice(0,a)+'  '+v.slice(b))
  requestAnimationFrame(()=>{el.selectionStart=el.selectionEnd=a+2})
 }
}
defineExpose({focus:()=>ta.value?.focus()})
</script>
<template>
<div class="sql-editor">
 <div ref="gutter" class="sql-gutter" aria-hidden="true"><div v-for="n in lines" :key="n">{{n}}</div></div>
 <div class="relative min-w-0 flex-1">
  <CodeBlock ref="code" class="sql-layer" aria-hidden="true" :language="language" :text="(modelValue || '') + '\n'"/>
  <textarea ref="ta" class="sql-input" :value="modelValue" :readonly="readonly" :aria-label="label" spellcheck="false" autocomplete="off" @input="emit('update:modelValue',$event.target.value)" @scroll="sync" @keydown="key"></textarea>
 </div>
</div>
</template>
