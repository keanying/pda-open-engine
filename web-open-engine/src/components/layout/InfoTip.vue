<!--
[INPUT]: text 提供控件说明。positionPopup 计算可用空间。
[OUTPUT]: 叹号按钮支持悬停、聚焦、点击和 Esc 关闭。
[POS]: 在浏览器顶层显示提示，随视口重新定位。宽度约束确保气泡在边界内换行。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {onBeforeUnmount,ref,useId} from 'vue'
import {positionPopup} from '../base/floating'
defineProps({text:String,label:{type:String,default:'查看说明'}})
const button=ref(),bubble=ref(),id=useId()
let pinned=false
function position(){
 positionPopup(bubble.value,button.value.getBoundingClientRect(),{gap:8})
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
  <span :id="id" ref="bubble" role="tooltip" popover="manual" class="tip-content">{{text}}</span>
 </span>
</template>
<style scoped>
.tip-content{position:fixed;inset:auto;margin:0;padding:8px 12px;border:0;border-radius:7px;width:max-content;max-width:min(320px,calc(100vw - 16px));max-height:calc(100dvh - 16px);background:#20283a;color:#fff;font-size:12px;line-height:1.65;white-space:normal;overflow-wrap:anywhere;box-shadow:0 4px 14px #17223e22;pointer-events:none}
</style>
