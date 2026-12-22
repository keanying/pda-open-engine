<!--
[INPUT]: resources 提供计算任务列与样例。
[OUTPUT]: 计算任务检索与业务操作。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import DataList from "../../components/business/DataList.vue"
import {resources} from "../../mock/resources"
import {ui} from "../../store/workspace"
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="标签计算" desc="设置计算规则、更新周期、全量或增量计算，查看执行结果。进度同步到 PDA 任务中心。"/>
 <DataList v-bind="resources.calculation"/>
</main>
</template>
