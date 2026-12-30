<!--
[INPUT]: 本次运行快照、子工作流归属和选择的节点。复用开发画布的视口、图标、连线、状态和运行中流光。
[OUTPUT]: 每个实例排版一次，刷新时仅更新执行状态。支持平移、缩放、定位和选择任务。向父级发送任务标识。
[POS]: 按运行时依赖展示已展开的任务图。没有编辑、领锁或跳转开发页的副作用。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, shallowRef } from 'vue'
import { instanceGraph } from './instance.js'
import { useViewport } from '../workflow/viewport'
import { statusMap } from '../workflow/viewGraph'
import NodeStatus from '../workflow/NodeStatus.vue'
import TaskIcon from '../tasks/TaskIcon.vue'
import '../workflow/canvas.css'

const props = defineProps({ snapshot: Object, owners: Map, selected: String })
const emit = defineEmits(['select'])
// 弹窗以实例标识为 key。实例执行期间，依赖、任务名称与坐标固定。
const graph = instanceGraph(props.snapshot)
const items = shallowRef(graph.items)
const status = computed(() => statusMap(items.value, props.snapshot))
const { host, camera, scale, fit, zoom, wheel, pan, point, focus } = useViewport(props.snapshot.id, items, false)
const transform = computed(() => {
  const { x, y, scale, aspect = 1 } = camera.value
  return {
    transform: `translate(${x}px,${y}px) scale(${scale * aspect}, ${scale})`,
    '--aspect': aspect,
    '--inverse': 1 / aspect,
    '--pixel': Math.min(5, Math.max(0.85, 1 / scale)) + 'px'
  }
})
let drag
function start(e) {
  if (e.button !== 0 || e.target.closest('button')) return
  const p = point(e)
  drag = { x: p.x - camera.value.x, y: p.y - camera.value.y }
  host.value.setPointerCapture(e.pointerId)
}
function move(e) {
  if (!drag || !host.value.hasPointerCapture(e.pointerId)) return
  const p = point(e)
  pan(p.x - drag.x, p.y - drag.y)
}
function locate(id) {
  const item = items.value.find((i) => i.task.id === id)
  if (item) focus(item)
}
defineExpose({ locate, fit })
</script>
<template>
  <section ref="host" class="dg-canvas instance-graph" aria-label="运行依赖图"
    :class="{ small: scale < .7, tiny: scale < .42 }" @pointerdown="start" @pointermove="move"
    @lostpointercapture="drag = null" @wheel.prevent="wheel">
    <div class="dg-world" :style="transform">
      <svg class="wires" aria-hidden="true">
        <defs>
          <marker id="run-arrow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto">
            <path d="M0 0 L10 5 L0 10Z" class="arrow-tip" />
          </marker>
        </defs>
        <g v-for="p in graph.paths" :key="p.key" :class="snapshot.nodes[p.from.task.id].status">
          <path class="wire" :d="p.d" marker-end="url(#run-arrow)" />
        </g>
      </svg>
      <button v-for="item in items" :key="item.key" type="button" class="dg-node task"
        :aria-label="'查看' + item.name + '日志'" :aria-pressed="selected === item.task.id"
        :class="[snapshot.nodes[item.task.id].status, { active: selected === item.task.id }]"
        :style="{ left: item.x+'px', top: item.y+'px', width: item.w+'px', height: item.h+'px' }"
        @focus="($event.target.matches(':focus-visible') && locate(item.task.id))"
        @click="emit('select', item.task.id)">
        <span v-if="snapshot.nodes[item.task.id].status === 'running'" class="node-beam" aria-hidden="true"></span>
        <span class="node-name">
          <TaskIcon v-if="item.task.type" :task="item.task" decorative />
          <i v-else class="fa-solid fa-file-code text-slate-400" aria-hidden="true"></i>
          <b class="truncate">{{ item.name }}</b>
        </span>
        <span class="node-caption truncate">{{ owners.get(item.task.id) || item.task.id }}</span>
        <NodeStatus :item="item" :result="status.get(item.key)" />
      </button>
    </div>
    <div class="controls dg-actions">
      <button type="button" class="op-icon" aria-label="缩小" @click="zoom(scale / 1.2)"><i class="fa-solid fa-minus"></i></button>
      <span>{{ Math.round(scale * 100) }}%</span>
      <button type="button" class="op-icon" aria-label="放大" @click="zoom(scale * 1.2)"><i class="fa-solid fa-plus"></i></button>
      <button type="button" class="op-icon" aria-label="适应画布" @click="fit"><i class="fa-solid fa-expand"></i></button>
    </div>
  </section>
</template>
<style scoped>
.instance-graph .dg-node { cursor: pointer; text-align: left; }
.controls {
  position: absolute;
  bottom: .4rem;
  right: .5rem;
  padding: .15rem .35rem;
  gap: .25rem;
  cursor: default;
  background: #ffffffed;
  border: 1px solid var(--dg-line);
  border-radius: 7px;
  font-size: 11px;
}
</style>
