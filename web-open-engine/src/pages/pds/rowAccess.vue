<!--
[INPUT]: resources 提供行级规则列与样例。
[OUTPUT]: 行级规则检索与业务操作。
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
 <PageHeader title="行级权限" desc="按组织、区域或用户限定可访问记录。查询、导出、API 调用统一执行。"/>
 <DataList v-bind="resources.rowAccess"/>
</main>
</template>
