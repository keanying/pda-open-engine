<!--
[INPUT]: 本地业务域 / 数据域、已确认划分的模型和标签；ModelView 的数据阅览、字段、标签与血缘。
[OUTPUT]: 标签目录：左侧紧凑目录树 业务域 → 数据域 → 模型（按标签数计数，顶部可搜索模型或表名），点数据域展开并选中第一个模型；右侧直接阅览所选模型的数据（列就是指标，列头悬停看字段描述和关联标签），可切到字段、标签、血缘，可新建标签、模型查询。选业务域时列出其数据域。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供；新建的标签在「标签定义」中维护；待确认划分和已归档的模型不进目录，来源异常的模型在树上标红。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed} from 'vue'
import DomainTree from '../../components/business/DomainTree.vue'
import ModelView from '../../components/business/ModelView.vue'
import TagDetail from '../../components/business/TagDetail.vue'
import {domainTree,modelsIn,tagsOf,modelRow,modelIssue,SRC_BAD,M} from '../../mock/catalog'
import {ui,go} from '../../store/workspace'
// 默认选中第一个有模型的数据域里的第一个模型
const firstModel=domainTree().flatMap(b=>b.children).map(d=>modelsIn(d.name)[0]).find(Boolean)
const node=ref(firstModel?'m:'+firstModel.values[0]:'')
const term=ref('')
const kind=computed(()=>node.value.slice(0,1)),name=computed(()=>node.value.slice(2))
const model=computed(()=>kind.value==='m'?name.value:'')
const row=computed(()=>modelRow(model.value)?.values||[])
// 当前数据域：选模型时取模型所在的数据域
const domainName=computed(()=>kind.value==='d'?name.value:kind.value==='m'?row.value[M.domain]:'')
const business=computed(()=>domainTree().find(b=>kind.value==='b'?b.name===name.value:b.children.some(c=>c.name===domainName.value)))
const tagCount=d=>modelsIn(d).reduce((n,m)=>n+tagsOf(m.values[0]).length,0)
const count=(k,n)=>k==='b'?n.children.reduce((s,c)=>s+tagCount(c.name),0):tagCount(n.name)
const modelCount=m=>tagsOf(m.values[0]).length
// 来源异常的模型在树上标红，阅览区顶部提示
const mark=m=>SRC_BAD.includes(m.values[M.src])?m.values[M.src]:''
const issue=computed(()=>model.value?modelIssue(model.value):null)
const stats=computed(()=>domainName.value?{models:modelsIn(domainName.value).length,tags:tagCount(domainName.value),owner:business.value?.children.find(c=>c.name===domainName.value)?.owner}:null)
const tag=ref('')
function newTag(){ui.newTag={model:model.value,field:'',name:''};go('definition')}
function query(){ui.asset=model.value;go('modelQuery')}
</script>
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-1">
 <div id="layout" class="grid grid-cols-1 lg:grid-cols-[232px_minmax(0,1fr)] gap-4">
  <aside id="domain-tree" v-fill class="panel fill-panel self-start flex flex-col">
   <div class="flex items-center justify-between mb-2">
    <h2 class="font-semibold">数据目录</h2>
    <button class="op-icon" title="在「数据领域」中管理业务域和数据域" aria-label="管理数据领域" @click.stop="go('domains')"><i aria-hidden="true" class="fa-solid fa-gear text-xs"></i></button>
   </div>
   <label class="search-box !w-full mb-2" @click.stop><i aria-hidden="true" class="fa-solid fa-magnifying-glass"></i><input v-model="term" type="search" placeholder="搜索模型或表名" aria-label="搜索模型"></label>
   <div class="min-h-0 flex-1 overflow-y-auto">
    <DomainTree v-model="node" models :filter="term" :count="count" :model-count="modelCount" :mark="mark"/>
    <EmptyState v-if="term&&!domainTree().some(b=>b.children.some(d=>modelsIn(d.name).some(m=>[m.values[0],m.values[M.table]].join(' ').toLowerCase().includes(term.trim().toLowerCase()))))" text="没有匹配的模型" hint="换个关键词"/>
   </div>
   <div v-if="stats" class="pt-3"><div class="p-3 rounded-lg bg-slate-50 text-xs space-y-1">
    <div class="text-11 text-slate-500">{{domainName}}</div>
    <div class="flex justify-between"><span class="text-slate-600">模型</span><b>{{stats.models}}</b></div>
    <div class="flex justify-between"><span class="text-slate-600">标签</span><b>{{stats.tags}}</b></div>
    <div class="flex justify-between"><span class="text-slate-600">数据负责人</span><b>{{stats.owner}}</b></div>
   </div></div>
  </aside>

  <div id="content" class="min-w-0">
   <!-- 选中业务域：列出数据域 -->
   <section v-if="kind==='b'||!node" class="panel">
    <h2 class="font-semibold mb-1">{{business?.name||'数据目录'}}</h2>
    <p class="text-xs text-slate-500 mb-4">选择数据域，展开查看域内模型</p>
    <div v-if="business?.children.length" class="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
     <button v-for="d in business.children" :key="d.id" class="text-left rounded-lg border border-slate-100 p-4 hover:border-brand-300 hover:bg-brand-50/40" @click="node=modelsIn(d.name)[0]?'m:'+modelsIn(d.name)[0].values[0]:'d:'+d.name">
      <div class="flex items-center gap-2"><i aria-hidden="true" class="fa-regular fa-folder text-sky-500"></i><b>{{d.name}}</b></div>
      <p class="mt-1 text-xs text-slate-500">{{d.note||'暂无说明'}}</p>
      <p class="mt-3 text-xs text-slate-400">模型 {{modelsIn(d.name).length}} · 标签 {{tagCount(d.name)}}</p>
     </button>
    </div>
    <EmptyState v-else text="还没有数据域" hint="在「数据领域」中为业务域新建数据域"><button class="minor" @click.stop="go('domains')">去数据领域</button></EmptyState>
   </section>

   <!-- 选中数据域但域内没有模型 -->
   <section v-else-if="kind==='d'" class="panel">
    <h2 class="font-semibold"><span class="text-slate-400 font-normal">{{business?.name}} ›</span> {{name}}</h2>
    <EmptyState text="这个数据域还没有模型" hint="在「模型管理」中确认或划分数据源的表到这个数据域"><button class="minor" @click.stop="go('models')">去模型管理</button></EmptyState>
   </section>

   <!-- 选中模型：数据阅览 / 字段 / 标签 / 血缘 -->
   <section v-else id="model-view" class="panel">
    <div class="flex flex-wrap items-start gap-3 mb-4">
     <div class="min-w-0 flex-1">
      <p class="text-xs text-slate-400">{{business?.name}} › {{domainName}}</p>
      <h2 class="!text-base font-semibold mt-0.5">{{model}}</h2>
      <p class="text-xs text-slate-500 mt-0.5"><code>{{row[M.source]}} · {{row[M.table]}}</code> · {{row[M.level]}} · 字段 {{row[M.count]}} · 标签 {{tagsOf(model).length}}</p>
     </div>
     <button class="minor" @click.stop="query"><i aria-hidden="true" class="fa-solid fa-magnifying-glass-chart text-xs"></i>模型查询</button>
     <button class="primary" @click.stop="newTag"><i aria-hidden="true" class="fa-solid fa-plus text-xs"></i>新建标签</button>
    </div>
    <p v-if="issue" class="mb-3 rounded-lg border border-rose-200 bg-rose-50/70 px-3 py-2 text-xs text-rose-700" @click.stop><i aria-hidden="true" class="fa-solid fa-triangle-exclamation mr-1"></i><b>{{issue.state}}</b>：暂停计算的标签 {{issue.paused.join('、')||'无'}}；已通知 {{issue.notified.join('、')}}<button class="ml-2 underline" @click="go('models')">去模型管理处理</button></p>
    <ModelView :key="model" :model="model" @open-tag="tag=$event"/>
   </section>
  </div>
 </div>
 <TagDetail v-if="tag" :name="tag" @close="tag=''" @open-model="node='m:'+$event;tag=''"/>
</main>
</template>
