<!--
[INPUT]: AccountDirectory 提供平台账号清单与授权表单。
[OUTPUT]: 模块权限入口。打开授权时定位到模块权限。
[POS]: PDS 路由页。账号数据由统一身份服务维护。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import AccountDirectory from '../../modules/pds/AccountDirectory.vue'
</script>
<template>
  <AccountDirectory section="modules" />
</template>
