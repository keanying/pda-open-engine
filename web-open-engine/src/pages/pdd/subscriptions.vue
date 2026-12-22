<!--
[INPUT]: resources 提供应用列与样例。
[OUTPUT]: 应用检索与业务操作。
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
 <PageHeader title="订阅管理" desc="登记应用用途，订阅接口，申请调用权限，分配额度。应用身份与调用许可由 PDS 认证。"/>
 <DataList v-bind="resources.subscriptions"/>
</main>
</template>
