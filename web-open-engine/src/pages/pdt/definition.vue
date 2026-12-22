<!--
[INPUT]: resources 提供标签列与样例。
[OUTPUT]: 标签检索与业务操作。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import DataList from "../../components/business/DataList.vue"
import {resources} from "../../mock/resources"
import {ui} from "../../store/workspace"
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="新建标签（指标）" desc="标签就是指标。定义一次口径，PDQ 与 PDD 复用同一版本。"/>
 <DataList v-bind="resources.definition"/>
</main>
</template>
