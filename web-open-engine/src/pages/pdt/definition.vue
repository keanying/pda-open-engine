<!--
[INPUT]: MetricWorkbench 连接服务端指标和计算任务。canTag 限制可见标签。InfoTip 展示新建说明。resources 提供标签与计算任务的列定义。mock/catalog 的标签函数、规格与来源异常。
[OUTPUT]: 标签定义：所有新建标签的入口都集中在这里，都要挂到一个数据模型上。入口有：可视化新建（选模型、关联键和标签函数）、SQL 新建（单函数或关联其他表）、基础标签（直接引用字段）、组合标签（由已有标签组合计算）、规则标签（条件标记）。每个入口都打开 TagEditor 弹窗并预设类型和方式。页签「标签列表」可检索筛选，点标签看详情，「编辑」也走 TagEditor，提交审核 / 发布 / 停用在列表里完成；页签「标签计算」是计算任务与执行日志（原「标签计算」菜单的内容，现已收到这里）。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import MetricWorkbench from "../../components/data/MetricWorkbench.vue"
import {ref} from 'vue'
import DataList from "../../components/data/DataList.vue"
import TagDetail from "../../modules/pdt/TagDetail.vue"
import ModelDetail from "../../modules/pdt/ModelDetail.vue"
import TagEditor from "../../modules/pdt/TagEditor.vue"
import TaskList from "../../components/data/TaskList.vue"
import {resources} from "../../mock/resources"
import {canTag} from "../../store/identity"
import {tagIssue} from "../../mock/catalog"
// 来源模型异常的标签在名称后标「暂停计算」等
const flagFor=v=>{const t=tagIssue(v[0]);return t?(t.includes('需修改口径')?'需修改口径':t.includes('停止')?'停止计算':'暂停计算'):''}
const tag=ref(''),model=ref(''),tab=ref('list')
// 新建入口：方式 + 预设类型；每种都挂到数据模型上
const ways=[
 {key:'visual',icon:'fa-sliders',title:'可视化新建',desc:'选模型、关联键和标签函数',mode:'visual',type:'统计'},
 {key:'sql',icon:'fa-code',title:'SQL 新建',desc:'单函数，或关联其他表',mode:'sql',type:'SQL'},
 {key:'base',icon:'fa-table-columns',title:'基础标签',desc:'直接引用模型字段',mode:'visual',type:'基础'},
 {key:'combo',icon:'fa-link',title:'组合标签',desc:'已有标签相除、相加等',mode:'sql',type:'组合'},
 {key:'rule',icon:'fa-filter',title:'规则标签',desc:'满足条件记为 1',mode:'visual',type:'规则'},
]
const editor=ref(null)
const create=w=>editor.value={mode:w.mode,type:w.type}
// 列表的「编辑」用 TagEditor；其他动作交给 DataList
const onAction=(a,r)=>{if(a!=='编辑')return false;editor.value={name:r.values[0]};return true}
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="标签定义" desc="每个标签都要挂载到一个数据模型。可在这里新建标签、提交审核、发布或停用标签，并查看计算任务。"><MetricWorkbench module="pdt"/></PageHeader>
 <section class="panel !py-3" aria-label="新建标签">
  <div class="flex flex-wrap items-center gap-x-3 gap-y-1 mb-2.5"><h2 class="font-semibold text-sm">新建标签</h2><InfoTip text="选择挂载模型并填写口径，保存后标签会出现在模型的数据阅览中。"/></div>
  <div id="tag-ways" class="grid gap-2 sm:grid-cols-3 xl:grid-cols-5">
   <button v-for="w in ways" :key="w.key" class="way-card" @click.stop="create(w)">
    <span class="way-ico"><i aria-hidden="true" class="fa-solid" :class="w.icon"></i></span>
    <span class="min-w-0"><b class="block text-sm text-slate-800">{{w.title}}</b><small class="block text-xs text-slate-500 truncate">{{w.desc}}</small></span>
   </button>
  </div>
 </section>
 <div class="semi-tabs" role="tablist" aria-label="标签定义">
  <button role="tab" :aria-selected="tab==='list'" :class="{on:tab==='list'}" @click.stop="tab='list'"><i aria-hidden="true" class="fa-solid fa-list"></i>标签列表</button>
  <button role="tab" :aria-selected="tab==='calc'" :class="{on:tab==='calc'}" @click.stop="tab='calc'"><i aria-hidden="true" class="fa-solid fa-gears"></i>标签计算</button>
 </div>
 <DataList v-if="tab==='list'" v-bind="resources.definition" :scope="v=>canTag(v[1])" :on-open="v=>tag=v[0]" :active="tag" :flag-for="flagFor" :on-action="onAction" :on-create="()=>create(ways[0])" create-text="新建标签"/>
 <TaskList v-else source="calculation" kind="计算"/>
 <TagDetail v-if="tag" :name="tag" @close="tag=''" @open-model="model=$event;tag=''"/>
 <ModelDetail v-if="model" :model="model" @close="model=''"/>
 <TagEditor v-if="editor" v-bind="editor" @close="editor=null"/>
</main>
</template>
