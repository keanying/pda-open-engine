<!--
[INPUT]: 统一登录模式、PDS 页头和真实数据插槽。
[OUTPUT]: 平台数据默认展示。提供样例来源时，演示预置账号可切换到本机独立样例。
[POS]: 组织、授权和审计共用页面外壳。样例操作只写浏览器。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ref } from 'vue'
import { identity } from '../../store/identity.js'
import { resources } from '../../mock/resources.js'
import DataList from '../../components/data/DataList.vue'

defineProps({ title: String, source: String, desc: String })
const sample = ref(false)
</script>
<template>
  <main id="main" class="px-4 sm:px-6 pb-8 space-y-4" @click.stop>
    <PageHeader :title="title">
      <template #desc>
        <span v-if="sample" class="text-amber-700">本地样例 · 修改仅保存在当前浏览器，不会改变平台账号、权限或审计。</span>
        <span v-else>{{ desc }}</span>
      </template>
      <slot v-if="!sample" name="actions" />
      <button v-if="source && identity.mode === 'demo' && !identity.user.managed" class="minor" type="button" @click="sample = !sample">
        <i class="fa-solid fa-arrow-right-arrow-left"></i>{{ sample ? '返回平台数据' : '本地样例' }}
      </button>
    </PageHeader>
    <DataList v-if="sample" v-bind="resources[source]" />
    <slot v-else />
  </main>
</template>
