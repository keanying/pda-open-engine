<!--
[INPUT]: 本人申请、负责人基线通知、触发与恢复实例和已读版本。
[OUTPUT]: 筛选并标记已读。申请定位到本人详情。告警按调度时区显示，新开对应环境的运维实例或基线。窄屏分行显示原因和入口。
[POS]: 复用工作台与顶栏的收件箱。标记已读不确认告警。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { refreshInbox, markRead, notices, isUnread, failure, unread, loading, eventTime, alerts, alertError, alertUrl } from '../../store/inbox.js'
import { dateTime, assetName, kinds, states } from '../../modules/pds/requests.js'
import { go, ui } from '../../store/workspace.js'

const page = ref(1), size = ref(10), scope = ref('all')
const rows = computed(() => {
  if (scope.value === 'alerts') return alerts.value
  return scope.value === 'unread' ? notices.value.filter(isUnread) : notices.value
})
const visible = computed(() => rows.value.slice((page.value-1)*size.value, page.value*size.value))
watch([scope,size], () => { page.value=1 })
watch(rows, list => { page.value=Math.min(page.value,Math.ceil(list.length/size.value)||1) })
function inspect(row) {
  markRead([row])
  ui.requestFocus = row.id
  go('approvals')
}
onMounted(refreshInbox)
</script>
<template>
  <main id="main" class="px-4 sm:px-6 pb-8 space-y-4" @click.stop>
    <PageHeader title="消息中心" desc="查看申请结果、授权变化和本人负责的基线告警。">
      <button class="minor" @click="markRead(notices)" :disabled="!unread">全部标为已读</button>
      <button class="minor" @click="refreshInbox" :disabled="loading"><i class="fa-solid fa-rotate-right"></i>刷新</button>
    </PageHeader>
    <section class="panel ledger flex flex-col" :aria-busy="loading">
      <nav class="flex flex-wrap gap-2 mb-3" aria-label="消息范围">
        <button class="chip-btn" :class="{'is-on':scope==='all'}" :aria-pressed="scope==='all'" @click="scope='all'">全部 {{ notices.length }}</button>
        <button class="chip-btn" :class="{'is-on':scope==='unread'}" :aria-pressed="scope==='unread'" @click="scope='unread'">未读 {{ unread }}</button>
        <button v-if="alerts.length || scope==='alerts'" class="chip-btn" :class="{'is-on':scope==='alerts'}"
          :aria-pressed="scope==='alerts'" @click="scope='alerts'">基线告警 {{ alerts.length }}</button>
      </nav>
      <p class="text-rose-600" role="alert" v-if="failure">{{ failure }}</p>
      <p class="text-rose-600" role="alert" v-if="alertError">{{ alertError }}</p>
      <ul class="divide-y divide-slate-100">
        <li v-for="r of visible" :key="r.id">
          <div v-if="r.kind==='baseline'" class="flex flex-wrap items-center gap-x-3 px-3 py-1 hover:bg-slate-50 rounded-lg">
            <a :href="alertUrl(r)" target="_blank" rel="noopener" @click="markRead([r])"
              class="grid sm:flex min-w-0 flex-1 items-center gap-x-3 py-2" style="grid-template-columns: auto minmax(0, 1fr)">
              <i aria-hidden="true" class="fa-solid fa-circle text-10 self-start mt-1.5 sm:self-center sm:mt-0" :class="isUnread(r)?'text-brand-500':'text-slate-200'"></i>
              <span class="min-w-0 flex-1">
                <span class="block break-words sm:truncate" :title="r.name">
                  <span :class="r.recoveredAt?'text-emerald-700':'text-rose-600'">{{ r.recoveredAt?'已恢复':r.alert }}</span>
                  · {{ r.name }}
                </span>
                <small class="block text-slate-500" :title="r.timezone">
                  <span class="inline-block">{{ r.day }} {{ r.time }} 保障</span> ·
                  <span v-if="r.recoveredAt">{{ r.alert }} · </span>
                  <span class="inline-block">{{ dateTime(eventTime(r), r.timezone) }}</span>
                </small>
              </span>
              <span class="op shrink-0 col-start-2 pt-1 sm:pt-0">{{ r.recoveryRun?'查看恢复实例':r.runId?'查看实例':'查看基线' }}</span>
            </a>
            <a v-if="r.recoveryRun && r.runId" :href="alertUrl(r,r.runId)" target="_blank" rel="noopener"
              class="op self-end pb-2 sm:self-center sm:pb-0" @click="markRead([r])">原实例</a>
          </div>
          <button v-else @click="inspect(r)" class="flex w-full items-center gap-3 p-3 text-left hover:bg-slate-50 rounded-lg">
            <i aria-hidden="true" class="fa-solid fa-circle text-10" :class="isUnread(r)?'text-brand-500':'text-slate-200'"></i>
            <span class="min-w-0 flex-1">
              <span class="block truncate">{{ kinds[r.kind] }} · {{ assetName(r) }} · {{ states[r.state] }}</span>
              <small class="block truncate text-slate-500">{{ r.trail.at(-1).comment || r.reason }}</small>
            </span>
            <span class="text-xs text-slate-500">{{ dateTime(eventTime(r)) }}</span>
            <span class="op">查看申请</span>
          </button>
        </li>
      </ul>
      <EmptyState v-if="!rows.length && !loading && !failure && !alertError" :text="scope==='unread'?'没有未读消息':'暂无消息'"/>
      <Pager v-model:page="page" v-model:size="size" :total="rows.length"/>
    </section>
  </main>
</template>
