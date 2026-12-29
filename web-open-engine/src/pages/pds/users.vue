<!--
[INPUT]: AccountDirectory 提供平台账号清单与授权表单。
[OUTPUT]: 组织管理入口。管理员在此新增账号。
[POS]: PDS 路由页。账号数据由统一身份服务维护。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import AccountDirectory from '../../modules/pds/AccountDirectory.vue'
</script>
<template>
  <AccountDirectory section="users" />
</template>
