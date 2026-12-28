<!--
[INPUT]: session 的项目目录和选中页签。catalogRows 过滤并展平树。
[OUTPUT]: 搜索目录、展开、固定、打开任务，向父组件请求编辑或创建。
[POS]: 项目开发的左侧导航。任务拖到画布时只传标识。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ref, computed, watch, nextTick, shallowRef } from 'vue'
import ContextMenu from '../../../components/base/ContextMenu.vue'
import DropdownItem from '../../../components/base/dropdown/DropdownItem.vue'
import { doc, project } from './session'
import { catalogRows, iconOf, isFlow } from './design'
import { taskLabel } from './tasks'
const props = defineProps({ active: String })
const emit = defineEmits(['open', 'action'])
const term = ref(''),
  menu = ref(),
  row = shallowRef(),
  list = ref()
const root = computed(() => doc.value.folders.find((f) => !f.parentId))
const preference = 'pda.pdg.treePinned'
const pinned = ref(localStorage.getItem(preference) === '1'),
  hover = ref(false)
const expanded = ref(new Set([root.value?.id, ...doc.value.flows.map((f) => f.folderId)]))
const rows = computed(() => catalogRows(doc.value, expanded.value, term.value))
const targetFolder = computed(() => row.value?.item?.id || root.value?.id)
watch(pinned, (v) => localStorage.setItem(preference, v ? '1' : '0'))
watch(
  () => props.active,
  async (id) => {
    const d = [...doc.value.tasks, ...doc.value.flows].find((t) => t.id === id)
    let folder = doc.value.folders.find((f) => f.id === d?.folderId)
    while (folder) {
      expanded.value.add(folder.id)
      folder = doc.value.folders.find((f) => f.id === folder.parentId)
    }
    await nextTick()
    list.value?.querySelector('.on')?.scrollIntoView({ block: 'nearest' })
  },
  { immediate: true }
)
function toggleTree() {
  pinned.value = !pinned.value
  hover.value = false
}
function select(r) {
  const id = r.item.id
  if (r.type === 'folders') {
    if (expanded.value.has(id)) expanded.value.delete(id)
    else expanded.value.add(id)
  } else {
    emit('open', id)
    hover.value = false
  }
}
function more(event, r) {
  row.value = r
  const b = event.currentTarget.getBoundingClientRect()
  menu.value.open(event.clientX || b.right, event.clientY || b.bottom)
}
function create(kind) {
  expanded.value.add(targetFolder.value)
  term.value = ''
  emit('action', { kind, folderId: targetFolder.value })
}
function edit(kind) {
  emit('action', { kind, list: row.value.type, item: row.value.item })
}
</script>
<template>
  <aside class="dev-tree" :class="{ pinned, open: hover }" @mouseenter="hover = true" @mouseleave="hover = false">
    <button v-if="!pinned" type="button" class="rail" aria-label="展开开发目录" @click="pinned = true">
      <i class="fa-solid fa-folder-tree"></i><span>开发目录</span><i class="fa-solid fa-angles-right mt-auto"></i>
    </button>
    <div class="tree-body dg-stack panel" :class="{ overlay: !pinned }">
      <div class="dg-bar">
        <h2>开发目录</h2>
        <button class="op-icon ml-auto" v-tip="'新建'" aria-label="新建目录内容" @click="more($event, null)">
          <i class="fa-solid fa-plus"></i>
        </button>
        <button
          class="op-icon"
          :aria-label="pinned ? '收起开发目录' : '固定开发目录'"
          v-tip="pinned ? '收起开发目录' : '固定开发目录'"
          @click="toggleTree"
        >
          <i class="fa-solid" :class="pinned ? 'fa-angles-left' : 'fa-thumbtack'"></i>
        </button>
      </div>
      <label class="dg-search !w-full my-2 shrink-0"
        ><i class="fa-solid fa-magnifying-glass"></i
        ><input v-model="term" type="search" aria-label="搜索目录" placeholder="搜索任务、表或工作流"
      /></label>
      <div ref="list" class="overflow-auto min-h-0 flex-1" aria-label="项目文件">
        <div
          v-for="r in rows"
          :key="r.type + r.item.id"
          class="tree-row"
          :class="{ on: r.item.id === active }"
          :style="{ paddingLeft: 4 + r.level * 13 + 'px' }"
          @contextmenu.prevent="more($event, r)"
        >
          <button
            class="min-w-0 flex-1 flex items-center gap-1.5"
            :aria-expanded="r.type === 'folders' ? r.open : undefined"
            :draggable="r.type === 'tasks'"
            @dragstart="$event.dataTransfer.setData('application/x-pdg-task', r.item.id)"
            v-tip="r.type === 'tasks' ? r.item.name + ' · ' + taskLabel(r.item) + ' · ' + r.item.table : r.item.name"
            @click="select(r)"
          >
            <i
              v-if="r.type === 'folders'"
              class="fa-solid fa-caret-right text-slate-400"
              :class="{ 'rotate-90': r.open }"
            ></i>
            <i
              class="fa-solid shrink-0"
              :class="
                r.type === 'folders'
                  ? r.open
                    ? 'fa-folder-open text-amber-400'
                    : 'fa-folder text-amber-400'
                  : iconOf(r.item) + (isFlow(r.item) ? ' text-brand-500' : ' text-slate-500')
              "
            ></i>
            <span class="truncate">{{ r.item.id === root.id ? project.name : r.item.name }}</span>
            <small v-if="r.type === 'folders'" class="ml-auto text-slate-400">{{ r.count }}</small>
          </button>
          <button class="op-icon more" :aria-label="'操作 ' + r.item.name" @click="more($event, r)">
            <i class="fa-solid fa-ellipsis"></i>
          </button>
        </div>
        <p v-if="!rows.length" class="hint p-3">没有匹配的文件</p>
      </div>
    </div>
    <ContextMenu ref="menu">
      <template v-if="!row || row.type === 'folders'">
        <DropdownItem @click="create('task')">新建任务</DropdownItem>
        <DropdownItem @click="create('flow')">新建工作流</DropdownItem>
        <DropdownItem @click="create('folder')">新建文件夹</DropdownItem>
      </template>
      <template v-else>
        <DropdownItem @click="select(row)">打开</DropdownItem>
        <DropdownItem v-if="row.type === 'tasks'" @click="edit('attach')">加入工作流</DropdownItem>
      </template>
      <template v-if="row && row.item.id !== root?.id">
        <DropdownItem @click="edit('edit')">{{ row.type === 'tasks' ? '任务设置' : '重命名与移动' }}</DropdownItem>
        <DropdownItem @click="edit('delete')">删除</DropdownItem>
      </template>
    </ContextMenu>
  </aside>
</template>
<style scoped>
.dev-tree {
  position: relative;
  flex: none;
  width: 2.65rem;
  min-height: 0;
}
.dev-tree.pinned {
  width: clamp(15rem, 17vw, 22rem);
}
.rail {
  display: flex;
  align-items: center;
  flex-direction: column;
  gap: 0.8rem;
  width: 100%;
  height: 100%;
  background: white;
  border: 1px solid #e1e4ed;
  border-radius: 11px;
  padding: 1rem 0;
  color: #53637c;
}
.rail span {
  writing-mode: vertical-lr;
  letter-spacing: 0.18em;
}
.tree-body {
  height: 100%;
  padding: 0.8rem !important;
  min-width: 0;
}
.tree-body.overlay {
  display: none;
  position: absolute;
  inset: 0 auto 0 calc(100% - 2px);
  z-index: 14;
  width: min(23rem, 76vw);
  box-shadow: 0 8px 28px #1e293b22;
}
.dev-tree.open .overlay {
  display: flex;
}
.tree-row {
  display: flex;
  align-items: center;
  gap: 2px;
  height: 2.12rem;
  border-radius: 6px;
  white-space: nowrap;
  font-size: max(11.5px, 0.88rem);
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
@media (max-width: 880px) {
  .dev-tree.pinned {
    width: 13.5rem;
  }
}
</style>
