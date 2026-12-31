<!--
[INPUT]: MetricWorkbench 连接服务端指标和计算任务。TaskList 从当前环境读取计算任务。
[OUTPUT]: 计算任务列表与执行日志：点击任务在右侧查看日志，可立即运行、取消。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import MetricWorkbench from "../../components/data/MetricWorkbench.vue"
import TaskList from "../../components/data/TaskList.vue"
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="标签计算" desc="设置计算规则、更新周期、全量或增量计算。点击任务名称查看执行日志，进度同步到 PDA 任务中心。"><MetricWorkbench module="pdt" start="jobs" label="共享计算任务"/></PageHeader>
 <TaskList source="calculation" kind="计算"/>
</main>
</template>
