<!--
[INPUT]: resources 提供字段权限列与样例；catalog 提供明文申请规则。
[OUTPUT]: 字段权限检索与业务操作；脱敏字段的展示方式标出能否申请明文。
[POS]: PDS 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import DataList from "../../components/business/DataList.vue"
import {resources} from "../../mock/resources"
import {plainAllowed} from "../../mock/catalog"
const display=(v,i)=>i===2&&v[2]==='脱敏'?'脱敏 · '+(plainAllowed(v[1])?'可申请明文':'不可申请明文'):undefined
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="字段权限" desc="分开控制可见、查询、明文、脱敏和导出。能查询脱敏手机号，不代表可明文导出或发布为 API。明文导出须先有该字段有效的明文查看权限。"/>
 <DataList v-bind="resources.fieldAccess" :display="display"/>
</main>
</template>
