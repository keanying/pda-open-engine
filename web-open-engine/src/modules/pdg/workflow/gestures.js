/**
 * [INPUT]: 画布只读状态、当前节点投影、视口、选中节点和提交回调。
 * [OUTPUT]: 点选、框选、连线。拖动节点和平移画布时保留选区。只读时允许选择。
 * [POS]: 每次拖动只产生一次可撤销操作。中途取消不改变工作流。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { ref, shallowRef, computed, onScopeDispose } from 'vue'
import { connectionPairs } from './graph.js'
import { portPoint } from './links.js'
import { moveNodes } from './viewGraph.js'

export function useGestures(props, view, graph, edit) {
  const selection = shallowRef(new Set()),
    edge = shallowRef(),
    mode = ref('move'),
    source = ref('')
  const delta = shallowRef(),
    marquee = shallowRef(),
    line = ref(''),
    moving = ref(false)
  let gesture = null
  const world = (e) => view.world(view.point(e))
  const linkHint = computed(() => (mode.value === 'link' ? (source.value ? '选择下游节点' : '选择上游节点') : ''))
  function clear() {
    selection.value = new Set()
    source.value = ''
    edge.value = null
  }
  function select(ids, extend = false) {
    const next = new Set(extend ? selection.value : [])
    const remove = extend && ids.every((id) => next.has(id))
    for (const id of ids)
      if (remove) next.delete(id)
      else next.add(id)
    selection.value = next
    edge.value = null
  }
  function tool(name) {
    cancel()
    clear()
    mode.value = name
  }
  function link(a, b) {
    if (!a || !b) return
    edit((f) => f.edges.push(...connectionPairs(f, a, b)))
    source.value = ''
    selection.value = new Set()
  }
  function begin(e, kind, { from, onClick } = {}) {
    gesture = {
      kind,
      from,
      origin: view.point(e),
      base: view.camera.value,
      initial: selection.value,
      onClick
    }
    window.addEventListener('pointermove', move)
    window.addEventListener('pointerup', end)
    window.addEventListener('pointercancel', cancel)
    window.addEventListener('blur', cancel)
  }
  function blank(e) {
    if (e.button === 2) return
    if (e.button === 0 && (mode.value === 'select' || e.shiftKey)) {
      if (!e.ctrlKey && !e.metaKey) clear()
      begin(e, 'select')
    } else begin(e, 'pan', { onClick: clear })
  }
  function node(e, item) {
    if (e.button !== 0) return
    if (!props.readonly && mode.value === 'link' && !item.frame) {
      if (source.value) link(source.value, item.key)
      else {
        source.value = item.key
        select(item.ids)
      }
      return
    }
    // 按下时可以扩选。缩小或取消选区要等松开时确认是单击。
    const extend = e.ctrlKey || e.metaKey || e.shiftKey
    const selected = item.ids.every((id) => selection.value.has(id))
    const pick = () => select(item.ids, extend)
    if (!selected) pick()
    begin(e, 'drag', { onClick: selected ? pick : undefined })
  }
  function port(e, item) {
    if (e.button !== 0) return
    clear()
    source.value = item.key
    select(item.ids)
    begin(e, 'link', { from: item })
  }
  function move(e) {
    if (!gesture) return
    const { origin, base, kind, from } = gesture
    const pos = view.point(e),
      dx = pos.x - origin.x,
      dy = pos.y - origin.y
    if (!moving.value && Math.abs(dx) + Math.abs(dy) < 3) return
    moving.value = true
    if (kind === 'pan') view.pan(base.x + dx, base.y + dy)
    if (kind === 'drag' && !props.readonly) {
      delta.value = { x: dx / (base.scale * (base.aspect || 1)), y: dy / base.scale }
    }
    if (kind === 'select') {
      const a = view.world(origin),
        b = world(e)
      marquee.value = {
        x: Math.min(a.x, b.x),
        y: Math.min(a.y, b.y),
        w: Math.abs(a.x - b.x),
        h: Math.abs(a.y - b.y)
      }
    }
    if (kind === 'link') {
      const p = portPoint(props.flow, from, 'out'),
        q = world(e)
      line.value = 'M' + p.x + ',' + p.y + ' L' + q.x + ',' + q.y
    }
  }
  function end(e) {
    if (!gesture) return
    const { kind, from, onClick, initial } = gesture
    if (!moving.value) onClick?.()
    const offset = delta.value
    if (offset) edit((f) => moveNodes(f, initial, offset))
    if (kind === 'link') {
      const dest = document.elementFromPoint(e.clientX, e.clientY)?.closest('[data-port-node]')?.dataset.portNode
      if (dest && dest !== from.key) link(from.key, dest)
      else if (!moving.value) {
        mode.value = 'link'
        source.value = from.key
      } else source.value = ''
    }
    if (marquee.value) {
      const r = marquee.value
      const picked = new Set(initial)
      for (const i of graph.value.items) {
        if (i.x < r.x + r.w && i.x + i.w > r.x && i.y < r.y + r.h && i.y + i.h > r.y)
          for (const id of i.ids) picked.add(id)
      }
      selection.value = picked
    }
    cancel()
  }
  function cancel() {
    window.removeEventListener('pointermove', move)
    window.removeEventListener('pointerup', end)
    window.removeEventListener('pointercancel', cancel)
    window.removeEventListener('blur', cancel)
    gesture = null
    moving.value = false
    marquee.value = null
    line.value = ''
    delta.value = null
  }
  onScopeDispose(cancel)
  return {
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
  }
}
