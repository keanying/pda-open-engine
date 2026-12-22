<!--
[INPUT]: resources 提供脱敏策略列与样例；catalog 提供明文申请规则。
[OUTPUT]: 脱敏策略检索与业务操作；等级列标出能否申请明文（F2、F3 可申请，F4 不可）。
[POS]: PDS 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import DataList from "../../components/business/DataList.vue"
import {resources} from "../../mock/resources"
import {plainAllowed} from "../../mock/catalog"
const note=level=>plainAllowed(level)?'可申请明文':level==='F4'?'不可申请明文':''
const display=(v,i)=>i===1&&note(v[1])?v[1]+' · '+note(v[1]):undefined
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="字段脱敏" desc="配置固定遮盖、部分遮盖、替换和按权限动态脱敏。预览、查询、导出、调用均执行策略；批准导出不自动解除脱敏。F2、F3 字段可申请明文（至少两级审批，期限 7 日或 30 日），F4 字段不可申请明文。"/>
 <DataList v-bind="resources.masking" :display="display"/>
</main>
</template>
