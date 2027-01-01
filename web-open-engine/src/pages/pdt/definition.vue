<!--
[INPUT]: StarCatalog 按会话环境读取 StarRocks 目录。以下为个人目录。MetricWorkbench 连接服务端指标和计算任务。canTag 限制可见标签。Dropdown 将五种新建方式收进列表工具栏。resources 提供标签与计算任务的列定义。mock/catalog 的标签函数、规格与来源异常。
[OUTPUT]: 联机环境优先显示共享资产。个人视图提供以下操作。按授权展示标签，通过新建菜单预设类型与方式。查看详情、编辑、审核、发布与停用。标签计算页签展示任务及日志。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import StarCatalog from '../../modules/pdt/StarCatalog.vue'
import {source as catalogSource} from '../../store/catalog.js'
import {ref as toggleRef} from 'vue'
const personalView=toggleRef(false)
import MetricWorkbench from "../../components/data/MetricWorkbench.vue"
import Dropdown from '../../components/base/dropdown/Dropdown.vue'
import DropdownItem from '../../components/base/dropdown/DropdownItem.vue'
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
<StarCatalog v-if="catalogSource.starrocks&&!personalView" page="definition" @personal="personalView=true"/>
<main v-else id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <button v-if="catalogSource.starrocks" type="button" class="op" @click="personalView=false"><i class="fa-solid fa-arrow-left mr-2" aria-hidden="true"></i>返回 StarRocks 共享目录</button>
 <PageHeader title="标签定义" desc="每个标签都要挂载到一个数据模型。可在这里新建标签、提交审核、发布或停用标签，并查看计算任务。"><MetricWorkbench module="pdt"/></PageHeader>
 <div class="semi-tabs" role="tablist" aria-label="标签定义">
  <button role="tab" :aria-selected="tab==='list'" :class="{on:tab==='list'}" @click.stop="tab='list'"><i aria-hidden="true" class="fa-solid fa-list"></i>标签列表</button>
  <button role="tab" :aria-selected="tab==='calc'" :class="{on:tab==='calc'}" @click.stop="tab='calc'"><i aria-hidden="true" class="fa-solid fa-gears"></i>标签计算</button>
 </div>
 <DataList v-if="tab==='list'" v-bind="resources.definition" :scope="v=>canTag(v[1])" :on-open="v=>tag=v[0]" :active="tag" :flag-for="flagFor" :on-action="onAction" :creatable="false">
  <template #toolbar>
   <Dropdown class="new-tag" placement="bottom-end">
    <template #label><i class="fa-solid fa-plus" aria-hidden="true"></i>新建标签</template>
    <DropdownItem v-for="w in ways" :key="w.key" @click="create(w)">
     <i class="fa-solid dd-ico" :class="w.icon" aria-hidden="true"></i>
     <span class="tag-way">{{w.title}}<small>{{w.desc}}</small></span>
    </DropdownItem>
   </Dropdown>
  </template>
 </DataList>
 <TaskList v-else source="calculation" kind="计算"/>
 <TagDetail v-if="tag" :name="tag" @close="tag=''" @open-model="model=$event;tag=''"/>
 <ModelDetail v-if="model" :model="model" @close="model=''"/>
 <TagEditor v-if="editor" v-bind="editor" @close="editor=null"/>
</main>
</template>

<style scoped>
.new-tag :deep(.dd-trigger){background:#4c4edb;color:white}
.new-tag :deep(.dd-trigger:hover){background:#383abd}
.tag-way{display:grid;text-align:left;line-height:1.55;padding-block:4px}
.tag-way small{font-size:11px;color:#63718a}
</style>
