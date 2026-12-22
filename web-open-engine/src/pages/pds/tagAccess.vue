<!--
[INPUT]: resources 提供标签授权列与样例。
[OUTPUT]: 标签授权检索与业务操作。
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
 <PageHeader title="标签权限" desc="控制标签的查看、使用、组合与输出。标签等级按来源字段与依赖标签中较高者判断。"/>
 <DataList v-bind="resources.tagAccess"/>
</main>
</template>
