<!--
[INPUT]: EntryDialog 提供 PDS 允许的任务类型或 SQL 引擎。TaskIcon 显示每项的原始图标。
[OUTPUT]: 用原生单选组提供可点击、可用方向键切换的任务类型或执行引擎。
[POS]: EntryDialog 使用选择结果生成任务模板。此处不写入草稿。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { useId } from 'vue'
import TaskIcon from '../tasks/TaskIcon.vue'
defineProps({ engine: Boolean, disabled: Boolean, choices: { type: Array, required: true } })
const selected = defineModel({ type: String, required: true })
const group = useId()
</script>
<template>
  <fieldset class="choices" :disabled="disabled">
    <legend>{{ engine ? '执行引擎' : '任务类型' }}</legend>
    <div class="choice-grid" :class="{ engines: engine }">
      <label
        v-for="choice in choices"
        :key="choice.id"
        class="choice inline"
        :class="{ selected: choice.id === selected }"
      >
        <input class="sr-only" type="radio" :name="group" :value="choice.id" v-model="selected" />
        <TaskIcon decorative :task="engine ? { type: 'sql', engine: choice.id } : { type: choice.id }" />
        <span>{{ choice.label }}</span>
      </label>
    </div>
  </fieldset>
</template>
<style scoped>
.choices {
  min-width: 0;
}
.choice-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(8.2rem, 1fr));
  gap: 0.45rem;
  margin-top: 0.45rem;
}
.engines {
  grid-template-columns: repeat(auto-fit, minmax(7rem, 1fr));
}
.choices .choice {
  --task-icon-size: 1.65rem;
  position: relative;
  justify-content: center;
  border: 1px solid var(--dg-line);
  border-radius: 7px;
  min-height: 3.1rem;
  cursor: pointer;
  white-space: nowrap;
}
.engines .choice {
  --task-icon-size: 1.4rem;
  font-size: max(11px, 0.9rem);
  min-height: 2.65rem;
}
.choice:hover {
  border-color: #adb5f5;
}
.choice.selected {
  border-color: var(--dg-accent);
  background: #f2f3ff;
  color: #4546cd;
  font-weight: 600;
}
.choice:focus-within {
  outline: 2px solid #a7b1fe;
  outline-offset: 2px;
}
</style>
