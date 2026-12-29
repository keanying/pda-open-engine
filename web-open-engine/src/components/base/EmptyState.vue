<!--
[INPUT]: 说明、提示与 Semi 官方无权限插画。根据浏览器明暗偏好切换。
[OUTPUT]: 空状态插画、说明和下一步提示，可在插槽中放操作（如清空筛选）。
[POS]: 列表空状态和模块拒绝访问页共用。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import IllustrationNoAccess from '../../illustrations/noAccess.svg'
import IllustrationNoAccessDark from '../../illustrations/noAccess-dark.svg'
defineProps({text:{type:String,default:'暂无数据'},hint:String,denied:Boolean})
</script>
<template>
<div class="flex flex-col items-center justify-center gap-3 text-sm text-slate-500" :class="denied?'!p-[30px]':'py-10'" role="status">
 <picture v-if="denied" class="shrink-0" aria-hidden="true">
  <source media="(prefers-color-scheme: dark)" :srcset="IllustrationNoAccessDark" />
  <img :src="IllustrationNoAccess" alt="" width="150" height="150" />
 </picture>
 <svg v-else aria-hidden="true" width="120" height="96" viewBox="0 0 120 96" fill="none">
  <ellipse cx="60" cy="86" rx="44" ry="6" fill="#EEF0F4"/>
  <rect x="26" y="14" width="56" height="66" rx="8" fill="#fff" stroke="#DCDFE6" stroke-width="2"/>
  <rect x="36" y="28" width="30" height="5" rx="2.5" fill="#E4E7ED"/>
  <rect x="36" y="40" width="36" height="5" rx="2.5" fill="#E4E7ED"/>
  <rect x="36" y="52" width="22" height="5" rx="2.5" fill="#E4E7ED"/>
  <circle cx="80" cy="58" r="14" fill="#EFEFFE" stroke="#5D5FEF" stroke-width="3"/>
  <path d="M90 68l9 9" stroke="#5D5FEF" stroke-width="4" stroke-linecap="round"/>
 </svg>
 <div class="text-center"><p class="font-medium text-slate-600" :class="{'text-lg !text-slate-900':denied}">{{text}}</p><p v-if="hint" :class="denied?'mt-2 text-sm text-slate-500':'mt-1 text-xs text-slate-400'">{{hint}}</p></div>
 <div v-if="$slots.default" class="flex flex-wrap justify-center gap-2"><slot/></div>
</div>
</template>
