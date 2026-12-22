<!--
[INPUT]: resources 提供数据源列与样例。
[OUTPUT]: 数据源检索与业务操作。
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
 <PageHeader title="数据源管理" desc="登记来源、测试连接、采集元数据、核对结构变化。"/>
 <DataList v-bind="resources.sources"/>
</main>
</template>
