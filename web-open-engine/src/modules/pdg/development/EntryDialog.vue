<!--
[INPUT]: 公共 FormDialog 提供弹窗。目录或画布的操作、候选目录、PDS 新建任务配置、TaskIcon 工作流标识。v-choice 选择工作流、目录和任务属性。
[OUTPUT]: 可直接新建并加入子工作流。新建前复核开关。Flink 固定实时。新文件由创建者持锁。修改已有工作流须先占锁。新建代码时填写文件头。
[POS]: 为画布选择任务或子工作流。删除任务时清理引用。被引用的工作流须先从父画布移除。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, reactive } from 'vue'
import { loadTaskPolicy } from '../../../api/pds.js'
import { readPolicy, taskChoices, chooseTask } from '../tasks/taskPolicy.js'
import { doc, uid, update, createFile, put, remove, notify, project, reload } from '../workspace/session'
import { owns } from '../workspace/leases'
import { layers, folderOptions, folderTargets, appendNodes } from './design'
import { normalizeTask, taskTemplate, taskLabel, defaultMode } from '../tasks/tasks'
import TaskIcon from '../tasks/TaskIcon.vue'
import TaskChoices from './TaskChoices.vue'
import { checkReferences, containedIds, flowReferences, memberSummary, nodeId, referencingFlows } from '../workflow/references'
import { removeNodes } from '../workflow/graph'
import { mock } from '../../../mock/mock'
import Modal from '../../../components/base/FormDialog.vue'
const props = defineProps({ spec: { type: Object, required: true } })
const emit = defineEmits(['close', 'open', 'new-flow'])
const { kind, item, list, flowId, point } = props.spec
const targetList = kind === 'delete' ? list : { task: 'tasks', flow: 'flows', folder: 'folders' }[kind]
const isTask = targetList === 'tasks'
const isFolder = targetList === 'folders'
const picking = kind === 'add' || kind === 'addFlow'
const newChild = kind === 'flow' && !!flowId
const asFlow = newChild || kind === 'addFlow' || (kind === 'attach' && list === 'flows')
const titles = {
  task: '新建开发任务',
  flow: newChild ? '新建子工作流' : '新建工作流',
  folder: '新建文件夹',
  delete: '确认删除',
  attach: '加入工作流',
  add: '添加已有任务',
  addFlow: '添加工作流',
  discard: '放弃本地修改'
}
const confirmLabel = { delete: '删除', discard: '放弃修改', add: '添加选中任务', addFlow: '添加选中工作流' }
const error = ref(''),
  search = ref(''),
  selected = ref([]),
  busy = ref(false)
const form = reactive({
  name: item?.name || '',
  table: item?.table || '',
  layer: item?.layer || '',
  folderId:
    item?.folderId ||
    item?.parentId ||
    props.spec.folderId ||
    doc.value.flows.find((f) => f.id === flowId)?.folderId ||
    'root',
  type: item?.type || 'sql',
  engine: item?.engine || 'spark',
  flowId: flowId || '',
  join: !!flowId
})
const options = computed(() => (isFolder ? folderTargets(doc.value.folders) : folderOptions(doc.value.folders)))
const flow = computed(() => doc.value.flows.find((f) => f.id === form.flowId))
const paths = computed(() => new Map(options.value.map((o) => [o.id, o.label])))
const available = computed(() => {
  const used = containedIds(doc.value.flows, form.flowId)
  if (asFlow) {
    for (const id of referencingFlows(doc.value.flows, form.flowId)) used.add(id)
    for (const id of flow.value?.dependsOn || []) used.add(id)
  }
  return (asFlow ? doc.value.flows : doc.value.tasks).filter((t) => !used.has(t.id))
})
const match = computed(() => {
  const q = search.value.trim().toLowerCase()
  return available.value.filter((t) => {
    const fields = asFlow ? [t.name, paths.value.get(t.folderId)] : [t.name, t.table, t.layer]
    return fields.join(' ').toLowerCase().includes(q)
  })
})
const destinations = computed(() => {
  const avoid = new Set([item.id])
  if (asFlow) {
    const index = new Map(doc.value.flows.map((f) => [f.id, f]))
    for (const id of avoid) {
      const link = index.get(id)
      if (link) for (const dep of flowReferences(link)) avoid.add(dep)
    }
  }
  return doc.value.flows.filter(
    (f) => !avoid.has(f.id) && !f.dependsOn?.includes(item.id) && !f.nodes.some((n) => nodeId(n) === item.id)
  )
})
const parentFlowNames = computed(() =>
  doc.value.flows.filter((f) => f.nodes.some((n) => nodeId(n) === item?.id)).map((f) => f.name)
)
const referenced = computed(() => kind === 'delete' && list === 'flows' && parentFlowNames.value.length > 0)
const choices = ref({ types: [], engines: [] })
const loading = ref(false), loadError = ref('')
const disabled = computed(() =>
  (kind === 'task' && (loading.value || !!loadError.value || !choices.value.types.length)) ||
  (picking && !selected.value.length) || (kind === 'attach' && !form.flowId) || referenced.value
)
async function refreshChoices() {
  if (loading.value) return false
  loading.value = true
  loadError.value = ''
  try {
    const options = taskChoices(readPolicy(await loadTaskPolicy()))
    const next = chooseTask(options, form)
    const unchanged = form.type === next.type && (next.type !== 'sql' || next.engine === form.engine)
    choices.value = options
    Object.assign(form, next)
    return unchanged
  } catch (e) {
    loadError.value = e.message
    return false
  } finally {
    loading.value = false
  }
}
if (kind === 'task') refreshChoices()
function attach(ids, child) {
  if (!flow.value) throw Error('请选择工作流')
  if (!ids.length) throw Error(asFlow ? '请选择工作流' : '请选择至少一个任务')
  const f = structuredClone(flow.value)
  appendNodes(f, ids, point, asFlow)
  const files = doc.value
  checkReferences(child ? { ...files, flows: [...files.flows, child] } : files, f)
  return put('flows', f)
}
function drop() {
  if (list === 'flows' && parentFlowNames.value.length)
    throw Error('请先从「' + parentFlowNames.value.join('、') + '」的画布移除此工作流')
  const refs = [...doc.value.flows, ...doc.value.tasks].filter((v) => v.dependsOn?.includes(item.id))
  if (refs.length) throw Error('请先解除「' + refs[0].name + '」的上游依赖')
  if (
    isFolder &&
    (doc.value.folders.some((f) => f.parentId === item.id) ||
      [...doc.value.flows, ...doc.value.tasks].some((t) => t.folderId === item.id))
  )
    throw Error('请先移动或删除文件夹内的内容')
  if (project.value.ops.baselines.some((b) => b.target === item.id))
    throw Error('已有基线引用，请先在数据基线中调整保障对象')
  if (project.value.ops.schedules.some((s) => s.target === item.id))
    throw Error('已有周期任务引用，请先在数据运维中移除调度')
  const changes = [remove(list, item.id)]
  if (isTask)
    for (const f of doc.value.flows) {
      if (!f.nodes.some((n) => n.taskId === item.id)) continue
      const copy = structuredClone(f)
      removeNodes(copy, new Set([item.id]))
      changes.push(put('flows', copy))
    }
  update(changes)
}
async function save() {
  const name = form.name.trim()
  if (!name) throw Error('请输入名称')
  if (!options.value.some((o) => o.id === form.folderId)) throw Error('请选择有效的上级目录，目录最多 5 层')
  if (doc.value[targetList].some((x) => x.name === name && (x.parentId || x.folderId) === form.folderId))
    throw Error('同一目录中已有同名内容')
  const id = uid()
  const next = { name, id }
  if (isFolder) next.parentId = form.folderId
  else next.folderId = form.folderId
  const changes = []
  if (isTask) {
    const table = form.table.trim()
    if (!/^[a-zA-Z_][\w]*$/.test(table)) throw Error('任务标识只能使用字母、数字和下划线，且不能以数字开头')
    if (doc.value.tasks.some((t) => t.table === table)) throw Error('任务标识已存在')
    Object.assign(
      next,
      normalizeTask({ ...next, table, layer: form.layer, type: form.type, engine: form.engine })
    )
    next.parameters = []
    next.code = taskTemplate(next, mock.currentUser.name)
    if (form.join) changes.push(attach([id]))
  } else if (!isFolder) {
    Object.assign(next, { nodes: [], edges: [], groups: [], parameters: [] })
    if (newChild) changes.push(attach([id], next))
  }
  const entry = put(targetList, next)
  if (isFolder) update([entry])
  else await createFile(entry, changes)
  if (!isFolder) emit('open', form.join ? form.flowId : id)
}
async function submit() {
  if (busy.value || disabled.value) return
  error.value = ''
  busy.value = true
  try {
    if (kind === 'task' && !(await refreshChoices())) {
      if (!loadError.value && choices.value.types.length) error.value = '原选项已被停用，请核对新的任务类型和引擎后再创建'
      return
    }
    if (kind === 'delete') drop()
    else if (kind === 'discard') await reload()
    else if (kind === 'attach' || picking) {
      update([attach(kind === 'attach' ? [item.id] : selected.value)])
      emit('open', form.flowId)
    } else await save()
    notify(kind === 'discard' ? '已恢复服务端版本' : '修改已记入开发草稿')
    emit('close')
  } catch (e) {
    error.value = e.message
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <Modal
    :title="titles[kind]"
    :busy="busy"
    :wide="(isTask && kind !== 'delete') || picking"
    :disabled="disabled"
    :danger="['delete', 'discard'].includes(kind)"
    :ok="confirmLabel[kind] || (newChild ? '创建并加入' : '确定')"
    :error="error"
    @submit="submit"
    @close="$emit('close')"
  >
    <p v-if="referenced">「{{ item.name }}」正在被引用，请先从「{{ parentFlowNames.join('、') }}」的画布移除此工作流。</p>
    <p v-else-if="kind === 'delete'">
      确认删除「{{ item.name }}」？<span v-if="isTask && parentFlowNames.length"
        >同时移除其在 {{ parentFlowNames.join('、') }} 中的节点和连线。</span
      >
      提交前可撤销。
    </p>
    <p v-else-if="kind === 'discard'">将用最近提交的版本替换本地开发草稿并清空撤销记录。需要保留时请先导出。</p>
    <label v-else-if="kind === 'attach'"
      >工作流<select v-choice v-model="form.flowId" required>
        <option value="">{{ destinations.length ? '请选择' : '没有可加入的工作流' }}</option>
        <option v-for="f in destinations" :value="f.id" :key="f.id" :disabled="!owns(f.id)">
          {{ f.name }} · {{ paths.get(f.folderId) }}{{ owns(f.id) ? '' : '（请先占锁）' }}
        </option>
      </select></label
    >
    <template v-else-if="picking">
      <div class="dg-bar">
        <input
          type="search"
          v-model="search"
          class="flex-1 min-w-0"
          autofocus
          :placeholder="asFlow ? '搜索工作流名称或目录' : '搜索任务名称、表名、分层'"
          :aria-label="asFlow ? '搜索工作流' : '搜索已有任务'"
        />
        <button v-if="asFlow && !selected.length" type="button" class="minor shrink-0" @click="emit('new-flow')">
          <i class="fa-solid fa-plus"></i>新建子工作流
        </button>
      </div>
      <div class="overflow-auto max-h-[47vh]">
        <table class="semi-table dg-table">
          <thead>
            <tr>
              <th>选择</th>
              <th>{{ asFlow ? '工作流名称' : '任务名称' }}</th>
              <th>{{ asFlow ? '目录' : '标识' }}</th>
              <th>{{ asFlow ? '成员' : '类型' }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="t in match" :key="t.id">
              <td><input type="checkbox" :aria-label="'选择 ' + t.name" v-model="selected" :value="t.id" /></td>
              <td><TaskIcon :task="t" decorative class="mr-2" />{{ t.name }}</td>
              <td>{{ asFlow ? paths.get(t.folderId) : t.table }}</td>
              <td>{{ asFlow ? memberSummary(t) : taskLabel(t) }}</td>
            </tr>
          </tbody>
        </table>
        <EmptyState v-if="!match.length" :text="asFlow ? '没有可添加的工作流' : '没有可添加的任务'" />
      </div>
      <small v-if="asFlow">已选 {{ selected.length }} 个工作流。双击节点打开原工作流，编辑前请先占锁。</small>
      <small v-else>已选 {{ selected.length }} 个任务，任务的代码与配置在各工作流间共享。</small>
    </template>
    <template v-else>
      <div class="dg-grid">
        <label
          ><span
            ><TaskIcon v-if="kind === 'flow'" workflow decorative class="mr-1.5" />{{
              isTask ? '任务' : isFolder ? '文件夹' : '工作流'
            }}名称</span
          ><input v-model.trim="form.name" required maxlength="100" autofocus placeholder="输入名称"
        /></label>
        <label
          >{{ isFolder ? '上级目录' : '保存目录'
          }}<select v-choice v-model="form.folderId" :aria-label="isFolder ? '上级目录' : '保存目录'" required>
            <option v-for="f in options" :key="f.id" :value="f.id">{{ f.label }}</option>
          </select></label
        >
      </div>
      <p v-if="newChild" class="hint">工作流会保存到开发目录，并加入「{{ flow?.name }}」的画布。</p>
      <template v-if="isTask">
        <div class="dg-grid">
          <label
            >任务标识<input
              v-model.trim="form.table"
              required
              placeholder="如 dwd_order_detail_di"
              maxlength="128"
          /></label>
          <label
            >数据分层<select v-choice v-model="form.layer">
              <option value="">不指定</option>
              <option v-for="l in layers" :key="l">{{ l }}</option>
            </select></label
          >
        </div>
        <p v-if="loadError" role="alert" class="text-rose-600">
          {{ loadError }} <button type="button" class="op ml-2" @click="refreshChoices">重试</button>
        </p>
        <p v-else-if="loading && !busy" class="hint" role="status">正在读取新建任务配置…</p>
        <p v-else-if="!choices.types.length" class="hint" role="status">
          PDS 暂未启用可新建的任务，请联系平台管理员。
          <button type="button" class="op ml-2" @click="refreshChoices">刷新配置</button>
        </p>
        <template v-else>
          <TaskChoices v-model="form.type" :choices="choices.types" :disabled="busy" />
          <TaskChoices v-if="form.type === 'sql'" engine v-model="form.engine" :choices="choices.engines" :disabled="busy" />
          <p class="hint">
            <span v-if="defaultMode(form.type, form.engine) === 'streaming'" class="pill mr-2">实时任务</span>
            任务类型和引擎创建后固定。可选项由 PDS 新建任务配置决定。
          </p>
        </template>
        <template v-if="doc.flows.length">
          <label class="inline"><input type="checkbox" v-model="form.join" />加入工作流</label>
          <label v-if="form.join"
            >选择工作流<select v-choice required v-model="form.flowId">
              <option value="">请选择</option>
              <option v-for="f in doc.flows" :key="f.id" :value="f.id" :disabled="!owns(f.id)">
                {{ f.name }}{{ owns(f.id) ? '' : '（请先占锁）' }}
              </option>
            </select></label
          >
        </template>
      </template>
    </template>
  </Modal>
</template>
