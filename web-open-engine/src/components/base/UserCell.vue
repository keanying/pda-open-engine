<!--
[INPUT]: 人员或组织名称。
[OUTPUT]: 首字头像加名称，颜色按名称稳定分配。
[POS]: 表格中负责人、用户和申请人列共用。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed} from 'vue'
const props=defineProps({name:String})
const colors=['bg-slate-400','bg-rose-400','bg-sky-500','bg-emerald-500','bg-amber-500','bg-violet-500','bg-teal-500']
const color=computed(()=>colors[[...(props.name||'')].reduce((n,c)=>n+c.charCodeAt(0),0)%colors.length])
</script>
<template>
<span class="inline-flex items-center gap-1.5 whitespace-nowrap"><span aria-hidden="true" class="grid place-items-center w-6 h-6 rounded-full text-white text-11 font-medium" :class="color">{{(name||'?').slice(0,1)}}</span>{{name||'—'}}</span>
</template>
