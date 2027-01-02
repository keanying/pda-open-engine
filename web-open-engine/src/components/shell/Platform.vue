<!--
[INPUT]: 地址指定的环境、同源统一会话、授权联系人与登录模式。浏览器凭据由 HTTP Cookie 承载。
[OUTPUT]: 登录页仅展示图标与平台名称。主入口和独立模块共用登录、到期检查和会话复核。等待补权的查询页可原地接收增量。
[POS]: 恢复环境、授权和个人记录后再加载 App。收权或授权版本变更时重载。过期时卸载旧账号页面。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ref, onMounted, onBeforeUnmount, defineAsyncComponent, provide } from 'vue'
import { identity, rolesOf, leaveWorkspace, extendsQueryAccess } from '../../store/identity'
import { openRecords, flushRecords, warnUnsaved } from '../../store/records.js'
import { linkedStage, restoreEnvironment } from '../../store/environment.js'
import { pageName } from '../../router/routes.js'
import { serviceRequest, serviceJSON } from '../../api/http'

const App = defineAsyncComponent(() => import('../../App.vue'))
const allowed = ref(false),
  busy = ref(false),
  issue = ref(''),
  mode = ref('')
const users = ref([]),
  account = ref(''),
  password = ref('')
let expired = false

async function restoreLogin(headers) {
  // 独立运行某个模块时，只探测同源会话入口。密码只提交给已响应的服务。
  const query = ['query','history','export'].includes(pageName(location.hash))
  const modules = query ? ['pdq', 'pdg'] : ['pdg', 'pdq']
  for (const module of [...modules, 'pdd', 'pdt', 'pdk']) {
    try {
      const response = await serviceRequest(module, '/session', { headers })
      identity.service = module
      return response
    } catch (e) {
      if (e.status && e.status < 500 && e.status !== 404) throw e
      if (module === 'pdk') throw e
    }
  }
}

async function authenticate(login = false) {
  if (busy.value) return
  busy.value = true
  issue.value = ''
  try {
    const stage = linkedStage()
    const headers = stage ? { 'X-PDA-Environment': stage } : {}
    const response = login
      ? await serviceJSON(identity.service, '/session', { id: account.value.trim(), password: password.value }, headers)
      : await restoreLogin(headers)
    mode.value = response.mode
    users.value = response.users || []
    if (!account.value) account.value = users.value[0]?.id || ''
    if (response.user) {
      const current = await restoreEnvironment(response)
      try {
        await openRecords(current)
      } catch (error) {
        identity.user = null
        identity.environment = ''
        throw error
      }
      allowed.value = true
      scheduleExpiry()
    }
  } catch (e) {
    issue.value = e.message
  } finally {
    password.value = ''
    busy.value = false
  }
}
async function expire() {
  if (expired) return
  expired = true
  try {
    await leaveWorkspace()
  } catch {
    issue.value = '上次会话的草稿未能保存'
  }
  allowed.value = false
  mode.value = 'expired'
}
const refresh = () => location.reload()
let checking, expiryTimer
const sessionAccess = { check: checkAccess, onGrant: null }
provide('sessionAccess', sessionAccess)
function scheduleExpiry() {
  clearTimeout(expiryTimer)
  const until = identity.user?.accessExpires
  if (!until) return
  const remaining = until - Date.now()
  expiryTimer = setTimeout(remaining > 86400000 ? scheduleExpiry : checkAccess, Math.min(86400000, Math.max(1000, remaining + 200)))
}
function checkAccess() {
  if (expired || !allowed.value) return false
  // 窗口聚焦与用户点击运行可能同时到达，二者共用一次复核。
  return checking ??= verifySession().finally(() => { checking = null })
}
async function verifySession() {
  try {
    const { user, environment, mode } = await serviceRequest(identity.service, '/session', { cache: 'no-store' })
    if (expired) return false
    if (!user || user.id !== identity.user.id) return expire()
    if (environment !== identity.environment || mode !== identity.mode) return reloadAccess()
    if (user.revision !== identity.user.revision || user.scope !== identity.user.scope) {
      if (!sessionAccess.onGrant || !extendsQueryAccess(identity.user, user)) return reloadAccess()
      identity.user = user
      scheduleExpiry()
      await sessionAccess.onGrant()
    } else scheduleExpiry()
    return true
  } catch {
    // 短暂离线不丢弃草稿。下个业务请求仍由服务端校验。
    return false
  }
}
async function reloadAccess() {
  if (expired || !allowed.value) return
  expired = true
  try {
    await leaveWorkspace()
  } finally {
    refresh()
  }
}
function saveCollections(event) {
  event.detail.push(flushRecords())
}
onMounted(() => {
  window.addEventListener('pda-leave', saveCollections)
  window.addEventListener('beforeunload', warnUnsaved)
  window.addEventListener('pda-unauthorized', expire)
  window.addEventListener('focus', checkAccess)
  window.addEventListener('hashchange', checkAccess)
  window.addEventListener('pda-access-changed', reloadAccess)
  authenticate()
})
onBeforeUnmount(() => {
  clearTimeout(expiryTimer)
  window.removeEventListener('pda-leave', saveCollections)
  window.removeEventListener('beforeunload', warnUnsaved)
  window.removeEventListener('pda-unauthorized', expire)
  window.removeEventListener('focus', checkAccess)
  window.removeEventListener('hashchange', checkAccess)
  window.removeEventListener('pda-access-changed', reloadAccess)
})
</script>
<template>
  <App v-if="allowed" />
  <main v-else class="login-shell">
    <form class="login-card" @submit.prevent="authenticate(true)">
      <header>
        <img src="../../../favicon.svg" alt="" width="42" height="42" />
        <h1>数据平台引擎</h1>
      </header>
      <template v-if="mode === 'demo'">
        <h2>选择本机演示账号</h2>
        <div class="login-accounts">
          <label v-for="u of users" :key="u.id" :class="{ chosen: account === u.id }">
            <input v-model="account" type="radio" name="user" :value="u.id" />
            <strong>{{ u.name }}</strong>
            <span>{{ rolesOf(u) }}</span>
          </label>
        </div>
      </template>
      <template v-else-if="mode === 'platform'">
        <label class="login-field"
          >平台账号<input v-model.trim="account" autocomplete="username" required maxlength="96"
        /></label>
        <label class="login-field"
          >密码<input v-model="password" autocomplete="current-password" type="password" required
        /></label>
      </template>
      <p v-else-if="mode === 'gateway'">请从企业统一身份入口登录后重试。</p>
      <p v-else-if="mode === 'expired'">登录已过期或账号已切换，请重新进入平台。</p>
      <p v-else-if="busy" role="status">正在恢复登录状态…</p>
      <p v-if="issue" role="alert">{{ issue }}</p>
      <button
        v-if="mode === 'demo' || mode === 'platform'"
        :disabled="busy || !account"
        class="sign-in"
        type="submit"
      >
        {{ busy ? '正在登录…' : '登录' }} <i class="fa-solid fa-arrow-right"></i>
      </button>
      <button v-else-if="!busy" class="sign-in" type="button" @click="refresh">重新进入</button>
    </form>
  </main>
</template>
<style scoped>
.login-shell {
  display: grid;
  place-items: center;
  min-height: 100dvh;
  padding: 24px;
  background: radial-gradient(ellipse at top, #f3f4ff, #e8eaf1 80%);
}
.login-card {
  width: min(390px, 100%);
  display: grid;
  gap: 14px;
  padding: 30px;
  background: white;
  border: 1px solid #dde1ea;
  border-radius: 18px;
  box-shadow: 0 14px 55px #36417610;
}
header,
.login-accounts label {
  display: flex;
  align-items: center;
  gap: 12px;
}
header {
  margin-bottom: 8px;
}
h1 {
  font-size: 19px;
  font-weight: 700;
  letter-spacing: 0.03em;
}
.login-accounts span {
  font-size: 12px;
  color: #64748b;
}
h2 {
  font-weight: 600;
}
.login-accounts,
.login-field {
  display: grid;
  gap: 7px;
}
.login-accounts {
  max-height: 55dvh;
  overflow-y: auto;
}
.login-accounts label,
.login-field input {
  cursor: pointer;
  border-radius: 9px;
  border: 1px solid #e5e7eb;
  padding: 10px 13px;
}
.login-field input {
  cursor: text;
  min-width: 0;
}
.login-accounts input {
  accent-color: #5b5fea;
}
.login-accounts strong { min-width: 0; overflow-wrap: anywhere; }
.login-accounts span {
  margin-left: auto;
}
.login-accounts .chosen {
  color: #4f46e5;
  background: #f3f4ff;
  border-color: #999af7;
}
.sign-in {
  color: white;
  background: #5b5fea;
  border-radius: 9px;
  padding: 11px;
  font-weight: 600;
}
.sign-in:hover {
  background: #494bd6;
}
.sign-in:disabled {
  opacity: 0.5;
}
.sign-in i {
  margin-left: 0.6rem;
}
[role='alert'] {
  color: #be123c;
}
</style>
