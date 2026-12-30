<!--
[INPUT]: 服务端授权记录和可执行操作。
[OUTPUT]: 查询、回收已批准的限时授权。账号固定授权回到账号目录调整。
[POS]: PDS 权限回收只提交当前账号获准处理的单据。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import RequestTable from '../../modules/pds/RequestTable.vue'
import { can } from '../../store/identity.js'
</script>
<template>
  <main id="main" class="px-4 sm:px-6 pb-8 space-y-4" @click.stop>
    <PageHeader title="权限回收" desc="回收后立即停止访问。查看或调整固定授权请前往账号目录。">
      <a v-if="can('grant')" href="#/users" class="minor">账号目录</a>
    </PageHeader>
    <RequestTable box="grants" />
  </main>
</template>
