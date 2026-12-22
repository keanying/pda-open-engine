<!--
[INPUT]: 本地业务域 / 数据域、模型和标签；ModelView 的数据阅览、字段、标签与血缘。
[OUTPUT]: 标签目录：左侧业务域 → 数据域树（按标签数计数）；选数据域后列出域内模型，选模型后阅览数据（列就是指标，列头悬停看字段描述和关联标签），可切到字段、标签、血缘；不符合需要时从字段或右上角新建标签。选业务域时列出其数据域。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供；新建的标签在「标签定义」中维护。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,watch} from 'vue'
import DomainTree from '../../components/business/DomainTree.vue'
import ModelView from '../../components/business/ModelView.vue'
import TagDetail from '../../components/business/TagDetail.vue'
import {domainTree,modelsIn,tagsOf,modelRow,M} from '../../mock/catalog'
import {ui,go} from '../../store/workspace'
const first=domainTree()[0]
const node=ref(first?.children[0]?'d:'+first.children[0].name:'')
const kind=computed(()=>node.value.slice(0,1)),name=computed(()=>node.value.slice(2))
const business=computed(()=>domainTree().find(b=>kind.value==='b'?b.name===name.value:b.children.some(c=>c.name===name.value)))
const term=ref('')
const list=computed(()=>kind.value==='d'?modelsIn(name.value).filter(m=>[m.values[0],m.values[M.table]].join(' ').toLowerCase().includes(term.value.trim().toLowerCase())):[])
const model=ref('')
watch(list,l=>{if(!l.some(m=>m.values[0]===model.value))model.value=l[0]?.values[0]||''},{immediate:true})
const row=computed(()=>modelRow(model.value)?.values||[])
const tagCount=d=>modelsIn(d).reduce((n,m)=>n+tagsOf(m.values[0]).length,0)
const count=(k,n)=>k==='b'?n.children.reduce((s,c)=>s+tagCount(c.name),0):tagCount(n.name)
const stats=computed(()=>kind.value==='d'?{models:modelsIn(name.value).length,tags:tagCount(name.value),owner:business.value?.children.find(c=>c.name===name.value)?.owner}:null)
const tag=ref('')
function newTag(){ui.newTag={model:model.value,field:'',name:''};go('definition')}
function query(){ui.asset=model.value;go('modelQuery')}
</script>
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-1">
 <div id="layout" class="grid grid-cols-1 lg:grid-cols-[232px_minmax(0,1fr)] gap-4">
  <aside id="domain-tree" v-fill class="panel fill-panel self-start flex flex-col">
   <div class="flex items-center justify-between mb-3">
    <h2 class="font-semibold">数据目录</h2>
    <button class="op-icon" title="在「数据领域」中管理业务域和数据域" aria-label="管理数据领域" @click.stop="go('domains')"><i aria-hidden="true" class="fa-solid fa-gear text-xs"></i></button>
   </div>
   <DomainTree v-model="node" :count="count"/>
   <div v-if="stats" class="mt-auto pt-4"><div class="p-3 rounded-lg bg-slate-50 text-xs space-y-1">
    <div class="text-11 text-slate-500">{{name}}</div>
    <div class="flex justify-between"><span class="text-slate-600">模型</span><b>{{stats.models}}</b></div>
    <div class="flex justify-between"><span class="text-slate-600">标签</span><b>{{stats.tags}}</b></div>
    <div class="flex justify-between"><span class="text-slate-600">数据负责人</span><b>{{stats.owner}}</b></div>
   </div></div>
  </aside>

  <div id="content" class="min-w-0 space-y-4">
   <!-- 选中业务域：先选数据域 -->
   <section v-if="kind!=='d'" class="panel">
    <h2 class="font-semibold mb-1">{{business?.name||'数据目录'}}</h2>
    <p class="text-xs text-slate-500 mb-4">选择数据域，查看域内模型和标签</p>
    <div v-if="business?.children.length" class="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
     <button v-for="d in business.children" :key="d.id" class="text-left rounded-lg border border-slate-100 p-4 hover:border-brand-300 hover:bg-brand-50/40" @click="node='d:'+d.name">
      <div class="flex items-center gap-2"><i aria-hidden="true" class="fa-regular fa-folder text-sky-500"></i><b>{{d.name}}</b></div>
      <p class="mt-1 text-xs text-slate-500">{{d.note||'暂无说明'}}</p>
      <p class="mt-3 text-xs text-slate-400">模型 {{modelsIn(d.name).length}} · 标签 {{tagCount(d.name)}}</p>
     </button>
    </div>
    <EmptyState v-else text="还没有数据域" hint="在「数据领域」中为业务域新建数据域"><button class="minor" @click.stop="go('domains')">去数据领域</button></EmptyState>
   </section>

   <template v-else>
    <!-- 域内模型 -->
    <section id="model-list" class="panel">
     <div class="flex flex-wrap items-center gap-2 mb-3">
      <h2 class="font-semibold mr-auto"><span class="text-slate-400 font-normal">{{business?.name}} ›</span> {{name}} <small class="text-xs text-slate-400 font-normal">模型 {{list.length}}</small></h2>
      <label class="search-box"><i aria-hidden="true" class="fa-solid fa-magnifying-glass"></i><input v-model="term" type="search" placeholder="搜索模型或表名" aria-label="搜索模型"></label>
      <button class="primary" :disabled="!model" @click.stop="newTag"><i aria-hidden="true" class="fa-solid fa-plus text-xs"></i>新建标签</button>
     </div>
     <div v-if="list.length" class="grid gap-2 sm:grid-cols-2 xl:grid-cols-4">
      <button v-for="m in list" :key="m.id" class="text-left rounded-lg border px-3 py-2.5 transition" :class="model===m.values[0]?'border-brand-400 bg-brand-50 ring-1 ring-brand-200':'border-slate-100 hover:border-slate-300'" :aria-pressed="model===m.values[0]" @click="model=m.values[0]">
       <div class="flex items-center gap-2"><i aria-hidden="true" class="fa-solid fa-table text-sky-500 text-xs"></i><b class="truncate">{{m.values[0]}}</b><span class="ml-auto pill !bg-slate-100 !text-slate-600">{{m.values[M.level]}}</span></div>
       <code class="block mt-0.5 text-11 text-slate-400 truncate">{{m.values[M.table]}}</code>
       <p class="mt-1.5 text-11 text-slate-500">字段 {{m.values[M.count]}} · 标签 {{tagsOf(m.values[0]).length}} · {{m.values[M.type]}}</p>
      </button>
     </div>
     <EmptyState v-else :text="term?'没有找到匹配的模型':'这个数据域还没有模型'" :hint="term?'换个关键词':'在「模型管理」中把数据源的表划分到这个数据域'"><button v-if="!term" class="minor" @click.stop="go('models')">去模型管理</button></EmptyState>
    </section>

    <!-- 选中模型：数据阅览 / 字段 / 标签 / 血缘 -->
    <section v-if="model" id="model-view" class="panel">
     <div class="flex flex-wrap items-start gap-3 mb-4">
      <div class="min-w-0 flex-1"><h2 class="!text-base font-semibold">{{model}}</h2><p class="text-xs text-slate-500 mt-0.5"><code>{{row[M.source]}} · {{row[M.table]}}</code> · {{row[M.type]}} · {{row[M.level]}}</p></div>
      <button class="minor" @click.stop="query"><i aria-hidden="true" class="fa-solid fa-magnifying-glass-chart text-xs"></i>模型查询</button>
     </div>
     <ModelView :model="model" @open-tag="tag=$event"/>
    </section>
   </template>
  </div>
 </div>
 <TagDetail v-if="tag" :name="tag" @close="tag=''" @open-model="model=$event;tag=''"/>
</main>
</template>
