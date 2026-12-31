<!--
[INPUT]: configuration 的分组、字段差异与两侧版本标题。
[OUTPUT]: 分组展示新旧值、变量类型和变化状态，支持只看变更和分段展开。
[POS]: 打包预检、环境对比和审批共用。只展示已格式化的值。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ref, computed } from 'vue'

const props = defineProps({ sections: Array, changedOnly: Boolean })
const statuses = { added: '新增', removed: '移除', modified: '变更' }
const visible = computed(() => props.sections.map((section) => ({
  ...section,
  rows: props.changedOnly ? section.rows.filter((r) => r.status !== 'same') : section.rows
})).filter((section) => section.rows.length))
const limit = 80
const expanded = ref({})
</script>
<template>
  <div class="settings-scroll">
    <div class="settings-row titles">
      <span>配置项</span>
      <span><slot name="before" /></span>
      <span><slot name="after" /></span>
    </div>
    <details v-for="section in visible" :key="section.title" open>
      <summary>
        <i class="fa-solid fa-angle-right" aria-hidden="true"></i>
        {{ section.title }}
        <small v-if="section.changes">{{ section.changes }} 项变更</small>
      </summary>
      <div
        v-for="row in section.rows.slice(0, expanded[section.title] || limit)"
        :key="row.key"
        class="settings-row settings-field"
        :data-state="row.status"
      >
        <div class="settings-label">
          <span>{{ row.label }}</span>
          <small v-if="statuses[row.status]">{{ statuses[row.status] }}</small>
        </div>
        <div v-for="side in ['before', 'after']" :key="side" :class="side">
          <template v-if="row[side]">
            <span>{{ row[side].text }}</span>
            <small v-if="row[side].note">{{ row[side].note }}</small>
          </template>
          <span v-else class="absent">—</span>
        </div>
      </div>
      <button v-if="section.rows.length > (expanded[section.title] || limit)" type="button" class="dg-link more"
        @click="expanded[section.title] = (expanded[section.title] || limit) + limit">显示更多{{ section.title }}</button>
    </details>
    <p v-if="!visible.length" class="hint p-3">{{ changedOnly ? '没有配置变更' : '暂无配置' }}</p>
  </div>
</template>
<style scoped>
.settings-scroll {
  min-height: 0;
  flex: 1;
  overflow: auto;
  container-type: inline-size;
  font-size: 12px;
  --line: var(--dg-line, #e5e7eb);
}
.settings-row {
  display: grid;
  grid-template-columns: minmax(130px, 24%) repeat(2, minmax(0, 1fr));
  line-height: 1.55;
  border-bottom: 1px solid var(--line);
}
.settings-row > * {
  min-width: 0;
  padding: 6px 12px;
  overflow-wrap: anywhere;
}
.titles {
  position: sticky;
  top: 0;
  z-index: 1;
  background: #f4f6fa;
  color: #50617c;
  font-weight: 500;
}
summary {
  cursor: pointer;
  list-style: none;
  display: flex;
  align-items: center;
  gap: 7px;
  padding: 9px 12px;
  font-weight: 600;
  background: #fafbfe;
  border-bottom: 1px solid var(--line);
}
summary::-webkit-details-marker { display: none; }
summary i { font-size: 10px; color: #74849c; }
details[open] summary i { transform: rotate(90deg); }
summary small, .absent, .settings-field small { color: #637490; font-size: 11px; font-weight: 400; }
.settings-label {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  align-items: center;
  justify-content: space-between;
}
.before, .after { white-space: pre-wrap; border-left: 1px solid var(--line); }
.settings-field small { display: block; }
.settings-field:hover { background: #f8f9fe; }
.settings-field[data-state='added'] .settings-label small, .settings-field[data-state='removed'] .settings-label small { color: #be2442; }
.settings-field[data-state='modified'] .settings-label small { color: #047657; }
.settings-field[data-state='added'] .after, .settings-field[data-state='removed'] .before { background: #fff1f3; }
.settings-field[data-state='modified'] .before { background: #fff6f5; }
.settings-field[data-state='modified'] .after { background: #e8f9f0; }
.more { margin: 8px 12px; }
@container (max-width: 540px) {
  .settings-row { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .titles > :first-child { display: none; }
  .settings-label { grid-column: 1 / -1; font-weight: 600; }
  .settings-row > * { padding: 5px 8px; }
  .before { border-left: 0; }
}
</style>
