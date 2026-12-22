<!--
[INPUT]: resources 提供模型列与样例；mock/catalog 提供业务域 / 数据域树、预划分规则与同步。
[OUTPUT]: 模型列表：只有物理表模型，即已登记数据源采集到的全部表。同步数据源表时按数据域的表名匹配预划分：命中的标为「待确认」并带建议的业务域 / 数据域，可逐个或批量「确认划分」，也可「划分域」改选；未命中的为「未划分」。按数据域 / 待确认 / 未划分筛选；点击模型打开字段、数据阅览与血缘；不提供手工新建模型。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供；业务域、数据域及表名匹配在「数据领域」中维护。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,nextTick} from 'vue'
import DataList from "../../components/business/DataList.vue"
import ModelDetail from "../../components/business/ModelDetail.vue"
import {resources} from "../../mock/resources"
import {list,commit} from "../../store/ledger"
import {domainTree,M,UNASSIGNED,syncTables} from "../../mock/catalog"
const res=resources.models
const PENDING='待确认'
const tree=computed(()=>domainTree())
const domainFilter=ref('')
const rows=computed(()=>list('models',res.seed))
const scope=computed(()=>{
 const f=domainFilter.value
 if(!f)return null
 if(f===PENDING)return v=>v[M.assign]===PENDING
 if(f===UNASSIGNED)return v=>!v[M.domain]
 return v=>v[M.domain]===f&&v[M.assign]!==PENDING
})
const pending=computed(()=>rows.value.filter(r=>r.values[M.assign]===PENDING))
const unassigned=computed(()=>rows.value.filter(r=>!r.values[M.domain]).length)
// 待确认的模型在业务域 / 数据域后标「建议」
const display=(v,i)=>{
 if(i!==M.domain&&i!==M.business)return undefined
 if(!v[i])return UNASSIGNED
 return v[M.assign]===PENDING?v[i]+'（建议）':undefined
}
const actionsFor=v=>v[M.assign]===PENDING?['确认划分','划分域','查询']:['划分域','查询']
const options=computed(()=>({业务域:tree.value.map(b=>b.name),数据域:tree.value.flatMap(b=>b.children.map(c=>c.name)),数据源:list('sources',resources.sources.seed).map(r=>r.values[0]),等级:['F1','F2','F3','F4'],划分状态:['已确认',PENDING,'未划分']}))
const open=ref('')
const set=(r,b,d)=>commit('models',{...r,values:r.values.map((v,i)=>i===M.business?b:i===M.domain?d:i===M.assign?(d?'已确认':'未划分'):v)})
// 划分域：先选业务域，再选其下的数据域
const dialog=ref(),target=ref(null),pickB=ref(''),pickD=ref('')
const childDomains=computed(()=>tree.value.find(b=>b.name===pickB.value)?.children||[])
// 只接管「确认划分」「划分域」，其余动作交回列表（须同步返回布尔值）
function onAction(action,row){
 if(action==='确认划分'){set(row,row.values[M.business],row.values[M.domain]);flash('已确认「'+row.values[0]+'」划分到 '+row.values[M.domain]);return true}
 if(action!=='划分域')return false
 target.value=row;pickB.value=row.values[M.business]||tree.value[0]?.name||'';pickD.value=row.values[M.domain]||''
 nextTick(()=>dialog.value.showModal());return true
}
function save(){set(target.value,pickB.value,pickD.value);dialog.value.close()}
function confirmAll(){const n=pending.value.length;for(const r of pending.value)set(r,r.values[M.business],r.values[M.domain]);flash('已确认 '+n+' 个模型的划分')}
const note=ref('')
let timer
function flash(t){note.value=t;clearTimeout(timer);timer=setTimeout(()=>note.value='',3000)}
function sync(){
 const r=syncTables()
 flash(r.added.length?`新增 ${r.added.length} 张表：${r.pending} 张按规则预划分待确认，${r.free} 张未划分`:'已同步全部数据源，没有新表')
 if(r.pending)domainFilter.value=PENDING
}
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="模型管理" desc="数据源采集到的表在这里显示为物理表模型。同步时按数据域的表名匹配预划分，命中的标为「待确认」，确认后才进入标签目录；未命中的为「未划分」，需手动划分。"/>
 <div v-if="pending.length" id="pending-bar" class="panel !py-2.5 flex flex-wrap items-center gap-3 text-sm" @click.stop>
  <i aria-hidden="true" class="fa-solid fa-wand-magic-sparkles text-amber-500"></i>
  <span><b>{{pending.length}}</b> 个模型已按表名匹配预划分，确认后进入标签目录</span>
  <button class="minor !h-7" @click="domainFilter=PENDING">只看待确认</button>
  <button class="primary !h-7 ml-auto" @click="confirmAll">全部确认</button>
 </div>
 <p v-if="note" role="status" class="text-xs text-emerald-600"><i aria-hidden="true" class="fa-solid fa-circle-check mr-1"></i>{{note}}</p>
 <DataList v-bind="res" :scope="scope" :display="display" :options="options" :actions-for="actionsFor" :on-open="v=>open=v[0]" :on-action="onAction" :active="open" :creatable="false">
  <template #toolbar>
   <select v-model="domainFilter" class="control" aria-label="数据域">
    <option value="">全部数据域</option><option :value="PENDING">待确认（{{pending.length}}）</option><option :value="UNASSIGNED">未划分（{{unassigned}}）</option>
    <optgroup v-for="b in tree" :key="b.id" :label="b.name"><option v-for="d in b.children" :key="d.id" :value="d.name">{{d.name}}</option></optgroup>
   </select>
   <button class="minor" title="从已登记数据源采集新表，并按表名匹配预划分" @click.stop="sync"><i aria-hidden="true" class="fa-solid fa-rotate"></i>同步数据源表</button>
  </template>
 </DataList>
 <dialog ref="dialog" class="p-6 rounded-2xl w-[440px] max-w-[94vw]" aria-label="划分域" @click.stop>
  <form v-if="target" @submit.prevent="save">
   <h2 class="!text-lg font-semibold">划分「{{target.values[0]}}」</h2>
   <p class="text-xs text-slate-500 mt-1 mb-4"><code>{{target.values[M.source]}} · {{target.values[M.table]}}</code><span v-if="target.values[M.assign]===PENDING" class="ml-2 text-amber-600">建议：{{target.values[M.domain]}}</span></p>
   <label class="text-sm block">业务域<select v-model="pickB" class="field" required @change="pickD=''"><option v-for="b in tree" :key="b.id">{{b.name}}</option></select></label>
   <label class="text-sm block mt-3">数据域<select v-model="pickD" class="field" required><option value="" disabled>请选择</option><option v-for="d in childDomains" :key="d.id">{{d.name}}</option></select></label>
   <p v-if="!childDomains.length" class="mt-2 text-xs text-amber-600">该业务域下还没有数据域，请先到「数据领域」新建</p>
   <div class="flex justify-end gap-3 mt-6"><button type="button" class="minor" @click="dialog.close()">取消</button><button class="primary" :disabled="!pickD">确认划分</button></div>
  </form>
 </dialog>
 <ModelDetail v-if="open" :model="open" @close="open=''"/>
</main>
</template>
