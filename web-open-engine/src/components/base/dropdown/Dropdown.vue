<!--
[INPUT]: tag（触发器：组件或标签名，默认 button）、placement（bottom-start / bottom-end）、label 插槽（触发器文字）、默认插槽（DropdownItem / DropdownDivider）。
[OUTPUT]: 下拉菜单：点击触发器展开浅色浮层，点选项、点外部或按 Esc 收起；方向键在选项间移动。用法与设计参考一致：<Dropdown :tag="Button"><template #label>…</template><DropdownItem>…</DropdownItem></Dropdown>。
[POS]: 数据资产筛选等下拉选择共用；右键菜单 ContextMenu 复用同一套浮层样式（.dd-menu / .dd-item）。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,provide,onMounted,onUnmounted,nextTick} from 'vue'
const props=defineProps({tag:{type:[String,Object],default:'button'},placement:{type:String,default:'bottom-start'},disabled:Boolean})
const open=ref(false),root=ref(),menu=ref()
const close=()=>open.value=false
async function toggle(){if(props.disabled)return;open.value=!open.value;if(open.value){await nextTick();menu.value?.querySelector('.dd-item:not([aria-disabled=true])')?.focus()}}
provide('dropdown',{close})
const outside=e=>{if(open.value&&!root.value?.contains(e.target))close()}
function keys(e){
 if(!open.value)return
 if(e.key==='Escape'){close();root.value?.querySelector('.dd-trigger')?.focus();return}
 if(!['ArrowDown','ArrowUp'].includes(e.key))return
 e.preventDefault()
 const items=[...menu.value.querySelectorAll('.dd-item:not([aria-disabled=true])')],i=items.indexOf(document.activeElement)
 items[(i+(e.key==='ArrowDown'?1:-1)+items.length)%items.length]?.focus()
}
onMounted(()=>document.addEventListener('pointerdown',outside,true))
onUnmounted(()=>document.removeEventListener('pointerdown',outside,true))
defineExpose({close})
</script>
<template>
<div ref="root" class="dd relative inline-flex" @keydown="keys" @click.stop>
 <component :is="tag" type="button" class="dd-trigger" :class="{'minor':tag==='button'}" :disabled="disabled" aria-haspopup="menu" :aria-expanded="open" @click="toggle">
  <slot name="label"/><i aria-hidden="true" class="fa-solid fa-chevron-down text-10 opacity-60 transition-transform" :class="{'rotate-180':open}"></i>
 </component>
 <Transition name="dd">
  <div v-if="open" ref="menu" class="dd-menu" :class="placement==='bottom-end'?'right-0':'left-0'" role="menu"><slot/></div>
 </Transition>
</div>
</template>
