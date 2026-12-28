<!--
[INPUT]: 目录或画布的操作、目标任务、当前工作流与插入坐标。
[OUTPUT]: 校验名称和标识。以一次可撤销操作创建、移动、复用或删除。
[POS]: 工作流引用目录任务，删除任务时同步清理所有引用。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, reactive, watch } from 'vue'
import { doc, uid, update, put, remove, notify, project, reload } from './session'
import { layers, folderOptions, appendNodes } from './design'
import { TASK_TYPES, SQL_ENGINES, normalizeTask, taskTemplate, taskLabel, defaultMode } from './tasks'
import { removeNodes } from './graph'
import { createSQLFile, renameSQLFile } from '../../../store/sqlFile'
import { mock } from '../../../mock/mock'
import Modal from './Modal.vue'
const props = defineProps({ spec: { type: Object, required: true } })
const emit = defineEmits(['close', 'open'])
const { kind, item, list, flowId, point } = props.spec
const editing = kind === 'edit'
const targetList = editing || kind === 'delete' ? list : { task: 'tasks', flow: 'flows', folder: 'folders' }[kind]
const isTask = targetList === 'tasks'
const isFolder = targetList === 'folders'
const titles = {
  task: '新建开发任务',
  flow: '新建工作流',
  folder: '新建文件夹',
  edit: isTask ? '任务设置' : '重命名与移动',
  delete: '确认删除',
  attach: '加入工作流',
  add: '添加已有任务',
  discard: '放弃本地修改'
}
const error = ref(''),
  search = ref(''),
  selected = ref([]),
  busy = ref(false)
const available = computed(() => folderOptions(doc.value.folders))
const root = doc.value.folders.find((f) => !f.parentId)
const form = reactive({
  name: item?.name || '',
  table: item?.table || '',
  layer: item?.layer || '',
  folderId:
    item?.folderId ||
    item?.parentId ||
    props.spec.folderId ||
    doc.value.folders.find((f) => f.name === (isTask ? 'DWD' : '工作流'))?.id ||
    root.id,
  type: item?.type || 'sql',
  engine: item?.engine || 'spark',
  mode: item?.mode || 'batch',
  flowId: flowId || '',
  join: !!flowId
})
const excluded = computed(() => {
  const ids = new Set()
  if (editing && isFolder) {
    ids.add(item.id)
    for (const row of available.value) if (ids.has(row.parentId)) ids.add(row.id)
  }
  return ids
})
const options = computed(() => available.value.filter((o) => !excluded.value.has(o.id)))
const flow = computed(() => doc.value.flows.find((f) => f.id === form.flowId))
const match = computed(() => {
  const used = new Set(flow.value?.nodes.map((n) => n.taskId))
  return doc.value.tasks.filter(
    (t) =>
      !used.has(t.id) &&
      [t.name, t.table, t.layer].join(' ').toLowerCase().includes(search.value.trim().toLowerCase())
  )
})
const parentFlowNames = computed(() =>
  doc.value.flows.filter((f) => f.nodes.some((n) => n.taskId === item?.id)).map((f) => f.name)
)
watch(
  () => [form.type, form.engine],
  () => {
    form.mode = defaultMode(form.type, form.engine)
  }
)
function attach(ids) {
  if (!flow.value) throw Error('请选择工作流')
  if (!ids.length) throw Error('请选择至少一个任务')
  const f = structuredClone(flow.value)
  appendNodes(f, ids, point)
  return put('flows', f)
}
function drop() {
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
function save() {
  const name = form.name.trim()
  if (!name) throw Error('请输入名称')
  if (
    doc.value[targetList].some(
      (x) => x.id !== item?.id && x.name === name && (x.parentId || x.folderId) === form.folderId
    )
  )
    throw Error('同一目录中已有同名内容')
  const id = item?.id || uid()
  const next = { ...(item || {}), name, id }
  if (isFolder) next.parentId = form.folderId
  else next.folderId = form.folderId
  const changes = []
  if (isTask) {
    const table = form.table.trim()
    if (!editing && !/^[a-zA-Z_][\w]*$/.test(table))
      throw Error('任务标识只能使用字母、数字和下划线，且不能以数字开头')
    if (table !== item?.table && doc.value.tasks.some((t) => t.table === table)) throw Error('任务标识已存在')
    Object.assign(
      next,
      normalizeTask({ ...next, table, layer: form.layer, type: form.type, mode: form.mode, engine: form.engine })
    )
    if (editing && next.type === 'sql' && name !== item.name) next.code = renameSQLFile(next.code, name)
    if (!editing) {
      next.parameters = []
      const text = taskTemplate(next)
      next.code = next.type === 'sql' ? createSQLFile(name, mock.currentUser.name, new Date(), text) : text
      if (form.join) changes.push(attach([id]))
    }
  } else if (!isFolder && !editing) Object.assign(next, { nodes: [], edges: [], groups: [], parameters: [] })
  changes.unshift(put(targetList, next))
  update(changes)
  if (!isFolder && !editing) emit('open', isTask && form.join ? form.flowId : id)
}
async function submit() {
  error.value = ''
  busy.value = true
  try {
    if (kind === 'delete') drop()
    else if (kind === 'discard') await reload()
    else if (['attach', 'add'].includes(kind)) {
      update([attach(kind === 'attach' ? [item.id] : selected.value)])
      emit('open', form.flowId)
    } else save()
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
    :wide="(isTask && kind !== 'delete') || kind === 'add'"
    :danger="['delete', 'discard'].includes(kind)"
    :ok="kind === 'delete' ? '删除' : kind === 'discard' ? '放弃修改' : kind === 'add' ? '添加选中任务' : '确定'"
    :error="error"
    @submit="submit"
    @close="$emit('close')"
  >
    <p v-if="kind === 'delete'">
      确认删除「{{ item.name }}」？<span v-if="isTask && parentFlowNames.length"
        >同时移除其在 {{ parentFlowNames.join('、') }} 中的节点和连线。</span
      >
      提交前可撤销。
    </p>
    <p v-else-if="kind === 'discard'">将用最近提交的版本替换本地开发草稿并清空撤销记录。需要保留时请先导出。</p>
    <label v-else-if="kind === 'attach'"
      >工作流<select v-model="form.flowId" required>
        <option value="">请选择</option>
        <option
          v-for="f in doc.flows"
          :value="f.id"
          :key="f.id"
          :disabled="f.nodes.some((n) => n.taskId === item.id)"
        >
          {{ f.name }}
        </option>
      </select></label
    >
    <template v-else-if="kind === 'add'">
      <input
        type="search"
        v-model="search"
        autofocus
        placeholder="搜索任务名称、表名、分层"
        aria-label="搜索已有任务"
      />
      <div class="overflow-auto max-h-[47vh]">
        <table class="semi-table dg-table">
          <thead>
            <tr>
              <th>选择</th>
              <th>任务名称</th>
              <th>标识</th>
              <th>类型</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="t in match" :key="t.id">
              <td><input type="checkbox" :aria-label="'选择 ' + t.name" v-model="selected" :value="t.id" /></td>
              <td>{{ t.name }}</td>
              <td>{{ t.table }}</td>
              <td>{{ taskLabel(t) }}</td>
            </tr>
          </tbody>
        </table>
        <EmptyState v-if="!match.length" text="没有可添加的任务" />
      </div>
      <small>已选 {{ selected.length }} 个任务，任务的代码与配置在各工作流间共享。</small>
    </template>
    <template v-else>
      <div class="dg-grid">
        <label
          >{{ isTask ? '任务' : isFolder ? '文件夹' : '工作流' }}名称<input
            v-model.trim="form.name"
            required
            maxlength="100"
            autofocus
            placeholder="输入名称"
        /></label>
        <label
          >{{ isFolder ? '上级目录' : '保存目录'
          }}<select v-model="form.folderId" required>
            <option v-for="f in options" :key="f.id" :value="f.id">{{ f.label }}</option>
          </select></label
        >
      </div>
      <template v-if="isTask">
        <div class="dg-grid">
          <label
            >任务标识<input
              v-model.trim="form.table"
              required
              :readonly="editing"
              placeholder="如 dwd_order_detail_di"
              maxlength="128"
          /></label>
          <label
            >数据分层<select v-model="form.layer">
              <option value="">不指定</option>
              <option v-for="l in layers" :key="l">{{ l }}</option>
            </select></label
          >
          <label
            >任务类型<select v-model="form.type" :disabled="editing">
              <option v-for="t in TASK_TYPES" :value="t.id" :key="t.id">{{ t.label }}</option>
            </select></label
          >
          <label v-if="form.type === 'sql'"
            >执行引擎<select v-model="form.engine">
              <option v-for="e in SQL_ENGINES" :value="e.id" :key="e.id">{{ e.label }}</option>
            </select></label
          >
          <label v-if="form.type === 'flink_jar' || (form.type === 'sql' && form.engine === 'flink')"
            >运行模式<select v-model="form.mode">
              <option value="streaming">实时</option>
              <option value="batch">离线</option>
            </select></label
          >
        </div>
        <template v-if="!editing && doc.flows.length">
          <label class="inline"><input type="checkbox" v-model="form.join" />加入工作流</label>
          <label v-if="form.join"
            >选择工作流<select required v-model="form.flowId">
              <option value="">请选择</option>
              <option v-for="f in doc.flows" :key="f.id" :value="f.id">{{ f.name }}</option>
            </select></label
          >
        </template>
      </template>
    </template>
  </Modal>
</template>
