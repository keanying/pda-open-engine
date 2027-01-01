<!--
[INPUT]: MetricHistory 查询服务端摘要。resources 提供个人调试记录。
[OUTPUT]: 分别检索服务端普通与指标 API 调用和个人预览。没有采集记录时展示空态。
[POS]: PDD 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref} from 'vue'
import MetricHistory from '../../components/data/MetricHistory.vue'
import DataList from "../../components/data/DataList.vue"
import {resources} from "../../mock/resources"
const local=ref(false)
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="调用监控"/>
 <nav class="semi-tabs" aria-label="调用来源">
  <button type="button" :class="{on:!local}" @click="local=false">服务端调用</button>
  <button type="button" :class="{on:local}" @click="local=true">本机调试</button>
 </nav>
 <MetricHistory v-if="!local" calls/>
 <DataList v-else v-bind="resources.monitoring"/>
</main>
</template>
