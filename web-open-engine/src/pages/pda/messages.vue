<!--
[INPUT]: resources 提供消息列与样例。
[OUTPUT]: 消息检索与业务操作。
[POS]: PDA 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import DataList from "../../components/business/DataList.vue"
import {resources} from "../../mock/resources"
import {ui} from "../../store/workspace"
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="消息中心" desc="审批结果、权限到期、资产变更和异常通知，点击可跳转到原对象。"/>
 <DataList v-bind="resources.messages"/>
</main>
</template>
