<!--
[INPUT]: tag 和 label 指定触发器。placement 指定对齐方式。默认插槽提供菜单项。
[OUTPUT]: 点击展开，方向键切换。点选项、移出焦点或按 Esc 收起。closeOnLeave 启用鼠标移出收起。
[POS]: 筛选和新建入口共用。positionPopup 定位顶层菜单。dd-menu 提供统一动效。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,provide,onMounted,onUnmounted,nextTick} from 'vue'
import {positionPopup} from '../floating'
const props=defineProps({tag:{type:[String,Object],default:'button'},placement:{type:String,default:'bottom-start'},disabled:Boolean,closeOnLeave:Boolean})
const open=ref(false),root=ref(),menu=ref(),upward=ref(false)
const close=()=>open.value=false
function onLeave(event){
 if(props.closeOnLeave&&event.pointerType==='mouse')close()
}
function position(){
 if(!open.value||!menu.value)return
 upward.value=positionPopup(menu.value,root.value.getBoundingClientRect(),{placement:props.placement})
}
async function toggle(){
 if(props.disabled)return
 if(open.value)return close()
 open.value=true
 await nextTick()
 if(!menu.value)return
 menu.value.showPopover()
 position()
 menu.value.querySelector('.dd-item:not([aria-disabled=true])')?.focus({preventScroll:true})
}
provide('dropdown',{close})
const outside=e=>{if(open.value&&!root.value?.contains(e.target))close()}
function blur(e){if(e.relatedTarget&&!root.value.contains(e.relatedTarget))close()}
function keys(e){
 if(!open.value)return
 if(e.key==='Escape'){e.preventDefault();close();root.value?.querySelector('.dd-trigger')?.focus();return}
 if(!['ArrowDown','ArrowUp'].includes(e.key))return
 e.preventDefault()
 const items=[...menu.value.querySelectorAll('.dd-item:not([aria-disabled=true])')],i=items.indexOf(document.activeElement)
 items[(i+(e.key==='ArrowDown'?1:-1)+items.length)%items.length]?.focus()
}
function onScroll(e){if(open.value&&!menu.value?.contains(e.target))close()}
onMounted(()=>{
 document.addEventListener('pointerdown',outside,true)
 window.addEventListener('resize',position)
 window.addEventListener('scroll',onScroll,true)
})
onUnmounted(()=>{
 document.removeEventListener('pointerdown',outside,true)
 window.removeEventListener('resize',position)
 window.removeEventListener('scroll',onScroll,true)
})
defineExpose({close})
</script>
<template>
<div ref="root" class="dd relative inline-flex" @focusout="blur" @keydown="keys" @pointerleave="onLeave" @click.stop>
 <component :is="tag" type="button" class="dd-trigger" :class="{'minor':tag==='button'}" :disabled="disabled" aria-haspopup="menu" :aria-expanded="open" @click="toggle">
  <slot name="label"/><i aria-hidden="true" class="fa-solid fa-chevron-down text-10 opacity-60 transition-transform" :class="{'rotate-180':open}"></i>
 </component>
 <!-- 填补触发器和菜单间的 4px 空隙，慢速移入菜单也不会误收起。 -->
 <span v-if="open&&closeOnLeave" aria-hidden="true" class="absolute inset-x-0 h-[4px] z-[60]" :class="upward?'bottom-full':'top-full'"></span>
 <div v-if="open" ref="menu" class="dd-menu" popover="manual" role="menu"><slot/></div>
</div>
</template>
