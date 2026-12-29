<!--
[INPUT]: text 原文、language 语言、PDQ 词表和本地着色器。
[OUTPUT]: 保留原始空白的 SQL 或 JSON 代码块。data-language 让函数斜体只作用于 SQL。
[POS]: 只读预览与编辑器底层共用，不改写输入数据。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,watch} from 'vue'
import {catalog,loadCatalog} from './sqlTools.js'
import {highlightSQL} from './sqlLanguage.js'
import {highlightJson} from './highlightJson.js'

const props=defineProps({text:String,language:{type:String,default:'sql'}})
watch(()=>props.language,lang=>{if(lang==='sql')loadCatalog()},{immediate:true})
const html=computed(()=>props.language==='json'
 ? highlightJson(props.text||'')
 : highlightSQL(props.text||'',catalog.value))
</script>
<template>
 <pre class="code-block" :data-language="language" v-html="html"></pre>
</template>
