<!--
[INPUT]: StarCatalog 读取当前环境的计算任务和批次。离线环境从 TaskList 读取计算记录。
[OUTPUT]: 联机查看任务和批次，按权限计算或查询结果。离线查看日志、立即运行或取消。
[POS]: PDT 标签计算页。离线页保留 MetricWorkbench 的指标任务入口。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import StarCatalog from '../../modules/pdt/StarCatalog.vue'
import {source as catalogSource} from '../../store/catalog.js'
import MetricWorkbench from "../../components/data/MetricWorkbench.vue"
import TaskList from "../../components/data/TaskList.vue"
</script>
<template>
<StarCatalog v-if="catalogSource.starrocks" page="calculation"/>
<main v-else id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="标签计算" desc="设置计算规则、更新周期、全量或增量计算。点击任务名称查看执行日志，进度同步到 PDA 任务中心。"><MetricWorkbench module="pdt" start="jobs" label="共享计算任务"/></PageHeader>
 <TaskList source="calculation" kind="计算"/>
</main>
</template>
