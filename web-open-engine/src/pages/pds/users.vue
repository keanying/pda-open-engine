<!--
[INPUT]: 登录服务的账号目录或本人的平台身份。
[OUTPUT]: 展示账号和角色。管理员可搜索全员，其他账号仅查看本人。
[POS]: 真实账号只读。演示组织和角色数据保存在单独的样例视图。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, watch, onMounted } from 'vue'
import { identity, roleLabels, can } from '../../store/identity.js'
import { loadAccounts } from '../../api/pds.js'
import { filterAccounts } from '../../modules/pds/governance.js'
import GovernancePage from '../../modules/pds/GovernancePage.vue'
import VanishingInput from '../../components/base/VanishingInput.vue'

const admin = can('admin')
const users = ref(admin ? [] : [identity.user])
const busy = ref(false), error = ref(''), term = ref(''), role = ref('')
const page = ref(1), size = ref(10)
const rows = computed(() => filterAccounts(users.value, term.value, role.value))
const visible = computed(() => rows.value.slice((page.value - 1) * size.value, page.value * size.value))
watch([term, role], () => { page.value = 1 })
async function refresh() {
  if (!admin || busy.value) return
  busy.value = true
  error.value = ''
  try {
    users.value = await loadAccounts()
  } catch (e) {
    users.value = []
    error.value = e.message
  } finally {
    busy.value = false
  }
}
onMounted(refresh)
</script>
<template>
  <GovernancePage title="组织管理" source="users"
    :desc="admin ? '显示统一登录已配置的账号。成员与角色由身份配置维护。' : '当前仅展示本人。平台管理员可查看全部账号。'">
    <template #actions>
      <a href="#/roles" class="minor">功能授权</a>
      <button v-if="admin" class="minor" :disabled="busy" @click="refresh"><i class="fa-solid fa-rotate-right"></i>刷新</button>
    </template>
    <section class="panel ledger flex flex-col" :aria-busy="busy">
      <div class="flex flex-wrap items-center gap-3 mb-3">
        <h2 class="mr-auto text-base font-semibold">平台账号 <small class="text-slate-500">{{ rows.length }}</small></h2>
        <template v-if="admin">
          <VanishingInput live label="搜索账号" :placeholders="['搜索姓名、账号或角色']" v-model="term" class="w-[23rem] max-w-full" />
          <select v-choice v-model="role" class="control" aria-label="按角色筛选">
            <option value="">全部角色</option>
            <option v-for="(label, key) of roleLabels" :key="key" :value="key">{{ label }}</option>
          </select>
        </template>
      </div>
      <p v-if="error" role="alert" class="text-rose-600">{{ error }}</p>
      <div class="overflow-x-auto">
        <table class="semi-table">
          <thead><tr><th>姓名</th><th>账号</th><th>平台角色</th><th>操作</th></tr></thead>
          <tbody>
            <tr v-for="row of visible" :key="row.id">
              <td data-label="姓名"><UserCell :name="row.name" /></td>
              <td data-label="账号"><code class="select-all">{{ row.id }}</code><span v-if="row.id === identity.user.id" class="pill ml-2">当前账号</span></td>
              <td data-label="平台角色"><span v-for="r of row.roles" :key="r" class="pill mr-1">{{ roleLabels[r] || r }}</span></td>
              <td data-label="操作">
                <a v-if="row.id === identity.user.id" class="op" href="#/auth">统一认证</a>
                <a v-else class="op" href="#/roles">查看角色权限</a>
              </td>
            </tr>
          </tbody>
        </table>
        <p v-if="busy" class="text-center p-4 text-slate-500" role="status">正在读取账号…</p>
        <EmptyState v-else-if="!error && !rows.length" text="没有匹配的账号">
          <button class="minor" @click="term = ''; role = ''">清空筛选</button>
        </EmptyState>
      </div>
      <Pager v-model:page="page" v-model:size="size" :total="rows.length" />
    </section>
  </GovernancePage>
</template>
