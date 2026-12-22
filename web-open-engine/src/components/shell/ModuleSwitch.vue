<!--
[INPUT]: 当前模块分组、模块列表和模块说明。
[OUTPUT]: 深色液态胶囊模块切换：未选中模块连成分组胶囊，选中模块分离成独立椭圆，二者以液态颈部相连，切换时液态分合。
[POS]: 仅 App 顶栏使用，桌面端显示；窄屏在抽屉中切换。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed} from 'vue'
const props=defineProps({group:String,modules:Array,description:Object})
const name=m=>m.badge==='PDA'?'平台入口':m.label
const at=computed(()=>props.modules.findIndex(m=>m.badge===props.group))
// 每个模块是独立形状：与选中模块相邻或位于两端时圆角收口，其余与邻居拼接成一条胶囊
const shape=i=>{
 const last=props.modules.length-1,on=i===at.value
 return {on,off:!props.modules[i].page,l:on||i===0||i-1===at.value,r:on||i===last||i+1===at.value}
}
</script>
<template>
<nav class="module-switch" aria-label="模块切换">
 <svg aria-hidden="true" width="0" height="0" class="absolute"><defs><filter id="module-goo">
  <feGaussianBlur in="SourceGraphic" stdDeviation="7" result="blur"/>
  <feColorMatrix in="blur" mode="matrix" values="1 0 0 0 0  0 1 0 0 0  0 0 1 0 0  0 0 0 26 -11" result="goo"/>
  <feComposite in="SourceGraphic" in2="goo" operator="atop"/>
 </filter></defs></svg>
 <a href="#/home" class="ms-dot" title="数据平台引擎 · 平台入口" aria-label="数据平台引擎首页"><i aria-hidden="true" class="fa-solid fa-cubes-stacked"></i></a>
 <template v-for="(m,i) in modules" :key="m.badge">
  <a v-if="m.page" :href="'#/'+m.page" class="ms-seg" :class="shape(i)" :aria-current="group===m.badge?'page':undefined"
   :title="name(m)+' · '+description[m.badge]" :aria-label="name(m)"><span>{{m.badge}}</span></a>
  <span v-else class="ms-seg" :class="shape(i)" aria-disabled="true" :title="name(m)+' · '+description[m.badge]" :aria-label="name(m)+'（首版预留）'"><span><i aria-hidden="true" class="fa-solid fa-lock text-[0.6rem] mr-1.5"></i>{{m.badge}}</span></span>
 </template>
</nav>
</template>
