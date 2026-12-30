<!--
[INPUT]: PDD 的本地调试密钥、订阅记录与统一 API Key 弹窗。
[OUTPUT]: 查看当前账号的密钥状态、轮换或撤销并前往订阅。默认隐藏密钥。
[POS]: PDS 应用认证复用 PDD 调试凭证。不读取其他账号的密钥。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ref, computed } from 'vue'
import { apiKey, revokeApiKey, API_KEY_HEADER, subscribed, apiSpecOf } from '../../mock/apiService.js'
import { list } from '../../store/ledger.js'
import { resources } from '../../mock/resources.js'
import { identity } from '../../store/identity.js'
import ApiKeyDialog from '../../modules/pdd/ApiKeyDialog.vue'
import FormDialog from '../../components/base/FormDialog.vue'

const key = ref(apiKey()), editing = ref(false), confirming = ref(false)
const items = computed(() => list('endpoints',resources.endpoints.seed).filter(row => subscribed(apiSpecOf(row).id)))
function refresh() {
  key.value = apiKey()
  editing.value = confirming.value = false
}
function revoke() {
  revokeApiKey()
  refresh()
}
</script>
<template>
  <main id="main" class="px-4 sm:px-6 pb-8 space-y-4" @click.stop>
    <PageHeader title="应用认证" desc="本机调试凭证供当前账号在 PDD 测试已订阅的接口。更换或撤销后，旧密钥立即停用。">
      <a href="#/subscriptions" class="minor">订阅管理</a>
      <button class="primary" @click="editing=true">{{ key ? '管理密钥' : '创建密钥' }}</button>
    </PageHeader>
    <section class="panel">
      <table class="semi-table">
        <thead><tr><th>当前账号</th><th>请求头</th><th>API Key</th><th>已订阅接口</th><th>操作</th></tr></thead>
        <tbody><tr>
          <td>{{ identity.user.name }}</td><td><code>{{ API_KEY_HEADER }}</code></td>
          <td><code>{{ key ? '••••••••' + key.slice(-4) : '未创建' }}</code></td>
          <td>{{ items.length }}</td>
          <td><button v-if="key" class="op text-rose-600" @click="confirming=true">撤销密钥</button><span v-else>—</span></td>
        </tr></tbody>
      </table>
    </section>
    <ApiKeyDialog v-if="editing" @close="refresh" />
    <FormDialog v-if="confirming" danger title="撤销本机调试密钥" ok="确认撤销" @close="confirming=false" @submit="revoke">
      撤销后，当前密钥无法继续调用已订阅的接口。订阅记录会保留。
    </FormDialog>
  </main>
</template>
