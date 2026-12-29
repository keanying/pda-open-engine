<!--
[INPUT]: 公共 FormDialog 提供弹窗。查询文档、可选的数仓表和 PDA 样例表。v-choice 选择查询文件的父目录。
[OUTPUT]: 浏览查询目录和表结构。独立触发改名与移动，展开保存路径。
[POS]: 仅读取目录，写入统一交由 queryFiles。表名可以生成独立的预览查询。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ref, shallowRef, computed, watch } from 'vue'
import { catalogRows, folderOptions } from '../development/design'
import Modal from '../../../components/base/FormDialog.vue'
import EntryChange from '../development/EntryChange.vue'
const props = defineProps({ files: Object, current: String, tables: Array, update: Function })
const emit = defineEmits(['open', 'insert'])
const tree = ref(true),
  search = ref(''),
  expanded = ref(new Set(props.files.folders.map((d) => d.id)))
const currentFolder = ref('qroot'),
  collapsed = ref(false),
  selected = ref(''),
  form = shallowRef(),
  name = ref(''),
  parent = ref(''),
  error = ref('')
const rows = computed(() => catalogRows({ ...props.files, flows: [] }, expanded.value, search.value))
const options = computed(() => folderOptions(props.files.folders))
const visible = computed(() =>
  props.tables.filter((t) =>
    [t.name, t.cn, t.db_name].join(' ').toLowerCase().includes(search.value.trim().toLowerCase())
  )
)
const title = computed(
  () => ({ create: '新建', delete: '删除' })[form.value.kind] + (form.value.list === 'folders' ? '文件夹' : '查询')
)
watch(tree, () => (search.value = ''))
function createIn(folderId) {
  currentFolder.value = folderId
  show()
}
function pick(t) {
  const id = t.item.id
  if (t.type === 'folders') {
    currentFolder.value = id
    if (expanded.value.has(id)) expanded.value.delete(id)
    else expanded.value.add(id)
  } else {
    currentFolder.value = t.item.folderId
    emit('open', id)
  }
}
function show(kind = 'create', list = 'tasks', item, code, initial = '') {
  form.value = { kind, list, item, code }
  error.value = ''
  name.value = item?.name || initial
  parent.value = item?.folderId || item?.parentId || currentFolder.value
}
function preview(table) {
  let label = table.cn + ' · 预览',
    n = 1
  while (props.files.tasks.some((t) => t.name === label && t.folderId === currentFolder.value))
    label = table.cn + ' · 预览 ' + ++n
  show('create', 'tasks', undefined, 'SELECT *\nFROM ' + table.name + '\nLIMIT 100;', label)
}
function saveEntry(next) {
  const { kind, list } = form.value
  props.update({ kind, list, item: next })
  currentFolder.value = next.parentId || next.folderId
  let id = currentFolder.value
  while (id) {
    expanded.value.add(id)
    id = props.files.folders.find((f) => f.id === id)?.parentId
  }
  search.value = ''
  form.value = undefined
}
function submit() {
  try {
    props.update({ ...form.value, parentId: parent.value, name: name.value.trim() })
    expanded.value.add(parent.value)
    currentFolder.value = parent.value
    tree.value = true
    search.value = ''
    form.value = undefined
  } catch (e) {
    error.value = e.message
  }
}
defineExpose({ create: () => show() })
</script>
<template>
  <aside class="query-nav dg-stack panel" :class="{ closed: collapsed }">
    <template v-if="!collapsed">
      <div class="dg-tabs">
        <button :class="{ on: tree }" @click="tree = true">查询目录</button>
        <button :class="{ on: !tree }" @click="tree = false">数据表</button>
        <button
          v-if="tree"
          class="ml-auto"
          v-tip="'新建文件夹'"
          aria-label="新建查询文件夹"
          @click="show('create', 'folders')"
        >
          <i class="fa-solid fa-folder-plus"></i>
        </button>
      </div>
      <label class="dg-search !w-full my-3 shrink-0"
        ><i class="fa-solid fa-magnifying-glass"></i
        ><input v-model="search" type="search" :placeholder="tree ? '查找查询或目录' : '搜索表名或中文名'"
      /></label>
      <div v-if="tree" class="flex-1 overflow-auto">
        <div
          v-for="row in rows"
          :key="row.item.id"
          class="q-row"
          :class="{ on: current === row.item.id }"
          :style="{ paddingLeft: row.level * 11 + 'px' }"
        >
          <button class="min-w-0 truncate text-left flex-1" @click="pick(row)" v-tip="row.item.name">
            <i
              class="fa-solid mr-2"
              :class="
                row.type === 'folders'
                  ? [row.open ? 'fa-folder-open' : 'fa-folder', 'text-yellow-500']
                  : 'fa-file-code text-indigo-500'
              "
            ></i
            >{{ row.item.name }}
          </button>
          <button
            v-if="row.type === 'folders'"
            class="op-icon"
            v-tip="'在此新建查询'"
            aria-label="在此新建查询"
            @click="createIn(row.item.id)"
          >
            <i class="fa-solid fa-plus"></i>
          </button>
          <template v-if="row.item.id !== 'qroot'">
            <button
              class="op-icon"
              aria-label="重命名"
              v-tip="'重命名'"
              @click="show('rename', row.type, row.item)"
            >
              <i class="fa-solid fa-pen"></i>
            </button>
            <button class="op-icon" aria-label="移动" v-tip="'移动'" @click="show('move', row.type, row.item)">
              <i class="fa-solid fa-folder-tree"></i>
            </button>
            <button class="op-icon" aria-label="删除" v-tip="'删除'" @click="show('delete', row.type, row.item)">
              <i class="fa-regular fa-trash-can"></i>
            </button>
          </template>
        </div>
        <p v-if="!rows.length" class="hint">未找到匹配的查询或目录</p>
      </div>
      <div v-else class="overflow-auto flex-1">
        <div v-for="t in visible" :key="t.name" class="catalog-entry">
          <button class="w-full text-left" @click="selected = selected === t.name ? '' : t.name">
            <i class="fa-solid fa-table mr-2 text-sky-500"></i>{{ t.cn }}
            <span class="block hint truncate" v-tip="t.name">{{ t.name }}</span>
          </button>
          <template v-if="selected === t.name">
            <div class="dg-actions my-2">
              <button class="minor" @click="preview(t)">预览查询</button>
              <button class="dg-link" :disabled="!current" @click="emit('insert', t.name)">插入表名</button>
            </div>
            <button
              v-for="c in t.columns"
              :key="c.name"
              class="q-column"
              :disabled="!current"
              v-tip="'插入字段 · ' + c.comment"
              @click="emit('insert', c.name)"
            >
              <span class="truncate">{{ c.name }}</span
              ><small class="hint">{{ c.type }}</small>
            </button>
          </template>
        </div>
        <p v-if="!visible.length" class="hint">没有匹配的数据表</p>
      </div>
    </template>
    <button
      class="minor mt-auto"
      v-tip="collapsed ? '展开查询目录' : '收起查询目录'"
      :aria-label="collapsed ? '展开查询目录' : '收起查询目录'"
      @click="collapsed = !collapsed"
    >
      <i class="fa-solid" :class="collapsed ? 'fa-angles-right' : 'fa-angles-left'"></i
      ><span v-if="!collapsed">收起</span>
    </button>
    <EntryChange
      v-if="form?.kind === 'rename' || form?.kind === 'move'"
      query
      :spec="form"
      :files="files"
      @save="saveEntry"
      @close="form = null"
    />
    <Modal
      v-else-if="form"
      :title="title"
      :error="error"
      :danger="form.kind === 'delete'"
      :ok="form.kind === 'delete' ? '删除' : '保存'"
      @submit="submit"
      @close="form = null"
    >
      <p v-if="form.kind === 'delete'">确认删除「{{ form.item.name }}」？</p>
      <template v-else>
        <label>名称<input v-model.trim="name" autofocus maxlength="100" required placeholder="输入名称" /></label>
        <label
          >保存目录<select v-choice v-model="parent" required>
            <option v-for="o in options" :key="o.id" :value="o.id">{{ o.label }}</option>
          </select></label
        >
      </template>
    </Modal>
  </aside>
</template>
<style scoped>
.query-nav {
  width: clamp(16rem, 18vw, 23rem);
  padding: 0 0.8rem 0.7rem !important;
  flex: none;
}
.query-nav.closed {
  width: 3rem;
  padding: 0.35rem !important;
}
.q-row {
  display: flex;
  align-items: center;
  gap: 0.2rem;
  min-height: 2.2rem;
  border-radius: 6px;
  padding-right: 0.35rem;
}
.q-row .op-icon {
  width: 1.25rem;
  opacity: 0;
  font-size: 0.8rem;
  flex: none;
}
.q-row:hover .op-icon,
.q-row:focus-within .op-icon {
  opacity: 1;
}
.q-row:hover,
.q-column:hover {
  background: #f5f6fa;
}
.q-row.on {
  background: #f0f0ff;
  color: #5355dc;
}
.catalog-entry {
  padding: 0.6rem 0.3rem;
  border-bottom: 1px solid var(--dg-line);
}
.q-column {
  display: flex;
  width: 100%;
  justify-content: space-between;
  align-items: center;
  gap: 0.5rem;
  padding: 0.38rem;
  border-radius: 5px;
  font-size: max(0.83rem, 11px);
}
</style>
