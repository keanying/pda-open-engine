<!--
[INPUT]: 摘要和单项加载函数，或预检及审批的完整快照。
[OUTPUT]: 按对象类型筛选，区分同名基线的来源。并排对比代码或按分组核对配置。关联规则展示所属对象与运维版本。切换对象时忽略迟到响应。
[POS]: PDG 与 PDS 共用。单据始终读取冻结内容，不读取最新开发代码。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ref, computed, watch, shallowRef } from 'vue'
import { matches, kinds, textOf, lineDiff } from './difference.js'
import ChangeLabel from './ChangeLabel.vue'
import { configuration, baselineSource } from './configuration.js'
import ConfigDiff from './ConfigDiff.vue'
import VanishingInput from '../base/VanishingInput.vue'
const props = defineProps({
  manifest: Object,
  target: String,
  source: String,
  loadItem: Function,
  initialKey: String
})
const group = ref('')
const changedOnly = ref(false)
const term = ref(''),
  selected = ref(props.initialKey || ''),
  code = ref(false),
  page = ref(0)
const busy = ref(false),
  error = ref(''),
  current = shallowRef(),
  retry = ref(0)
const keyOf = (row) => row.kind + ':' + row.id
const binding = computed(() => {
  const id = current.value?.binding
  if (!id) return ''
  return props.manifest.items.find((x) => (x.kind === 'task' || x.kind === 'flow') && x.id === id)?.name || id
})
const categories = computed(() => [...new Set(props.manifest.items.map((item) => item.kind))])
const list = computed(() => props.manifest.items.filter((row) => (!group.value || row.kind === group.value) && matches(row, term.value)))
const active = computed(
  () =>
    list.value.find((row) => keyOf(row) === selected.value) ||
    list.value.find((row) => row.kind === 'task' && row.status === 'modified') ||
    list.value.find((row) => row.kind === 'task' && row.status === 'added') ||
    list.value.find((row) => row.status === 'modified' || row.status === 'added') ||
    list.value[0]
)
watch(
  [active, retry],
  async ([row], _, onCleanup) => {
    let alive = true
    onCleanup(() => {
      alive = false
    })
    current.value = undefined
    error.value = ''
    busy.value = false
    if (!row) return
    if (!props.loadItem) {
      current.value = row
      return
    }
    busy.value = true
    try {
      const item = await props.loadItem(row)
      if (alive) current.value = item
    } catch (e) {
      if (alive) error.value = e.message
    } finally {
      if (alive) busy.value = false
    }
  },
  { immediate: true }
)
const hasCode = computed(() => !!(current.value?.after?.code || current.value?.before?.code))
const sections = computed(() => configuration(current.value))
const changed = computed(() => sections.value.reduce((n, section) => n + section.changes, 0))
const targetLabel = computed(() =>
  props.target + (binding.value ? ' · 运维 v' + props.manifest.targetOpsRevision : ' · v' + props.manifest.targetRevision) +
  (current.value?.status === 'added' ? ' · 暂无此对象' : '')
)
const resultLabel = computed(() => !props.loadItem ? '上线后' : current.value?.status === 'retained'
  ? '保留'
  : props.source + (binding.value ? ' · 运维 v' + props.manifest.opsRevision : ' · v' + props.manifest.revision))
const rows = computed(() =>
  code.value && current.value ? lineDiff(textOf(current.value.before, true), textOf(current.value.after, true)) : []
)
const limit = 300
const pages = computed(() => Math.ceil(rows.value.length / limit))
watch(
  current,
  () => {
    changedOnly.value = current.value?.status === 'modified' && changed.value > 0
    code.value = hasCode.value && current.value.before?.code !== current.value.after?.code
  },
  { immediate: true }
)
watch(
  rows,
  () => {
    page.value = Math.max(0, Math.floor(rows.value.findIndex((x) => x.mark) / limit))
  },
  { immediate: true }
)
</script>
<template>
  <div class="compare">
    <aside>
      <VanishingInput live v-model="term" class="shrink-0" label="筛选变更对象" :placeholders="['搜索名称、标识或表名']" />
      <select v-if="categories.length > 1" v-choice v-model="group" aria-label="按变更类型筛选" class="dg-input w-full">
        <option value="">全部类型</option>
        <option v-for="kind in categories" :key="kind" :value="kind">{{ kinds[kind] || kind }}</option>
      </select>
      <div class="overflow-auto">
        <button
          type="button"
          v-for="row of list"
          :key="keyOf(row)"
          @click="selected = keyOf(row)"
          :class="{ chosen: row === active }"
          :aria-pressed="row === active"
        >
          <span class="truncate">{{ row.name }}</span>
          <small>{{ kinds[row.kind] }}<template v-if="baselineSource(row)"> · {{ baselineSource(row) }}</template> · <ChangeLabel :status="row.status" /></small>
        </button>
        <p v-if="!list.length" class="hint p-3">没有匹配的变更</p>
      </div>
    </aside>
    <p v-if="busy" class="hint m-auto" role="status">正在读取对比内容…</p>
    <p v-else-if="error" role="alert" class="m-auto text-rose-600">
      {{ error }}<button class="minor" type="button" @click="retry++">重试</button>
    </p>
    <section v-else-if="current" class="dg-stack">
      <div class="dg-bar px-3 py-2">
        <strong class="truncate flex-1">
          {{ current.name }}
          <span v-if="binding" class="hint"> · {{ kinds[current.kind] }} · 关联 {{ binding }}</span>
        </strong>
        <span v-if="pages > 1"
          ><button type="button" :disabled="!page" @click="page--">上一段</button> {{ page + 1 }} / {{ pages }}
          <button type="button" :disabled="page + 1 >= pages" @click="page++">下一段</button></span
        >
        <label v-if="!code && changed" class="changes-only">
          <input type="checkbox" v-model="changedOnly" />仅看变更
        </label>
        <button v-if="hasCode" type="button" :class="{ chosen: code }" :aria-pressed="code" @click="code = true">代码</button>
        <button type="button" :class="{ chosen: !code }" :aria-pressed="!code" @click="code = false">
          配置<template v-if="changed"> ({{ changed }})</template>
        </button>
      </div>
      <div v-if="current.jarDigest" class="hint px-3 pb-2 break-all select-all">
        JAR SHA-256 · {{ current.jarDigest }}
      </div>
      <ConfigDiff v-if="!code" :key="keyOf(current)" :sections="sections" :changed-only="changedOnly">
        <template #before>{{ targetLabel }}</template>
        <template #after>{{ resultLabel }} · <ChangeLabel :status="current.status" /></template>
      </ConfigDiff>
      <div v-if="code" class="compare-title">
        <span>{{ targetLabel }}</span>
        <span>{{ resultLabel }} · <ChangeLabel :status="current.status" /></span>
      </div>
      <div
        v-if="code"
        class="overflow-auto flex-1"
        :key="keyOf(current) + code + page"
        :class="{ newlyAdded: current.status === 'added' }"
      >
        <div v-for="(row, i) in rows.slice(page * limit, (page + 1) * limit)" :key="i" class="code-line">
          <code :class="{ before: current.status !== 'retained' && row.mark && row.a }"
            ><i>{{ row.a }}</i
            ><span>{{ row.left }}</span></code
          >
          <code :class="{ after: row.mark && row.b }"
            ><i>{{ row.b }}</i
            ><span>{{ row.right }}</span></code
          >
        </div>
        <p v-if="!rows.length" class="hint p-3">暂无内容</p>
      </div>
    </section>
  </div>
</template>
<style scoped>
.compare {
  display: grid;
  grid-template-columns: clamp(155px, 17vw, 240px) minmax(0, 1fr);
  height: clamp(210px, 41dvh, 610px);
  flex: none;
  border: 1px solid #e5e7eb;
  border-radius: 9px;
  overflow: hidden;
}
section, aside { min-width: 0; min-height: 0; }
.compare label.changes-only { display: inline-flex; flex-direction: row; gap: 5px; white-space: nowrap; align-items: center; cursor: pointer; font-size: 12px; color: #51617a; }
.compare .changes-only input { width: 13px; height: 13px; margin: 0; cursor: pointer; accent-color: var(--primary, #5456e9); }
aside {
  display: flex;
  flex-direction: column;
  min-height: 0;
  padding: 7px;
  gap: 6px;
  border-right: 1px solid var(--dg-line);
}
aside button {
  width: 100%;
  text-align: left;
  display: grid;
  gap: 3px;
}
button {
  border-radius: 6px;
  padding: 5px 8px;
}
button:hover {
  background: #f2f4f8;
}
.chosen {
  background: #eef0ff;
  color: #5355df;
}
small {
  color: #64748b;
}
.compare-title,
.code-line {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
}
.compare-title {
  background: #f4f6fa;
  padding: 6px;
  color: #546581;
  font-size: 12px;
}
code {
  display: flex;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  line-height: 1.5;
  padding: 1px 6px 1px 0;
  font-size: 12px;
  border-right: 1px solid #eee;
}
code i {
  flex: none;
  width: 3em;
  margin-right: 9px;
  text-align: right;
  font-style: normal;
  color: #8a97aa;
  user-select: none;
}
.before {
  background: #fee9e9;
}
.after {
  background: #dcf8e7;
}
.newlyAdded .after {
  background: #fff1f3;
}
.compare-title span {
  min-width: 0;
  overflow-wrap: anywhere;
}
@media (max-width: 900px) {
  .compare {
    grid-template-columns: 155px minmax(0, 1fr);
  }
  .dg-bar {
    gap: 3px;
  }
  code i {
    width: 2em;
    margin-right: 4px;
  }
}
@media (max-width: 640px) {
  .compare { grid-template-columns: minmax(0, 1fr); grid-template-rows: auto minmax(0, 1fr); height: min(65dvh, 580px); }
  aside { display: grid; grid-template-columns: minmax(0, 1fr) minmax(92px, 32%); border: none; border-bottom: 1px solid var(--dg-line); }
  aside > div:last-child { grid-column: 1 / -1; display: flex; }
  aside button { width: auto; flex: none; max-width: 170px; }
  .dg-bar { flex-wrap: wrap; }
  .dg-bar strong { flex-basis: 100%; }
}
</style>
