<!--
[INPUT]: PDS 字段目录中的脱敏标识和有效等级。
[OUTPUT]: 查阅内嵌数据的脱敏范围，跳转字段授权或数据分级。
[POS]: 本页只展示目录，不读取用户数据或模拟解除脱敏。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref } from 'vue'
import { fieldCatalog } from '../../modules/pds/access.js'

const term = ref('')
const rows = computed(() => fieldCatalog.filter(r => r.masked &&
  [r.name,r.field,r.model,r.code].join(' ').toLowerCase().includes(term.value.trim().toLowerCase())))
</script>
<template>
  <main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
    <PageHeader title="字段脱敏" desc="内嵌数据入库前已脱敏。开通字段或批准导出后仍保留遮盖，平台不提供原值。">
      <a class="minor" href="#/levels">数据分级</a>
      <a class="primary" href="#/fieldAccess">字段权限</a>
    </PageHeader>
    <section class="panel ledger">
      <div class="flex flex-wrap items-center gap-2 mb-3">
        <h2 class="font-semibold mr-auto">已脱敏字段 · {{ rows.length }}</h2>
        <label class="search-box"><i class="fa-solid fa-magnifying-glass"></i>
          <input v-model="term" type="search" aria-label="搜索脱敏字段" placeholder="搜索模型、表或字段"/>
        </label>
      </div>
      <div class="overflow-x-auto">
        <table class="semi-table">
          <thead><tr><th>所属模型</th><th>表名</th><th>字段</th><th>等级</th><th>遮盖方式</th><th>格式示例</th></tr></thead>
          <tbody><tr v-for="r of rows" :key="r.code+'.'+r.field">
            <td>{{ r.model }}</td><td><code>{{ r.code }}</code></td>
            <td>{{ r.name }} · <code>{{ r.field }}</code></td><td><span class="pill">{{ r.level }}</span></td>
            <td>保留首 3 位和末 4 位</td><td><code>1XX****XXXX</code></td>
          </tr></tbody>
        </table>
        <EmptyState v-if="!rows.length" text="没有匹配的脱敏字段"/>
      </div>
    </section>
  </main>
</template>
