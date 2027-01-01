<!--
[INPUT]: 调用方提供各示例的名称、语言与原文。CopyButton 只复制当前内容。
[OUTPUT]: 在单一阅读区按需显示 SQL、JSON 或 cURL。切换时重置滚动位置。
[POS]: PDD 接口配置、详情、调试、文档与 PDT 标签定义共用。密钥取舍由上游决定。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref} from 'vue'
import CodeBlock from '../editor/CodeBlock.vue'
import CopyButton from './CopyButton.vue'

const props=defineProps({items:{type:Array,required:true},label:{type:String,default:'示例'}})
const choice=ref('')
const current=computed(()=>props.items.find(s=>s.name===choice.value)||props.items[0])
</script>
<template>
 <section v-if="current" class="sample" :aria-label="label">
  <header>
   <span v-if="items.length===1">{{current.name}}</span>
   <div v-else class="sample-modes" role="group" :aria-label="label+'格式'">
    <button v-for="item in items" :key="item.name" type="button" :aria-pressed="current===item" @click="choice=item.name">{{item.name}}</button>
   </div>
   <slot/>
   <CopyButton class="op-icon ml-auto" :hint="'复制'+current.name" :text="current.text"/>
  </header>
  <CodeBlock v-if="current.language&&current.text.length<=128*1024" :key="current.name" :aria-label="current.name" :text="current.text" :language="current.language" class="sample-code sql-block"/>
  <pre v-else :key="current.name" :aria-label="current.name" class="sample-code sql-block">{{current.text}}</pre>
 </section>
</template>
<style scoped>
.sample{min-width:0;max-width:100%;font-size:13px;color:#54627d}
header,.sample-modes{display:flex;align-items:center;gap:12px;flex-wrap:wrap}
header{margin-bottom:6px}
.sample-modes button{font-size:13px;padding:5px 1px;border-bottom:2px solid transparent}
.sample-modes [aria-pressed=true]{color:#4c4edb;font-weight:600;border-color:currentColor}
.sample-modes button:hover{color:#4c4edb}
.sample pre.sample-code{
 margin:0;overflow:auto;max-height:var(--sample-height,44dvh);white-space:pre-wrap;overflow-wrap:anywhere;
 font:12px/1.65 'JetBrains Mono',monospace;background:#f7f8fb;border-radius:8px;padding:15px;color:#354463
}
</style>
