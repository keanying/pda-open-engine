<!--
[INPUT]: resources 提供模型授权列与样例。
[OUTPUT]: 模型授权检索与业务操作。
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
 <PageHeader title="模型权限" desc="控制模型的可见、查询、使用与导出范围。"/>
 <DataList v-bind="resources.modelAccess"/>
</main>
</template>
