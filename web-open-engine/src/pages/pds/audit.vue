<!--
[INPUT]: resources 提供访问日志列与样例。
[OUTPUT]: 访问日志检索与业务操作。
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
 <PageHeader title="访问审计" desc="按用户、应用、资源和时间追溯登录、查询、导出、调用与授权变更。审计记录保留授权依据和结果，不记录敏感原文。"/>
 <DataList v-bind="resources.audit"/>
</main>
</template>
