<!--
[INPUT]: 会话功能和从申请页返回的查看范围。
[OUTPUT]: 普通用户查看本人记录，运维审核环境申请，管理员审核数据与导出申请。
[POS]: PDS 审批入口按功能提供切换。各列表由服务端再次校验范围。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ref } from 'vue'
import { can, mayApply, reviewLabel } from '../../store/identity.js'
import { ui } from '../../store/workspace.js'
import RequestTable from '../../modules/pds/RequestTable.vue'

const boxes = [
  ...(can('review') ? [['review','数据与导出审批']] : []),
  ...(can('approveOps') ? [['ops','运维审批']] : []),
  ...(!can('approveOps') || can('review') ? [['mine','我的申请']] : [])
]
const current = ref(boxes.find(([id]) => id === ui.requestBox)?.[0] || boxes[0][0])
ui.requestBox = ''
</script>
<template>
  <main id="main" class="px-4 sm:px-6 pb-8 space-y-4" @click.stop>
    <PageHeader :title="reviewLabel()">
      <a v-if="mayApply()" href="#/apply" class="primary"><i class="fa-solid fa-plus"></i>发起权限申请</a>
    </PageHeader>
    <nav v-if="boxes.length>1" aria-label="申请范围" class="flex flex-wrap gap-2">
      <button v-for="[id,label] of boxes" :key="id" class="chip-btn" :class="{'is-on':id===current}"
        :aria-pressed="id===current" @click="current=id">{{ label }}</button>
    </nav>
    <RequestTable :box="current" />
  </main>
</template>
