<!--
[INPUT]: Studio 提供刷新状态。NodeStatus 显示运行结果。canvasRun 提供当前版本的执行状态。工作流、只读与运行权限、任务与工作流字典、父画布、几何投影、视口和服务端运行状态。
[OUTPUT]: 单击选中，双击打开任务或子工作流。分组标题避开连线。底栏显示选中项详情。只读收展和搜索使用当前画布副本。向 Studio 传递选区、运行、刷新、自检和进入子工作流事件。
[POS]: 开发工作区画布。只通过 session 修改文档，坐标变化在拖动结束后提交。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, shallowRef, nextTick, watch, onMounted, onBeforeUnmount } from 'vue'
import { doc, modify, taskMap, notify, uid } from '../workspace/session'
import { useViewport } from './viewport'
import { useGestures } from './gestures'
import { nodeId, memberSummary, checkReferences } from './references'
import { appendNodes, arrange, arrangeGroup, direction, nest, ungroup, toggleGroup, removeLinks } from '../development/design'
import { edgeStyle, viewDir, levelBadges, headerSlot } from './links'
import { groupBounds, removeNodes } from './graph'
import { projection, routes, highlight, statusMap, preview, neighbors } from './viewGraph'
import { canvasRun as run } from '../operations/run'
import { includesFlow, labels } from '../operations/plan'
import { taskLabel } from '../tasks/tasks'
import TaskIcon from '../tasks/TaskIcon.vue'
import NodeStatus from './NodeStatus.vue'
import Modal from '../../../components/base/FormDialog.vue'
import ContextMenu from '../../../components/base/ContextMenu.vue'
import DropdownItem from '../../../components/base/dropdown/DropdownItem.vue'
import './canvas.css'

const props = defineProps({
  flow: { type: Object, required: true },
  parentFlow: Object,
  readonly: Boolean,
  canRun: Boolean,
  refreshing: Boolean
})
const emit = defineEmits(['open', 'enter', 'action', 'run-selected', 'refresh', 'inspect'])
const flows = computed(() => new Map(doc.value.flows.map((f) => [f.id, f])))
// 只读时分组的展开状态仅存在当前画布，不写入工作流。
const localGroups = ref(new Set())
const displayFlow = computed(() => {
  if (!props.readonly || !localGroups.value.size) return props.flow
  const copy = {
    ...props.flow,
    nodes: props.flow.nodes.map((n) => ({ ...n })),
    groups: props.flow.groups.map((g) => localGroups.value.has(g.id) ? { ...g, collapsed: !g.collapsed } : g),
    layout: props.flow.layout && { ...props.flow.layout }
  }
  arrange(copy)
  return copy
})
const graph = computed(() =>
  projection(preview(displayFlow.value, selection.value, delta.value), taskMap.value, flows.value)
)
const paths = computed(() => routes(displayFlow.value, graph.value))
const all = computed(() => [...graph.value.items, ...graph.value.frames])
const frames = computed(() =>
  graph.value.frames.map((g) => ({ ...g, slot: headerSlot(g, paths.value, all.value) }))
)
const bounds = computed(() => [
  ...all.value,
  ...frames.value
    .filter((g) => g.slot.left < 0 || g.slot.left + g.slot.width > g.w)
    .map((g) => ({ x: g.x + g.slot.left, y: g.y, w: g.slot.width, h: 40 }))
])
const view = useViewport(props.flow.id, bounds)
const { host, camera, scale, fit, focus, zoom, wheel } = view
const {
  selection,
  edge,
  mode,
  source,
  marquee,
  line,
  delta,
  linkHint,
  moving,
  blank,
  node,
  port,
  clear,
  select,
  tool
} = useGestures(props, view, graph, edit)
defineExpose({ selectedNodeIds: computed(() => [...selection.value]) })
const unit = computed(() => [...selection.value].some((id) => flows.value.has(id)) ? '个节点' : '个任务')
const flowMenu = ref()
function showFlowMenu(event) {
  const { left, bottom } = event.currentTarget.getBoundingClientRect()
  flowMenu.value.open(left, bottom)
}
const menu = ref(),
  subject = shallowRef(),
  position = ref(),
  dialog = ref(''),
  name = ref(''),
  error = ref('')
const levels = ref(true),
  needle = ref(''),
  matches = computed(() => {
    const q = needle.value.trim().toLowerCase()
    if (!q) return []
    return props.flow.nodes
      .map((n) => (n?.flowId ? flows.value.get(n.flowId) : taskMap.value.get(n?.taskId)))
      .filter((t) => t && [t.name, t.table].join(' ').toLowerCase().includes(q))
  })
const badges = computed(() => (levels.value ? levelBadges(displayFlow.value, graph.value.items) : []))
const tb = computed(() => viewDir(props.flow) === 'TB')
const curve = computed(() => edgeStyle(props.flow) === 'curve')
const picked = computed(() => highlight(graph.value, selection.value))
const adjacent = computed(() => neighbors(props.flow.edges, selection.value))
const status = computed(() => statusMap(all.value, includesFlow(run.value, props.flow.id) ? run.value : null))
const group = computed(() => props.flow.groups.find((g) => g.id === subject.value?.groupId))
const wrapper = computed(
  () =>
    group.value &&
    [...Object.values(props.flow.layout?.laneGroups || {}), props.flow.layout?.branch?.group].includes(
      group.value.id
    )
)
const titles = {
  rename: '重命名分组',
  group: '创建分组',
  remove: '从工作流移除',
  edge: '删除依赖',
  ungroup: '解除分组'
}
const aspect = computed(() => camera.value.aspect || 1)
const transform = computed(() => ({
  transform: `translate(${camera.value.x}px,${camera.value.y}px) scale(${scale.value * aspect.value}, ${scale.value})`,
  '--aspect': aspect.value,
  '--inverse': 1 / aspect.value,
  '--pixel': Math.min(5, Math.max(0.85, 1 / scale.value)) + 'px'
}))
const timerText = (state) =>
  state?.start
    ? new Date(state.start).toLocaleTimeString() +
      ' 开始 · ' +
      ((state.end || Date.now()) - state.start) / 1000 +
      ' s'
    : ''
function shortName(i) {
  if (scale.value >= 0.56) return i.name
  if (i.groupId) return i.name.replace(/^[A-Z]+( 实时)? · /, '')
  return i.name.replace(/（[日周月年]）$/, '').replace(/ · /g, '')
}
const selectedItem = computed(() => {
  if (!selection.value.size || mode.value === 'link') return null
  return all.value.find((i) =>
    i.ids.length === selection.value.size && i.ids.every((id) => selection.value.has(id))
  )
})
function hint(i) {
  if (i.missing) return '引用失效 · ' + i.name + ' · 点击自检查看详情'
  const s = status.value.get(i.key)
  const timer = i.task && s && !s.empty ? timerText(run.value.nodes[i.task.id]) : ''
  return [
    i.name,
    i.flow ? memberSummary(i.flow) : i.task ? i.task.table || taskLabel(i.task) : i.ids.length + ' 个节点',
    s && (s.empty ? '空节点 · 已跳过' : labels[s.status]),
    s?.error,
    timer,
    i.groupId ? '点击箭头收起或展开' : i.flowId ? '双击进入子工作流' : '双击打开任务'
  ]
    .filter(Boolean)
    .join(' · ')
}
function edit(fn) {
  if (props.readonly) return false
  try {
    modify('flows', props.flow.id, fn)
    return true
  } catch (e) {
    notify(e.message, true)
    return false
  }
}
function layout(fn) {
  if (edit(fn)) {
    clear()
    nextTick(fit)
  }
}
function arrangeSelected() {
  const id = group.value.id
  if (!edit((f) => arrangeGroup(f, id))) return
  clear()
  nextTick(() =>
    focus(
      groupBounds(
        props.flow,
        props.flow.groups.find((g) => g.id === id)
      )
    )
  )
}
function flipLocalGroup(id) {
  if (localGroups.value.has(id)) localGroups.value.delete(id)
  else localGroups.value.add(id)
}
function toggle(i) {
  const id = i.groupId
  if (props.readonly) flipLocalGroup(id)
  else if (!edit((f) => toggleGroup(f, id))) return
  tool('move')
  nextTick(() => view.reframe(i, all.value.find((item) => item.groupId === id)))
}
function expand(i) {
  if (mode.value === 'link') return
  if (i.missing) return emit('inspect')
  if (i.groupId) toggle(i)
  else if (i.flowId) emit('enter', i.flowId)
  else emit('open', i.ids[0])
}
function lookUp(t) {
  if (!t) return
  const id = t.id
  needle.value = ''
  if (graph.value.hidden.has(id)) {
    if (props.readonly) {
      for (const g of displayFlow.value.groups) {
        if (g.collapsed && g.ids.includes(id)) flipLocalGroup(g.id)
      }
    } else if (!edit((f) => {
      for (const g of f.groups) if (g.ids.includes(id)) g.collapsed = false
      arrange(f)
    })) return
  }
  nextTick(() => {
    const item = graph.value.items.find((i) => i.ids.includes(id))
    if (!item) return
    tool('move')
    select([id])
    focus(item)
  })
}
function choosePath(p) {
  clear()
  edge.value = p
}
function menuAt(e, item = null, path = null) {
  if (props.readonly) return
  subject.value = item
  if (path) choosePath(path)
  else if (item && !item.ids.every((id) => selection.value.has(id))) select(item.ids)
  else if (!item) clear()
  position.value = view.world(view.point(e))
  menu.value.open(e.clientX, e.clientY)
}
function action(kind, atMenu = false) {
  const pos = atMenu ? position.value : view.world()
  const point = { x: pos.x - 96, y: pos.y - 48 }
  emit('action', { kind, flowId: props.flow.id, point })
}
function dropNode(e) {
  if (props.readonly) return
  const flowId = e.dataTransfer.getData('application/x-pdg-flow')
  const id = flowId || e.dataTransfer.getData('application/x-pdg-task')
  if (!id || !(flowId ? flows : taskMap).value.has(id)) return
  const pos = view.world(view.point(e))
  edit((f) => {
    appendNodes(f, [id], { x: pos.x - 96, y: pos.y - 48 }, !!flowId)
    checkReferences(doc.value, f)
  })
}
function changeSubject(kind) {
  const { flow, task } = subject.value
  emit('action', { kind, item: flow || task, list: flow ? 'flows' : 'tasks' })
}
function prompt(action) {
  error.value = ''
  dialog.value = action
  name.value = action === 'rename' ? group.value.name : ''
}
function confirm() {
  const act = dialog.value,
    id = group.value?.id
  try {
    const title = name.value.trim()
    if ((act === 'group' || act === 'rename') && !title) throw Error('请填写分组名称')
    modify('flows', props.flow.id, (f) => {
      if (act === 'group') nest(f, { id: uid(), name: title, ids: [...selection.value], collapsed: false })
      if (act === 'rename') f.groups.find((g) => g.id === id).name = title
      if (act === 'ungroup') ungroup(f, id)
      if (act === 'remove') removeNodes(f, selection.value)
      if (act === 'edge') removeLinks(f, edge.value.from.ids, edge.value.to.ids)
    })
    dialog.value = ''
    clear()
  } catch (e) {
    error.value = e.message
  }
}
function keydown(e) {
  if (e.target.closest('input,textarea,select,[contenteditable]') || document.querySelector('dialog[open]')) return
  if (e.key === 'Escape') {
    tool('move')
    needle.value = ''
  }
  if (props.readonly) return
  if (e.key === 'Delete' && (selection.value.size || edge.value)) prompt(edge.value ? 'edge' : 'remove')
  if ((e.metaKey || e.ctrlKey) && e.key === 'a' && host.value?.contains(e.target)) {
    e.preventDefault()
    select(props.flow.nodes.map(nodeId))
  }
}
function box(i) {
  return { left: i.x + 'px', top: i.y + 'px', width: i.w + 'px', height: i.h + 'px' }
}
function tone(p) {
  if (edge.value?.key === p.key) return 'chosen'
  if (picked.value.active.has(p.to.key)) return 'up'
  if (picked.value.active.has(p.from.key)) return 'down'
  if (selection.value.size) return 'muted'
  const dest = status.value.get(p.to.key)?.status
  if (dest === 'running') return 'running'
  if (dest === 'success') return 'success'
  return ''
}
const tones = ['normal', 'up', 'down', 'chosen', 'running', 'success']
function cardClasses(i) {
  const p = picked.value
  return [
    i.groupId ? 'cluster' : i.flowId ? 'subflow' : 'task',
    status.value.get(i.key)?.status,
    {
      active: p.active.has(i.key) || source.value === i.key,
      before: p.up.has(i.key),
      after: p.down.has(i.key),
      linked: mode.value === 'link'
    }
  ]
}
watch(
  () => props.readonly,
  () => {
    localGroups.value.clear()
    tool('move')
  }
)
watch(
  () => props.flow,
  (f, prev) => {
    if (f.nodes.length > prev.nodes.length) {
      const old = new Set(prev.nodes.map(nodeId))
      const added = f.nodes.map(nodeId).filter((id) => !old.has(id))
      nextTick(() => {
        if (f.nodes.length <= 10) fit()
        else if (added.length === 1) {
          const node = graph.value.items.find((i) => i.ids.includes(added[0]))
          if (node) focus(node)
        }
      })
    }
    if (edge.value && !paths.value.some((p) => p.key === edge.value.key)) edge.value = null
    if (selection.value.size) {
      const available = new Set(f.nodes.map(nodeId))
      if ([...selection.value].some((id) => !available.has(id))) clear()
    }
  }
)
onMounted(() => window.addEventListener('keydown', keydown))
onBeforeUnmount(() => window.removeEventListener('keydown', keydown))
</script>

<template>
  <header class="dg-bar flow-toolbar">
    <button
      v-if="parentFlow"
      class="minor back-flow"
      :aria-label="'返回上级工作流 ' + parentFlow.name"
      v-tip="'返回上级工作流 · ' + parentFlow.name"
      @click="emit('open', parentFlow.id)"
    >
      <i class="fa-solid fa-arrow-left"></i><span class="truncate">{{ parentFlow.name }}</span>
    </button>
    <template v-if="!readonly">
      <button class="minor" @click="action('task')" aria-label="新建节点" v-tip="'新建节点'">
        <i class="fa-solid fa-plus"></i><span>新建节点</span>
      </button>
      <button class="minor" @click="action('add')" aria-label="添加已有任务" v-tip="'添加已有任务'">
        <i class="fa-solid fa-folder-plus"></i><span>添加已有任务</span>
      </button>
      <button class="minor" @click="action('addFlow')" aria-label="添加工作流" v-tip="'引用已有工作流'">
        <TaskIcon workflow decorative /><span>添加工作流</span>
      </button>
      <span class="divider-line"></span>
      <button
        class="op-icon"
        :class="{ chosen: mode === 'select' }"
        v-tip="'框选节点 · Shift + 拖动'"
        aria-label="框选"
        @click="tool(mode === 'select' ? 'move' : 'select')"
      >
        <i class="fa-solid fa-vector-square"></i>
      </button>
      <button
        class="op-icon"
        :class="{ chosen: mode === 'link' }"
        v-tip="'依次选择上游、下游'"
        aria-label="连接节点"
        @click="tool(mode === 'link' ? 'move' : 'link')"
      >
        <i class="fa-solid fa-link"></i>
      </button>
      <button
        class="op-icon"
        v-tip="'选中至少两个节点后分组'"
        aria-label="创建分组"
        @click="prompt('group')"
        :disabled="selection.size < 2"
      >
        <i class="fa-regular fa-object-group"></i>
      </button>
      <button
        class="op-icon"
        v-tip="'从工作流移除选中项'"
        aria-label="移除选中项"
        @click="prompt(edge ? 'edge' : 'remove')"
        :disabled="!selection.size && !edge"
      >
        <i class="fa-solid fa-trash-can"></i>
      </button>
      <span class="divider-line"></span>
      <button class="op-icon" v-tip="'自动排布'" aria-label="自动排布" @click="layout(arrange)">
        <i class="fa-solid fa-wand-magic-sparkles"></i>
      </button>
      <button
        class="op-icon"
        :aria-label="tb ? '切换横向排布' : '切换纵向排布'"
        v-tip="tb ? '切换横向排布' : '切换纵向排布'"
        @click="layout(direction)"
      >
        <i class="fa-solid" :class="tb ? 'fa-arrows-left-right' : 'fa-arrows-up-down'"></i>
      </button>
      <button
        class="op-icon"
        v-tip="curve ? '切换折线' : '切换曲线'"
        :aria-label="curve ? '切换折线' : '切换曲线'"
        @click="edit((f) => (f.view = { ...f.view, edge: curve ? 'ortho' : 'curve' }))"
      >
        <i class="fa-solid" :class="curve ? 'fa-turn-up' : 'fa-bezier-curve'"></i>
      </button>
    </template>
    <button
      class="op-icon"
      aria-label="显示层级"
      :class="{ chosen: levels }"
      v-tip="'显示 / 隐藏依赖层级'"
      @click="levels = !levels"
    >
      L
    </button>
    <div class="node-search ml-auto relative">
      <label class="dg-search"
        ><i class="fa-solid fa-magnifying-glass"></i
        ><input
          type="search"
          placeholder="定位任务、工作流或表名"
          v-model="needle"
          @keyup.enter="lookUp(matches[0])"
          @keydown.esc="needle = ''"
      /></label>
      <div v-if="needle.trim()" class="found-nodes">
        <p class="hint py-1 px-2">匹配 {{ matches.length }} 个节点</p>
        <button v-for="t in matches" :key="t.id" @click="lookUp(t)">
          {{ t.name }}<span class="hint block">{{ t.nodes ? '工作流 · ' + memberSummary(t) : t.table }}</span>
        </button>
      </div>
    </div>
    <button
      class="op-icon"
      aria-label="刷新工作流"
      :aria-busy="refreshing"
      :disabled="refreshing"
      v-tip="'刷新工作流与运行状态，保留本地草稿'"
      @click="emit('refresh')"
    >
      <i class="fa-solid fa-rotate" :class="{ 'fa-spin': refreshing }" aria-hidden="true"></i>
    </button>
    <button
      class="op-icon"
      v-if="!readonly"
      aria-label="工作流设置"
      aria-haspopup="menu"
      v-tip="'工作流设置'"
      @click="showFlowMenu"
    >
      <i class="fa-solid fa-gear"></i>
    </button>
  </header>

  <div
    class="dg-canvas"
    ref="host"
    tabindex="0"
    :class="[mode, { moving, tb, tiny: scale < 0.56, small: scale < 0.78 }]"
    @pointerdown.prevent="blank"
    @dragover.prevent
    @drop.prevent="dropNode"
    @contextmenu.prevent="menuAt"
    @wheel.prevent="wheel"
    @mousedown="needle = ''"
  >
    <div class="dg-world" :style="transform">
      <section v-for="g in frames" :key="g.key" class="flow-frame" :style="box(g)">
        <div
          class="frame-head"
          :style="{ left: g.slot.left + 'px', maxWidth: g.slot.width * aspect + 'px' }"
          @pointerdown.prevent.stop="node($event, { ...g, frame: true })"
          @dblclick.exact.stop="toggle(g)"
          @contextmenu.prevent.stop="menuAt($event, g)"
        >
          <button
            class="group-toggle"
            :aria-label="'收起分组 ' + g.name"
            aria-expanded="true"
            @pointerdown.stop
            @click.stop="toggle(g)"
            @dblclick.stop
          ><i class="fa-solid fa-chevron-down"></i></button>
          <span class="truncate">{{ g.name }}</span>
        </div>
      </section>
      <svg class="wires" aria-hidden="true">
        <defs>
          <marker
            v-for="tone in tones"
            :key="tone"
            :id="'dg-arrow-' + tone"
            viewBox="0 0 10 10"
            refX="9"
            refY="5"
            markerWidth="6"
            markerHeight="6"
            orient="auto"
          >
            <path d="M 0 0 L 10 5 L 0 10 z" class="arrow-tip" :class="tone" />
          </marker>
        </defs>
        <g v-for="p in paths" :key="p.key" :class="[p.cls, tone(p)]">
          <path
            class="wire"
            :d="p.d"
            :marker-end="'url(#dg-arrow-' + (tones.includes(tone(p)) ? tone(p) : 'normal') + ')'"
          />
          <path
            class="wire-target"
            :d="p.d"
            @pointerdown.stop="choosePath(p)"
            @contextmenu.prevent.stop="menuAt($event, null, p)"
          />
        </g>
        <path v-if="line" class="link-preview" :d="line" marker-end="url(#dg-arrow-chosen)" />
      </svg>
      <template v-if="scale >= 0.49">
        <span
          v-for="{ it, level } in badges"
          :key="'level:' + it.key"
          class="level"
          :style="{ left: it.x - 2 + 'px', top: it.y + 'px' }"
          >L{{ level }}</span
        >
      </template>
      <article
        v-for="i in graph.items"
        :key="i.key"
        :data-port-node="i.key"
        class="dg-node"
        :class="cardClasses(i)"
        :style="box(i)"
        tabindex="0"
        :aria-label="i.name"
        :aria-description="hint(i)"
        @pointerdown.prevent.stop="node($event, i)"
        @dblclick.exact.stop="expand(i)"
        @keydown.enter.self.exact.stop="expand(i)"
        @keydown.space.self.prevent.stop="select(i.ids, $event.ctrlKey || $event.metaKey || $event.shiftKey)"
        @contextmenu.prevent.stop="menuAt($event, i)"
      >
        <span v-if="status.get(i.key)?.status === 'running'" class="node-beam" aria-hidden="true"></span>
        <button v-if="!readonly" class="port in" aria-label="输入端口" tabindex="-1"></button>
        <button
          v-if="!readonly"
          class="port out"
          aria-label="拖动创建依赖"
          tabindex="-1"
          @pointerdown.prevent.stop="port($event, i)"
        ></button>
        <div class="node-name">
          <i v-if="i.groupId" class="fa-solid type-icon fa-layer-group"></i>
          <i v-else-if="i.missing" class="fa-solid type-icon fa-triangle-exclamation text-rose-600"></i>
          <span v-else class="type-icon"><TaskIcon :task="i.flow || i.task" :workflow="!!i.flowId" /></span>
          <b class="truncate">{{ shortName(i) }}</b>
          <button
            v-if="i.groupId"
            class="group-toggle"
            :aria-label="'展开分组 ' + i.name"
            aria-expanded="false"
            @pointerdown.stop
            @click.stop="toggle(i)"
            @dblclick.stop
          ><i class="fa-solid fa-chevron-right"></i></button>
        </div>
        <button v-if="i.missing" class="dg-link !text-rose-600" @pointerdown.stop @click.stop="emit('inspect')">引用失效 · 自检</button>
        <NodeStatus v-else-if="status.has(i.key)" :item="i" :result="status.get(i.key)" />
        <div v-else-if="i.groupId" class="node-tech"><small>任务分组</small><span>双击展开</span></div>
        <div v-else-if="i.flow" class="node-tech">
          <small>子工作流</small><span class="truncate">{{ memberSummary(i.flow) }}</span>
        </div>
        <template v-else-if="i.task">
          <div class="node-caption truncate">{{ i.task.table }}</div>
          <div class="node-tech">
            <small>{{ taskLabel(i.task) }}</small
            ><small v-if="i.task.layer">{{ i.task.layer }}</small>
          </div>
        </template>
      </article>
      <div v-if="marquee" class="marquee" :style="box(marquee)"></div>
    </div>
    <div v-if="!flow.nodes.length" class="drop-start" @pointerdown.stop>
      <TaskIcon :task="flow" decorative />
      <h2>添加任务或工作流</h2>
      <p class="hint">从开发目录拖入任务或工作流，拖动端口连接上下游。</p>
      <div v-if="!readonly" class="dg-actions">
        <button class="primary" @click="action('task')">新建节点</button>
        <button class="minor" @click="action('addFlow')">从目录添加工作流</button>
      </div>
    </div>
  </div>
  <footer class="dg-bar canvas-foot">
    <div v-if="selection.size || (!readonly && (linkHint || edge))" class="selection-tip">
      <span>{{ linkHint || (edge ? '已选中依赖' : '已选 ' + selection.size + ' ' + unit) }}</span>
      <span v-if="selection.size && !linkHint" class="hint"
        >上游 {{ adjacent.up }} · 下游 {{ adjacent.down }}</span
      >
      <button
        v-if="!readonly && selection.size && !linkHint"
        :disabled="!canRun"
        class="dg-link"
        @click="emit('run-selected')"
      >
        运行选中
      </button>
      <button class="dg-link" @click="tool('move')">取消</button>
    </div>
    <span v-else class="truncate">{{ memberSummary(flow) }} · {{ flow.edges.length }} 条依赖 · {{ flow.groups.length }} 个分组</span>
    <span v-if="selectedItem" class="selection-detail truncate">{{ hint(selectedItem) }}</span>
    <span v-else class="hint">单击选中 · 双击打开 · Ctrl 多选 · 右键操作</span>
    <div class="dg-actions ml-auto">
      <button class="op-icon" @click="zoom(scale / 1.2)" aria-label="缩小" v-tip="'缩小'">
        <i class="fa-solid fa-minus"></i>
      </button>
      <button class="dg-link min-w-12" @click="zoom(1)" v-tip="'恢复 100%'">{{ Math.round(scale * 100) }}%</button>
      <button class="op-icon" @click="zoom(scale * 1.2)" aria-label="放大" v-tip="'放大'">
        <i class="fa-solid fa-plus"></i>
      </button>
      <button class="op-icon" aria-label="适应画布" @click="fit" v-tip="'适应画布'">
        <i class="fa-solid fa-expand"></i>
      </button>
    </div>
  </footer>
  <ContextMenu ref="flowMenu">
    <DropdownItem @click="emit('action', { kind: 'rename', list: 'flows', item: flow })">重命名</DropdownItem>
    <DropdownItem @click="emit('action', { kind: 'move', list: 'flows', item: flow })">移动</DropdownItem>
  </ContextMenu>
  <ContextMenu ref="menu">
    <template v-if="edge"><DropdownItem @click="prompt('edge')">删除依赖</DropdownItem></template>
    <template v-else-if="subject">
      <template v-if="group">
        <DropdownItem @click="toggle(subject)">{{ group.collapsed ? '展开' : '收起' }}分组</DropdownItem>
        <DropdownItem @click="arrangeSelected">按依赖分层排布</DropdownItem>
        <DropdownItem @click="prompt('rename')">重命名分组</DropdownItem>
        <DropdownItem :disabled="wrapper" hint="泳道外框由案例布局维护" @click="prompt('ungroup')"
          >解除分组</DropdownItem
        >
      </template>
      <DropdownItem v-else-if="subject.missing" @click="emit('inspect')">检查失效引用</DropdownItem>
      <template v-else>
        <DropdownItem @click="expand(subject)">{{ subject.flow ? '进入工作流' : '打开任务' }}</DropdownItem>
        <DropdownItem @click="changeSubject('rename')">重命名</DropdownItem>
        <DropdownItem @click="changeSubject('move')">移动到目录</DropdownItem>
      </template>
      <DropdownItem v-if="selection.size > 1" @click="prompt('group')">创建分组</DropdownItem>
      <DropdownItem @click="emit('run-selected')" :disabled="!canRun || !selection.size">运行选中</DropdownItem>
      <DropdownItem @click="prompt('remove')"><span class="text-rose-600">从工作流移除</span></DropdownItem>
    </template>
    <template v-else>
      <DropdownItem @click="action('task', true)">新建节点</DropdownItem>
      <DropdownItem @click="action('add', true)">添加已有任务</DropdownItem>
      <DropdownItem @click="action('addFlow', true)">添加工作流</DropdownItem>
      <DropdownItem @click="layout(arrange)">自动排布</DropdownItem>
      <DropdownItem @click="fit">适应画布</DropdownItem>
    </template>
  </ContextMenu>
  <Modal
    v-if="dialog"
    :title="titles[dialog]"
    :danger="['remove', 'edge'].includes(dialog)"
    :ok="['rename', 'group'].includes(dialog) ? '确定' : titles[dialog]"
    :error="error"
    @submit="confirm"
    @close="dialog = ''"
  >
    <label v-if="['rename', 'group'].includes(dialog)"
      >分组名称<input v-model.trim="name" maxlength="70" autofocus required
    /></label>
    <p v-else-if="dialog === 'edge'">
      将删除「{{ edge.from.name }}」到「{{ edge.to.name }}」的直接依赖。分组之间可能包含多条依赖。
    </p>
    <p v-else-if="dialog === 'remove'">
      从本工作流移除 {{ selection.size }} {{ unit }}及其连线。开发目录中的任务和工作流仍会保留。
    </p>
    <p v-else>解除「{{ group?.name }}」的分组，保留其中的节点和连线。</p>
  </Modal>
</template>
