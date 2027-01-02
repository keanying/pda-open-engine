<!--
[INPUT]: viewGraph 按执行快照汇总的卡片状态。references 提供当前成员摘要。
[OUTPUT]: 显示任务、分组和子工作流的结果。区分没有成员与所有成员均跳过，仅等待、运行和成功时显示进度条。
[POS]: FlowCanvas 与 InstanceGraph 的卡片状态行。只读取本次运行，选中后由画布底栏展示原因。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { labels } from '../operations/plan'
import { memberSummary } from './references'

defineProps({
  item: { type: Object, required: true },
  result: { type: Object, required: true }
})
</script>

<template>
  <div v-if="item.flow && !result.empty && result.ignored" class="node-caption truncate">
    {{ memberSummary(item.flow) }}<span v-if="result.total"> · 跳过 {{ result.ignored }}</span>
  </div>
  <div v-if="!result.total" class="node-status">
    <i class="fa-solid fa-circle-minus" aria-hidden="true"></i>
    <span v-if="result.empty"><span class="node-reason">空节点 · </span>已跳过</span>
    <span v-else>已跳过<span class="node-reason"> · 无可执行任务</span></span>
  </div>
  <div v-else class="node-status">
    <i v-if="item.flowId && result.status === 'success'" class="fa-solid fa-circle-check" aria-hidden="true"></i>
    <span>{{ labels[result.status] }}</span>
    <span v-if="item.groupId || item.flowId">{{ result.finished }}/{{ result.total }}</span>
    <progress v-if="['waiting', 'running', 'success'].includes(result.status)" :value="result.finished" :max="result.total" :aria-label="item.name + '运行进度'"></progress>
  </div>
</template>
