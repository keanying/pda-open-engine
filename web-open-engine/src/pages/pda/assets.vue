<!--
[INPUT]: SearchResults；mock 资产与申请记录、本地收藏。
[OUTPUT]: 我的资产：与数据资产同一套排布——归属页签（我创建的 | 我负责的 | 已获权 | 已收藏，带数量）、Dropdown 选资产类型（全部 / 数据模型 / 数据指标 / API）、VanishingInput 搜索并显示可清除的关键词，下方为资产表格。
[POS]: PDA 个人资产入口。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed} from 'vue'
import SearchResults from '../../components/business/SearchResults.vue'
import VanishingInput from '../../components/base/VanishingInput.vue'
import Dropdown from '../../components/base/dropdown/Dropdown.vue'
import DropdownItem from '../../components/base/dropdown/DropdownItem.vue'
import {mock} from '../../mock/mock'
import {ui} from '../../store/workspace'
const TABS=[['我创建的','fa-pen-to-square'],['我负责的','fa-user-check'],['已获权','fa-key'],['已收藏','fa-star']]
const KINDS=[['全部','全部类型','fa-layer-group'],['模型','数据模型','fa-table'],['标签','数据指标','fa-tag'],['API','API','fa-code']]
const tab=ref('我创建的'),kind=ref('全部'),query=ref('')
const types=computed(()=>kind.value==='全部'?['模型','标签','API']:[kind.value])
// 页签数量与 SearchResults 的归属规则一致
const all=computed(()=>mock.search('','全部','').filter(x=>['模型','标签','API'].includes(x.type)))
const favs=()=>JSON.parse(localStorage.getItem('pda.favorites')||'[]')
const count=t=>all.value.filter(x=>({我创建的:x.owner==='林晓',我负责的:x.owner==='林晓',已获权:x.level==='F1'||ui.records.some(r=>r.name===x.name&&r.status==='已通过'),已收藏:favs().includes(x.name)})[t]).length
function reset(){kind.value='全部';query.value=''}
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="我的资产" desc="我创建、负责、已获权和收藏的模型、指标与 API。"><a class="minor" href="#/catalog">浏览全部资产</a></PageHeader>
 <section class="panel !py-3 space-y-3" @click.stop>
  <div class="flex flex-wrap items-center gap-3">
   <div class="semi-tabs !border-0 mr-auto" role="tablist" aria-label="归属">
    <button v-for="[t,ic] in TABS" :key="t" role="tab" :aria-selected="tab===t" :class="{on:tab===t}" @click="tab=t"><i aria-hidden="true" class="fa-solid" :class="ic"></i>{{t}}<small class="text-xs text-slate-400 font-normal">{{count(t)}}</small></button>
   </div>
   <Dropdown class="filter-dd">
    <template #label><i aria-hidden="true" class="fa-solid text-xs text-slate-400" :class="KINDS.find(k=>k[0]===kind)[2]"></i>{{KINDS.find(k=>k[0]===kind)[1]}}</template>
    <DropdownItem v-for="[k,l,ic] in KINDS" :key="k" :active="kind===k" @click="kind=k"><i aria-hidden="true" class="fa-solid dd-ico" :class="ic"></i>{{l}}</DropdownItem>
   </Dropdown>
   <VanishingInput class="w-full sm:w-[20rem]" label="搜索我的资产" :placeholders="['搜索名称、编码或说明','试试：支付金额合计']" @submit="query=$event"/>
  </div>
  <div v-if="query||kind!=='全部'" class="flex flex-wrap items-center gap-2 text-xs text-slate-500">
   <span>筛选</span>
   <span v-if="query" class="pill gap-1">关键词：{{query}}<button class="ml-0.5 text-brand-500" aria-label="清除关键词" @click="query=''"><i aria-hidden="true" class="fa-solid fa-xmark text-10"></i></button></span>
   <span v-if="kind!=='全部'" class="pill">{{KINDS.find(k=>k[0]===kind)[1]}}</span>
   <button class="op" @click="reset">清空</button>
  </div>
 </section>
 <SearchResults :tab="tab" :types="types" kind="全部" :query="query" @reset="reset"/>
</main>
</template>
