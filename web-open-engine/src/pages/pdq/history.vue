<!--
[INPUT]: resources 提供执行记录列与样例。
[OUTPUT]: 执行记录列表与执行日志：点击查询在右侧查看日志，可重跑、取消。
[POS]: PDQ 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import TaskList from "../../components/business/TaskList.vue"
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="历史与任务" desc="查看历史查询，重跑、取消或重试失败任务。点击查询名称查看执行日志。"/>
 <TaskList source="history" kind="查询"/>
</main>
</template>
