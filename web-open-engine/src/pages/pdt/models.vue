<!--
[INPUT]: resources 提供模型列与样例；mock/catalog 提供业务域 / 数据域树。
[OUTPUT]: 模型列表：展示已登记数据源采集到的全部表（物理表模型）及 SQL / 关联模型，未划分的显示「未划分」；按数据域筛选；「划分域」为模型指定业务域和数据域；点击模型打开字段、数据阅览与血缘；可同步数据源新表、新建 SQL / 关联模型。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供；业务域和数据域在「数据领域」中创建。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,nextTick} from 'vue'
import DataList from "../../components/business/DataList.vue"
import ModelDetail from "../../components/business/ModelDetail.vue"
import {resources} from "../../mock/resources"
import {list,commit} from "../../store/ledger"
import {domainTree,M,UNASSIGNED} from "../../mock/catalog"
const res=resources.models
const tree=computed(()=>domainTree())
const domainFilter=ref('')
const scope=computed(()=>domainFilter.value?v=>domainFilter.value===UNASSIGNED?!v[M.domain]:v[M.domain]===domainFilter.value:null)
const unassigned=computed(()=>list('models',res.seed).filter(r=>!r.values[M.domain]).length)
const display=(v,i)=>(i===M.domain||i===M.business)&&!v[i]?UNASSIGNED:undefined
const options=computed(()=>({类型:['SQL模型','关联模型'],业务域:tree.value.map(b=>b.name),数据域:tree.value.flatMap(b=>b.children.map(c=>c.name)),数据源:list('sources',resources.sources.seed).map(r=>r.values[0]),等级:['F1','F2','F3','F4']}))
const open=ref('')
// 划分域：先选业务域，再选其下的数据域
const dialog=ref(),target=ref(null),pickB=ref(''),pickD=ref('')
const childDomains=computed(()=>tree.value.find(b=>b.name===pickB.value)?.children||[])
// 只接管「划分域」，其余动作交回列表（须同步返回布尔值）
function onAction(action,row){
 if(action!=='划分域')return false
 target.value=row;pickB.value=row.values[M.business]||tree.value[0]?.name||'';pickD.value=row.values[M.domain]||''
 nextTick(()=>dialog.value.showModal());return true
}
function save(){
 const r=target.value
 commit('models',{...r,values:r.values.map((v,i)=>i===M.business?pickB.value:i===M.domain?pickD.value:v)})
 dialog.value.close()
}
const synced=ref('')
function sync(){synced.value='已同步 6 个数据源，没有新表';setTimeout(()=>synced.value='',2500)}
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="模型管理" desc="新增数据源并采集后，数据源的表在这里显示为物理表模型。为模型划分业务域 / 数据域，点击模型查看字段和数据。"/>
 <DataList v-bind="res" :scope="scope" :display="display" :options="options" :on-open="v=>open=v[0]" :on-action="onAction" :active="open" create-text="新建 SQL / 关联模型">
  <template #toolbar>
   <select v-model="domainFilter" class="control" aria-label="数据域">
    <option value="">全部数据域</option><option :value="UNASSIGNED">未划分（{{unassigned}}）</option>
    <optgroup v-for="b in tree" :key="b.id" :label="b.name"><option v-for="d in b.children" :key="d.id" :value="d.name">{{d.name}}</option></optgroup>
   </select>
   <button class="minor" :title="synced||'从已登记数据源采集新表'" @click.stop="sync"><i aria-hidden="true" class="fa-solid" :class="synced?'fa-circle-check text-emerald-500':'fa-rotate'"></i>{{synced||'同步数据源表'}}</button>
  </template>
 </DataList>
 <dialog ref="dialog" class="p-6 rounded-2xl w-[440px] max-w-[94vw]" aria-label="划分域" @click.stop>
  <form v-if="target" @submit.prevent="save">
   <h2 class="!text-lg font-semibold">划分「{{target.values[0]}}」</h2>
   <p class="text-xs text-slate-500 mt-1 mb-4"><code>{{target.values[M.source]}} · {{target.values[M.table]}}</code></p>
   <label class="text-sm block">业务域<select v-model="pickB" class="field" required @change="pickD=''"><option v-for="b in tree" :key="b.id">{{b.name}}</option></select></label>
   <label class="text-sm block mt-3">数据域<select v-model="pickD" class="field" required><option value="" disabled>请选择</option><option v-for="d in childDomains" :key="d.id">{{d.name}}</option></select></label>
   <p v-if="!childDomains.length" class="mt-2 text-xs text-amber-600">该业务域下还没有数据域，请先到「数据领域」新建</p>
   <div class="flex justify-end gap-3 mt-6"><button type="button" class="minor" @click="dialog.close()">取消</button><button class="primary" :disabled="!pickD">确认划分</button></div>
  </form>
 </dialog>
 <ModelDetail v-if="open" :model="open" @close="open=''"/>
</main>
</template>
