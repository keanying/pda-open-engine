<!--
[INPUT]: 说明文字和提示。
[OUTPUT]: 空状态插画、说明和下一步提示，可在插槽中放操作（如清空筛选）。
[POS]: 列表、记录表和资产检索无结果时共用。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
defineProps({text:{type:String,default:'暂无数据'},hint:String})
</script>
<template>
<div class="flex flex-col items-center justify-center gap-3 py-10 text-sm text-slate-500" role="status">
 <svg aria-hidden="true" width="120" height="96" viewBox="0 0 120 96" fill="none">
  <ellipse cx="60" cy="86" rx="44" ry="6" fill="#EEF0F4"/>
  <rect x="26" y="14" width="56" height="66" rx="8" fill="#fff" stroke="#DCDFE6" stroke-width="2"/>
  <rect x="36" y="28" width="30" height="5" rx="2.5" fill="#E4E7ED"/>
  <rect x="36" y="40" width="36" height="5" rx="2.5" fill="#E4E7ED"/>
  <rect x="36" y="52" width="22" height="5" rx="2.5" fill="#E4E7ED"/>
  <circle cx="80" cy="58" r="14" fill="#EFEFFE" stroke="#5D5FEF" stroke-width="3"/>
  <path d="M90 68l9 9" stroke="#5D5FEF" stroke-width="4" stroke-linecap="round"/>
 </svg>
 <div class="text-center"><p class="font-medium text-slate-600">{{text}}</p><p v-if="hint" class="mt-1 text-xs text-slate-400">{{hint}}</p></div>
 <div v-if="$slots.default" class="flex flex-wrap justify-center gap-2"><slot/></div>
</div>
</template>
