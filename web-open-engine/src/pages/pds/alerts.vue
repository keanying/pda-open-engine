<!--
[INPUT]: resources 提供安全告警列与样例。
[OUTPUT]: 安全告警检索与业务操作。
[POS]: PDS 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import DataList from "../../components/business/DataList.vue"
import {resources} from "../../mock/resources"
import {ui} from "../../store/workspace"
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="安全告警" desc="识别异常访问、大批量导出和高频调用，记录处理结果。"/>
<article class="panel"><h2 class="font-semibold">近 7 日告警分布</h2><div class="h-[270px]" id="chart-alerts"></div></article>
 <DataList v-bind="resources.alerts"/>
</main>
</template>
