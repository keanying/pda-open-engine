<!--
[INPUT]: resources 提供数据域列与样例。
[OUTPUT]: 数据域检索与业务操作。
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
 <PageHeader title="数据领域" desc="业务域下钻到数据域，数据域下归类模型和标签。无需独立管理数据主体。"/>
<DataList v-bind="resources.business"/>

 <DataList v-bind="resources.domains"/>
</main>
</template>
