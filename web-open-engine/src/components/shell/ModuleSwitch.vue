<!--
[INPUT]: 当前模块分组、模块列表和模块说明。
[OUTPUT]: 浅色图标条模块切换：已启用模块为圆形图标按钮，选中模块展开成「图标 + 模块代码」靛蓝胶囊，切换时平滑伸缩。
[POS]: 仅 App 顶栏使用，桌面端显示；窄屏在抽屉中切换。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed} from 'vue'
const props=defineProps({group:String,modules:Array,description:Object})
const icons={PDA:'fa-cubes-stacked',PDT:'fa-tags',PDQ:'fa-magnifying-glass-chart',PDD:'fa-plug',PDS:'fa-shield-halved',PDK:'fa-book'}
const name=m=>m.badge==='PDA'?'平台入口':m.label
const list=computed(()=>props.modules.filter(m=>m.page))
</script>
<template>
<nav class="module-switch" aria-label="模块切换">
 <a v-for="m in list" :key="m.badge" :href="'#/'+m.page" class="ms-btn" :class="{on:group===m.badge}" :aria-current="group===m.badge?'page':undefined"
  :title="m.badge+' · '+name(m)+' · '+description[m.badge]" :aria-label="m.badge+' '+name(m)">
  <i aria-hidden="true" class="fa-solid ms-icon" :class="icons[m.badge]||'fa-circle'"></i>
  <span class="ms-code" aria-hidden="true">{{m.badge}}</span>
 </a>
</nav>
</template>
