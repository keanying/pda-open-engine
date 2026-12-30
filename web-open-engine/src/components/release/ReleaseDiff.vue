<!--
[INPUT]: 摘要和单项加载函数，或预检及审批的完整快照。
[OUTPUT]: 按对象筛选和对比两侧代码与配置。关联规则展示所属对象与运维版本。切换对象时忽略迟到响应。
[POS]: PDG 与 PDS 共用。单据始终读取冻结内容，不读取最新开发代码。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ref, computed, watch, shallowRef } from 'vue'
import { matches, kinds, textOf, lineDiff } from './difference.js'
import ChangeLabel from './ChangeLabel.vue'
import VanishingInput from '../base/VanishingInput.vue'
const props = defineProps({
  manifest: Object,
  target: String,
  source: String,
  loadItem: Function,
  initialKey: String
})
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
const list = computed(() => props.manifest.items.filter((row) => matches(row, term.value)))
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
const rows = computed(() =>
  current.value ? lineDiff(textOf(current.value.before, code.value), textOf(current.value.after, code.value)) : []
)
const limit = 300
const pages = computed(() => Math.ceil(rows.value.length / limit))
watch(
  current,
  () => {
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
          <small>{{ kinds[row.kind] }} · <ChangeLabel :status="row.status" /></small>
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
        <button v-if="hasCode" type="button" :class="{ chosen: code }" @click="code = true">代码</button>
        <button type="button" :class="{ chosen: !code }" @click="code = false">配置</button>
      </div>
      <div v-if="current.jarDigest" class="hint px-3 pb-2 break-all select-all">
        JAR SHA-256 · {{ current.jarDigest }}
      </div>
      <div class="compare-title">
        <span
          >{{ target }} · {{ binding ? '运维 v' + manifest.targetOpsRevision : 'v' + manifest.targetRevision
          }}{{ current.status === 'added' ? ' · 暂无此对象' : '' }}</span
        >
        <span
          >{{
            loadItem && current.status !== 'retained'
              ? source + (binding ? ' · 运维 v' + manifest.opsRevision : ' · v' + manifest.revision)
              : loadItem
                ? '仅目标环境存在'
                : '上线后'
          }}
          · <ChangeLabel :status="current.status"
        /></span>
      </div>
      <div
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
</style>
