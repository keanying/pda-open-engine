<!--
[INPUT]: disabled、active（当前选中，显示勾）、hint（禁用原因，悬停提示）；默认插槽为选项内容。
[OUTPUT]: 下拉 / 右键菜单的选项：点击抛出 click 并收起所在菜单；禁用时置灰不可点。
[POS]: Dropdown 与 ContextMenu 的子项。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {inject} from 'vue'
const props=defineProps({disabled:Boolean,active:Boolean,hint:String})
const emit=defineEmits(['click'])
const dd=inject('dropdown',null)
function pick(e){if(props.disabled)return;emit('click',e);dd?.close()}
</script>
<template>
<button type="button" class="dd-item" role="menuitem" :class="{on:active}" :aria-disabled="disabled||undefined" :title="disabled?hint:undefined" @click.stop="pick">
 <span class="min-w-0 flex-1 inline-flex items-center gap-[9px]"><slot/></span><i v-if="active" aria-hidden="true" class="fa-solid fa-check text-10 text-brand-500"></i>
</button>
</template>
