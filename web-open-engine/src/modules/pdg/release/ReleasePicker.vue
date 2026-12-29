<!--
[INPUT]: 工作区、发起人选择和工作流依赖。
[OUTPUT]: 按名称或标识筛选工作流和任务，自动勾选上游与成员，支持沿用目标版本。
[POS]: 选择状态由上线单持有，最终依赖检查由服务器执行。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref } from 'vue'
import { doc } from '../workspace/session'
import { matches, collect } from './packaging'
import TaskIcon from '../tasks/TaskIcon.vue'

const form = defineModel({ required: true })
const search = ref('')
const included = computed(() => collect(doc.value, form.value.flows, form.value.tasks, form.value.exclude))
const flows = computed(() => doc.value.flows.filter((t) => matches(t, search.value)))
const tasks = computed(() => doc.value.tasks.filter((t) => matches(t, search.value)))
function toggle(id, on) {
  const data = form.value
  const linked = included.value.linked.has(id)
  data.tasks = data.tasks.filter((k) => k !== id)
  data.exclude = data.exclude.filter((k) => k !== id)
  if (!linked && on) data.tasks.push(id)
  if (linked && !on) data.exclude.push(id)
}
const keeping = computed(() => form.value.exclude.filter((k) => included.value.linked.has(k)))
defineExpose({ keeping })
</script>
<template>
  <div class="dg-bar">
    <input
      v-model="search"
      type="search"
      placeholder="搜索工作流、任务或表标识"
      class="flex-1"
      aria-label="搜索上线对象"
    />
    <span class="hint"
      >勾选工作流会自动关联上游和全部成员。取消关联任务的勾选，将沿用目标环境中已上线的版本。</span
    >
  </div>
  <div class="pick">
    <section>
      <header>
        工作流 <span class="dg-chip">{{ included.flows.size }}</span>
      </header>
      <label v-for="f in flows" :key="f.id" class="inline">
        <input type="checkbox" v-if="included.flows.has(f.id) && !form.flows.includes(f.id)" disabled checked />
        <input v-else type="checkbox" v-model="form.flows" :value="f.id" />
        <TaskIcon :task="f" /><span class="truncate">{{ f.name }}</span>
        <small class="ml-auto">{{ f.nodes.length }} 个任务</small>
      </label>
      <p v-if="!flows.length" class="hint">无匹配工作流</p>
    </section>
    <section>
      <header>
        任务 <span class="dg-chip">{{ included.tasks.size - keeping.length }}</span
        ><small class="ml-auto">可搜索并追加单独任务</small>
      </header>
      <label v-for="t of tasks" :key="t.id" class="inline">
        <input
          type="checkbox"
          :checked="included.tasks.has(t.id) && !keeping.includes(t.id)"
          @change="toggle(t.id, $event.target.checked)"
          :aria-label="t.name"
        />
        <TaskIcon :task="t" /><span class="truncate">{{ t.name }}</span>
        <small class="truncate">{{ t.table }}</small>
        <small class="ml-auto" v-if="included.linked.has(t.id)">{{
          keeping.includes(t.id) ? '沿用目标版本' : '自动关联'
        }}</small>
      </label>
      <p v-if="!tasks.length" class="hint">无匹配任务</p>
    </section>
  </div>
</template>
<style scoped>
.pick {
  display: grid;
  grid-template-columns: minmax(180px, 2fr) minmax(0, 3fr);
  gap: 12px;
}
section {
  border: 1px solid var(--dg-line);
  border-radius: 9px;
  overflow: auto;
  max-height: 42dvh;
  min-height: min(220px, 38dvh);
}
label,
section header,
p {
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 11px 13px;
  border-bottom: 1px solid #f1f3f7;
}
section header {
  background: #f7f9fd;
  position: sticky;
  top: 0;
  font-weight: 600;
}
label:hover {
  background: #f7f8ff;
}
small {
  color: #64748b;
  font-weight: 400;
  white-space: nowrap;
}
</style>
