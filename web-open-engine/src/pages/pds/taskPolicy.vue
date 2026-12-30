<!--
[INPUT]: 超级管理员全局配置权限、平台角色、PDG 任务目录和全局新建任务配置接口。
[OUTPUT]: 展示已启用选项。管理员核对差异后按原版本保存，冲突时重新加载。
[POS]: PDS 配置入口。仅影响新任务，不修改开发工作区和云端运行参数。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, onMounted, ref } from 'vue'
import { can } from '../../store/identity.js'
import { loadTaskPolicy, saveTaskPolicy } from '../../api/pds.js'
import { readPolicy, policyGroups, policyChanges, taskChoices } from '../../modules/pdg/tasks/taskPolicy.js'
import PolicyOptions from '../../modules/pds/PolicyOptions.vue'
import FormDialog from '../../components/base/FormDialog.vue'
import { timeOf } from '../../modules/pds/tickets.js'

const admin = can('system')
const saved = ref(null), draft = ref(null)
const busy = ref(false), confirm = ref(false), stale = ref(false)
const error = ref(''), message = ref('')
const changes = computed(() => draft.value ? policyChanges(saved.value, draft.value) : [])
const warning = computed(() => {
  if (!draft.value) return ''
  if (!taskChoices(draft.value).types.length) return '没有可用的任务类型，PDG 将暂停新建任务。'
  if (!draft.value.taskTypes.includes('sql')) return 'SQL 任务已停用。已选引擎会保留，重新启用 SQL 后生效。'
  if (!draft.value.sqlEngines.length) return '没有启用的 SQL 引擎，PDG 将隐藏 SQL 任务。'
  return ''
})
function accept(data) {
  draft.value = readPolicy(data)
  saved.value = data
  stale.value = false
}
function revert() {
  draft.value = readPolicy(saved.value)
  error.value = message.value = ''
}
async function load() {
  if (busy.value) return
  busy.value = true
  error.value = message.value = ''
  try {
    accept(await loadTaskPolicy())
  } catch (e) {
    error.value = e.message
    stale.value = true
  } finally {
    busy.value = false
  }
}
async function save() {
  if (!admin || !changes.value.length || busy.value || stale.value) return
  busy.value = true
  message.value = error.value = ''
  try {
    accept(await saveTaskPolicy(readPolicy(draft.value)))
    message.value = '已保存，PDG 新建任务时生效'
  } catch (e) {
    error.value = e.message
    stale.value = e.status === 409 || e.status === 403
  } finally {
    busy.value = confirm.value = false
  }
}
onMounted(load)
</script>
<template>
  <main id="main" class="px-4 sm:px-6 pb-8 space-y-4" @click.stop>
    <PageHeader title="新建任务配置" desc="所有环境共用。此处只限制新建任务。已有任务的编辑、运行、调度和上线不受影响。">
      <template #desc>控制 PDG 新建开发任务的可选项。已有任务保持原配置。</template>
      <a v-if="admin" href="#/audit" class="minor"><i class="fa-solid fa-clock-rotate-left"></i>访问审计</a>
      <button class="minor" :disabled="busy || (!!changes.length && !stale)" @click="load">
        <i class="fa-solid fa-rotate-right"></i>{{ stale ? '重新加载' : '刷新' }}
      </button>
      <template v-if="admin && saved">
        <button class="minor" :disabled="busy || stale || !changes.length" @click="revert">还原</button>
        <button class="primary" :disabled="busy || stale || !changes.length" @click="confirm = true">
          保存更改{{ changes.length ? '（' + changes.length + '）' : '' }}
        </button>
      </template>
    </PageHeader>
    <p v-if="error" class="panel text-rose-600" role="alert">{{ error }}</p>
    <div v-if="!saved && busy" role="status" class="panel text-slate-500">正在加载任务配置…</div>
    <template v-if="saved">
      <div class="flex items-center gap-x-4 gap-y-1 flex-wrap text-sm text-slate-600" role="status">
        <span class="pill">{{ saved.revision ? '全局配置 v' + saved.revision : '全局默认配置' }}</span>
        <span v-if="saved.updatedAt">最近更新 {{ timeOf(saved.updatedAt) }} {{ saved.updatedBy }}</span>
        <span v-if="!admin"><i class="fa-solid fa-lock mr-1"></i>只读，联系超级管理员修改</span>
        <span v-else-if="changes.length && !stale" class="text-amber-700">有 {{ changes.length }} 项更改待保存</span>
        <span v-else-if="message" class="text-emerald-700">{{ message }}</span>
      </div>
      <p v-if="warning" class="bg-amber-50 text-amber-800 text-sm rounded-lg px-4 py-3" role="status">{{ warning }}</p>
      <div class="policy-grid">
        <PolicyOptions v-for="group in policyGroups" :key="group.key" v-model="draft[group.key]"
          :group="group" :readonly="!admin" :busy="busy || stale" />
      </div>
      <p class="text-sm text-slate-500">
        SQL 引擎开关仅影响 SQL 任务。Spark JAR 和 Flink JAR 可单独启停。Flink SQL 和 Flink JAR 新建后均为实时任务。
      </p>
    </template>
    <FormDialog v-if="confirm" title="确认新建任务配置" ok="确认保存" :busy="busy" @submit="save" @close="confirm = false">
      <p>保存后对所有账号生效。已提交任务不受影响。</p>
      <p v-if="warning" class="text-amber-700">{{ warning }}</p>
      <ul class="divide-y divide-slate-100">
        <li v-for="item of changes" :key="item.key" class="flex items-center gap-3 py-2">
          <span :class="item.enabled ? 'text-emerald-700' : 'text-rose-600'">{{ item.enabled ? '启用' : '停用' }}</span>
          <span>{{ item.title }} · {{ item.label }}</span>
        </li>
      </ul>
    </FormDialog>
  </main>
</template>
<style scoped>
.policy-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 25rem), 1fr));
  gap: 1rem;
}
</style>
