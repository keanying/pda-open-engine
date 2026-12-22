<!--
[INPUT]: SearchResults 与本地资产目录。。
[OUTPUT]: 按业务域、类型或个人归属浏览资产。。
[POS]: PDA 汇总资产并跳转来源。。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed} from 'vue'
import SearchResults from '../SearchResults.vue'
import {mock} from '../mock'
const tab=ref('目录'),domain=ref(''),kind=ref('全部'),query=ref('')
const domains=computed(()=>[...new Set(mock.search('','全部','').map(x=>x.domain))])
const business=ref('')
const groups=computed(()=>domains.value.filter(x=>!business.value||(x.includes('会员')?'会员业务域':'销售业务域')===business.value))
</script>
<template>
<main id="main" class="px-6 pb-8 space-y-5">
 <section class="panel space-y-4" @click.stop>
  <div class="flex flex-wrap gap-3 items-center"><span class="bg-brand-500 text-white p-3 rounded-2xl fa-solid fa-folder-tree"></span><h1 class="mr-auto text-xl font-semibold">数据资产目录</h1><a class="minor" href="#/tags">在标签中心管理</a></div>
  <div class="flex flex-wrap gap-3">
   <select class="control" aria-label="业务域" v-model="business" @change="domain=''"><option value="">全部业务域</option><option>销售业务域</option><option>会员业务域</option></select>
   <select class="control" v-model="domain" aria-label="数据域"><option value="">全部数据域</option><option v-for="d in groups" :key="d">{{d}}</option></select>
   <select class="control" v-model="kind" aria-label="类型"><option v-for="t in ['全部','标签','模型','字段','API']" :key="t">{{t}}</option></select>
   <input type="search" v-model="query" class="control" placeholder="搜索名称、编码或说明">
  </div>
 </section>
 <SearchResults :tab="tab" :domain="domain" :groups="groups" :kind="kind" :query="query"/>
</main>
</template>
