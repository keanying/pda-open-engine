<!--
[INPUT]: 打包时冻结或审批时补验的来源环境、时区、运行模式和完整运行凭据。
[OUTPUT]: 折叠展示核验结论，展开核对运行编号、结束时间和空节点。
[POS]: PDG 打包预检和 PDS 上线单详情共用。区分本地校验、云端运行和空流程。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed } from 'vue'
import { stageName } from '../../store/pdgEnvironment.js'
import { timeOf } from './time.js'

const props = defineProps({ check: { type: Object, required: true }, rechecked: Boolean })
const executed = computed(() => props.check.runs.filter((run) => run.count > 0).length)
</script>
<template>
  <details>
    <summary>
      <span>{{ stageName[check.source] }} v{{ check.revision }}</span>
      <strong v-if="rechecked">原包补验通过</strong>
      <strong v-if="executed">
        <i class="fa-solid fa-circle-check"></i>
        {{ check.mode === 'preview' ? '本地完整校验通过' : '云端整体运行通过' }} · {{ executed }} 个运行实例
      </strong>
      <span v-if="executed && check.mode === 'preview'">仅校验编排，不执行脚本</span>
      <span v-if="executed < check.runs.length">{{ check.runs.length - executed }} 项内容为空，保留结构</span>
      <span class="link">运行依据</span>
    </summary>
    <ul>
      <li v-for="run in check.runs" :key="run.target">
        <b>{{ run.name }}</b>
        <template v-if="run.count">
          <span>{{ run.count }} 个任务通过</span>
          <time>{{ timeOf(run.end, check.timezone, true) }}</time>
          <code>{{ run.runId }}</code>
        </template>
        <span v-if="run.empty">跳过 {{ run.empty }} 个空节点</span>
      </li>
    </ul>
  </details>
</template>
<style scoped>
details {
  color: #475569;
  background: #f8fafc;
  border-radius: 8px;
  font-size: 12px;
}
summary {
  cursor: pointer;
  padding: 7px 10px;
  line-height: 1.7;
}
summary > * {
  margin-right: 12px;
}
strong {
  color: #047857;
}
.link {
  color: #4f46e5;
}
ul {
  max-height: 19dvh;
  overflow: auto;
}
li {
  display: flex;
  gap: 4px 12px;
  padding: 6px 12px;
  border-top: 1px solid #e2e8f0;
  flex-wrap: wrap;
  overflow-wrap: anywhere;
}
</style>
