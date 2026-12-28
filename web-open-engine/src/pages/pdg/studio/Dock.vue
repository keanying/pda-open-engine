<!--
[INPUT]: 侧栏名称、方向、初始开合、折叠偏好键及内容插槽。
[OUTPUT]: 点击底部按钮收展。窄窗口只改变参数栏的占位方式。
[POS]: 开发目录和参数面板共用。保留插槽内输入及滚动位置。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ref } from 'vue'
const props = defineProps({
  title: String,
  icon: String,
  preference: String,
  right: Boolean,
  initiallyOpen: Boolean
})
const saved = localStorage.getItem(props.preference)
const expanded = ref(saved === null ? props.initiallyOpen : saved === '1')
function toggle() {
  expanded.value = !expanded.value
  localStorage.setItem(props.preference, expanded.value ? '1' : '0')
}
</script>
<template>
  <aside class="dg-dock" :class="{ right, expanded }" :aria-label="title">
    <div class="dock-inner panel dg-stack">
      <div v-show="expanded" class="dg-stack flex-1"><slot /></div>
      <button v-if="!expanded" class="dock-label" :aria-label="'打开' + title" @click="toggle">
        <i class="fa-solid" :class="icon"></i><span>{{ title }}</span
        ><slot name="badge" />
      </button>
      <button
        class="dock-toggle"
        :aria-expanded="expanded"
        :aria-label="(expanded ? '收起' : '展开') + title"
        v-tip="{ text: (expanded ? '收起' : '展开') + title, place: right ? 'left' : 'right' }"
        @click="toggle"
      >
        <i class="fa-solid" :class="right === expanded ? 'fa-angles-right' : 'fa-angles-left'"></i>
        <span v-if="expanded">收起</span>
      </button>
    </div>
  </aside>
</template>
<style scoped>
.dg-dock {
  position: relative;
  flex: none;
  width: 2.15rem;
  min-height: 0;
  max-height: none;
  height: 100%;
}
.dg-dock.expanded {
  width: clamp(13rem, 15vw, 18rem);
}
.dg-dock.right.expanded {
  width: clamp(20rem, 23vw, 26rem);
}
.dock-inner {
  height: 100%;
  padding: 0.35rem 0.22rem !important;
  gap: 0.55rem;
  font-size: max(11px, 0.84rem);
}
.expanded .dock-inner {
  padding: 0.65rem !important;
}
.dock-label,
.dock-toggle {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
  color: #53637c;
  border-radius: 7px;
}
.dock-label {
  flex: 1;
  flex-direction: column;
  justify-content: flex-start;
  padding-top: 0.55rem;
}
.dock-label span {
  writing-mode: vertical-lr;
  letter-spacing: 0.12em;
}
.dock-toggle {
  background: #f1f4fa;
  height: 2rem;
  flex: none;
}
.dock-toggle:hover,
.dock-label:hover {
  color: var(--dg-accent);
  background: #edefff;
}
@container (max-width: 970px) {
  .dg-dock.expanded {
    width: clamp(152px, 19cqw, 180px);
  }
  .dg-dock.right.expanded {
    width: clamp(232px, 29cqw, 270px);
  }
  .expanded .dock-inner {
    padding: 7px !important;
  }
}
@container (max-width: 755px) {
  .dg-dock.right.expanded {
    width: 2.15rem;
  }
  .right.expanded .dock-inner {
    position: absolute;
    inset: 0 0 0 auto;
    width: min(22rem, 68cqw);
    z-index: 14;
    box-shadow: 0 8px 28px #1e293b22;
  }
}
</style>
