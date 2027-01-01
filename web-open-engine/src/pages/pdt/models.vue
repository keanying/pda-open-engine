<!--
[INPUT]: StarCatalog 按会话环境读取 StarRocks 目录。以下为个人目录。MetricWorkbench 提供当前环境的本体映射和关系画布。当前环境已配置的来源表目录。resources 提供模型列。按账号授权筛选模型；mock/catalog 提供业务域 / 数据域树、预划分规则与同步。v-choice 选择业务域和数据域。
[OUTPUT]: 联机环境优先显示共享资产。个人视图提供以下操作。字段数按授权投影。模型列表：只有物理表模型，即已登记数据源采集到的全部表。同步数据源表时按数据域的表名匹配预划分：命中的标为「待确认」并带建议的业务域 / 数据域，可逐个或批量「确认划分」，也可「划分域」改选；未命中的为「未划分」。同步同时比对来源：表被删标「来源已删除」可「归档」，字段被删或改类型标「来源已变更」可「确认变更」，新增字段自动同步；已归档的默认隐藏。按数据域 / 待确认 / 未划分筛选；点击模型打开字段、数据阅览与血缘；不提供手工新建模型。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供；业务域、数据域及表名匹配在「数据领域」中维护。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import StarCatalog from '../../modules/pdt/StarCatalog.vue'
import {source as catalogSource} from '../../store/catalog.js'
import {ref as toggleRef} from 'vue'
const personalView=toggleRef(false)
import MetricWorkbench from '../../components/data/MetricWorkbench.vue'
import {ref,computed,nextTick} from 'vue'
import DataList from "../../components/data/DataList.vue"
import ModelDetail from "../../modules/pdt/ModelDetail.vue"
import {resources} from "../../mock/resources"
import {list,commit} from "../../store/ledger"
import {canModel} from "../../store/identity"
import {modelSpec,models,domainTree,M,UNASSIGNED,syncTables,setSource,SRC_BAD} from "../../mock/catalog"
const res=resources.models
const PENDING='待确认',BAD='来源异常',ARCHIVED='已归档'
const tree=computed(()=>domainTree())
const domainFilter=ref('')
const rows=computed(models)
const scope=computed(()=>{
 const f=domainFilter.value
 if(!f)return v=>v[M.src]!==ARCHIVED
 if(f===ARCHIVED)return v=>v[M.src]===ARCHIVED
 if(f===BAD)return v=>SRC_BAD.includes(v[M.src])
 if(f===PENDING)return v=>v[M.assign]===PENDING
 if(f===UNASSIGNED)return v=>!v[M.domain]
 return v=>v[M.domain]===f&&v[M.assign]!==PENDING
})
const pending=computed(()=>rows.value.filter(r=>r.values[M.assign]===PENDING))
const unassigned=computed(()=>rows.value.filter(r=>!r.values[M.domain]).length)
const bad=computed(()=>rows.value.filter(r=>SRC_BAD.includes(r.values[M.src])))
const archived=computed(()=>rows.value.filter(r=>r.values[M.src]===ARCHIVED).length)
// 待确认的模型在业务域 / 数据域后标「建议」
const display=(v,i)=>{
 if(i===M.count)return modelSpec(v[0]).fields.length
 if(i!==M.domain&&i!==M.business)return undefined
 if(!v[i])return UNASSIGNED
 return v[M.assign]===PENDING?v[i]+'（建议）':undefined
}
const actionsFor=v=>v[M.src]===ARCHIVED?[]:v[M.src]==='来源已删除'?['归档','查询']:v[M.src]==='来源已变更'?['确认变更','划分域','查询']:v[M.assign]===PENDING?['确认划分','划分域','查询']:['划分域','查询']
const flagFor=v=>SRC_BAD.includes(v[M.src])?v[M.src]:v[M.src]===ARCHIVED?ARCHIVED:''
const options=computed(()=>({业务域:tree.value.map(b=>b.name),数据域:tree.value.flatMap(b=>b.children.map(c=>c.name)),数据源:list('sources',resources.sources.seed).map(r=>r.values[0]),等级:['F1','F2','F3','F4'],划分状态:['已确认',PENDING,'未划分'],来源状态:['正常','来源已删除','来源已变更','已确认变更',ARCHIVED]}))
const open=ref('')
const set=(r,b,d)=>commit('models',{...r,values:r.values.map((v,i)=>i===M.business?b:i===M.domain?d:i===M.assign?(d?'已确认':'未划分'):v)})
// 划分域：先选业务域，再选其下的数据域
const dialog=ref(),target=ref(null),pickB=ref(''),pickD=ref('')
const childDomains=computed(()=>tree.value.find(b=>b.name===pickB.value)?.children||[])
// 只接管「确认划分」「划分域」，其余动作交回列表（须同步返回布尔值）
function onAction(action,row){
 if(action==='确认划分'){set(row,row.values[M.business],row.values[M.domain]);flash('已确认「'+row.values[0]+'」划分到 '+row.values[M.domain]);return true}
 if(action==='确认变更'){setSource(row.values[0],'已确认变更');flash('已确认「'+row.values[0]+'」的来源变更，未受影响的标签恢复计算');return true}
 if(action==='归档'){if(window.confirm('归档「'+row.values[0]+'」？模型移出目录，记录保留，依赖它的标签停止计算。')){setSource(row.values[0],ARCHIVED);flash('已归档「'+row.values[0]+'」')}return true}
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
 if(r.unavailable)return flash('当前环境未配置来源表，已保留现有模型')
 const parts=[r.added.length?`新增 ${r.added.length} 张表（${r.pending} 张预划分待确认，${r.free} 张未划分）`:'',r.deleted.length?`${r.deleted.length} 张来源表已删除`:'',r.changed.length?`${r.changed.length} 张表结构变更`:'',r.restored.length?`${r.restored.length} 张来源表已恢复`:''].filter(Boolean)
 flash(parts.length?'同步完成：'+parts.join('，'):'当前环境的目录没有变化')
 if(r.deleted.length||r.changed.length)domainFilter.value=BAD
 else if(r.pending)domainFilter.value=PENDING
}
</script>
<template>
<StarCatalog v-if="catalogSource.starrocks&&!personalView" page="models" @personal="personalView=true"/>
<main v-else id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <button v-if="catalogSource.starrocks" type="button" class="op" @click="personalView=false"><i class="fa-solid fa-arrow-left mr-2" aria-hidden="true"></i>返回 StarRocks 共享目录</button>
 <PageHeader title="模型管理" desc="数据源采集到的表在这里显示为物理表模型。同步时按数据域的表名匹配预划分，命中的标为「待确认」，确认后才进入标签目录；未命中的为「未划分」，需手动划分。"><div class="flex flex-wrap gap-2"><MetricWorkbench module="pdt" label="业务本体" start="concepts"/><MetricWorkbench module="pdt" label="关系画布" start="relations"/></div></PageHeader>
 <div v-if="pending.length" id="pending-bar" class="panel !py-2.5 flex flex-wrap items-center gap-3 text-sm" @click.stop>
  <i aria-hidden="true" class="fa-solid fa-wand-magic-sparkles text-amber-500"></i>
  <span><b>{{pending.length}}</b> 个模型已按表名匹配预划分，确认后进入标签目录</span>
  <button class="minor !h-7" @click="domainFilter=PENDING">只看待确认</button>
  <button class="primary !h-7 ml-auto" @click="confirmAll">全部确认</button>
 </div>
 <div v-if="bad.length" id="source-bar" class="panel !py-2.5 flex flex-wrap items-center gap-3 text-sm border border-rose-100" @click.stop>
  <i aria-hidden="true" class="fa-solid fa-triangle-exclamation text-rose-500"></i>
  <span><b>{{bad.length}}</b> 个模型来源异常（{{bad.map(r=>r.values[0]+' · '+r.values[M.src]).join('、')}}），相关标签已暂停计算</span>
  <button class="minor !h-7 ml-auto" @click="domainFilter=BAD">只看来源异常</button>
 </div>
 <p v-if="note" role="status" class="text-xs text-emerald-600"><i aria-hidden="true" class="fa-solid fa-circle-check mr-1"></i>{{note}}</p>
 <DataList v-bind="res" :scope="v=>canModel(v[M.table])&&scope(v)" :display="display" :options="options" :actions-for="actionsFor" :flag-for="flagFor" :on-open="v=>open=v[0]" :on-action="onAction" :active="open" :creatable="false">
  <template #toolbar>
   <select v-choice v-model="domainFilter" class="control" aria-label="数据域">
    <option value="">全部数据域</option><option :value="PENDING">待确认（{{pending.length}}）</option><option :value="UNASSIGNED">未划分（{{unassigned}}）</option><option :value="BAD">来源异常（{{bad.length}}）</option><option :value="ARCHIVED">已归档（{{archived}}）</option>
    <optgroup v-for="b in tree" :key="b.id" :label="b.name"><option v-for="d in b.children" :key="d.id" :value="d.name">{{d.name}}</option></optgroup>
   </select>
   <button class="minor" title="从已登记数据源采集新表并按表名匹配预划分；同时比对已登记表的删除和结构变化" @click.stop="sync"><i aria-hidden="true" class="fa-solid fa-rotate"></i>同步数据源表</button>
  </template>
 </DataList>
 <dialog ref="dialog" class="p-6 rounded-2xl w-[440px] max-w-[94vw]" aria-label="划分域" @click.stop>
  <form v-if="target" @submit.prevent="save">
   <h2 class="!text-lg font-semibold">划分「{{target.values[0]}}」</h2>
   <p class="text-xs text-slate-500 mt-1 mb-4"><code>{{target.values[M.source]}} · {{target.values[M.table]}}</code><span v-if="target.values[M.assign]===PENDING" class="ml-2 text-amber-600">建议：{{target.values[M.domain]}}</span></p>
   <label class="text-sm block">业务域<select v-choice v-model="pickB" class="field" required @change="pickD=''"><option v-for="b in tree" :key="b.id">{{b.name}}</option></select></label>
   <label class="text-sm block mt-3">数据域<select v-choice v-model="pickD" class="field" required><option value="" disabled>请选择</option><option v-for="d in childDomains" :key="d.id">{{d.name}}</option></select></label>
   <p v-if="!childDomains.length" class="mt-2 text-xs text-amber-600">该业务域下还没有数据域，请先到「数据领域」新建</p>
   <div class="flex justify-end gap-3 mt-6"><button type="button" class="minor" @click="dialog.close()">取消</button><button class="primary" :disabled="!pickD">确认划分</button></div>
  </form>
 </dialog>
 <ModelDetail v-if="open" :model="open" @close="open=''"/>
</main>
</template>
