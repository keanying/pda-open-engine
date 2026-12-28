<!--
[INPUT]: text 提供文本或按需取值的函数。hint 说明范围。useCopyFeedback 返回写入状态。
[OUTPUT]: 使用 v-tip 显示范围。剪贴板确认写入后显示成功，失败时允许重试。
[POS]: 日志、DDL、API ID、密钥和请求示例共用。提示中只显示操作说明。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {watch} from 'vue'
import {useCopyFeedback} from './resultCopy.js'

const props=defineProps({
 text:{type:[String,Function],required:true},
 hint:{type:String,required:true},
 label:String
})
const {copy,notice,failed,reset}=useCopyFeedback()
watch(()=>props.text,reset)
</script>
<template>
 <button type="button" v-tip.top="notice||hint" :aria-label="notice||hint" @click.stop="copy(text)">
  <slot/>
  <i aria-hidden="true" :class="failed?'fa-solid fa-circle-exclamation text-rose-500':notice?'fa-regular fa-circle-check text-emerald-500':'fa-regular fa-copy'"></i>
  <span v-if="label">{{notice||label}}</span>
  <span class="sr-only" role="status">{{notice}}</span>
 </button>
</template>
