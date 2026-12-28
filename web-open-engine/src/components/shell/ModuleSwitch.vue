<!--
[INPUT]: 当前模块、可用模块列表、ModuleIcon 与 v-tip 操作提示。
[OUTPUT]: 选中模块展开为图标和模块代码。悬停或键盘聚焦时显示模块名。
[POS]: 仅 App 顶栏使用，桌面端显示；窄屏在抽屉中切换。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed} from 'vue'
import ModuleIcon from './ModuleIcon.vue'
const props=defineProps({group:String,modules:Array,description:Object})
const list=computed(()=>props.modules.filter(m=>m.page))
</script>
<template>
<nav class="module-switch" aria-label="模块切换">
 <a v-for="m in list" :key="m.badge" :href="'#/'+m.page" class="ms-btn" :class="{on:group===m.badge}" :aria-current="group===m.badge?'page':undefined"
  v-tip="m.label" :aria-label="m.badge+' '+m.label">
  <ModuleIcon class="ms-icon" :badge="m.badge"/>
  <span class="ms-code" aria-hidden="true">{{m.badge}}</span>
 </a>
</nav>
</template>
