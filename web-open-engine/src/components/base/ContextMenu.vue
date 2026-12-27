<!--
[INPUT]: 打开位置（open(x,y)）、默认插槽（DropdownItem / DropdownDivider）。
[OUTPUT]: 右键菜单：在鼠标位置弹出与 Dropdown 同款浮层，靠边时自动收回视口内；点选项、点外部、滚动或按 Esc 收起。
[POS]: 数据领域等文件夹树的右键菜单（更名、删除、移动）。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,provide,onMounted,onUnmounted,nextTick} from 'vue'
const pos=ref(null),menu=ref()
const close=()=>pos.value=null
provide('dropdown',{close})
async function open(x,y){
 pos.value={x,y};await nextTick()
 const r=menu.value.getBoundingClientRect()
 pos.value={x:Math.min(x,innerWidth-r.width-8),y:Math.min(y,innerHeight-r.height-8)}
 menu.value.querySelector('.dd-item:not([aria-disabled=true])')?.focus()
}
const outside=e=>{if(pos.value&&!menu.value?.contains(e.target))close()}
const esc=e=>{if(e.key==='Escape')close()}
onMounted(()=>{document.addEventListener('pointerdown',outside,true);addEventListener('scroll',close,true);addEventListener('keydown',esc)})
onUnmounted(()=>{document.removeEventListener('pointerdown',outside,true);removeEventListener('scroll',close,true);removeEventListener('keydown',esc)})
defineExpose({open,close})
</script>
<template>
<Teleport to="body">
 <div v-if="pos" ref="menu" class="dd-menu !fixed" :style="{left:pos.x+'px',top:pos.y+'px'}" role="menu" @click.stop @contextmenu.prevent><slot/></div>
</Teleport>
</template>
