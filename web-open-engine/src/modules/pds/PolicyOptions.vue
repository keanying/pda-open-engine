<!--
[INPUT]: 新建任务配置分组、已选值、登录权限和只读状态。
[OUTPUT]: 显示每种任务或引擎的图标、开关与数量，支持整组启停。
[POS]: PDS 新建任务配置的单组控件。变更暂存到父页面。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import TaskIcon from '../pdg/tasks/TaskIcon.vue'

const props = defineProps({ group: Object, readonly: Boolean, busy: Boolean })
const ids = defineModel({ type: Array, required: true })
const engine = props.group.key === 'sqlEngines'
const descriptions = {
  sql: '可选引擎由 SQL 执行引擎开关决定',
  python: 'Python 脚本',
  shell: 'Shell 脚本',
  spark_jar: 'Spark 程序包',
  flink_jar: 'Flink 程序包'
}
function toggle(id) {
  if (props.readonly || props.busy) return
  ids.value = ids.value.includes(id) ? ids.value.filter((item) => item !== id) : [...ids.value, id]
}
</script>
<template>
  <section class="panel options">
    <header class="flex flex-wrap items-center gap-3">
      <h2 class="text-base font-semibold">{{ group.title }}</h2>
      <span class="text-xs text-slate-500 mr-auto">已启用 {{ ids.length }} / {{ group.items.length }}</span>
      <template v-if="!readonly">
        <button class="op" :disabled="busy || ids.length === group.items.length"
          :aria-label="'全部启用' + group.title" @click="ids = group.items.map((item) => item.id)">全部启用</button>
        <button class="op" :disabled="busy || !ids.length" :aria-label="'全部停用' + group.title" @click="ids = []">全部停用</button>
      </template>
    </header>
    <div v-for="item in group.items" :key="item.id" class="option">
      <TaskIcon decorative :task="engine ? { type: 'sql', engine: item.id } : { type: item.id }" />
      <div class="min-w-0 mr-auto">
        <b class="font-medium">{{ item.label }}</b>
        <span v-if="item.id === 'flink' || item.id === 'flink_jar'" class="pill ml-2">实时</span>
        <small v-if="!engine" class="block mt-1 text-xs text-slate-500">{{ descriptions[item.id] }}</small>
      </div>
      <span v-if="readonly" class="text-xs" :class="ids.includes(item.id) ? 'text-emerald-700' : 'text-slate-500'">
        {{ ids.includes(item.id) ? '已启用' : '已停用' }}
      </span>
      <button v-else type="button" class="policy-switch" role="switch" :aria-label="item.label"
        :aria-checked="ids.includes(item.id)" :disabled="busy" @click="toggle(item.id)" />
    </div>
  </section>
</template>
<style scoped>
.options {
  display: flex;
  flex-direction: column;
  padding-block: 0;
  --task-icon-size: 1.55rem;
}
.options header { min-height: 3.75rem; padding-block: .65rem; }
.option {
  display: flex;
  align-items: center;
  gap: .9rem;
  flex: 1;
  min-height: 3.7rem;
  padding-block: .75rem;
  border-top: 1px solid #edf0f5;
}
.policy-switch {
  flex: none;
  width: 2.5rem;
  height: 1.4rem;
  border-radius: 999px;
  background: #a5adbd;
  padding: .2rem;
  transition: background .16s;
}
.policy-switch::before {
  content: '';
  display: block;
  width: 1rem;
  height: 1rem;
  border-radius: 50%;
  background: white;
  box-shadow: 0 1px 2px #0f172a22;
  transition: transform .16s;
}
.policy-switch[aria-checked='true'] { background: #5b5cf6; }
.policy-switch[aria-checked='true']::before { transform: translateX(1.1rem); }
.policy-switch:focus-visible { outline: 2px solid #7b83fb; outline-offset: 3px; }
button:disabled { opacity: .45; cursor: default; }
@media (prefers-reduced-motion:reduce) {
  .policy-switch, .policy-switch::before { transition: none; }
}
</style>
