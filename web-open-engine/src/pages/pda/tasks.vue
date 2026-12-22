<!--
[INPUT]: resources 提供任务列与样例。
[OUTPUT]: 任务列表与执行日志：点击任务在右侧查看日志，可取消、重试。
[POS]: PDA 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import TaskList from "../../components/business/TaskList.vue"
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="任务中心" desc="汇总查询、计算与导出任务。点击任务名称在右侧查看执行日志和失败原因。"/>
 <TaskList source="tasks"/>
</main>
</template>
