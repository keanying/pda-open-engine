<!--
[INPUT]: 可见的来源差异和实际下游。当前账号创建 API 的权限与可读字段查询。模型名称、可选的聚焦字段与初始页签。
[OUTPUT]: 模型详情抽屉：表名、类型、数据源、业务域 › 数据域、等级，来源异常时顶部显示变更明细、暂停计算的标签、受影响下游和已通知对象，可确认变更或归档；内容复用 ModelView（数据阅览、字段、标签、血缘）；点击标签叠加打开标签详情。
[POS]: 模型管理、数据资产 / 我的资产 / 数据源浏览点击模型或字段时打开。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed} from 'vue'
import ModelView from './ModelView.vue'
import TagEditor from './TagEditor.vue'
import TagDetail from './TagDetail.vue'
import {canModule,canCreateApi} from '../../store/identity'
import {modelSQL,modelRow,M,UNASSIGNED,modelIssue,setSource} from '../../mock/catalog'
import {ui,go,startFlow} from '../../store/workspace'
const props=defineProps({model:String,field:String,tab:String})
const emit=defineEmits(['close'])
const current=ref(props.model)
const row=computed(()=>modelRow(current.value)?.values||[])
const tag=ref('')
const issue=computed(()=>modelIssue(current.value))
function archive(){if(window.confirm('归档「'+current.value+'」？模型移出目录，记录保留，依赖它的标签停止计算。')){setSource(current.value,'已归档');emit('close')}}
function query(){ui.asset=current.value;ui.sql=modelSQL(current.value);go('query')}
const newTag=ref(false)
</script>
<template>
<Drawer :title="current" :subtitle="row[M.table]" width="min(64rem,96vw)" @close="emit('close')">
 <template #icon><span aria-hidden="true" class="grid place-items-center w-10 h-10 shrink-0 rounded-lg bg-sky-500 text-white"><i class="fa-solid fa-table"></i></span></template>
 <template #meta><span class="pill">物理表模型</span><span><i aria-hidden="true" class="fa-solid fa-database mr-1 text-slate-400"></i>{{row[M.source]}}</span><span><i aria-hidden="true" class="fa-solid fa-folder-tree mr-1 text-slate-400"></i>{{row[M.business]||UNASSIGNED}} › {{row[M.domain]||UNASSIGNED}}</span><span class="pill !bg-slate-100 !text-slate-600">{{row[M.level]}}</span></template>
 <section v-if="issue" id="source-issue" class="mb-4 rounded-lg border border-rose-200 bg-rose-50/70 p-3 text-xs text-rose-800">
  <div class="flex items-center gap-2"><i aria-hidden="true" class="fa-solid fa-triangle-exclamation"></i><b class="text-sm">{{issue.state}}</b><span class="text-rose-600">{{issue.source}} · {{issue.table}}</span>
   <button v-if="issue.state==='来源已变更'" class="primary !h-7 ml-auto" @click="setSource(current,'已确认变更')">确认变更</button>
   <button v-else class="primary danger !h-7 ml-auto" @click="archive">归档</button></div>
  <ul v-if="issue.changes.length" class="mt-2 space-y-0.5"><li v-for="c in issue.changes" :key="c[1]"><span class="pill !bg-white mr-1">{{c[0]}}</span><code>{{c[1]}}</code><span v-if="c[2]" class="ml-1 text-slate-500">{{c[2]}}</span></li></ul>
  <p v-else class="mt-2">最近一次同步未在数据源中找到该表。表恢复后自动取消标记；确认不再使用时归档（移出目录，记录保留）。</p>
  <p class="mt-2">暂停计算的标签：{{issue.paused.join('、')||'无'}}<template v-if="issue.consumers.length">；受影响：{{issue.consumers.map(c=>c[0]+'「'+c[1]+'」').join('、')}}</template></p>
  <p v-if="issue.owner" class="mt-1">数据负责人 {{issue.owner}}</p>
 </section>
 <ModelView :model="current" :field="field" :tab="tab||(field?'fields':'data')" @open-tag="tag=$event"/>
 <template #footer>
  <button v-if="canModule('PDQ')" class="primary" @click="query">模型查询</button>
  <button v-if="canCreateApi()" class="minor" @click="startFlow('new',{source:'数据模型',name:current+' 接口',asset:current})">创建 API</button>
  <button class="minor ml-auto" @click="newTag=true"><i aria-hidden="true" class="fa-solid fa-plus text-xs"></i>新建标签</button>
 </template>
</Drawer>
<TagEditor v-if="newTag" :model="current" @close="newTag=false"/>
<TagDetail v-if="tag" :name="tag" @close="tag=''" @open-model="current=$event;tag=''"/>
</template>
