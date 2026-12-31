<!--
[INPUT]: resources 提供策略列。DataList 从当前环境读取策略。
[OUTPUT]: 策略检索与业务操作。
[POS]: PDD 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import DataList from "../../components/data/DataList.vue"
import {resources} from "../../mock/resources"
import {ui} from "../../store/workspace"
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="服务治理" desc="配置限流、超时、缓存、熔断和异常提醒，可作用于接口或应用。"/>
 <DataList v-bind="resources.governance"/>
</main>
</template>
