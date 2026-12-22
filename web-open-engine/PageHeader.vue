<!--
[INPUT]: 标题、说明和右侧操作插槽。
[OUTPUT]: 无卡片的统一页头，页面说明收进标题旁的提示图标。
[POS]: 各页面共用，面包屑只由顶栏提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
defineProps({title:String,desc:String})
</script>
<template>
<header class="page-head flex flex-wrap items-start gap-x-4 gap-y-3">
 <div class="mr-auto min-w-0">
  <h1 class="flex items-center gap-1 text-xl font-semibold text-slate-900"><slot name="title">{{title}}</slot><InfoTip v-if="desc" :text="desc"/></h1>
  <p v-if="$slots.desc" class="mt-1 text-sm text-slate-500"><slot name="desc"/></p>
 </div>
 <div v-if="$slots.default" class="flex flex-wrap items-center gap-2"><slot/></div>
</header>
</template>
