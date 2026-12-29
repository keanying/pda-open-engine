<!--
[INPUT]: 业务库中的账号、数据审批和运维审批列表。
[OUTPUT]: 筛选审批缺口、等待超时、即将到期和宽范围授权，定位对应单据与账号。
[POS]: 安全中心只显示需复核的当前状态。不保存手工关闭标记。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { loadAccounts, loadRequests } from '../../api/pds.js'
import { ui, go } from '../../store/workspace.js'
import { securityAlerts } from '../../modules/pds/governance.js'
import { assetName, kinds, dateTime } from '../../modules/pds/requests.js'

const items = ref([]), busy = ref(false), error = ref('')
const category = ref(''), search = ref(''), page = ref(1), size = ref(10)
const filtered = computed(() => items.value.filter(x => (!category.value || category.value===x.category) &&
  [x.owner,x.name,x.detail,x.request?.id].join(' ').toLowerCase().includes(search.value.trim().toLowerCase())))
const visible = computed(() => filtered.value.slice((page.value-1)*size.value, page.value*size.value))
watch([search,category], () => { page.value=1 })
async function refresh() {
  if (busy.value) return
  error.value = ''
  busy.value = true
  try {
    const [accounts, data, ops] = await Promise.all([loadAccounts(),loadRequests('review'),loadRequests('ops')])
    items.value = securityAlerts(accounts,[...data,...ops])
    page.value = 1
  } catch(e) {
    items.value = []
    error.value = e.message
  } finally { busy.value = false }
}
function locate(item) {
  if (item.request) {
    ui.requestBox = item.request.kind === 'ops' ? 'ops' : 'review'
    ui.requestFocus = item.request.id
    go('review')
  } else {
    ui.accountFocus = item.owner
    go('modelAccess')
  }
}
onMounted(refresh)
</script>
<template>
  <main id="main" class="px-4 sm:px-6 pb-8 space-y-4" @click.stop>
    <PageHeader title="安全告警" desc="核查审批人、超时申请、即将到期的授权和范围较大的固定授权。调整后刷新列表。">
      <a class="minor" href="#/roles">功能授权</a>
      <button class="minor" :disabled="busy" @click="refresh"><i class="fa-solid fa-rotate-right"></i>刷新</button>
    </PageHeader>
    <section class="panel ledger flex flex-col" :aria-busy="busy">
      <div class="flex items-center flex-wrap gap-2 mb-3">
        <h2 class="font-semibold mr-auto">待核查 · {{ filtered.length }}</h2>
        <label class="search-box"><i class="fa-solid fa-magnifying-glass"></i>
          <input type="search" v-model="search" aria-label="搜索告警" placeholder="搜索账号、姓名或单号"/>
        </label>
        <select v-choice class="control" v-model="category" aria-label="告警类型">
          <option value="">全部类型</option>
          <option v-for="type of ['无审批人','待审超时','即将到期','宽范围授权']" :key="type">{{ type }}</option>
        </select>
      </div>
      <p v-if="error" role="alert" class="text-rose-600">{{ error }}</p>
      <div class="overflow-x-auto">
        <table class="semi-table">
          <thead><tr><th>类型</th><th>账号</th><th>核查内容</th><th>操作</th></tr></thead>
          <tbody><tr v-for="item of visible" :key="item.key">
            <td><span class="pill">{{ item.category }}</span></td>
            <td>{{ item.name }} · <code>{{ item.owner }}</code></td>
            <td>
              <div v-if="item.request">{{ kinds[item.request.kind] }} · {{ assetName(item.request) }} ·
                {{ dateTime(item.request.state==='pending'?item.request.created:item.request.until) }}</div>
              {{ item.detail }}
            </td>
            <td><button class="op" @click="locate(item)">{{ item.request ? '查看申请' : '检查授权' }}</button></td>
          </tr></tbody>
        </table>
        <p v-if="busy" role="status" class="text-center p-4 text-slate-500">正在核查授权与申请…</p>
        <EmptyState v-else-if="!error && !filtered.length" :text="items.length?'没有匹配的告警':'暂无需要核查的告警'"/>
      </div>
      <Pager v-model:page="page" v-model:size="size" :total="filtered.length"/>
    </section>
  </main>
</template>
