<!--
[INPUT]: text 原文、language 语言和 sqlrun 的 SQL 着色器。
[OUTPUT]: 保留原始空白的 SQL 或 JSON 高亮代码块。
[POS]: 只读预览与编辑器底层共用，不改写输入数据。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed} from 'vue'
import {highlight} from '../../mock/sqlrun'
import {highlightJson} from './highlightJson.js'

const props=defineProps({text:String,language:{type:String,default:'sql'}})
const html=computed(()=>props.language==='json'
 ? highlightJson(props.text||'')
 : highlight(props.text).slice(0,-1))
</script>
<template>
 <pre class="code-block" v-html="html"></pre>
</template>
