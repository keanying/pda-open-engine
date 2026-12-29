<!--
[INPUT]: 统一登录账号、当前页签和管理员权限。
[OUTPUT]: 账号检索、新增账号和分项授权。按操作人的授权范围限制可编辑对象。
[POS]: PDS 组织管理、模块权限与数据权限共用列表。按版本区别未变更和已更新。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, watch, onMounted } from 'vue'
import { identity, roleLabels, can } from '../../store/identity.js'
import { ui } from '../../store/workspace.js'
import { loadAccounts } from '../../api/pds.js'
import { filterAccounts, mayManage, permissions } from './governance.js'
import { accessSummary, sections } from './access.js'
import GovernancePage from './GovernancePage.vue'
import AccessDialog from './AccessDialog.vue'
import CreateAccount from './CreateAccount.vue'
import VanishingInput from '../../components/base/VanishingInput.vue'

const props = defineProps({ section: { type: String, default: 'users' } })
const organization = props.section === 'users'
const title = organization ? '组织管理' : sections[props.section]
const scope = organization ? 'modules' : props.section
const creating = ref(false), selected = ref(null), notice = ref('')
const admin = can('grant')
const editable = row => mayManage(row)
function saved(row, created = false) {
  const changed = created || row.revision !== selected.value?.revision
  selected.value = null
  creating.value = false
  if (created) {
    term.value = ''
    role.value = ''
    page.value = 1
    users.value.unshift(row)
  } else {
    users.value = users.value.map(u => u.id === row.id ? row : u)
    if (changed && identity.user.id === row.id) window.dispatchEvent(new Event('pda-access-changed'))
  }
  notice.value = created ? row.name + ' 的账号已创建，角色为' + roleLabels[row.roles[0]] + '，未授予业务数据。' : row.name + (changed ? ' 的权限已更新。' : ' 的权限没有变化。')
}
const users = ref(admin ? [] : [identity.user])
const busy = ref(false), error = ref(''), term = ref(''), role = ref('')
const page = ref(1), size = ref(10)
const rows = computed(() => filterAccounts(users.value, term.value, role.value))
const visible = computed(() => rows.value.slice((page.value - 1) * size.value, page.value * size.value))
watch([term, role], () => { page.value = 1 })
watch(rows, list => { page.value = Math.min(page.value, Math.ceil(list.length / size.value) || 1) })
async function refresh() {
  if (!admin || busy.value) return
  selected.value = null
  notice.value = ''
  page.value = 1
  busy.value = true
  error.value = ''
  try {
    users.value = await loadAccounts()
    if (ui.accountFocus) {
      const id = ui.accountFocus
      ui.accountFocus = ''
      selected.value = users.value.find(u => u.id === id) || null
      if (!selected.value) notice.value = '账号已移出目录，请重新选择。'
    }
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
  <GovernancePage :title="title"
    :desc="admin ? '按角色分配模块和功能，模型、字段、行和标签单独授权。' : '仅展示本人的权限。如需调整，请联系平台管理员。'">
    <template #actions>
      <a v-if="organization" href="#/roles" class="minor">功能授权</a>
      <a v-if="organization" href="#/moduleAccess" class="minor">模块权限</a>
      <a v-else href="#/users" class="minor">组织管理</a>
      <button v-if="admin" class="minor" :disabled="busy" @click="refresh"><i aria-hidden="true" class="fa-solid fa-rotate-right"></i>刷新</button>
      <button v-if="admin && organization" type="button" class="primary" :disabled="busy || !!error" @click="creating = true"><i aria-hidden="true" class="fa-solid fa-plus"></i>新增账号</button>
    </template>
    <details v-if="section==='features'" class="panel role-grid">
      <summary class="cursor-pointer font-semibold">八类角色的默认权限</summary>
      <div class="overflow-x-auto mt-2">
        <table class="semi-table">
          <thead><tr><th>角色</th><th>可用模块</th><th>默认功能</th></tr></thead>
          <tbody><tr v-for="(spec,key) of permissions" :key="key">
            <td class="whitespace-nowrap"><button class="op" @click="role=key;term=''">{{ roleLabels[key] }}</button></td>
            <td class="whitespace-nowrap">{{ spec.scope }}</td>
            <td class="!whitespace-normal leading-6">{{ spec.rights }}</td>
          </tr></tbody>
        </table>
      </div>
    </details>
    <section class="panel ledger flex flex-col" :aria-busy="busy">
      <div class="flex flex-wrap items-center gap-3 mb-3">
        <h2 class="mr-auto text-base font-semibold">{{ section==='features' ? '账号功能' : '平台账号' }} <small class="text-slate-500">{{ rows.length }}</small></h2>
        <template v-if="admin">
          <VanishingInput live label="搜索账号" :placeholders="['搜索姓名、账号或角色']" v-model="term" class="w-[23rem] max-w-full" />
          <select v-choice v-model="role" class="control" aria-label="按角色筛选">
            <option value="">全部角色</option>
            <option v-for="(label, key) of roleLabels" :key="key" :value="key">{{ label }}</option>
          </select>
        </template>
      </div>
      <p v-if="notice" role="status" class="mb-2 text-emerald-700">{{ notice }}</p>
      <p v-if="error" role="alert" class="text-rose-600">{{ error }}</p>
      <div class="overflow-x-auto">
        <table class="semi-table">
          <thead><tr><th>姓名</th><th>账号</th><th>平台角色</th><th>{{ sections[scope] }}</th><th>操作</th></tr></thead>
          <tbody>
            <tr v-for="row of visible" :key="row.id">
              <td data-label="姓名"><UserCell :name="row.name" /></td>
              <td data-label="账号"><code class="select-all">{{ row.id }}</code><span v-if="row.id === identity.user.id" class="pill ml-2">当前账号</span></td>
              <td data-label="平台角色"><span v-for="r of row.roles" :key="r" class="pill mr-1">{{ roleLabels[r] || r }}</span></td>
              <td :data-label="sections[scope]">{{ accessSummary(row, scope) }}</td>
              <td data-label="操作">
                <button type="button" class="op" :disabled="busy" @click="selected = row">
                  {{ editable(row) ? (section==='features' ? '配置功能' : '配置权限') : '查看权限' }}
                </button>
                <a v-if="row.id === identity.user.id" class="op ml-2" href="#/auth">统一认证</a>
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
    <CreateAccount v-if="creating" @close="creating = false" @created="saved($event, true)" />
    <AccessDialog v-if="selected" :account="selected" :section="scope" :editable="editable(selected)"
      @close="selected = null" @saved="saved" @refresh="refresh" />
  </GovernancePage>
</template>
