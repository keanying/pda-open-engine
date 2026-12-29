<!--
[INPUT]: 触发元素、对齐方向和浮层内容。floating.js 计算视口内的位置。
[OUTPUT]: 在当前对话框或页面顶层展示浮层。定位后发出 ready，外部交互发出 close。
[POS]: 选择器和健康卡片共用。调用方决定何时打开、选择及恢复焦点。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { onMounted, onBeforeUnmount, ref } from 'vue'
import { positionPopup } from './floating'

defineOptions({ inheritAttrs: false })
const props = defineProps({
  anchor: { type: HTMLElement, required: true },
  placement: { type: String, default: 'bottom-start' },
  matchWidth: Boolean
})
const emit = defineEmits(['ready', 'close'])
const panel = ref()
const dialog = props.anchor.closest('dialog[open]')
const inside = (target) => props.anchor.contains(target) || panel.value?.contains(target)
let lastBox
function position() {
  if (!props.anchor.isConnected || !props.anchor.getClientRects().length) return emit('close')
  const box = props.anchor.getBoundingClientRect()
  lastBox = box
  if (props.matchWidth) panel.value.style.setProperty('--trigger-width', box.width + 'px')
  positionPopup(panel.value, box, { placement: props.placement })
}
function outside(event) {
  if (!inside(event.target)) emit('close')
}
function scroll(event) {
  // 聚焦屏外控件时浏览器先滚动再派发 scroll，锚点已在新位置。
  if (!lastBox || !event.target.contains?.(props.anchor)) return
  const box = props.anchor.getBoundingClientRect()
  if (box.top !== lastBox.top || box.left !== lastBox.left) emit('close')
}
function escape(event) {
  if (event.key !== 'Escape') return
  event.preventDefault()
  event.stopPropagation()
  emit('close', true)
}

const controller = new AbortController()
const listen = { capture: true, signal: controller.signal }
const observer = new ResizeObserver(position)
onMounted(() => {
  panel.value.showPopover?.()
  position()
  observer.observe(props.anchor)
  observer.observe(panel.value)
  document.addEventListener('pointerdown', outside, listen)
  document.addEventListener('focusin', outside, listen)
  document.addEventListener('keydown', escape, listen)
  window.addEventListener('scroll', scroll, listen)
  window.addEventListener('resize', position, listen)
  dialog?.addEventListener('close', () => emit('close'), listen)
  emit('ready')
})
onBeforeUnmount(() => {
  controller.abort()
  observer.disconnect()
})
</script>

<template>
  <Teleport :to="dialog || 'body'">
    <div ref="panel" class="popup-panel anchored-panel" popover="manual" v-bind="$attrs" @click.stop>
      <slot />
    </div>
  </Teleport>
</template>

<style>
.anchored-panel {
  position: fixed;
  inset: auto;
  margin: 0;
  z-index: 80;
  max-width: calc(100vw - 16px);
  overflow: auto;
  color: #1c1f23;
  font-size: max(12px, 0.875rem);
  line-height: 1.5;
}
</style>
