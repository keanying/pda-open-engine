<!--
[INPUT]: 共享角色矩阵与平台账号。
[OUTPUT]: 从功能授权入口查看职责并调整账号功能。
[POS]: 与模块权限页共用账号目录，角色上限由服务端复核。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import AccountDirectory from '../../modules/pds/AccountDirectory.vue'
</script>
<template>
  <AccountDirectory section="features" />
</template>
