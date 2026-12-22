<!--
[INPUT]: resources 提供返回字段列与样例。
[OUTPUT]: 创建流程第 4 步「返回配置」：返回字段别名、来源、类型和展示方式。
[POS]: PDD 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import DataList from "../../components/business/DataList.vue"
import ApiSteps from "../../components/business/ApiSteps.vue"
import {resources} from "../../mock/resources"
import {ui} from "../../store/workspace"
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <ApiSteps current="response" desc="配置返回字段的别名、来源和展示方式；敏感字段按 PDS 策略脱敏。"/>
 <DataList v-bind="resources.response"/>
</main>
</template>
