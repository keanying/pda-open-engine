<!--
[INPUT]: tag 指定触发器，placement 指定对齐方式，closeOnLeave 启用鼠标移出收起。label 和默认插槽提供触发器内容和菜单项。
[OUTPUT]: 点击展开菜单，点选项、点外部或按 Esc 收起。方向键移动焦点。可选的移出收起只响应鼠标。
[POS]: 数据资产筛选等下拉选择共用；右键菜单 ContextMenu 复用同一套浮层样式（.dd-menu / .dd-item）。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,provide,onMounted,onUnmounted,nextTick} from 'vue'
const props=defineProps({tag:{type:[String,Object],default:'button'},placement:{type:String,default:'bottom-start'},disabled:Boolean,closeOnLeave:Boolean})
const open=ref(false),root=ref(),menu=ref()
const close=()=>open.value=false
function onLeave(event){
 if(props.closeOnLeave&&event.pointerType==='mouse')close()
}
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
<div ref="root" class="dd relative inline-flex" @keydown="keys" @pointerleave="onLeave" @click.stop>
 <component :is="tag" type="button" class="dd-trigger" :class="{'minor':tag==='button'}" :disabled="disabled" aria-haspopup="menu" :aria-expanded="open" @click="toggle">
  <slot name="label"/><i aria-hidden="true" class="fa-solid fa-chevron-down text-10 opacity-60 transition-transform" :class="{'rotate-180':open}"></i>
 </component>
 <!-- 填补触发器和菜单间的 4px 空隙，慢速移入菜单也不会误收起。 -->
 <span v-if="open&&closeOnLeave" aria-hidden="true" class="absolute inset-x-0 top-full h-[4px] z-[60]"></span>
 <Transition name="dd">
  <div v-if="open" ref="menu" class="dd-menu" :class="placement==='bottom-end'?'right-0':'left-0'" role="menu"><slot/></div>
 </Transition>
</div>
</template>
