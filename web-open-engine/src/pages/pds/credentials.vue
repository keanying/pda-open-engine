<!--
[INPUT]: 普通 API 目录的订阅版本与共享环境密钥状态。
[OUTPUT]: 查看当前账号的密钥状态、轮换或撤销并前往订阅。默认隐藏密钥。
[POS]: PDS 应用认证复用 PDD 的凭据接口。只允许当前账号操作自己的密钥。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ref, computed } from 'vue'
import { API_KEY_HEADER } from '../../mock/apiService.js'
import { useEndpointDirectory, onlineRows, isSubscribed, endpointKey } from '../../store/endpoints.js'
import EndpointStatus from '../../modules/pdd/EndpointStatus.vue'
import { identity } from '../../store/identity.js'
import ApiKeyDialog from '../../modules/pdd/ApiKeyDialog.vue'
import FormDialog from '../../components/base/FormDialog.vue'

const directory=useEndpointDirectory()
const editing=ref(false),confirming=ref(false),busy=ref(false),error=ref('')
const items=computed(()=>onlineRows.value.filter(isSubscribed))
async function revoke(){
 if(busy.value)return
 busy.value=true
 try{
  await endpointKey('revoke')
  confirming.value=false
 }catch(e){error.value=e.message}
 finally{busy.value=false}
}
</script>
<template>
  <main id="main" class="px-4 sm:px-6 pb-8 space-y-4" @click.stop>
    <PageHeader title="应用认证" desc="当前环境的普通 API 和指标 API 共用密钥。更换或撤销后，旧密钥立即失效。">
      <a href="#/subscriptions" class="minor">订阅管理</a>
      <button class="primary" :disabled="!directory.loaded" @click="editing=true">{{ directory.hasKey ? '管理密钥' : '创建密钥' }}</button>
    </PageHeader>
    <EndpointStatus/>
    <section v-if="directory.loaded" class="panel">
      <table class="semi-table">
        <thead><tr><th>当前账号</th><th>请求头</th><th>API Key</th><th>已订阅普通 API</th><th>操作</th></tr></thead>
        <tbody><tr>
          <td>{{ identity.user.name }}</td><td><code>{{ API_KEY_HEADER }}</code></td>
          <td><code>{{ directory.hasKey ? '已创建' : '未创建' }}</code></td>
          <td>{{ items.length }}</td>
          <td><button v-if="directory.hasKey" class="op text-rose-600" @click="confirming=true">撤销密钥</button><span v-else>—</span></td>
        </tr></tbody>
      </table>
    </section>
    <ApiKeyDialog v-if="editing" @close="editing=false" />
    <FormDialog v-if="confirming" danger :title="directory.engine?'撤销当前环境的 API Key':'撤销本机调试密钥'" :busy="busy" :error="error" ok="确认撤销" @close="confirming=false" @submit="revoke">
      撤销后，当前密钥无法继续调用已订阅的接口。订阅记录会保留。
    </FormDialog>
  </main>
</template>
