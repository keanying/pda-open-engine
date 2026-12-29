<!--
[INPUT]: 服务端按对象判定的差异状态。
[OUTPUT]: 新增用红色、内容变更用绿色，未变更和沿用使用普通文字。
[POS]: 选择清单、对比侧栏和审批明细使用同一种状态标识。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { changes } from './difference.js'
defineProps({ status: String })
</script>
<template>
  <span class="change-label" :data-change="status">{{ changes[status] }}</span>
</template>
<style scoped>
.change-label {
  font-size: max(11px, 0.83rem);
  font-weight: 400;
  line-height: 1.6;
  white-space: nowrap;
  flex: none;
}
[data-change='added'],
[data-change='modified'] {
  padding: 0 6px;
  border-radius: 5px;
  font-weight: 500;
}
[data-change='added'] {
  color: #c82740;
  background: #ffeff2;
}
[data-change='modified'] {
  color: #067550;
  background: #e4f8ef;
}
</style>
