<!--
[INPUT]: 项目查询文件和参数、数仓字段、PDQ 只读样例查询及共用结果表格。
[OUTPUT]: 查询编辑、运行或停止、结果复制和历史重开。
[POS]: 只读计算留在浏览器。查询文档与历史按项目单独保存。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ref, shallowRef, computed, watch, onMounted, onBeforeUnmount, nextTick } from 'vue'
import { project, notify, metadata, getMeta, describe, download } from './session'
import { SQL_ENGINES } from './tasks'
import { sampleModel, injectParams } from './queryData'
import { paramError } from './parameters'
import { useQueries } from './queryFiles'
import { models, modelSpec, M } from '../../../mock/catalog'
import { runSql } from '../../../mock/sqlrun'
import { toTSV } from '../../../components/business/resultCopy'
import QueryResults from '../../../components/business/QueryResults.vue'
import CopyButton from '../../../components/business/CopyButton.vue'
import CodeEditor from './CodeEditor.vue'
import QueryNav from './QueryNav.vue'
import Modal from './Modal.vue'
import Parameters from './Parameters.vue'

const {
  files,
  id,
  active,
  tabs,
  busy,
  status,
  conflict,
  open,
  close,
  change,
  update,
  restoreRun,
  remember,
  save,
  discard
} = useQueries()
const editor = ref(),
  resultTable = ref(),
  nav = ref(),
  strip = ref(),
  panel = ref('结果'),
  confirm = ref(false)
const outputs = shallowRef({}),
  running = ref(''),
  collapsed = ref(false),
  expanded = ref(false)
const result = computed(() => outputs.value[id.value])
const tables = computed(() => [
  ...models().map((m) => ({
    name: m.values[M.table],
    cn: m.values[M.name],
    columns: modelSpec(m.values[M.name]).fields.map((f) => ({ name: f.field, type: f.type, comment: f.cn }))
  })),
  ...Object.values(warehouse.value)
])
const warehouse = computed(() => (project.value.hasMetadata ? metadata.value?.tables || {} : {}))
const schema = computed(() => Object.fromEntries(tables.value.map((t) => [t.name, t.columns.map((c) => c.name)])))
let timer
function details(which) {
  panel.value = which
  collapsed.value = false
}
function collapsedView() {
  expanded.value = false
  collapsed.value = !collapsed.value
}
function bigView() {
  collapsed.value = false
  expanded.value = !expanded.value
}
function execute() {
  if (!active.value || running.value) return
  const snapshot = active.value
  const error = paramError(snapshot.parameters)
  if (error) return notify(error, true)
  const code = editor.value?.selection().trim() || snapshot.code
  const sql = injectParams(code, snapshot.parameters)
  running.value = id.value
  details('结果')
  const now = Date.now()
  timer = setTimeout(() => {
    const out = runSql(sql, { resolveTable: (name) => sampleModel(warehouse.value[name]) })
    outputs.value = { ...outputs.value, [snapshot.id]: out }
    remember({
      ...snapshot,
      code,
      at: now,
      status: out.ok ? '成功' : '失败',
      rows: out.rows.length,
      ms: out.ms,
      error: out.error
    })
    running.value = ''
  }, 520)
}
function stop() {
  clearTimeout(timer)
  running.value = ''
  notify('已停止本次查询')
}
function reopen(r) {
  restoreRun(r)
  collapsed.value = true
  expanded.value = false
  nextTick(() => strip.value?.querySelector('.on')?.scrollIntoView({ block: 'nearest', inline: 'nearest' }))
}
function keydown(e) {
  if (e.isComposing || (!e.ctrlKey && !e.metaKey) || document.querySelector('dialog[open]')) return
  if (e.key.toLowerCase() === 's') {
    e.preventDefault()
    save()
  }
  if (e.key === 'Enter') {
    e.preventDefault()
    execute()
  }
}
watch(id, () => {
  expanded.value = false
  panel.value = '结果'
  nextTick(() => strip.value?.querySelector('.on')?.scrollIntoView({ block: 'nearest', inline: 'nearest' }))
})
onMounted(() => {
  getMeta().catch((e) => notify(describe(e), true))
  window.addEventListener('keydown', keydown, true)
})
onBeforeUnmount(() => {
  clearTimeout(timer)
  window.removeEventListener('keydown', keydown, true)
})
</script>
<template>
  <header class="dg-bar">
    <a class="dg-link truncate max-w-[21vw]" href="#/projects"
      ><i class="fa-solid fa-angle-left"></i> {{ project.name }}</a
    >
    <span class="text-slate-300">/</span>
    <h2>项目查询</h2>
    <span class="dg-chip warn" v-tip="'只读 SELECT。PDA 使用样例行，数仓表按字段定义生成模拟行，未连接数据库。'"
      >模拟数据</span
    >
    <button class="minor" @click="nav.create()"><i class="fa-solid fa-plus"></i>新建查询</button>
    <div class="dg-actions ml-auto">
      <span class="hint" :class="{ '!text-rose-600': conflict }">{{ status }}</span>
      <button v-if="conflict" class="minor" @click="download(project.name + '-queries.json', files)">导出草稿</button>
      <button v-if="conflict" class="minor" @click="confirm = true">重新加载</button>
      <button class="minor" :disabled="busy || conflict" v-tip="'将查询和历史保存到项目 Ctrl+S'" @click="save">
        <i class="fa-regular fa-floppy-disk"></i>保存
      </button>
      <button v-if="running" class="primary danger" @click="stop"><i class="fa-solid fa-stop"></i>停止查询</button>
      <button v-else class="primary" :disabled="!active" v-tip="'运行所选或完整 SQL · Ctrl+Enter'" @click="execute">
        <i class="fa-solid fa-play"></i>运行查询
      </button>
    </div>
  </header>
  <div class="flex min-w-0 min-h-0 flex-1 gap-3">
    <QueryNav
      ref="nav"
      :files="files"
      :current="id"
      :tables="tables"
      :update="update"
      @open="open"
      @insert="editor?.insert($event)"
    />
    <section class="dg-stack flex-1 gap-3">
      <section v-show="!expanded" class="panel dg-stack !p-0 flex-1 overflow-hidden">
        <div class="dg-tabs px-4" ref="strip">
          <button v-for="t in tabs" :key="t.id" :class="{ on: t.id === id }" @click="open(t.id)">
            <i class="fa-solid fa-file-code mr-2"></i>{{ t.name }}
            <span
              class="close-tab"
              tabindex="0"
              role="button"
              :aria-label="'关闭 ' + t.name"
              @click.stop="close(t.id)"
              @keydown.enter.stop.prevent="close(t.id)"
              ><i class="fa-solid fa-xmark"></i
            ></span>
          </button>
        </div>
        <div v-if="active" class="dg-stack px-3 pb-2 flex-1">
          <CodeEditor
            ref="editor"
            :task="active"
            :key="active.id"
            :schema="schema"
            @change="change({ code: $event })"
          >
            <select
              class="dg-input engine"
              aria-label="SQL 引擎"
              :value="active.engine"
              @change="change({ engine: $event.target.value })"
            >
              <option v-for="e in SQL_ENGINES" :value="e.id" :key="e.id">{{ e.label }} SQL</option>
            </select>
          </CodeEditor>
        </div>
        <button v-else class="minor m-auto" @click="nav.create()">新建查询文件</button>
      </section>
      <section class="panel dg-stack results !p-0 overflow-hidden" :class="{ collapsed, expanded }">
        <header class="dg-bar px-3">
          <div class="dg-tabs">
            <button v-for="v in ['结果', '历史']" :key="v" :class="{ on: panel === v }" @click="details(v)">
              查询{{ v }} <small>{{ v === '历史' ? files.history.length : '' }}</small>
            </button>
          </div>
          <span v-if="running && running === id" class="hint">运行中…</span>
          <template v-else-if="result && panel === '结果'">
            <span class="dg-chip" :class="result.ok ? 'good' : 'bad'">{{ result.ok ? '成功' : '失败' }}</span>
            <span class="hint">{{ result.rows.length }} 行 · {{ result.ms }}ms</span>
          </template>
          <div class="dg-actions ml-auto">
            <template v-if="result?.ok && !collapsed && panel === '结果'">
              <CopyButton class="minor" :text="() => toTSV([result.columns])" hint="复制列名" label="复制列名" />
              <button class="minor" @click="resultTable?.copyPage()">复制本页</button>
              <CopyButton
                class="minor"
                :text="() => toTSV([result.columns, ...result.rows])"
                hint="复制本次模拟结果"
                label="复制结果"
              />
            </template>
            <button class="op-icon" :aria-label="collapsed ? '展开结果' : '收起结果'" @click="collapsedView">
              <i class="fa-solid" :class="collapsed ? 'fa-angle-up' : 'fa-angle-down'"></i>
            </button>
            <button class="op-icon" :aria-label="expanded ? '还原结果' : '放大结果'" @click="bigView">
              <i class="fa-solid" :class="expanded ? 'fa-compress' : 'fa-expand'"></i>
            </button>
          </div>
        </header>
        <div v-if="!collapsed && panel === '历史'" class="dg-table-wrap">
          <table class="dg-table semi-table">
            <thead>
              <tr>
                <th>查询名称</th>
                <th>执行时间</th>
                <th>状态</th>
                <th>行数</th>
                <th>操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="h in files.history" :key="h.at">
                <td>{{ h.name }}</td>
                <td>{{ new Date(h.at).toLocaleString('zh-CN') }}</td>
                <td v-tip="h.error">{{ h.status }}</td>
                <td>{{ h.rows }}</td>
                <td><button class="dg-link" @click="reopen(h)">打开查询</button></td>
              </tr>
            </tbody>
          </table>
          <EmptyState v-if="!files.history.length" text="暂无查询记录" />
        </div>
        <div v-else-if="!collapsed" class="dg-table-wrap">
          <p v-if="running && running === id" class="hint p-4">正在计算只读样例结果…</p>
          <QueryResults v-else-if="result?.ok" :result="result" ref="resultTable" />
          <p v-else-if="result" role="alert" class="p-4 text-rose-600">{{ result.error }}</p>
          <EmptyState
            v-else
            text="还没有结果"
            hint="按 Ctrl + Enter 查询样例数据。支持单表 SELECT、筛选、分组、排序和 LIMIT。"
          />
        </div>
      </section>
    </section>
    <Parameters v-if="active" query :target="active" @replace="change({ parameters: $event })" />
  </div>
  <Modal v-if="confirm" title="重新加载查询" danger ok="丢弃并重新加载" @submit="discard" @close="confirm = false"
    >重新加载会移除本地查询草稿，请先导出需要保留的内容。</Modal
  >
</template>
<style scoped>
.results {
  flex: 0 0 38%;
}
.results.collapsed {
  flex: 0 0 auto;
}
.results.expanded {
  flex: 1;
}
.results > header {
  border-bottom: 1px solid var(--dg-line);
}
.results .dg-tabs {
  border-bottom: none;
}
.close-tab {
  display: inline-block;
  padding: 0 0.3rem;
  margin-left: 0.4rem;
  color: #939db3;
  border-radius: 4px;
}
.close-tab:hover {
  background: #f0f2fc;
  color: #5154cf;
}
.pdg .dg-input.engine {
  padding: 0.3rem 0.65rem;
}
</style>
