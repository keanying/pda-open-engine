<!--
[INPUT]: MetricHistory 提供指标审计。访问审计权限、操作审计接口、登录角色、环境与动作名称。
[OUTPUT]: 追溯服务调用和订阅授权。按账号与操作筛选开发流水。切换到账号授权历史。
[POS]: 仅持有审计权限的账号可访问。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { onMounted, ref } from 'vue'
import { can } from '../../store/identity.js'
import { loadAudit } from '../../api/pds.js'
import { stageName } from '../../store/pdgEnvironment.js'
import { timeOf } from '../../modules/pds/tickets.js'
import { auditActions } from '../../modules/pds/governance.js'
import MetricHistory from '../../components/data/MetricHistory.vue'
import AccessAudit from '../../modules/pds/AccessAudit.vue'
import GovernancePage from '../../modules/pds/GovernancePage.vue'

const admin = can('audit')
const tab = ref('development')
const rows = ref([]), cursors = ref(['']), next = ref('')
const actor = ref(''), action = ref(''), busy = ref(false), error = ref('')
const filtered = ref({ actor: '', action: '' })
async function load(stack = ['']) {
  if (busy.value) return
  busy.value = true
  error.value = ''
  const filters = { actor: actor.value.trim(), action: action.value }
  try {
    const data = await loadAudit({ ...filters, before: stack.at(-1) })
    rows.value = data.entries
    next.value = data.next || ''
    cursors.value = stack
    filtered.value = filters
  } catch (e) {
    rows.value = []
    next.value = ''
    cursors.value = ['']
    error.value = e.message
  } finally {
    busy.value = false
  }
}
function clear() {
  actor.value = action.value = ''
  load()
}
function turn(forward) {
  if (filtered.value.actor !== actor.value.trim() || filtered.value.action !== action.value) return load()
  load(forward ? [...cursors.value, next.value] : cursors.value.slice(0, -1))
}
onMounted(() => load())
</script>
<template>
  <GovernancePage title="访问审计" source="audit"
    desc="开发操作包含编辑占锁、上线审批和任务配置。授权变更按账号保留每个版本。">
    <template #actions>
      <a v-if="can('system')" class="minor" href="#/taskPolicy">新建任务配置</a>
      <button v-if="tab==='development'" class="minor" :disabled="busy" @click="load()"><i class="fa-solid fa-rotate-right"></i>刷新</button>
    </template>
    <nav class="flex flex-wrap gap-2" aria-label="审计类型">
      <button class="chip-btn" :class="{'is-on':tab==='development'}" :aria-pressed="tab==='development'" @click="tab='development'">开发操作</button>
      <button class="chip-btn" :class="{'is-on':tab==='access'}" :aria-pressed="tab==='access'" @click="tab='access'">授权变更</button>
      <button class="chip-btn" :class="{'is-on':tab==='metrics'}" :aria-pressed="tab==='metrics'" @click="tab='metrics'">指标与服务</button>
    </nav>
    <MetricHistory v-if="tab==='metrics'"/>
    <AccessAudit v-else-if="tab==='access'"/>
    <section v-else class="panel ledger flex flex-col" :aria-busy="busy">
      <form class="flex flex-wrap items-center gap-2 mb-3" @submit.prevent="load()">
        <h2 class="text-base font-semibold mr-auto">操作记录</h2>
        <label v-if="admin" class="search-box">
          <i class="fa-solid fa-magnifying-glass"></i>
          <input type="search" aria-label="操作账号" placeholder="输入完整账号" v-model="actor" maxlength="96" :disabled="busy" />
        </label>
        <select v-choice class="control" aria-label="操作类型" :disabled="busy" :value="action"
          @change="action = $event.target.value; load()">
          <option value="">全部操作</option>
          <option v-for="(label, key) of auditActions" :key="key" :value="key">{{ label }}</option>
        </select>
        <button v-if="admin" type="submit" class="minor" :disabled="busy">查询</button>
        <button type="button" class="minor" :disabled="busy" @click="clear">重置</button>
      </form>
      <p v-if="error" class="text-rose-600" role="alert">{{ error }}</p>
      <div class="overflow-x-auto">
        <table class="semi-table">
          <thead><tr><th>操作时间</th><th>账号</th><th>环境</th><th>操作</th><th>对象</th><th>变更说明</th></tr></thead>
          <tbody>
            <tr v-for="row of rows" :key="row.id">
              <td data-label="操作时间" class="whitespace-nowrap">{{ timeOf(row.at) }}</td>
              <td data-label="账号"><code class="select-all">{{ row.actor }}</code></td>
              <td data-label="环境"><span class="pill">{{ row.stage === 'global' ? '全局' : stageName[row.stage] || row.stage }}</span></td>
              <td data-label="操作">{{ auditActions[row.action] || row.action }}</td>
              <td data-label="对象"><code class="select-all">{{ row.subject }}</code></td>
              <td data-label="变更说明">{{ row.detail || '—' }}</td>
            </tr>
          </tbody>
        </table>
        <p v-if="busy" role="status" class="text-center text-slate-500 p-4">正在读取审计记录…</p>
        <EmptyState v-else-if="!error && !rows.length" :text="actor || action ? '没有匹配的操作记录' : '暂无操作记录'">
          <button v-if="actor || action" class="minor" @click="clear">清空筛选</button>
        </EmptyState>
      </div>
      <nav v-if="rows.length" aria-label="审计分页" class="pager">
        <span class="mr-auto text-slate-500">第 {{ cursors.length }} 页 · 本页 {{ rows.length }} 条</span>
        <button class="minor" :disabled="busy || cursors.length === 1" @click="turn(false)">上一页</button>
        <button class="minor" :disabled="busy || !next" @click="turn(true)">下一页</button>
      </nav>
    </section>
  </GovernancePage>
</template>
<style scoped>
.semi-table td { max-width: 27rem; overflow-wrap: anywhere; }
.semi-table td:last-child { text-align: left; white-space: normal; }
</style>
