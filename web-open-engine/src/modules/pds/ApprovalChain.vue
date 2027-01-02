<!--
[INPUT]: 上线单的来源时区、不可变操作记录和当前可处理人。
[OUTPUT]: 展示实际提交人、审批人、发布人及当前等待步骤。终止时保留原因和环境。
[POS]: PDS 上线单详情只读展示。状态与候选人随操作回执更新。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { stageName } from '../../store/pdgEnvironment.js'
import { approvalSteps, timeOf } from './tickets.js'

defineProps({ ticket: { type: Object, required: true } })
</script>
<template>
  <section class="chain" aria-label="审批链路">
    <h3>审批链路</h3>
    <ol>
      <li
        v-for="(step, index) in approvalSteps(ticket)"
        :key="index"
        :class="step.state"
        :aria-current="['current', 'blocked'].includes(step.state) ? 'step' : undefined"
      >
        <div class="stage">
          <span class="marker">
            <i v-if="step.state === 'done'" class="fa-solid fa-check"></i>
            <template v-else>{{ index + 1 }}</template>
          </span>
          <strong>{{ step.title }} · {{ stageName[step.stage] }}</strong>
          <span class="state">{{ step.label }}</span>
        </div>
        <div class="identity">
          <strong v-if="step.name">{{ step.name }}</strong>
          <time v-if="step.time" :title="ticket.timezone">{{ timeOf(step.time, ticket.timezone) }}</time>
          <span v-if="step.hint">{{ step.hint }}</span>
        </div>
        <p v-if="step.comment">{{ step.comment }}</p>
      </li>
    </ol>
  </section>
</template>
<style scoped>
.chain {
  font-size: 12px;
}
h3 {
  font-size: 13px;
  font-weight: 600;
  margin-bottom: 6px;
}
ol {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 18px;
}
li {
  --tone: #64748b;
  --tint: #f1f5f9;
  position: relative;
  padding: 9px 12px;
  border: 1px solid var(--dg-line, #e2e8f0);
  border-radius: 9px;
  overflow-wrap: anywhere;
}
li:not(:last-child)::after {
  content: '';
  position: absolute;
  top: 18px;
  left: 100%;
  width: 19px;
  border-top: 1px solid #cbd5e1;
}
.stage, .identity {
  display: flex;
  align-items: center;
  gap: 4px 8px;
  flex-wrap: wrap;
}
.marker, .state {
  color: var(--tone);
  background: var(--tint);
  border-radius: 12px;
  font-size: 11px;
  font-weight: 600;
}
.marker {
  display: grid;
  place-items: center;
  width: 18px;
  height: 18px;
}
.state {
  padding: 2px 7px;
  margin-left: auto;
}
.identity {
  margin-top: 7px;
}
.identity span, time, p {
  color: #64748b;
  font-size: 11px;
}
p {
  white-space: pre-wrap;
  margin-top: 5px;
  max-height: 6em;
  overflow: auto;
}
.done {
  --tone: #047857;
  --tint: #d1fae5;
}
.current {
  --tone: #4338ca;
  --tint: #e0e7ff;
  background: #f6f7ff;
  border-color: #a5b4fc;
}
.inactive {
  color: #64748b;
  background: #f8fafc;
}
.blocked, .rejected {
  --tone: #be123c;
  --tint: #ffe4e6;
  border-color: #fecdd3;
}
@media (max-width: 835px) {
  ol { grid-template-columns: 1fr; gap: 5px; }
  li:not(:last-child)::after { display: none; }
}
</style>
