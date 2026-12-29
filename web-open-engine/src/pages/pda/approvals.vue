<!--
[INPUT]: Records 提供共享审批数据和审批中心设计和工作区交互。
[OUTPUT]: 审批中心和服务端 PDG 上线审批入口。
[POS]: PDA 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import Records from '../../components/approval/Records.vue'
function openTickets(){
 sessionStorage.setItem('pda.pdg.openTickets','1')
}
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
<PageHeader title="审批中心"><a href="#/development" class="minor" @click.stop="openTickets">PDG 上线审批</a><a href="#/apply" class="minor">发起权限申请</a><a href="#/export" class="minor">申请导出</a></PageHeader>
<Records scope="approvals" class="panel"/>
</main>
</template>
