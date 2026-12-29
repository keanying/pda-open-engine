<!--
[INPUT]: canvasRun 提供当前版本的执行状态。工作流、只读与运行权限、任务与工作流字典、父画布、几何投影、视口和服务端运行状态。
[OUTPUT]: 拖入目录条目，编辑分组和依赖。标出空节点和失效引用。向 Studio 传递选区、运行、自检和进入子工作流事件。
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
import { edgeStyle, viewDir, levelBadges } from './links'
import { groupBounds, removeNodes } from './graph'
import { projection, routes, highlight, statusMap, preview, neighbors } from './viewGraph'
import { canvasRun as run } from '../operations/run'
import { labels } from '../operations/plan'
import { taskLabel } from '../tasks/tasks'
import TaskIcon from '../tasks/TaskIcon.vue'
import Modal from '../../../components/base/FormDialog.vue'
import ContextMenu from '../../../components/base/ContextMenu.vue'
import DropdownItem from '../../../components/base/dropdown/DropdownItem.vue'
import './canvas.css'

const props = defineProps({
  flow: { type: Object, required: true },
  parentFlow: Object,
  readonly: Boolean,
  canRun: Boolean
})
const emit = defineEmits(['open', 'enter', 'action', 'run-selected', 'inspect'])
const flows = computed(() => new Map(doc.value.flows.map((f) => [f.id, f])))
// 只读时分组的展开状态仅存在当前画布，不写入工作流。
const localGroups = ref(new Set())
const displayFlow = computed(() =>
  !props.readonly
    ? props.flow
    : {
        ...props.flow,
        groups: props.flow.groups.map((g) => (localGroups.value.has(g.id) ? { ...g, collapsed: !g.collapsed } : g))
      }
)
const graph = computed(() =>
  projection(preview(displayFlow.value, selection.value, delta.value), taskMap.value, flows.value)
)
const paths = computed(() => routes(props.flow, graph.value))
const all = computed(() => [...graph.value.frames, ...graph.value.items])
const view = useViewport(props.flow.id, all)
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
} = useGestures(props, view, graph, edit, (id) => emit('enter', id))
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
const badges = computed(() => (levels.value ? levelBadges(props.flow, graph.value.items) : []))
const tb = computed(() => viewDir(props.flow) === 'TB')
const curve = computed(() => edgeStyle(props.flow) === 'curve')
const picked = computed(() => highlight(graph.value, selection.value))
const adjacent = computed(() => neighbors(props.flow.edges, selection.value))
const status = computed(() => {
  const instance = run.value
  const included = instance?.target === props.flow.id || Object.hasOwn(instance?.subflows || {}, props.flow.id)
  return statusMap(all.value, included ? instance : null)
})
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
function hint(i) {
  if (i.missing) return '引用失效 · ' + i.name + ' · 点击自检查看详情'
  const s = status.value.get(i.key)
  const timer = i.task && s && !s.empty ? timerText(run.value.nodes[i.task.id]) : ''
  return [
    i.name,
    i.flow ? memberSummary(i.flow) : i.task?.table || i.ids.length + ' 个节点',
    s?.error || (s && labels[s.status]),
    timer,
    i.groupId ? '双击展开分组' : i.flowId ? '点击进入子工作流 · Ctrl + 点击选中' : '双击打开任务'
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
function toggle(i) {
  const id = i.groupId
  if (props.readonly) {
    if (localGroups.value.has(id)) localGroups.value.delete(id)
    else localGroups.value.add(id)
    nextTick(fit)
    return
  }
  if (!edit((f) => toggleGroup(f, id))) return
  clear()
  nextTick(() => {
    const g = props.flow.groups.find((g) => g.id === id)
    if (g && !g.collapsed) focus(groupBounds(props.flow, g))
    else fit()
  })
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
    if (
      !edit((f) => {
        for (const g of f.groups) if (g.ids.includes(id)) g.collapsed = false
        arrange(f)
      })
    )
      return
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
  if (props.readonly) return
  if (e.target.closest('input,textarea,select,[contenteditable]') || document.querySelector('dialog[open]')) return
  if (e.key === 'Escape') {
    tool('move')
    needle.value = ''
  }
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
      <section v-for="g in graph.frames" :key="g.key" class="flow-frame" :style="box(g)">
        <button
          class="frame-head"
          @pointerdown.prevent.stop="node($event, { ...g, frame: true })"
          @dblclick.stop="toggle(g)"
          @contextmenu.prevent.stop="menuAt($event, g)"
        >
          <i class="fa-solid fa-chevron-down" @pointerdown.stop @click.stop="toggle(g)"></i>{{ g.name }} ·
          {{ g.ids.length }}
          <span v-if="status.get(g.key)?.empty">空节点 · 已跳过</span>
          <span v-else-if="status.has(g.key)">{{ status.get(g.key).finished }} / {{ status.get(g.key).total }}</span>
        </button>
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
          :style="{ left: it.x - 2 + 'px', top: it.y - 6 + 'px' }"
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
        v-tip="hint(i)"
        :aria-label="i.name"
        @pointerdown.prevent.stop="node($event, i)"
        @dblclick.stop="expand(i)"
        @keydown.enter.exact.stop="expand(i)"
        @contextmenu.prevent.stop="menuAt($event, i)"
      >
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
          <span v-if="i.groupId" class="node-count">{{ i.ids.length }}</span>
          <button
            class="node-open"
            :aria-label="(i.missing ? '自检 ' : i.groupId ? '展开分组 ' : i.flowId ? '进入工作流 ' : '打开任务 ') + i.name"
            @pointerdown.stop
            @click.stop="expand(i)"
          >
            <i class="fa-solid" :class="i.groupId || i.flowId ? 'fa-chevron-right' : 'fa-arrow-up-right-from-square'"></i>
          </button>
        </div>
        <button v-if="i.missing" class="dg-link !text-rose-600" @pointerdown.stop @click.stop="emit('inspect')">引用失效 · 自检</button>
        <div v-else-if="status.get(i.key)?.empty" class="node-caption">空节点 · 已跳过</div>
        <div v-else-if="status.has(i.key)" class="node-status">
          <span>{{ labels[status.get(i.key).status] }}</span>
          <span v-if="i.groupId || i.flowId">{{ status.get(i.key).finished }}/{{ status.get(i.key).total }}</span>
          <progress :value="status.get(i.key).finished" :max="status.get(i.key).total"></progress>
        </div>
        <div v-else-if="i.groupId" class="node-caption">任务分组 · 双击展开</div>
        <template v-else-if="i.flow">
          <div class="node-caption truncate">{{ memberSummary(i.flow) }}</div>
          <div class="node-tech"><small>子工作流</small>点击进入</div>
        </template>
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
    <div v-if="!readonly && (selection.size || linkHint || edge)" class="selection-tip" @pointerdown.stop>
      <span>{{ linkHint || (edge ? '已选中依赖' : '已选 ' + selection.size + ' ' + unit) }}</span>
      <span v-if="selection.size && !linkHint" class="hint"
        >上游 {{ adjacent.up }} · 下游 {{ adjacent.down }}</span
      >
      <button
        v-if="selection.size && !linkHint"
        :disabled="!canRun"
        class="dg-link"
        @click="emit('run-selected')"
      >
        运行选中
      </button>
      <button class="dg-link" @click="tool('move')">取消</button>
    </div>
  </div>
  <footer class="dg-bar canvas-foot">
    <span>{{ memberSummary(flow) }} · {{ flow.edges.length }} 条依赖 · {{ flow.groups.length }} 个分组</span>
    <span class="hint">拖动平移 · 滚轮缩放 · Ctrl 多选 · 右键操作</span>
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
