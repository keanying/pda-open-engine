<!--
[INPUT]: 说明文字。
[OUTPUT]: 标题旁的提示图标，悬停或聚焦时显示说明。
[POS]: 页头等位置共用，替代常驻的说明行。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
defineProps({text:String})
</script>
<template>
<span class="info-tip group relative inline-flex align-middle font-normal">
 <button type="button" class="grid place-items-center w-6 h-6 rounded-full text-slate-400 hover:text-brand-600 focus-visible:text-brand-600" aria-label="页面说明" @click.stop><i aria-hidden="true" class="fa-solid fa-circle-info text-sm"></i></button>
 <span role="tooltip" class="pointer-events-none absolute left-0 top-full z-30 mt-1.5 w-max max-w-[min(24rem,80vw)] rounded-lg bg-slate-900 px-3 py-2 text-xs leading-5 text-white opacity-0 shadow-lg transition-opacity group-hover:opacity-100 group-focus-within:opacity-100">{{text}}</span>
</span>
</template>
