<!--
[INPUT]: resources 提供执行记录列与样例。
[OUTPUT]: 执行记录检索与业务操作。
[POS]: PDQ 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import DataList from "../../components/business/DataList.vue"
import {resources} from "../../mock/resources"
import {ui} from "../../store/workspace"
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="历史与任务" desc="查看历史查询，重跑、取消或重试失败任务。"/>
 <DataList v-bind="resources.history"/>
</main>
</template>
