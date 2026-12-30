<!--
[INPUT]: 当前账号的本地草稿、试算和查询记录。PDS 单据使用独立服务。
[OUTPUT]: 续写、返回来源、删除本地记录或跳转本人申请。
[POS]: 头像弹窗只展示本地工作记录。所有审批和下载都在 RequestTable 完成。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed,ref } from 'vue'
import { ui } from '../../store/workspace.js'
import { mock } from '../../mock/mock.js'
defineEmits(['resume','edit','requests'])
const term = ref(''), removing = ref(null)
const rows = computed(() => ui.records.filter(r => !r.kind.endsWith('申请') &&
  [r.kind, r.name, r.status].join(' ').toLowerCase().includes(term.value.trim().toLowerCase())))
function discard(id){
  if (removing.value !== id) { removing.value = id; return }
  ui.records = mock.remove(id)
  removing.value = null
}
</script>
<template>
  <div class="space-y-3">
    <div class="flex items-center gap-3">
      <input class="field flex-1" type="search" v-model="term" placeholder="搜索本地记录" aria-label="搜索本地记录" />
      <button class="minor" @click="$emit('requests')">我的申请</button>
    </div>
    <div class="overflow-auto max-h-[55vh]">
      <div v-for="r of rows" :key="r.id" class="flex gap-3 items-center py-3 border-b">
        <div class="min-w-0 flex-1"><p class="truncate">{{ r.name }}</p><small class="text-slate-500">{{ r.kind }} · {{ r.time }}</small></div>
        <button v-if="r.status==='草稿'" class="op" @click="$emit('edit',r.kind,r)">编辑草稿</button>
        <button v-if="r.page" class="op" @click="$emit('resume', r)">返回来源</button>
        <button class="op" @click="discard(r.id)" @blur="removing=null">{{ removing===r.id ? '确认删除' : '删除' }}</button>
      </div>
      <EmptyState v-if="!rows.length" text="暂无本地记录" />
    </div>
  </div>
</template>
