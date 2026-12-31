<!--
[INPUT]: 授权后的查询分页、请求确定的列顺序。
[OUTPUT]: 指标单位、结果表、计算时间、批次和翻页事件，区分零值与空值。
[POS]: PDT 展示最多 20 条预览。PDQ 按当前查询或固定批次翻页。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
defineProps({data:Object,columns:Array,preview:Boolean})
defineEmits(['page'])
</script>
<template>
 <section v-if="data" class="space-y-2 min-w-0">
  <header class="flex flex-wrap items-center gap-2 text-xs text-slate-500">
   <strong class="text-sm text-slate-800">{{preview?'样例预览':'查询结果'}}</strong>
   共 {{data.total}} 行 · {{new Date(data.asOf).toLocaleString()}}
   <span v-if="data.batch" :title="data.batch">批次 {{data.batch.slice(0,10)}}</span>
   <span v-else-if="!preview">实时读取，翻页会重新计算</span>
   <span v-if="preview && data.total>data.pageSize">仅显示前 {{data.pageSize}} 行</span>
  </header>
  <div v-if="data.data.length" class="overflow-auto max-h-80 rounded-md border border-slate-200">
   <table class="w-full text-sm text-left whitespace-nowrap">
    <thead class="sticky top-0 bg-slate-50 text-slate-500"><tr><th v-for="k in columns" :key="k" class="font-medium px-3 py-2">{{k}}<span v-if="Object.hasOwn(data.units||{},k)">（{{data.units[k]}}）</span></th></tr></thead>
    <tbody><tr v-for="(row,i) in data.data" :key="i" class="border-t border-slate-100">
     <td v-for="k in columns" :key="k" class="px-3 py-2 font-mono" :class="{'text-slate-400':row[k]==null}">{{row[k]??'NULL'}}</td>
    </tr></tbody>
   </table>
  </div>
  <p v-else class="py-5 text-slate-500 text-center">当前范围没有符合条件的记录</p>
  <div v-if="!preview && (data.total>data.pageSize||data.page>1)" class="flex flex-wrap gap-3 items-center justify-end">
   <button type="button" class="minor" :disabled="data.page<=1" @click="$emit('page',data.page-1)">上一页</button>
   <span>{{data.page}} / {{Math.max(1,Math.ceil(data.total/data.pageSize))}}</span>
   <button type="button" class="minor" :disabled="data.page*data.pageSize>=data.total" @click="$emit('page',data.page+1)">下一页</button>
  </div>
 </section>
</template>
