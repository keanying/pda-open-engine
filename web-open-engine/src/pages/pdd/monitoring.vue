<!--
[INPUT]: resources 定义调用记录列。
[OUTPUT]: 提供已有调用记录检索。没有采集记录时展示空态。
[POS]: PDD 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import DataList from "../../components/data/DataList.vue"
import {resources} from "../../mock/resources"
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="调用监控"/>
 <DataList v-bind="resources.monitoring"/>
</main>
</template>
