<!--
[INPUT]: resources 提供调用记录列与样例。
[OUTPUT]: 调用量、成功率与响应耗时图表（宽屏并排），调用记录检索与业务操作。
[POS]: PDD 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import DataList from "../../components/business/DataList.vue"
import {resources} from "../../mock/resources"
import {ui} from "../../store/workspace"
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="调用监控"/>
 <div class="grid grid-cols-1 xl:grid-cols-2 gap-4"><article class="panel min-w-0"><h2 class="font-semibold">调用量与成功率</h2><div class="h-[230px]" id="chart-calls"></div></article><article class="panel min-w-0"><h2 class="font-semibold">响应耗时</h2><div class="h-[230px]" id="chart-latency"></div></article></div>
 <DataList v-bind="resources.monitoring"/>
</main>
</template>
