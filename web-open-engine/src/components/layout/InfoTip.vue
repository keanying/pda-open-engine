<!--
[INPUT]: text 提供控件说明。positionTip 与 v-tip 共用方向和箭头定位。
[OUTPUT]: 叹号按钮支持悬停、聚焦、点击固定和 Esc 关闭。
[POS]: 页面和弹窗内的长说明共用 float-tip。窗口缩放时重新定位。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {onBeforeUnmount,ref,useId} from 'vue'
import {positionTip} from '../base/floating'
defineProps({text:String,label:{type:String,default:'查看说明'}})
const button=ref(),bubble=ref(),id=useId()
let pinned=false
function position(){
 positionTip(bubble.value,button.value.getBoundingClientRect())
}
function show(){
 if(!bubble.value.matches(':popover-open'))bubble.value.showPopover()
 position()
 window.addEventListener('resize',position)
 window.addEventListener('scroll',close,true)
 document.addEventListener('keydown',escape,true)
 document.addEventListener('pointerdown',outside,true)
}
function outside(e){if(!button.value.contains(e.target))close()}
function escape(e){
 if(e.key==='Escape'){e.preventDefault();e.stopPropagation();close()}
}
function close(){
 pinned=false
 bubble.value?.hidePopover()
 window.removeEventListener('resize',position)
 window.removeEventListener('scroll',close,true)
 document.removeEventListener('keydown',escape,true)
 document.removeEventListener('pointerdown',outside,true)
}
function toggle(){
 if(pinned)return close()
 pinned=true
 show()
}
onBeforeUnmount(close)
</script>
<template>
 <span class="info-tip inline-flex align-middle font-normal">
  <button ref="button" type="button" class="grid place-items-center w-6 h-6 rounded-full text-slate-400 hover:text-brand-600 focus-visible:text-brand-600"
   :aria-label="label" :aria-describedby="id" @mouseenter="show" @mouseleave="!pinned&&close()" @focus="show" @blur="close" @click.stop="toggle">
   <i aria-hidden="true" class="fa-solid fa-circle-exclamation text-sm"></i>
  </button>
  <span :id="id" ref="bubble" role="tooltip" popover="manual" class="float-tip tip-content">{{text}}</span>
 </span>
</template>
