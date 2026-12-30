<!--
[INPUT]: 登录账号的申请记录与审批功能。
[OUTPUT]: 从工作台查看本人申请、发起申请或前往获准的审批入口。
[POS]: PDA 使用 PDS 的申请单，不在浏览器重复写入审批状态。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import RequestTable from '../../modules/pds/RequestTable.vue'
import { can, mayApply, mayRelease, reviewLabel, canModule } from '../../store/identity.js'
</script>
<template>
  <main id="main" class="px-4 sm:px-6 pb-8 space-y-4" @click.stop>
    <PageHeader title="我的申请">
      <a v-if="can('review') || can('approveOps')" href="#/review" class="minor">{{ reviewLabel() }}</a>
      <a v-if="mayRelease() || (can('pack') && canModule('PDG'))" href="#/releases" class="minor">{{ mayRelease() ? '上线单' : '我的上线申请' }}</a>
      <a v-if="mayApply()" href="#/apply" class="primary">发起权限申请</a>
    </PageHeader>
    <RequestTable box="mine" />
  </main>
</template>
