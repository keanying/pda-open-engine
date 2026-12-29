<!--
[INPUT]: 平台身份、当前账号的会话列表和共享退出接口。
[OUTPUT]: 展示实际登录方式、有效期和平台角色。支持核对并退出本人其他会话。
[POS]: PDS 只管理本账号的平台会话，企业网关保留自己的退出入口。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, onMounted, ref } from 'vue'
import { identity, rolesOf } from '../../store/identity'
import { serviceRequest } from '../../api/http'

const modes = { platform: '平台统一登录', demo: '平台统一登录 · 本机演示', gateway: '企业身份网关' }
const gateway = identity.mode === 'gateway'
const sessions = ref([]),
  busy = ref(false),
  message = ref(''),
  selected = ref(''),
  page = ref(1),
  size = ref(10)
const active = computed(() => sessions.value.slice((page.value - 1) * size.value, page.value * size.value))
const path = '/session/active'
const date = new Intl.DateTimeFormat('zh-CN', { dateStyle: 'medium', timeStyle: 'medium', hour12: false })
async function load(revoke) {
  if (busy.value || gateway) return
  message.value = ''
  busy.value = true
  try {
    if (revoke) await serviceRequest(identity.service, path + '/' + revoke, { method: 'DELETE' })
    const list = await serviceRequest(identity.service, path)
    sessions.value = list.sort((a, b) => Number(b.current) - Number(a.current))
    selected.value = ''
  } catch (e) {
    message.value = e.message
  } finally {
    busy.value = false
  }
}
onMounted(() => load())
</script>
<template>
  <main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
    <PageHeader title="统一认证" desc="同一账号在已开启的环境间切换时共用登录状态。切换环境不会改变角色。">
      <button v-if="!gateway" class="minor" :disabled="busy" @click="load()">
        <i class="fa-solid fa-arrows-rotate"></i>刷新会话
      </button>
    </PageHeader>
    <section class="identity-cards">
      <article class="panel">
        <i class="fa-solid fa-user-shield"></i>
        <div>
          <small>当前账号</small>
          <h2>{{ identity.user.name }} · {{ identity.user.id }}</h2>
        </div>
      </article>
      <article class="panel">
        <i class="fa-solid fa-key"></i>
        <div>
          <small>认证方式</small>
          <h2>{{ modes[identity.mode] }}</h2>
        </div>
      </article>
      <article class="panel">
        <i class="fa-solid fa-id-badge"></i>
        <div>
          <small>平台角色</small>
          <h2>{{ rolesOf(identity.user) }}</h2>
        </div>
      </article>
    </section>
    <section v-if="gateway" class="panel">
      当前登录由企业身份网关提供。请前往企业统一登录入口查看和退出会话。
    </section>
    <section v-else class="panel space-y-4">
      <h2>
        我的在线会话 <small>{{ sessions.length }}</small>
      </h2>
      <p class="text-sm text-slate-500">
        当前窗口和同一浏览器中共享登录的标签页属于同一会话。退出其他会话后，对方需要重新登录。
      </p>
      <p v-if="message" class="text-rose-600" role="alert">{{ message }}</p>
      <div class="overflow-auto">
        <table class="w-full text-left text-sm">
          <thead>
            <tr>
              <th>会话标识</th>
              <th>登录状态</th>
              <th>到期时间（本机）</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="s in active" :key="s.id">
              <td>
                <code>{{ s.id.slice(0, 10) }}</code>
              </td>
              <td>
                <span :class="s.current ? 'text-emerald-600' : 'text-slate-500'">{{
                  s.current ? '当前会话' : '其他会话'
                }}</span>
              </td>
              <td>{{ date.format(s.expires) }}</td>
              <td>
                <span v-if="s.current" class="text-slate-500">通过顶部退出登录</span>
                <template v-else-if="selected === s.id">
                  <button class="text-rose-600 mr-4" :disabled="busy" @click="load(s.id)">确认退出</button>
                  <button :disabled="busy" @click="selected = ''">取消</button>
                </template>
                <button v-else class="text-brand-600" :disabled="busy" @click="selected = s.id">退出此会话</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <Pager v-model:page="page" v-model:size="size" :total="sessions.length" />
    </section>
  </main>
</template>
<style scoped>
.identity-cards {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(220px, 100%), 1fr));
  gap: 1rem;
}
article.panel {
  display: flex;
  align-items: center;
  gap: 1rem;
  overflow-wrap: anywhere;
}
article i {
  display: grid;
  place-items: center;
  width: 38px;
  height: 38px;
  border-radius: 12px;
  background: #efefff;
  color: #5959f2;
  flex: none;
}
small {
  font-size: 0.85rem;
  color: #64748b;
  font-weight: 400;
}
h2 {
  font-size: 1rem;
  font-weight: 600;
}
th,
td {
  padding: 12px 10px;
  white-space: nowrap;
  border-bottom: 1px solid #eceff5;
}
th {
  background: #f7f8fa;
  font-weight: 500;
  color: #64748b;
}
th:last-child,
td:last-child {
  text-align: right;
}
</style>
