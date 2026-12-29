<!--
[INPUT]: 公共 FormDialog 提供弹窗。当前任务或工作流、平台身份、服务端锁状态和上游选择。
[OUTPUT]: 显示谁在何时占锁，提供只读查看、释放、抢锁确认与依赖维护。校验上游和子工作流的组合引用。
[POS]: 画布和任务编辑器使用同一份令牌。持有人变化后旧草稿仍留在原窗口。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, shallowRef } from 'vue'
import { developer, site, stageName } from '../../../store/pdgEnvironment.js'
import { doc, state, project, notify, modify, refreshBase, flush } from '../workspace/session'
import { acquire, leases, take, release, owns, since, lockIssue, remoteVersion } from '../workspace/leases'
import { checkReferences } from '../workflow/references'
import { isFlow, listOf } from './design'
import Modal from '../../../components/base/FormDialog.vue'
import TaskIcon from '../tasks/TaskIcon.vue'
import StreamDialog from '../tasks/StreamDialog.vue'

const props = defineProps({ target: { type: Object, required: true } })
const row = computed(() => leases.get(props.target.id))
const mine = computed(() => owns(props.target.id))
const editable = computed(() => site.editor === site.stage)
const action = ref(''),
  busy = ref(false),
  error = ref(''),
  previous = shallowRef()
const candidates = computed(() => doc.value[listOf(props.target)].filter((x) => x.id !== props.target.id))
const term = ref(''),
  upstream = ref([])
const matches = computed(() =>
  candidates.value.filter((t) =>
    [t.name, t.table, t.id].join(' ').toLowerCase().includes(term.value.toLowerCase().trim())
  )
)
const label = computed(() => (isFlow(props.target) ? '工作流' : '任务'))
const realTime = computed(() => props.target.engine === 'flink' || props.target.type === 'flink_jar')
const stale = computed(() => remoteVersion.value > project.value.revision)

function open(kind) {
  error.value = ''
  previous.value = row.value
  action.value = kind
  if (kind === 'deps') {
    term.value = ''
    upstream.value = [...(props.target.dependsOn || [])]
  }
}
async function run(kind) {
  const id = props.target.id
  busy.value = true
  error.value = ''
  try {
    if (kind === 'release') {
      await flush()
      await release([id])
    } else if (kind === 'take' || kind === 'acquire') {
      if (kind === 'take') await take(previous.value)
      else await acquire([id], true)
      try {
        await refreshBase()
      } catch (e) {
        await release([id])
        throw e
      }
    } else if (kind === 'refresh') await refreshBase()
    else if (kind === 'deps' && canChange.value) {
      if (isFlow(props.target) && !props.target.nodes.length && upstream.value.length)
        throw Error('请先给当前工作流添加任务，再设置上游')
      const reach = new Set(upstream.value)
      for (const dep of reach) {
        if (dep === id) throw Error(label.value + '上游存在循环依赖')
        const item = candidates.value.find((t) => t.id === dep)
        if (!item) throw Error('上游已删除，请刷新')
        if (isFlow(item) && !item.nodes.length) throw Error('上游工作流「' + item.name + '」还没有任务')
        for (const parent of item.dependsOn || []) reach.add(parent)
      }
      if (JSON.stringify(props.target.dependsOn || []) !== JSON.stringify(upstream.value)) {
        modify(listOf(props.target), id, (t) => {
          t.dependsOn = [...upstream.value]
          if (isFlow(t)) checkReferences(doc.value, t)
        })
      }
    }
    action.value = ''
  } catch (e) {
    if (action.value) error.value = e.message
    else notify(e.message, true)
  } finally {
    busy.value = false
  }
}
const canChange = computed(() => mine.value && !state.submitting)
</script>
<template>
  <div class="lock-strip">
    <span class="lock-meta" :class="{ taken: row && !mine }">
      <i class="fa-solid" :class="mine ? 'fa-pen' : 'fa-lock'"></i>
      <b>{{ mine ? '编辑中' : '只读' }}</b>
      <span v-if="row" class="truncate">{{ row.name }} · {{ since(row.since) }} 占锁</span>
      <span v-else-if="!editable">{{ stageName[site.stage] }} · 上线版本 v{{ project.revision }}</span>
      <span v-else>v{{ project.revision }}</span>
    </span>
    <template v-if="developer">
      <button v-if="mine" :disabled="busy || state.submitting" @click="run('release')">释放锁</button>
      <button v-else-if="row" :disabled="busy" @click="open('take')">抢锁编辑</button>
      <button v-else :disabled="busy" @click="run('acquire')">获取编辑锁</button>
    </template>
    <button v-if="stale" @click="run('refresh')">同步 v{{ remoteVersion }}</button>
    <small v-if="lockIssue" class="text-rose-600 truncate">{{ lockIssue }}</small>
    <span class="flex-1"></span>
    <button v-if="realTime" @click="open('stream')"><i class="fa-solid fa-water mr-1"></i>Oceanus</button>
    <button @click="open('deps')">
      <i class="fa-solid fa-link mr-1"></i>上游{{ label }} · {{ target.dependsOn?.length || 0 }}
    </button>
  </div>
  <Modal
    v-if="action === 'take'"
    title="确认抢锁"
    danger
    ok="抢锁编辑"
    :busy="busy"
    :error="error"
    @submit="run('take')"
    @close="action = ''"
  >
    <p>
      {{ previous.name }} 于 {{ since(previous.since) }} 占用「{{
        target.name
      }}」。抢锁后，对方将转为只读，未提交的草稿保留在原窗口。
    </p>
  </Modal>
  <Modal
    v-if="action === 'deps'"
    :title="'上游' + label + ' · ' + target.name"
    :ok="canChange ? '确定' : '关闭'"
    :dismiss="!canChange"
    :busy="busy"
    :error="error"
    @submit="run('deps')"
    @close="action = ''"
  >
    <p class="hint">所有上游{{ label }}成功后，当前{{ label }}才开始运行。打包时自动关联上游。</p>
    <input v-model="term" type="search" placeholder="搜索名称或标识" />
    <div class="dep-list">
      <label v-for="t in matches" :key="t.id" class="inline">
        <input v-model="upstream" type="checkbox" :value="t.id" :disabled="!canChange" />
        <TaskIcon :task="t" /><span class="truncate">{{ t.name }}</span>
      </label>
      <p v-if="!matches.length" class="hint">没有可选的上游{{ label }}</p>
    </div>
  </Modal>
  <StreamDialog v-if="action === 'stream'" :task="target" @close="action = ''" />
</template>
<style scoped>
.lock-strip,
.lock-meta {
  display: flex;
  gap: 0.65rem;
  align-items: center;
  min-width: 0;
  white-space: nowrap;
}
.lock-strip {
  flex: none;
  padding: 0.34rem 1rem;
  border-bottom: 1px solid var(--dg-line);
  font-size: 12px;
  color: #65748b;
  background: #fbfcff;
  overflow-x: auto;
  scrollbar-width: thin;
}
.lock-meta b,
.lock-meta i {
  color: #5262ca;
}
.lock-meta.taken b,
.lock-meta.taken i {
  color: #b45309;
}
.lock-strip button {
  color: var(--dg-accent);
  border-radius: 5px;
  padding: 0.14rem 0.35rem;
}
.lock-strip button:hover {
  background: #ebeefe;
}
.dep-list {
  max-height: 44dvh;
  overflow: auto;
}
.dep-list label {
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 8px;
  border-bottom: 1px solid var(--dg-line);
}
</style>
