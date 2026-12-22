<!--
[INPUT]: resources 提供任务列与样例。
[OUTPUT]: 任务检索与业务操作。
[POS]: PDA 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import DataList from "../../components/business/DataList.vue"
import {resources} from "../../mock/resources"
import {ui} from "../../store/workspace"
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="任务中心" desc="汇总查询、计算与导出任务的进度和失败原因。任务由来源模块执行，处理请前往对应模块。"/>
 <DataList v-bind="resources.tasks"/>
</main>
</template>
