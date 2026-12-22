<!--
[INPUT]: 本地业务域、数据域、模型和标签列表。
[OUTPUT]: 左侧业务域 → 数据域树（新建业务域、在业务域下新建数据域、删除）；右侧选中业务域时列出其数据域，选中数据域时列出域内模型和标签，可把「未划分」的模型归入该数据域、在域内新建标签。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供；资产组织的起点。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,nextTick} from 'vue'
import DomainTree from '../../components/business/DomainTree.vue'
import ModelDetail from '../../components/business/ModelDetail.vue'
import TagDetail from '../../components/business/TagDetail.vue'
import {domainTree,models,modelsIn,tagsOf,M} from '../../mock/catalog'
import {commit} from '../../store/ledger'
import {ui,go} from '../../store/workspace'
const tree=ref()
const first=domainTree()[0]
const node=ref(first?.children[0]?'d:'+first.children[0].name:first?'b:'+first.name:'')
const kind=computed(()=>node.value.slice(0,1)),name=computed(()=>node.value.slice(2))
const business=computed(()=>domainTree().find(b=>kind.value==='b'?b.name===name.value:b.children.some(c=>c.name===name.value)))
const domain=computed(()=>business.value?.children.find(c=>c.name===name.value))
const domainModels=computed(()=>kind.value==='d'?modelsIn(name.value):[])
const domainTags=computed(()=>domainModels.value.flatMap(m=>tagsOf(m.values[0])))
const tagCount=d=>modelsIn(d).reduce((n,m)=>n+tagsOf(m.values[0]).length,0)
const count=(k,n)=>k==='b'?n.children.length:modelsIn(n.name).length
const model=ref(''),tag=ref('')
// 归入模型：从「未划分」的模型中勾选
const dialog=ref(),picked=ref([])
const free=computed(()=>models().filter(m=>!m.values[M.domain]))
async function assign(){picked.value=[];await nextTick();dialog.value.showModal()}
function save(){
 for(const m of models().filter(m=>picked.value.includes(m.values[0])))commit('models',{...m,values:m.values.map((v,i)=>i===M.domain?name.value:i===M.business?business.value.name:v)})
 dialog.value.close()
}
function newTag(){ui.newTag={model:domainModels.value[0]?.values[0]||'',field:'',name:''};go('definition')}
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="数据领域" desc="先建业务域，再在业务域下建数据域；数据域下归入模型、定义标签。"/>
 <SideLayout title="业务域" width="200px" :count="domainTree().length">
  <template #actions><button class="op-icon" title="新建业务域" aria-label="新建业务域" @click.stop="tree.add('')"><i aria-hidden="true" class="fa-solid fa-plus text-xs"></i></button></template>
  <template #side><DomainTree ref="tree" v-model="node" editable :count="count"/></template>

  <EmptyState v-if="!business" text="还没有业务域" hint="点左上角「+」新建业务域，再在业务域下新建数据域"/>

  <!-- 业务域：列出下属数据域 -->
  <div v-else-if="kind==='b'" class="space-y-4">
   <section class="panel">
    <div class="flex flex-wrap items-start gap-3">
     <span aria-hidden="true" class="grid place-items-center w-10 h-10 rounded-lg bg-brand-50 text-brand-600"><i class="fa-solid fa-briefcase"></i></span>
     <div class="min-w-0 flex-1"><h2 class="!text-lg font-semibold">{{business.name}}</h2><p class="text-xs text-slate-500 mt-0.5"><code>{{business.code}}</code> · {{business.note||'暂无说明'}}</p></div>
     <UserCell :name="business.owner"/>
    </div>
   </section>
   <section class="panel">
    <div class="flex items-center gap-2 mb-3"><h2 class="font-semibold mr-auto">数据域 <small class="text-xs text-slate-400 font-normal">{{business.children.length}}</small></h2><button class="primary" @click.stop="tree.add(business.name)"><i aria-hidden="true" class="fa-solid fa-plus text-xs"></i>新建数据域</button></div>
    <table v-if="business.children.length" class="semi-table w-full text-sm">
     <thead><tr><th class="text-left">数据域</th><th class="text-left">编码</th><th class="text-left">负责人</th><th class="text-right">模型</th><th class="text-right">标签</th><th class="text-left">说明</th></tr></thead>
     <tbody><tr v-for="d in business.children" :key="d.id" class="cursor-pointer" tabindex="0" @click="node='d:'+d.name" @keydown.enter="node='d:'+d.name">
      <td><b class="cell-link">{{d.name}}</b></td><td class="font-mono text-xs text-slate-500">{{d.code}}</td><td><UserCell :name="d.owner"/></td>
      <td class="text-right tabular-nums">{{modelsIn(d.name).length}}</td><td class="text-right tabular-nums">{{tagCount(d.name)}}</td><td class="text-slate-500">{{d.note||'—'}}</td>
     </tr></tbody>
    </table>
    <EmptyState v-else text="这个业务域下还没有数据域" hint="数据域用来归类模型和标签"/>
   </section>
  </div>

  <!-- 数据域：域内模型与标签 -->
  <div v-else class="space-y-4">
   <section class="panel">
    <div class="flex flex-wrap items-start gap-3">
     <span aria-hidden="true" class="grid place-items-center w-10 h-10 rounded-lg bg-sky-50 text-sky-600"><i class="fa-regular fa-folder-open"></i></span>
     <div class="min-w-0 flex-1"><p class="text-xs text-slate-400">{{business.name}} ›</p><h2 class="!text-lg font-semibold">{{domain.name}}</h2><p class="text-xs text-slate-500 mt-0.5"><code>{{domain.code}}</code> · {{domain.note||'暂无说明'}}</p></div>
     <dl class="flex gap-6 text-center"><div><dt class="text-11 text-slate-400">模型</dt><dd class="text-lg font-semibold">{{domainModels.length}}</dd></div><div><dt class="text-11 text-slate-400">标签</dt><dd class="text-lg font-semibold">{{domainTags.length}}</dd></div><div><dt class="text-11 text-slate-400">数据负责人</dt><dd class="mt-1"><UserCell :name="domain.owner"/></dd></div></dl>
    </div>
   </section>
   <section class="panel">
    <div class="flex flex-wrap items-center gap-2 mb-3"><h2 class="font-semibold mr-auto">模型 <small class="text-xs text-slate-400 font-normal">{{domainModels.length}}</small></h2><button class="minor" @click.stop="assign"><i aria-hidden="true" class="fa-solid fa-right-to-bracket text-xs"></i>归入模型<span v-if="free.length" class="ml-1 text-xs text-slate-400">{{free.length}} 个未划分</span></button></div>
    <table v-if="domainModels.length" class="semi-table w-full text-sm">
     <thead><tr><th class="text-left">模型</th><th class="text-left">表名</th><th class="text-left">类型</th><th class="text-left">数据源</th><th class="text-left">等级</th><th class="text-right">字段</th><th class="text-right">标签</th></tr></thead>
     <tbody><tr v-for="m in domainModels" :key="m.id" class="cursor-pointer" tabindex="0" @click="model=m.values[0]" @keydown.enter="model=m.values[0]">
      <td><b class="cell-link">{{m.values[0]}}</b></td><td class="font-mono text-xs text-slate-500">{{m.values[M.table]}}</td><td><span class="pill">{{m.values[M.type]}}</span></td><td>{{m.values[M.source]}}</td><td>{{m.values[M.level]}}</td><td class="text-right tabular-nums">{{m.values[M.count]}}</td><td class="text-right tabular-nums">{{tagsOf(m.values[0]).length}}</td>
     </tr></tbody>
    </table>
    <EmptyState v-else text="这个数据域还没有模型" hint="新增数据源后，表会出现在模型管理中，可在这里归入"><button class="primary" @click.stop="assign">归入模型</button></EmptyState>
   </section>
   <section class="panel">
    <div class="flex flex-wrap items-center gap-2 mb-3"><h2 class="font-semibold mr-auto">标签 <small class="text-xs text-slate-400 font-normal">{{domainTags.length}}</small></h2><button class="primary" :disabled="!domainModels.length" :title="domainModels.length?'':'先归入模型'" @click.stop="newTag"><i aria-hidden="true" class="fa-solid fa-plus text-xs"></i>新建标签</button></div>
    <table v-if="domainTags.length" class="semi-table w-full text-sm">
     <thead><tr><th class="text-left">标签</th><th class="text-left">类型</th><th class="text-left">模型</th><th class="text-left">等级</th><th class="text-left">口径</th><th class="text-left">状态</th></tr></thead>
     <tbody><tr v-for="t in domainTags" :key="t.id" class="cursor-pointer" tabindex="0" @click="tag=t.values[0]" @keydown.enter="tag=t.values[0]">
      <td><b class="cell-link">{{t.values[0]}}</b><code class="block text-11 text-slate-400">{{t.values[1]}}</code></td><td><span class="pill">{{t.values[2]}}</span></td><td>{{t.values[3]}}</td><td>{{t.values[4]}}</td><td class="text-slate-600">{{t.values[5]}}</td><td><StatusTag :text="t.values[6]"/></td>
     </tr></tbody>
    </table>
    <EmptyState v-else text="这个数据域还没有标签" hint="标签基于域内模型的字段定义"/>
   </section>
  </div>
 </SideLayout>

 <dialog ref="dialog" class="p-6 rounded-2xl w-[520px] max-w-[94vw]" aria-label="归入模型" @click.stop>
  <form @submit.prevent="save">
   <h2 class="!text-lg font-semibold">归入「{{name}}」</h2>
   <p class="text-xs text-slate-500 mt-1 mb-4">以下是尚未划分业务域 / 数据域的模型（来自已登记数据源的表）。</p>
   <div v-if="free.length" class="max-h-72 overflow-y-auto divide-y divide-slate-100 rounded-lg border border-slate-100">
    <label v-for="m in free" :key="m.id" class="flex items-center gap-3 px-3 py-2.5 text-sm hover:bg-slate-50"><input type="checkbox" v-model="picked" :value="m.values[0]"><span class="flex-1"><b>{{m.values[0]}}</b><code class="block text-11 text-slate-400">{{m.values[M.source]}} · {{m.values[M.table]}}</code></span><span class="pill">{{m.values[M.level]}}</span></label>
   </div>
   <EmptyState v-else text="没有未划分的模型" hint="新增数据源并采集元数据后，新表会出现在这里"/>
   <div class="flex justify-end gap-3 mt-5"><button type="button" class="minor" @click="dialog.close()">取消</button><button class="primary" :disabled="!picked.length">归入 {{picked.length||''}} 个模型</button></div>
  </form>
 </dialog>
 <ModelDetail v-if="model" :model="model" @close="model=''"/>
 <TagDetail v-if="tag" :name="tag" @close="tag=''" @open-model="model=$event;tag=''"/>
</main>
</template>
