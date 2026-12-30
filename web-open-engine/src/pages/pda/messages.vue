<!--
[INPUT]: 本人申请的状态、最后一次处理记录和本账号已读标识。
[OUTPUT]: 筛选、标读、刷新消息，点击后定位到本人申请详情。
[POS]: 复用工作台与顶栏的同一份申请状态，审批意见来自 PDS。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { refreshInbox, markRead, notices, isUnread, failure, unread, loading, eventTime } from '../../store/inbox.js'
import { dateTime, assetName, kinds, states } from '../../modules/pds/requests.js'
import { go, ui } from '../../store/workspace.js'

const page = ref(1), size = ref(10), onlyUnread = ref(false)
const rows = computed(() => onlyUnread.value ? notices.value.filter(isUnread) : notices.value)
const visible = computed(() => rows.value.slice((page.value-1)*size.value, page.value*size.value))
watch(onlyUnread, () => { page.value=1 })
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
    <PageHeader title="消息中心" desc="查看本人申请的审批结果、权限回收和到期提醒。">
      <button class="minor" @click="markRead(notices)" :disabled="!unread">全部标为已读</button>
      <button class="minor" @click="refreshInbox" :disabled="loading"><i class="fa-solid fa-rotate-right"></i>刷新</button>
    </PageHeader>
    <section class="panel ledger flex flex-col" :aria-busy="loading">
      <nav class="flex gap-2 mb-3" aria-label="消息范围">
        <button class="chip-btn" :class="{'is-on':!onlyUnread}" :aria-pressed="!onlyUnread" @click="onlyUnread=false">全部 {{ notices.length }}</button>
        <button class="chip-btn" :class="{'is-on':onlyUnread}" :aria-pressed="onlyUnread" @click="onlyUnread=true">未读 {{ unread }}</button>
      </nav>
      <p class="text-rose-600" role="alert" v-if="failure">{{ failure }}</p>
      <ul class="divide-y divide-slate-100">
        <li v-for="r of visible" :key="r.id">
          <button @click="inspect(r)" class="flex w-full items-center gap-3 p-3 text-left hover:bg-slate-50 rounded-lg">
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
      <EmptyState v-if="!rows.length && !loading && !failure" :text="onlyUnread?'没有未读消息':'暂无申请消息'"/>
      <Pager v-model:page="page" v-model:size="size" :total="rows.length"/>
    </section>
  </main>
</template>
