<!--
[INPUT]: resources 提供应用凭证列与样例。
[OUTPUT]: 应用凭证检索与业务操作。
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
 <PageHeader title="应用认证" desc="核验应用身份，管理凭证、API 调用许可和数据范围。外部应用接入后沿用同一调用授权。"/>
 <DataList v-bind="resources.credentials"/>
</main>
</template>
