<!--
[INPUT]: open(x,y) 提供鼠标位置。默认插槽提供 DropdownItem 和 DropdownDivider。
[OUTPUT]: positionPopup 根据可用空间选择展开方向。滚动菜单外部、点选项、点外部或按 Esc 收起。
[POS]: 数据领域等文件夹树的右键菜单（更名、删除、移动）。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,provide,onMounted,onUnmounted,nextTick} from 'vue'
import {positionPopup} from './floating'
const pos=ref(null),menu=ref()
const close=()=>pos.value=null
provide('dropdown',{close})
function position(){
 if(!pos.value||!menu.value)return
 const {x,y}=pos.value
 positionPopup(menu.value,{left:x,right:x,top:y,bottom:y},{gap:0})
}
async function open(x,y){
 pos.value={x,y}
 await nextTick()
 position()
 menu.value?.querySelector('.dd-item:not([aria-disabled=true])')?.focus({preventScroll:true})
}
const outside=e=>{if(pos.value&&!menu.value?.contains(e.target))close()}
const esc=e=>{if(e.key==='Escape')close()}
onMounted(()=>{
 document.addEventListener('pointerdown',outside,true)
 window.addEventListener('scroll',outside,true)
 window.addEventListener('resize',position)
 window.addEventListener('keydown',esc)
})
onUnmounted(()=>{
 document.removeEventListener('pointerdown',outside,true)
 window.removeEventListener('scroll',outside,true)
 window.removeEventListener('resize',position)
 window.removeEventListener('keydown',esc)
})
defineExpose({open,close})
</script>
<template>
<Teleport to="body">
 <div v-if="pos" ref="menu" class="dd-menu" role="menu" @click.stop @contextmenu.prevent><slot/></div>
</Teleport>
</template>
