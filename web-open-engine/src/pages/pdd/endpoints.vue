<!--
[INPUT]: resources 提供 API 列与样例，mock/apis 提供请求与返回规格。
[OUTPUT]: API 目录：按来源新建 API（进入创建流程），列表检索，点击接口名称查看请求参数与返回字段。
[POS]: PDD 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref} from 'vue'
import DataList from "../../components/business/DataList.vue"
import ApiDetail from "../../components/business/ApiDetail.vue"
import {resources} from "../../mock/resources"
import {startFlow} from "../../store/workspace"
const detail=ref(null)
const sources=[
 ['标签','fa-tags','bg-brand-500','选择口径兼容的指标、维度与筛选，保留标签版本'],
 ['数据模型','fa-table-cells','bg-aqua-400','选择输出字段、过滤条件和排序，明细或汇总'],
 ['自定义 SQL','fa-code','bg-slate-800','编写只读查询，标记参数槽位，确认返回列'],
 ['PDQ 查询方案','fa-regular fa-bookmark','bg-coral-500','复制定义生成草稿，不复制结果与个人权限']
]
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="API 目录" desc="把标签、模型、SQL 或查询方案发布为可订阅、可监控的 API。首版仅内网提供服务。点击接口名称查看请求参数与返回字段。"/>
 <section id="create" class="grid grid-cols-2 xl:grid-cols-4 gap-4">
  <button v-for="[label,icon,bg,desc] in sources" :key="label" class="text-left rounded-card bg-white p-5 shadow-sm ring-1 ring-slate-900/5 hover:ring-2 hover:ring-brand-200" @click.stop="startFlow('new',{source:label})">
   <span class="w-11 h-11 rounded-2xl text-white flex items-center justify-center" :class="bg"><i aria-hidden="true" class="fa-solid" :class="icon"></i></span>
   <div class="mt-3 font-semibold text-slate-900">基于{{label}}创建</div><div class="text-xs text-slate-500 mt-1">{{desc}}</div>
  </button>
 </section>
 <DataList v-bind="resources.endpoints" :on-open="row=>detail=row" :on-create="()=>startFlow('new')"/>
 <ApiDetail v-if="detail" :row="detail" @close="detail=null"/>
</main>
</template>
