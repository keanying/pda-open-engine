<!--
[INPUT]: PDS 页头、说明与业务数据插槽。
[OUTPUT]: 展示当前账号可访问的平台内容。
[POS]: 组织、授权和审计页面外壳。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
defineProps({ title: String, source: String, desc: String })
</script>
<template>
  <main id="main" class="px-4 sm:px-6 pb-8 space-y-4" @click.stop>
    <PageHeader :title="title" :desc="desc">
      <slot name="actions" />
    </PageHeader>
    <slot />
  </main>
</template>
