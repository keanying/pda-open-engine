<!--
[INPUT]: resources 提供成员列与样例。
[OUTPUT]: 成员检索与业务操作。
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
 <PageHeader title="组织管理" desc="维护组织、部门、成员和账号状态。组织架构与统一身份平台每日同步。"/>
 <DataList v-bind="resources.users"/>
</main>
</template>
