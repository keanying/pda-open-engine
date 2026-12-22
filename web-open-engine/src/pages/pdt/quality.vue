<!--
[INPUT]: resources 提供检查规则列与样例。
[OUTPUT]: 检查规则检索与业务操作。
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
 <PageHeader title="质量管理" desc="查看空值、重复、异常波动与新鲜度，跟进异常直至处理完成。"/>
<article class="panel"><h2 class="font-semibold">支付金额合计 · 日环比波动</h2><div class="h-[270px]" id="chart-fluct"></div></article>
 <DataList v-bind="resources.quality"/>
</main>
</template>
