/**
 * [INPUT]: 画布可视尺寸、工作流或运行实例的投影边界、鼠标位置。
 * [OUTPUT]: 平移缩放、适配可见区域、定位分组与指针坐标换算。收展时保持手动缩放和分组位置。
 * [POS]: 开发视口在本页记忆，实例视口随弹窗销毁。不会将缩放写入任务坐标。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { ref, onMounted, onBeforeUnmount, computed } from 'vue'
import { worldPoint, zoomAt } from './graph.js'
import { project } from '../workspace/session'

const cameras = new Map()
export function bounds(items) {
  if (!items.length) return null
  const x = Math.min(...items.map((i) => i.x)),
    y = Math.min(...items.map((i) => i.y))
  return { x, y, w: Math.max(...items.map((i) => i.x + i.w)) - x, h: Math.max(...items.map((i) => i.y + i.h)) - y }
}
export function useViewport(id, items, remember = true) {
  const key = remember ? project.value.id + '|' + id : null
  const host = ref(),
    camera = ref(cameras.get(key) || { scale: 1, x: 0, y: 0 })
  const size = ref({ w: 0, h: 0 })
  let auto = !cameras.has(key),
    observer
  const scale = computed(() => camera.value.scale)
  const center = () => ({ x: size.value.w / 2, y: size.value.h / 2 })
  const world = (point) => worldPoint(camera.value, point || center())
  function point(e) {
    const box = host.value.getBoundingClientRect()
    return {
      x: ((e.clientX - box.left) * host.value.clientWidth) / box.width,
      y: ((e.clientY - box.top) * host.value.clientHeight) / box.height
    }
  }
  function focus(rect, whole = false) {
    auto = whole
    if (!rect) {
      camera.value = { scale: 1, x: 0, y: 0 }
      return
    }
    const { w, h } = size.value
    const s = Math.max(0.04, Math.min((w - 56) / rect.w, (h - 46) / rect.h, whole ? 1 : 1.05))
    // 全景高度受限时，把两侧空白分给节点名称。文字和端口始终等比。
    const aspect = whole ? Math.max(1, Math.min(1.65, (w - 56) / (rect.w * s), 0.56 / s)) : 1
    camera.value = {
      scale: s,
      aspect,
      x: (w - rect.w * s * aspect) / 2 - rect.x * s * aspect,
      y: (h - rect.h * s) / 2 - rect.y * s
    }
  }
  function fit() {
    focus(bounds(items.value), true)
  }
  function reframe(before, after) {
    if (auto || !after) return fit()
    const { x, y, scale, aspect = 1 } = camera.value
    pan(x + (before.x - after.x) * scale * aspect, y + (before.y - after.y) * scale)
  }
  function zoom(s, p = center()) {
    auto = false
    camera.value = zoomAt(camera.value, s, p)
  }
  function pan(x, y) {
    auto = false
    camera.value = { ...camera.value, x, y }
  }
  function wheel(e) {
    if (e.shiftKey && !e.ctrlKey) pan(camera.value.x - e.deltaY, camera.value.y)
    else zoom(scale.value * Math.exp(-Math.sign(e.deltaY) * 0.14), point(e))
  }
  function resize() {
    if (!host.value?.clientWidth) return
    const next = { w: host.value.clientWidth, h: host.value.clientHeight },
      prev = size.value
    size.value = next
    if (auto) fit()
    else if (prev.w && prev.h) pan(camera.value.x + (next.w - prev.w) / 2, camera.value.y + (next.h - prev.h) / 2)
  }
  onMounted(() => {
    resize()
    observer = new ResizeObserver(resize)
    observer.observe(host.value)
  })
  onBeforeUnmount(() => {
    observer?.disconnect()
    if (!remember) return
    if (!auto) cameras.set(key, camera.value)
    else cameras.delete(key)
  })
  return { host, camera, point, world, scale, fit, focus, reframe, zoom, pan, wheel }
}
