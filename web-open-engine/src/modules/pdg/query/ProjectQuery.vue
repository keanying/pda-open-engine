<!--
[INPUT]: 公共 FormDialog 提供弹窗。数据查询文件和参数、PDQ 只读服务、导入的数仓字段及共用结果表格。
[OUTPUT]: 按明确的数据来源运行或停止查询。结果分页，历史只存代码、参数和执行摘要。
[POS]: 服务端执行与本机字段模拟分开。查询文档与历史使用独立的查询版本。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ref, shallowRef, computed, watch, onMounted, onBeforeUnmount, nextTick } from 'vue'
import { project, notify, metadata, getMeta, describe, download } from '../workspace/session'
import { SQL_ENGINES } from '../tasks/tasks'
import { sampleModel, injectParams } from './queryData'
import { paramError } from '../tasks/parameters'
import { useQueries } from './queryFiles'
import { models, modelSpec, M } from '../../../mock/catalog'
import { runSql } from '../../../mock/sqlrun'
import { cancelQuery, engineName, failure, queryMode, readQuery, requestQuery } from '../../../api/queryExecution'
import TaskLog from '../../../components/data/TaskLog.vue'
import { toTSV } from '../../../components/data/resultCopy'
import QueryResults from '../../pdq/QueryResults.vue'
import CopyButton from '../../../components/data/CopyButton.vue'
import CodeEditor from '../tasks/CodeEditor.vue'
import QueryNav from './QueryNav.vue'
import Modal from '../../../components/base/FormDialog.vue'
import Parameters from '../tasks/Parameters.vue'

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
const options = ref(),
  source = ref('service'),
  stopping = ref(false),
  queryId = ref(''),
  progress = ref([])
const simulated = computed(() => source.value === 'synthetic' && project.value.hasMetadata)
const sourceName = computed(() =>
  options.value ? engineName(options.value.mode) + ' · ' + options.value.engine : '查询服务未连接'
)
let closed = false
async function connect() {
  try {
    options.value = await queryMode()
  } catch (e) {
    notify(e.message, true)
  }
}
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
async function execute() {
  if (!active.value || running.value) return
  if (!simulated.value && !options.value) return connect()
  const snapshot = active.value
  const problem = paramError(snapshot.parameters)
  if (problem) return notify(problem, true)
  const code = editor.value?.selection().trim() || snapshot.code
  const at = Date.now()
  const sourceLabel = simulated.value ? '数仓字段模拟' : sourceName.value
  running.value = snapshot.id
  progress.value = []
  stopping.value = false
  queryId.value = ''
  details('结果')
  let out
  try {
    if (simulated.value) {
      const sql = injectParams(code, snapshot.parameters)
      out = runSql(sql, { resolveTable: (name) => sampleModel(warehouse.value[name]) })
    } else {
      const job = await requestQuery(code, options.value.mode, snapshot.parameters)
      queryId.value = job.id
      if (closed) {
        await cancelQuery(job.id)
        return
      }
      progress.value = job.log
      out = await readQuery(
        job.id,
        () => !closed,
        (v) => {
          progress.value = v.log
        }
      )
    }
  } catch (e) {
    if (e.status === 409) options.value = undefined
    out = failure(e)
  } finally {
    running.value = ''
    queryId.value = ''
    stopping.value = false
  }
  if (closed || !out) return
  const result = {
    ...out,
    total: out.total ?? out.rows.length,
    ms: out.ms ?? Date.now() - at,
    source: sourceLabel
  }
  outputs.value = { ...outputs.value, [snapshot.id]: result }
  remember({
    ...snapshot,
    code,
    at,
    source: sourceLabel,
    status: result.status || (result.ok ? '成功' : '失败'),
    rows: result.total,
    ms: result.ms,
    error: result.error
  })
}
async function stop() {
  const key = queryId.value
  if (!key || stopping.value) return
  stopping.value = true
  try {
    await cancelQuery(key)
  } catch (e) {
    if (!closed && key === queryId.value) {
      stopping.value = false
      notify(e.message, true)
    }
  }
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
  connect()
  getMeta().catch((e) => notify(describe(e), true))
  window.addEventListener('keydown', keydown, true)
})
onBeforeUnmount(() => {
  closed = true
  if (queryId.value && !stopping.value) cancelQuery(queryId.value).catch(() => {})
  window.removeEventListener('keydown', keydown, true)
})
</script>
<template>
  <header class="dg-bar">
    <a class="dg-link" href="#/development"><i class="fa-solid fa-angle-left"></i> 数据开发</a>
    <h2>数据查询</h2>
    <select
      v-if="project.hasMetadata"
      v-choice
      class="dg-input"
      aria-label="查询数据来源"
      v-model="source"
      :disabled="!!running"
    >
      <option value="service">{{ sourceName }}</option>
      <option value="synthetic">数仓字段模拟</option>
    </select>
    <span v-else class="dg-chip" v-tip="'查询参数时区 · ' + (options?.timezone || '等待连接')">{{
      sourceName
    }}</span>
    <button class="minor" @click="nav.create()"><i class="fa-solid fa-plus"></i>新建查询</button>
    <div class="dg-actions ml-auto">
      <span class="hint" :class="{ '!text-rose-600': conflict }">{{ status }}</span>
      <button v-if="conflict" class="minor" @click="download('数据查询草稿.json', files)">导出草稿</button>
      <button v-if="conflict" class="minor" @click="confirm = true">重新加载</button>
      <button class="minor" :disabled="busy || conflict" v-tip="'保存查询和历史 Ctrl+S'" @click="save">
        <i class="fa-regular fa-floppy-disk"></i>保存
      </button>
      <button v-if="running" class="primary danger" :disabled="!queryId || stopping" @click="stop">
        <i class="fa-solid fa-stop"></i>{{ stopping ? '取消中' : '停止查询' }}
      </button>
      <button
        v-else
        class="primary"
        :disabled="!active"
        v-tip="'运行所选或完整 SQL · Ctrl+Enter'"
        @click="execute"
      >
        <i class="fa-solid fa-play"></i
        >{{ simulated ? '模拟查询' : !options ? '重新连接' : options.mode === 'dlc' ? '运行 DLC' : '运行查询' }}
      </button>
    </div>
  </header>
  <div class="dg-workbench flex flex-1 min-h-0 min-w-0 gap-2">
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
              v-choice
              class="dg-input engine"
              aria-label="编辑器 SQL 方言"
              v-tip="'仅切换编辑器方言，实际执行引擎见页首'"
              :value="active.engine"
              @change="change({ engine: $event.target.value })"
            >
              <option v-for="e in SQL_ENGINES" :value="e.id" :key="e.id">方言 · {{ e.label }} SQL</option>
            </select>
          </CodeEditor>
        </div>
        <button v-else class="minor m-auto" @click="nav.create()">新建查询文件</button>
      </section>
      <section class="panel dg-stack results !p-0 overflow-hidden" :class="{ collapsed, expanded }">
        <header class="dg-bar px-3">
          <div class="dg-tabs">
            <button
              v-for="v in ['结果', '日志', '历史']"
              :key="v"
              :class="{ on: panel === v }"
              @click="details(v)"
            >
              查询{{ v }} <small>{{ v === '历史' ? files.history.length : '' }}</small>
            </button>
          </div>
          <span v-if="running && running === id" class="hint">运行中…</span>
          <template v-else-if="result && panel === '结果'">
            <span class="dg-chip" :class="result.ok ? 'good' : 'bad'">{{
              result.status || (result.ok ? '成功' : '失败')
            }}</span>
            <span class="hint"
              >{{ result.truncated ? '仅预览 ' : '' }}{{ result.total }} 行 · {{ result.ms }}ms ·
              {{ result.source }}</span
            >
          </template>
          <div class="dg-actions ml-auto">
            <template v-if="running !== id && result?.ok && !collapsed && panel === '结果'">
              <CopyButton class="minor" :text="() => toTSV([result.columns])" hint="复制列名" label="复制列名" />
              <button
                class="minor"
                :disabled="resultTable?.loading || !!resultTable?.error"
                @click="resultTable?.copyPage()"
              >
                复制本页
              </button>
              <CopyButton
                v-if="!result.loadPage"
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
                <th>数据来源</th>
                <th>执行时间</th>
                <th>状态</th>
                <th>行数</th>
                <th>操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="h in files.history" :key="h.at">
                <td>{{ h.name }}</td>
                <td>{{ h.source || '旧版样例' }}</td>
                <td>{{ new Date(h.at).toLocaleString('zh-CN') }}</td>
                <td v-tip="h.error">{{ h.status }}</td>
                <td>{{ h.rows }}</td>
                <td><button class="dg-link" @click="reopen(h)">打开查询</button></td>
              </tr>
            </tbody>
          </table>
          <EmptyState v-if="!files.history.length" text="暂无查询记录" />
        </div>
        <div v-else-if="!collapsed && panel === '日志'" class="dg-table-wrap">
          <TaskLog
            v-if="running === id || result?.log?.length"
            :name="active?.name"
            :lines="running === id ? progress : result.log"
            embedded
            class="h-full !min-h-0"
          />
          <EmptyState v-else text="暂无执行日志" />
        </div>
        <div v-else-if="!collapsed" class="dg-table-wrap">
          <p v-if="running && running === id" class="hint p-4">
            {{ stopping ? '正在取消查询…' : '正在执行只读查询…' }}
          </p>
          <QueryResults v-else-if="result?.ok" :result="result" ref="resultTable" />
          <p v-else-if="result" role="alert" class="p-4 text-rose-600">{{ result.error }}</p>
          <EmptyState
            v-else
            text="还没有结果"
            :hint="simulated ? '根据数仓字段生成样例行' : '按 Ctrl + Enter 运行选区或一条只读 SQL'"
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
