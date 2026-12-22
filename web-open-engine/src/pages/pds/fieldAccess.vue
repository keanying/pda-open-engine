<!--
[INPUT]: resources 提供字段权限列与样例。
[OUTPUT]: 字段权限检索与业务操作。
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
 <PageHeader title="字段权限" desc="分开控制可见、查询、明文、脱敏和导出。能查询脱敏手机号，不代表可明文导出或发布为 API。"/>
 <DataList v-bind="resources.fieldAccess"/>
</main>
</template>
