<!--
[INPUT]: 关键词、类型、等级和演示资产。
[OUTPUT]: 可操作的检索结果。
[POS]: 传递查询上下文。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed} from 'vue'
import {mock} from './mock'
import {ui,go} from './workspace'
const results=computed(()=>mock.search(ui.keyword,ui.type,ui.level).filter(x=>
 (!ui.domains.length||ui.domains.includes(x.domain))&&x.owner.includes(ui.owner.trim())&&(ui.access==='全部'||x.access===ui.access)))
function open(item,page){ui.asset=item.name;go(page)}
</script>
<template>
<section id="results" class="space-y-3">
 <p class="text-sm text-slate-600">找到 {{ results.length }} 个演示资产 {{ ui.level }}</p>
 <article v-for="item in results" :key="item.code" class="panel flex gap-4 items-start flex-wrap">
  <i aria-hidden="true" class="fa-solid fa-layer-group bg-brand-500 text-white p-4 rounded-2xl"></i>
  <div class="flex-1 min-w-[180px]">
   <strong>{{ item.name }}</strong> <span class="text-xs bg-brand-50 text-brand-600 rounded-lg px-2 py-1">{{ item.type }} · {{ item.level }}</span>
   <div class="text-xs text-slate-400 font-mono my-2">{{ item.code }} · {{item.domain}} · {{item.owner}} · {{item.access}}</div>
   <p class="text-sm">{{ item.description }}</p>
   <div class="flex gap-2 mt-4 flex-wrap">
    <button @click.stop="open(item,item.type==='API'?'documentation':item.type==='标签'?'analysis':'modelQuery')" class="primary">{{item.type==='API'?'接口文档':item.type==='标签'?'用标签分析':'模型查询'}}</button>
    <button v-if="item.type!=='API'" @click.stop="open(item,'api')" class="minor">创建 API</button>
    <button @click.stop="open(item,'apply')" class="minor">申请权限</button>
   </div>
  </div>
 </article>
 <div v-if="!results.length" class="panel">暂无匹配的演示资产，请调整关键词或筛选条件。</div>
</section>
</template>
