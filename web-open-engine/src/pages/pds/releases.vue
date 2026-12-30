<!--
[INPUT]: 后端启用的环境、审批与发布权限、本人或该环境的上线单。
[OUTPUT]: 提供独立的操作环境、本人发布与审批说明、当前处理人搜索、状态筛选、分页与详情入口。
[POS]: PDS 加载单据时不打开 PDG 工作区，也不领取编辑锁。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, onMounted, ref, shallowRef, watch } from 'vue'
import { loadEnvironments, listReleases, releaseDetails } from '../../api/pdg.js'
import { site, stageName } from '../../store/pdgEnvironment.js'
import { mayRelease } from '../../store/identity.js'
import { labels, handlerNames, filterTickets, timeOf } from '../../modules/pds/tickets.js'
import ReleaseDetail from '../../modules/pds/ReleaseDetail.vue'
import VanishingInput from '../../components/base/VanishingInput.vue'
const stages = ref([]),
  stage = ref(''),
  term = ref(''),
  status = ref('')
const busy = ref(false),
  error = ref(''),
  page = ref(1),
  size = ref(10)
const orders = shallowRef([]),
  detail = shallowRef()
const rows = computed(() => filterTickets(orders.value, term.value, status.value))
const visible = computed(() => rows.value.slice((page.value - 1) * size.value, page.value * size.value))
watch([term, status, stage], () => {
  page.value = 1
})
async function fetchPage(id = '') {
  if (busy.value) return
  error.value = ''
  busy.value = true
  try {
    if (id) {
      detail.value = await releaseDetails(stage.value, id)
      changed(detail.value.ticket)
      return
    }
    const config = await loadEnvironments()
    stages.value = config.stages
    if (!stages.value.includes(stage.value)) {
      const preferred = mayRelease() ? stages.value[1] : site.stage
      stage.value = stages.value.includes(preferred) ? preferred : config.editor
    }
    orders.value = await listReleases(stage.value)
  } catch (e) {
    error.value = e.message
  } finally {
    busy.value = false
  }
}
function clearFilters() {
  term.value = ''
  status.value = ''
}
function changeStage(event) {
  stage.value = event.target.value
  orders.value = []
  fetchPage()
}
function changed(ticket) {
  orders.value = orders.value.map((t) => (t.id === ticket.id ? ticket : t))
  page.value = Math.min(page.value, Math.max(1, Math.ceil(rows.value.length / size.value)))
}
onMounted(() => fetchPage())
</script>
<template>
  <main id="main" @click.stop class="px-4 sm:px-6 pb-8 space-y-4">
    <PageHeader
      :title="mayRelease() ? '上线单' : '我的上线申请'"
      :desc="mayRelease()
        ? '在目标环境审批他人的上线单。审批通过后，提交人或有发布权限的管理员可确认发布。'
        : '仅显示本人提交的上线单。审批通过后可发布到目标环境，发布前可在源环境撤回。'"
    >
      <select
        v-if="stages.length"
        v-choice
        :value="stage"
        :disabled="busy"
        class="control"
        aria-label="操作环境"
        @change="changeStage"
      >
        <option v-for="item of stages" :key="item" :value="item">{{ stageName[item] }}环境</option>
      </select>
      <button type="button" class="minor" :disabled="busy" @click="fetchPage()">
        <i class="fa-solid fa-rotate-right"></i>刷新上线单
      </button>
    </PageHeader>
    <section class="panel ledger flex flex-col" :aria-busy="busy">
      <div class="flex flex-wrap gap-3 items-center mb-3">
        <h2 class="mr-auto font-semibold text-base">
          上线记录 <span class="ml-1 font-normal text-xs text-slate-400">{{ rows.length }}</span>
        </h2>
        <VanishingInput
          live
          v-model="term"
          label="搜索上线单"
          :placeholders="['搜索单号、提交人、处理人或变更说明']"
          class="w-[23rem] max-w-full"
        />
        <select v-choice v-model="status" class="control" aria-label="上线状态">
          <option value="">全部状态</option>
          <option v-for="(name, key) of labels" :key="key" :value="key">{{ name }}</option>
        </select>
      </div>
      <p v-if="error" class="text-rose-600 mb-3" role="alert">{{ error }}</p>
      <div class="overflow-x-auto">
        <table class="semi-table">
          <thead>
            <tr>
              <th>变更说明 / 单号</th>
              <th>上线环境</th>
              <th>变更对象</th>
              <th>提交人</th>
              <th>提交时间</th>
              <th>状态</th>
              <th>当前处理人</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="t of visible" :key="t.id">
              <td data-label="变更说明">
                <button
                  type="button"
                  class="cell-link !font-semibold text-left"
                  :disabled="busy"
                  @click="fetchPage(t.id)"
                >
                  <span v-tip="t.reason" class="reason">{{ t.reason }}</span>
                </button>
                <small class="block text-xs text-slate-500 select-all" v-tip="t.id">{{ t.id.slice(0, 10) }}</small>
              </td>
              <td data-label="上线环境" class="whitespace-nowrap">
                {{ stageName[t.source] }} <i class="fa-solid fa-arrow-right mx-1 text-slate-400 text-10"></i>
                {{ stageName[t.target] }}
              </td>
              <td data-label="变更对象">{{ t.changed }} 项</td>
              <td data-label="提交人"><UserCell :name="t.name" /></td>
              <td data-label="提交时间" class="whitespace-nowrap text-slate-500">{{ timeOf(t.created) }}</td>
              <td data-label="状态"><StatusTag :text="labels[t.status]" /></td>
              <td data-label="当前处理人">
                <span class="handlers" :class="{ vacant: handlerNames(t) === '暂无可处理人' }" v-tip="handlerNames(t)">
                  {{ handlerNames(t) }}
                </span>
              </td>
              <td data-label="操作">
                <button type="button" class="op" :disabled="busy" @click="fetchPage(t.id)">查看详情</button>
              </td>
            </tr>
          </tbody>
        </table>
        <p v-if="busy" role="status" class="text-slate-500 p-4 text-center">正在读取上线单…</p>
        <EmptyState
          v-else-if="!rows.length && !error"
          :text="term || status ? '没有匹配的上线单' : '当前环境暂无上线单'"
          :hint="term || status ? '' : '打包申请提交后，可在源环境和目标环境查看。'"
        >
          <button v-if="term || status" type="button" class="minor" @click="clearFilters">清空筛选</button>
        </EmptyState>
      </div>
      <Pager :total="rows.length" v-model:page="page" v-model:size="size" />
      <ReleaseDetail
        v-if="detail"
        :detail="detail"
        :stage="stage"
        @changed="changed"
        @close="detail = undefined"
      />
    </section>
  </main>
</template>
<style scoped>
.handlers,
.reason {
  display: block;
  white-space: nowrap;
  max-width: clamp(10rem, 26vw, 40rem);
  overflow: hidden;
  text-overflow: ellipsis;
}
.handlers {
  max-width: clamp(8rem, 14vw, 18rem);
}
.vacant {
  color: #b45309;
}
</style>
