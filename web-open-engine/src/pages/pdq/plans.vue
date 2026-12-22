<!--
[INPUT]: resources 提供查询方案列与样例。
[OUTPUT]: 查询方案检索与业务操作。
[POS]: PDQ 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import DataList from "../../components/business/DataList.vue"
import {resources} from "../../mock/resources"
import {ui} from "../../store/workspace"
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="查询方案" desc="保存、复制、收藏和共享查询定义。共享只分享定义，不分享结果。"/>
 <DataList v-bind="resources.plans"/>
</main>
</template>
