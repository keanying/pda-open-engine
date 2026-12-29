<!--
[INPUT]: 任务、字段定位、lineage 数据与运维调度。
[OUTPUT]: 浏览表 DDL、字段上下游和质量断言。按层级显示任务和所在子工作流的调度依赖。
[POS]: 只读数仓说明与当前工作流依赖共用任务标签页。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, watch, defineAsyncComponent } from 'vue'
import { doc, findDoc, metadata, project, taskByTable, taskMap, notify } from '../workspace/session'
import { lookup, dependencies, columnTone } from './lineage'
import TaskIcon from './TaskIcon.vue'
import { writeClipboard } from '../../../components/data/resultCopy'
const CodeEditor = defineAsyncComponent(() => import('./CodeEditor.vue'))
const props = defineProps({ task: Object, part: String, column: String })
const emit = defineEmits(['open'])
const filter = ref(''),
  focus = ref('')
const info = computed(() => lookup(project.value.hasMetadata ? metadata.value : null, props.task))
const table = computed(() => info.value.table)
const deps = computed(() => dependencies(doc.value.flows, props.task.id))
const cols = computed(
  () =>
    table.value?.columns.filter((c) =>
      [c.name, c.type, c.comment, c.source, c.kind]
        .join(' ')
        .toLowerCase()
        .includes(filter.value.trim().toLowerCase())
    ) || []
)
const lineage = computed(() =>
  [
    ['来源表', table.value?.up || []],
    ['关联维表', (table.value?.dims || []).filter((d) => !table.value?.up?.includes(d))],
    ['下游表', table.value?.down || []]
  ].filter((r) => r[1].length)
)
const strongest = computed(() => info.value.rules.filter((r) => r.level === '强').length)
const target = (name) => taskMap.value.get(name) || taskByTable.value.get(name)
const ruleTarget = (r) => metadata.value?.nodes[r.node_id]?.task_key
const cycles = computed(() =>
  project.value.ops.schedules.filter(
    (s) => s.target === props.task.id || deps.value.some((d) => d.flow.id === s.target)
  )
)
const groups = [
  ['upstream', '直接上游'],
  ['downstream', '直接下游']
]
const nodeLabels = {
  id: '调度节点',
  stage: '阶段',
  engine: '引擎',
  priority: '优先级',
  retries: '失败重试',
  timeout_min: '超时（分钟）',
  job: 'Flink 作业',
  cmd: '执行命令',
  desc: '说明'
}
function go(name, column) {
  const t = findDoc(name) || taskByTable.value.get(name)
  if (t) emit('open', t.id, column ? { column } : null)
  else notify('未找到对应的开发任务 ' + name, true)
}
watch(
  () => props.column,
  (c) => {
    focus.value = c || ''
    filter.value = focus.value
  },
  { immediate: true }
)
async function copy(s) {
  try {
    await writeClipboard(s)
    notify('已复制')
  } catch {
    notify('复制失败，请选中文本后手动复制', true)
  }
}
</script>
<template>
  <div class="meta dg-stack flex-1 min-h-0">
    <div v-if="part === 'deps'" class="scroll-meta">
      <h2>
        调度依赖 <small>{{ deps.length }} 个工作流</small>
      </h2>
      <div v-for="s in cycles" :key="s.id" class="dg-bar my-3">
        <a class="dg-link" href="#/operations">{{ s.name }}</a
        ><span class="dg-chip" :class="s.enabled ? 'good' : 'gray'">{{ s.enabled ? '已启用' : '已暂停' }}</span
        ><code>{{ s.time }}</code
        ><span class="hint">{{ s.sla }}</span>
      </div>
      <article v-for="d in deps" :key="d.flow.id" class="meta-card">
        <button class="dg-link" @click="go(d.flow.id)">
          <TaskIcon :task="d.flow" class="mr-1.5" />{{ d.flow.name }}
          <i class="fa-solid fa-arrow-up-right-from-square"></i>
        </button>
        <small class="hint ml-2" v-if="d.via">经子工作流「{{ findDoc(d.via)?.name }}」</small>
        <div class="dg-grid mt-3">
          <div v-for="[key, label] in groups" :key="key">
            <b>{{ label }} · {{ d[key].length }}</b>
            <div class="dg-bar mt-2">
              <button
                v-for="id in d[key]"
                :key="id"
                class="ref-link"
                @click="go(id)"
                v-tip="findDoc(id)?.table || findDoc(id)?.name"
              >
                <TaskIcon v-if="findDoc(id)" :task="findDoc(id)" class="mr-1.5" />{{
                  findDoc(id)?.name || id
                }}
              </button>
              <span v-if="!d[key].length" class="hint">无</span>
            </div>
          </div>
        </div>
      </article>
      <p v-if="!deps.length" class="hint mt-4">尚未加入工作流，可从开发目录将此任务加入已有工作流。</p>
      <section v-for="n in info.nodes" :key="n.id" class="meta-card">
        <h2>
          案例节点 · {{ metadata.flows[n.flow_id]?.name }} <small>{{ metadata.flows[n.flow_id]?.when }}</small>
        </h2>
        <dl class="kv">
          <template v-for="(label, key) in nodeLabels" :key="key"
            ><template v-if="n[key] != null && n[key] !== ''"
              ><dt>{{ label }}</dt>
              <dd>{{ n[key] }}</dd></template
            ></template
          >
          <dt v-if="n.cut?.length">跨周期依赖</dt>
          <dd v-if="n.cut?.length">{{ [].concat(n.cut).join(' ') }}</dd>
        </dl>
      </section>
    </div>
    <div v-else-if="part === 'rules'" class="scroll-meta">
      <h2>
        质量规则
        <small
          >{{ info.rules.length }} 条 · 强规则 {{ strongest }} 条，弱规则
          {{ info.rules.length - strongest }} 条</small
        >
      </h2>
      <p class="hint my-2">案例中强规则失败阻断下游，弱规则触发告警。当前只展示规则定义。</p>
      <article v-for="r in info.rules" :key="r.id" class="meta-card">
        <header class="dg-bar">
          <span class="hint">{{ r.id }}</span
          ><span class="dg-chip">{{ r.code }}</span>
          <span class="dg-chip" :class="r.level === '强' ? 'bad' : 'warn'">{{ r.level }}规则</span
          ><b>{{ r.name }}</b>
          <button
            v-if="taskMap.has(ruleTarget(r)) && ruleTarget(r) !== task.id"
            class="dg-link ml-auto"
            @click="go(ruleTarget(r))"
          >
            查看校验任务
          </button>
          <button class="minor" @click="copy(r.sql_text)">复制 SQL</button>
        </header>
        <p class="my-2">{{ r.descr }}</p>
        <pre>{{ r.sql_text }}</pre>
        <p class="mt-2">
          通过条件　<code>{{ r.expect }}</code>
        </p>
      </article>
      <p v-if="!info.rules.length" class="hint mt-4">此任务没有关联的质量规则。</p>
    </div>
    <p v-else-if="!table" class="hint m-auto">此任务没有关联的数据表。</p>
    <template v-else-if="part === 'ddl'">
      <div class="dg-bar mt-4">
        <h2>{{ table.cn }}</h2>
        <span class="hint"
          >{{ table.db_name }}.{{ table.name }} · {{ table.layer }} · {{ table.domain }} · {{ table.engine }}</span
        >
      </div>
      <p v-if="table.grain" class="my-2">粒度　{{ table.grain }}</p>
      <p v-if="table.src" class="hint">来源　{{ table.src }}</p>
      <p v-if="table.note" class="hint">{{ table.note }}</p>
      <CodeEditor :task="{ id: task.id + '-ddl', type: 'sql', engine: task.engine, code: table.ddl }" readonly
        ><button class="minor" @click="copy(table.ddl)">复制 DDL</button></CodeEditor
      >
    </template>
    <template v-else>
      <header class="dg-bar py-3">
        <h2>
          {{ table.cn }} <small>{{ cols.length }} / {{ table.columns.length }} 个字段</small>
        </h2>
        <label class="dg-search ml-auto"
          ><i class="fa-solid fa-magnifying-glass"></i
          ><input type="search" placeholder="筛选字段、角色或口径" v-model="filter"
        /></label>
      </header>
      <div class="max-h-[20%] overflow-auto shrink-0">
        <div v-for="[label, items] in lineage" :key="label" class="dg-bar mb-2">
          <b>{{ label }}</b>
          <button v-for="name in items" :key="name" class="ref-link" @click="go(name)" :disabled="!target(name)">
            {{ name }}
          </button>
        </div>
      </div>
      <div class="dg-table-wrap">
        <table class="semi-table dg-table columns-grid">
          <thead>
            <tr>
              <th>字段 / 类型</th>
              <th>角色</th>
              <th>说明与来源</th>
              <th>上游字段</th>
              <th>下游字段</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="c in cols" :key="c.name" :class="{ 'focus-col': focus === c.name }">
              <td>
                <b>{{ c.name }}</b>
                <div class="hint">{{ c.type }}</div>
              </td>
              <td>
                <span class="dg-chip" :class="columnTone(c.kind)">{{ c.kind || '普通' }}</span>
              </td>
              <td class="wrap">
                {{ c.comment }}
                <p class="hint">{{ c.source }}</p>
              </td>
              <td v-for="key in ['refs', 'downs']" :key="key" class="wrap">
                <div class="grid gap-1">
                  <button
                    v-for="([name, col], i) in c[key]"
                    :key="i"
                    class="ref-link"
                    :disabled="!target(name)"
                    @click="go(name, col)"
                    v-tip="name + '.' + col"
                  >
                    {{ name }}.{{ col }}
                  </button>
                  <span v-if="!c[key]?.length" class="hint">—</span>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
        <p v-if="!cols.length" class="hint text-center p-4">无匹配字段</p>
      </div>
    </template>
  </div>
</template>
<style scoped>
.scroll-meta {
  overflow: auto;
  padding-top: 1.1rem;
  line-height: 1.7;
}
.meta-card {
  border: 1px solid #e5e8f1;
  padding: 1rem 1.2rem;
  border-radius: 9px;
  margin: 1rem 0;
}
.ref-link {
  border: 1px solid #dde3ff;
  background: #f7f8ff;
  color: #5152c6;
  border-radius: 5px;
  padding: 0.23rem 0.54rem;
  font-size: max(11px, 0.82rem);
  text-align: left;
  overflow-wrap: anywhere;
}
.ref-link:hover {
  border-color: #7475f4;
}
.columns-grid {
  table-layout: fixed;
  width: 100%;
  min-width: 920px;
}
.columns-grid th:nth-child(1) {
  width: 18%;
}
.columns-grid th:nth-child(2) {
  width: 10%;
}
.columns-grid th:nth-child(3) {
  width: 22%;
}
.columns-grid th:last-child {
  text-align: left;
}
.columns-grid td:first-child,
.columns-grid td.wrap {
  min-width: 0;
  white-space: normal;
  overflow-wrap: anywhere;
}
.columns-grid .ref-link {
  display: block;
  width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.columns-grid td.wrap > div {
  grid-template-columns: minmax(0, 1fr);
}
.focus-col {
  background: #f4f6ff;
}
.kv {
  display: grid;
  grid-template-columns: 8rem minmax(0, 1fr);
  row-gap: 0.6rem;
  margin-top: 1rem;
}
.kv dt {
  color: #7987a1;
}
.kv dd {
  overflow-wrap: anywhere;
}
pre {
  padding: 0.85rem 1rem;
  overflow: auto;
  background: #1e1f22;
  color: #d2dcf0;
  border-radius: 6px;
  font-size: 13px;
  line-height: 1.45;
}
.dg-chip.key {
  background: #e9f2ff;
  color: #275eaf;
}
.dg-chip.link {
  background: #f3e9ff;
  color: #8342ba;
}
.dg-chip.dim {
  background: #e4f9fc;
  color: #117c8b;
}
</style>
