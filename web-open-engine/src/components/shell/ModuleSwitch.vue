<!--
[INPUT]: 当前模块、可用模块列表与 v-tip 操作提示。
[OUTPUT]: 选中模块展开为图标和模块代码。悬停或键盘聚焦时显示模块名。
[POS]: 仅 App 顶栏使用，桌面端显示；窄屏在抽屉中切换。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed} from 'vue'
const props=defineProps({group:String,modules:Array,description:Object})
const icons={PDA:'fa-cubes-stacked',PDT:'fa-tags',PDQ:'fa-magnifying-glass-chart',PDD:'fa-plug',PDS:'fa-shield-halved',PDK:'fa-book'}
const list=computed(()=>props.modules.filter(m=>m.page))
</script>
<template>
<nav class="module-switch" aria-label="模块切换">
 <a v-for="m in list" :key="m.badge" :href="'#/'+m.page" class="ms-btn" :class="{on:group===m.badge}" :aria-current="group===m.badge?'page':undefined"
  v-tip="m.label" :aria-label="m.badge+' '+m.label">
  <i aria-hidden="true" class="fa-solid ms-icon" :class="icons[m.badge]||'fa-circle'"></i>
  <span class="ms-code" aria-hidden="true">{{m.badge}}</span>
 </a>
</nav>
</template>
