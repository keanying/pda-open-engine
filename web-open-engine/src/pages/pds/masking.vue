<!--
[INPUT]: resources 提供脱敏策略列与样例。
[OUTPUT]: 脱敏策略检索与业务操作。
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
 <PageHeader title="字段脱敏" desc="配置固定遮盖、部分遮盖、替换和按权限动态脱敏。预览、查询、导出、调用均执行策略；批准导出不自动解除脱敏。"/>
 <DataList v-bind="resources.masking"/>
</main>
</template>
