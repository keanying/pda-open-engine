<!--
[INPUT]: resources 提供数据源列与样例；mock/catalog 提供数据源的表与被引用关系。
[OUTPUT]: 数据源列表（引用数按实际引用计算，含创建人、创建时间）；点击数据源打开详情抽屉：基本信息、已采集的表及其模型 / 数据域归属（已删除的表划线并标「来源已删除」）、被引用清单（模型、标签、API、查询方案），可跳转到引用方。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供；新表采集后出现在模型管理（未划分）。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed} from 'vue'
import DataList from "../../components/business/DataList.vue"
import ModelDetail from "../../components/business/ModelDetail.vue"
import TagDetail from "../../components/business/TagDetail.vue"
import {resources} from "../../mock/resources"
import {list} from "../../store/ledger"
import {sourceTables,sourceRefs,UNASSIGNED} from "../../mock/catalog"
import {go} from "../../store/workspace"
const res=resources.sources
const refIndex=res.columns.indexOf('引用数')
const display=(v,i)=>i===refIndex?String(sourceRefs(v[0]).length):undefined
const open=ref(''),model=ref(''),tag=ref('')
const row=computed(()=>list('sources',res.seed).find(r=>r.values[0]===open.value)?.values||[])
const tables=computed(()=>sourceTables(open.value))
const refs=computed(()=>sourceRefs(open.value))
const kinds=computed(()=>[...new Set(refs.value.map(r=>r.kind))].map(k=>[k,refs.value.filter(r=>r.kind===k).length]))
function follow(r){if(r.kind==='模型')model.value=r.name;else if(r.kind==='标签')tag.value=r.name;else go(r.page)}
const icon={模型:'fa-table text-sky-500',标签:'fa-tag text-brand-500',API:'fa-plug text-emerald-600',查询方案:'fa-magnifying-glass-chart text-amber-500'}
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="数据源管理" desc="登记来源、测试连接、采集元数据。点击数据源查看已采集的表、在哪里被引用和创建信息。"/>
 <DataList v-bind="res" :display="display" :on-open="v=>open=v[0]" :active="open"/>
 <Drawer v-if="open" :title="open" :subtitle="row[2]+' / '+row[3]" width="46rem" @close="open=''">
  <template #icon><span aria-hidden="true" class="grid place-items-center w-10 h-10 shrink-0 rounded-lg bg-slate-800 text-white"><i class="fa-solid fa-database"></i></span></template>
  <template #meta><span class="pill">{{row[1]}}</span><StatusTag :text="row[4]"/><span>创建人</span><UserCell :name="row[6]"/><span>创建于 {{row[7]}}</span><span>最近采集 2025-06-18 02:00</span></template>
  <div class="space-y-6">
   <section>
    <h3 class="drawer-h">被引用 · {{refs.length}} 处<span class="ml-2 font-normal"><span v-for="[k,n] in kinds" :key="k" class="mr-2">{{k}} {{n}}</span></span></h3>
    <div v-if="refs.length" class="rounded-lg border border-slate-100 divide-y divide-slate-100">
     <button v-for="r in refs" :key="r.kind+r.name" class="flex w-full items-center gap-3 px-3 py-2.5 text-left hover:bg-slate-50" @click="follow(r)">
      <i aria-hidden="true" class="fa-solid w-4" :class="icon[r.kind]"></i><span class="min-w-0 flex-1"><b class="text-slate-900">{{r.name}}</b><span class="block text-xs text-slate-500 truncate">{{r.detail}}</span></span><span class="pill">{{r.kind}}</span><i aria-hidden="true" class="fa-solid fa-chevron-right text-10 text-slate-300"></i>
     </button>
    </div>
    <EmptyState v-else text="还没有被引用" hint="把这个数据源的表划分到数据域后，即可基于它定义标签"/>
    <p v-if="refs.length" class="mt-2 text-11 text-amber-700 bg-amber-50 rounded-lg px-3 py-2"><i aria-hidden="true" class="fa-solid fa-circle-info mr-1"></i>修改连接或下线此数据源前，将通知以上引用的负责人</p>
   </section>
   <section>
    <h3 class="drawer-h">已采集的表 · {{tables.length}}</h3>
    <table class="semi-table w-full text-sm">
     <thead><tr><th class="text-left">表名</th><th class="text-left">表注释</th><th class="text-right">行数</th><th class="text-left">模型 / 数据域</th></tr></thead>
     <tbody><tr v-for="t in tables" :key="t.table">
      <td class="font-mono text-slate-900" :class="{'line-through !text-slate-400':t.src==='来源已删除'}">{{t.table}}<span v-if="t.src==='来源已删除'||t.src==='来源已变更'" class="ml-1 pill !bg-rose-50 !text-rose-600 no-underline">{{t.src}}</span></td><td>{{t.cn}}</td><td class="text-right tabular-nums text-slate-500">{{t.count}}</td>
      <td><button v-if="t.model" class="cell-link" @click="model=t.model">{{t.model}}</button><span class="block text-xs" :class="t.domain?'text-slate-500':'text-amber-600'">{{t.domain||UNASSIGNED}}</span></td>
     </tr></tbody>
    </table>
   </section>
  </div>
 </Drawer>
 <ModelDetail v-if="model" :model="model" @close="model=''"/>
 <TagDetail v-if="tag" :name="tag" @close="tag=''" @open-model="model=$event;tag=''"/>
</main>
</template>
