<!--
[INPUT]: Records 提供共享审批数据和审批中心设计和工作区交互。
[OUTPUT]: 审批中心页面。
[POS]: PDA 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import Records from '../../components/business/Records.vue'
</script>
<template>
<main id="main" class="px-6 pb-8">
<PageHeader title="审批中心"><a href="#/apply" class="minor">发起权限申请</a><a href="#/export" class="minor">申请导出</a></PageHeader>
<section class="panel"><Records scope="approvals"/></section>
</main>
</template>
