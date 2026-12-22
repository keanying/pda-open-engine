<!--
[INPUT]: 模型名称、可选的聚焦字段与初始页签。
[OUTPUT]: 模型详情抽屉：表名、类型、数据源、业务域 › 数据域、等级，内容复用 ModelView（数据阅览、字段、标签、血缘）；点击标签叠加打开标签详情。
[POS]: 模型管理、数据资产 / 我的资产 / 统一搜索点击模型或字段时打开。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed} from 'vue'
import ModelView from './ModelView.vue'
import TagDetail from './TagDetail.vue'
import {modelRow,M,UNASSIGNED} from '../../mock/catalog'
import {ui,go,startFlow} from '../../store/workspace'
const props=defineProps({model:String,field:String,tab:String})
const emit=defineEmits(['close'])
const current=ref(props.model)
const row=computed(()=>modelRow(current.value)?.values||[])
const tag=ref('')
function query(){ui.asset=current.value;go('modelQuery')}
</script>
<template>
<Drawer :title="current" :subtitle="row[M.table]" width="min(64rem,96vw)" @close="emit('close')">
 <template #icon><span aria-hidden="true" class="grid place-items-center w-10 h-10 shrink-0 rounded-lg bg-sky-500 text-white"><i class="fa-solid fa-table"></i></span></template>
 <template #meta><span class="pill">{{row[M.type]}}</span><span><i aria-hidden="true" class="fa-solid fa-database mr-1 text-slate-400"></i>{{row[M.source]}}</span><span><i aria-hidden="true" class="fa-solid fa-folder-tree mr-1 text-slate-400"></i>{{row[M.business]||UNASSIGNED}} › {{row[M.domain]||UNASSIGNED}}</span><span class="pill !bg-slate-100 !text-slate-600">{{row[M.level]}}</span></template>
 <ModelView :model="current" :field="field" :tab="tab||(field?'fields':'data')" @open-tag="tag=$event"/>
 <template #footer>
  <button class="primary" @click="query">模型查询</button>
  <button class="minor" @click="startFlow('new',{source:'数据模型',name:current+' 接口',asset:current})">创建 API</button>
  <button class="minor ml-auto" @click="ui.newTag={model:current,field:'',name:''};go('definition')"><i aria-hidden="true" class="fa-solid fa-plus text-xs"></i>新建标签</button>
 </template>
</Drawer>
<TagDetail v-if="tag" :name="tag" @close="tag=''" @open-model="current=$event;tag=''"/>
</template>
