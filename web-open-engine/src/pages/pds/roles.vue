<!--
[INPUT]: resources 提供角色列与样例。
[OUTPUT]: 角色检索与业务操作。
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
 <PageHeader title="功能授权" desc="角色决定可以发起哪些操作；数据等级、授权范围和有效期共同约束可用数据。"/>
 <DataList v-bind="resources.roles"/>
</main>
</template>
