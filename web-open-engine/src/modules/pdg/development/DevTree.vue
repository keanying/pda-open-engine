<!--
[INPUT]: 工作区上线锁、当前环境和编辑锁、session 的开发目录和选中页签。TaskIcon 区分工作流与代码任务。
[OUTPUT]: 在最外层创建目录或文件。文件名打开编辑页。与页签共用闭合锁，隐藏本窗口持有的锁。任务改名、移动和删除须持锁。工作流仅受上线锁限制。
[POS]: 数据开发的左侧导航。拖入画布时只传任务或工作流标识。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ref, computed, watch, nextTick, shallowRef } from 'vue'
import { developer } from '../../../store/pdgEnvironment.js'
import { owns, canEditFlow, canReference, releaseLocked } from '../workspace/leases'
import LockBar from './LockBar.vue'
import ContextMenu from '../../../components/base/ContextMenu.vue'
import DropdownItem from '../../../components/base/dropdown/DropdownItem.vue'
import { doc } from '../workspace/session'
import Dock from '../shared/Dock.vue'
import { catalogRows, MAX_FOLDER_DEPTH } from './design'
import { taskLabel } from '../tasks/tasks'
import TaskIcon from '../tasks/TaskIcon.vue'
const props = defineProps({ active: String })
const emit = defineEmits(['open', 'action'])
const term = ref(''),
  menu = ref(),
  row = shallowRef(),
  list = ref()
const expanded = ref(new Set(doc.value.flows.map((f) => f.folderId)))
const rows = computed(() => catalogRows(doc.value, expanded.value, term.value))
const targetFolder = computed(() => row.value?.item?.id || 'root')
const atLimit = computed(() => row.value?.type === 'folders' && row.value.level + 1 >= MAX_FOLDER_DEPTH)
const editHint = computed(() => releaseLocked(row.value?.item.id) ? '上线锁定中' : '请先打开编辑')
const editable = computed(() => {
  if (!developer.value || !row.value) return false
  const { type, item } = row.value
  return type === 'folders' || (type === 'flows' ? canEditFlow(item.id) : owns(item.id))
})
function reveal(folderId) {
  let folder = doc.value.folders.find((f) => f.id === folderId)
  while (folder) {
    expanded.value.add(folder.id)
    folder = doc.value.folders.find((f) => f.id === folder.parentId)
  }
}
const activeFolder = computed(
  () => [...doc.value.tasks, ...doc.value.flows].find((t) => t.id === props.active)?.folderId
)
watch(
  [() => props.active, activeFolder],
  async ([, folderId]) => {
    reveal(folderId)
    await nextTick()
    list.value?.querySelector('.on')?.scrollIntoView({ block: 'nearest' })
  },
  { immediate: true }
)

async function revealEntry(type, item) {
  term.value = ''
  reveal(item.parentId || item.folderId)
  await nextTick()
  const index = rows.value.findIndex((r) => r.type === type && r.item.id === item.id)
  list.value?.children[index]?.scrollIntoView({ block: 'nearest' })
}
defineExpose({ revealEntry })

// 新建目录时也允许在弹窗里更换上级目录。
watch(
  () => doc.value.folders,
  (folders, before) => {
    if (folders.length <= before.length) return
    const known = new Set(before.map((f) => f.id))
    const added = folders.find((f) => !known.has(f.id))
    if (added) revealEntry('folders', added)
  }
)
function select(r) {
  const id = r.item.id
  if (r.type === 'folders') {
    if (expanded.value.has(id)) expanded.value.delete(id)
    else expanded.value.add(id)
  } else {
    emit('open', id)
  }
}
function more(event, r) {
  if (!developer.value) return
  row.value = r
  const b = event.currentTarget.getBoundingClientRect()
  menu.value.open(event.clientX || b.right, event.clientY || b.bottom)
}
function create(kind) {
  if (kind === 'folder' && atLimit.value) return
  term.value = ''
  emit('action', { kind, folderId: targetFolder.value })
}
function edit(kind) {
  if (kind === 'attach' ? !canReference(row.value.item.id) : !editable.value) return
  emit('action', { kind, list: row.value.type, item: row.value.item })
}
</script>
<template>
  <Dock initially-open class="dev-tree" title="开发目录" icon="fa-folder-tree" preference="pda.pdg.treePinned">
    <div class="tree-body dg-stack flex-1">
      <div class="dg-bar">
        <h2>开发目录</h2>
        <a v-if="developer" href="#/projectQuery" class="op-icon ml-auto" aria-label="数据查询" v-tip="'数据查询'"
          ><i class="fa-solid fa-terminal"></i
        ></a>
        <button
          v-if="developer"
          class="op-icon"
          v-tip="'新建'"
          aria-label="新建目录内容"
          @click="more($event, null)"
        >
          <i class="fa-solid fa-plus"></i>
        </button>
      </div>
      <label class="dg-search !w-full my-2 shrink-0"
        ><i class="fa-solid fa-magnifying-glass"></i
        ><input v-model="term" type="search" aria-label="搜索目录" placeholder="搜索任务、表或工作流"
      /></label>
      <div ref="list" class="overflow-auto min-h-0 flex-1" aria-label="开发文件">
        <div
          v-for="r in rows"
          :key="r.type + r.item.id"
          class="tree-row"
          :class="{ on: r.item.id === active }"
          :style="{ paddingLeft: 3 + r.level * 10 + 'px' }"
          @contextmenu.prevent="more($event, r)"
        >
          <button
            class="min-w-0 flex-1 flex items-center gap-1.5"
            :aria-expanded="r.type === 'folders' ? r.open : undefined"
            :draggable="r.type !== 'folders' && canReference(r.item.id)"
            @dragstart="$event.dataTransfer.setData(r.type === 'flows' ? 'application/x-pdg-flow' : 'application/x-pdg-task', r.item.id)"
            v-tip="
              r.type === 'tasks' ? r.item.name + ' · ' + taskLabel(r.item) + ' · ' + r.item.table : r.item.name
            "
            @click="select(r)"
          >
            <i
              v-if="r.type === 'folders'"
              class="fa-solid fa-caret-right text-slate-400"
              :class="{ 'rotate-90': r.open }"
            ></i>
            <i
              v-if="r.type === 'folders'"
              class="fa-solid shrink-0 text-amber-400"
              :class="r.open ? 'fa-folder-open' : 'fa-folder'"
            ></i>
            <TaskIcon v-else :task="r.item" />
            <span class="truncate">{{ r.item.name }}</span>
            <small v-if="r.type === 'folders'" class="ml-auto text-slate-400">{{ r.count }}</small>
          </button>
          <LockBar v-if="r.type !== 'folders'" :target="r.item" @open="emit('open', $event)" />
          <button
            v-if="developer"
            class="op-icon more"
            :aria-label="'操作 ' + r.item.name"
            @click="more($event, r)"
          >
            <i class="fa-solid fa-ellipsis"></i>
          </button>
        </div>
        <p v-if="!rows.length" class="hint p-3">没有匹配的文件</p>
      </div>
    </div>
    <ContextMenu ref="menu">
      <template v-if="!row || row.type === 'folders'">
        <DropdownItem @click="create('task')">新建任务</DropdownItem>
        <DropdownItem @click="create('flow')"
          ><TaskIcon workflow decorative class="mr-1.5" />新建工作流</DropdownItem
        >
        <DropdownItem :disabled="atLimit" hint="目录最多 5 层" @click="create('folder')">{{
          !row ? '新建一级目录' : atLimit ? '已达 5 层上限' : '新建子目录'
        }}</DropdownItem>
      </template>
      <template v-else>
        <DropdownItem @click="select(row)">打开</DropdownItem>
        <DropdownItem :disabled="!canReference(row.item.id)" @click="edit('attach')"
          ><TaskIcon workflow decorative class="mr-1.5" />加入工作流</DropdownItem
        >
      </template>
      <template v-if="row">
        <DropdownItem :disabled="!editable" :hint="editHint" @click="edit('rename')">重命名</DropdownItem>
        <DropdownItem :disabled="!editable" :hint="editHint" @click="edit('move')">移动</DropdownItem>
        <DropdownItem :disabled="!editable" :hint="editHint" @click="edit('delete')">删除</DropdownItem>
      </template>
    </ContextMenu>
  </Dock>
</template>
<style scoped>
.tree-row {
  display: flex;
  align-items: center;
  gap: 2px;
  height: 1.95rem;
  border-radius: 6px;
  white-space: nowrap;
  font-size: max(11px, 0.84rem);
}
.tree-row:hover {
  background: #f6f7fa;
}
.tree-row.on {
  background: #ededff;
  color: #4f50d9;
}
.more {
  opacity: 0;
  flex: none;
}
.tree-row:hover .more,
.tree-row:focus-within .more {
  opacity: 1;
}
</style>
