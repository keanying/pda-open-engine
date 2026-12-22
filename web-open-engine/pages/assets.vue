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
const tab=ref('我创建的'),domain=ref(''),kind=ref('全部'),query=ref('')
const domains=computed(()=>[...new Set(mock.search('','全部','').map(x=>x.domain))])
const business=ref('')
const groups=computed(()=>domains.value.filter(x=>!business.value||(x.includes('会员')?'会员业务域':'销售业务域')===business.value))
</script>
<template>
<main id="main" class="px-6 pb-8 space-y-4">
 <section class="panel space-y-4" @click.stop>
  <div class="flex flex-wrap gap-3 items-center"><span class="bg-brand-500 text-white p-3 rounded-2xl fa-solid fa-folder-tree"></span><h1 class="mr-auto text-xl font-semibold">我的资产</h1><a class="minor" href="#/tags">在标签中心管理</a></div>
  <div class="flex flex-wrap gap-3">
   <button v-for="t in ['我创建的','我负责的','已获权','已收藏']" :key="t" :class="tab===t?'primary':'minor'" @click="tab=t">{{t}}</button>
   <select class="control" v-model="kind" aria-label="类型"><option v-for="t in ['全部','标签','模型','字段','API']" :key="t">{{t}}</option></select>
   <input type="search" v-model="query" class="control" placeholder="搜索名称、编码或说明">
  </div>
 </section>
 <SearchResults :tab="tab" :domain="domain" :groups="groups" :kind="kind" :query="query"/>
</main>
</template>
