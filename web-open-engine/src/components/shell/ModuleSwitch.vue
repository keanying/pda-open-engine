<!--
[INPUT]: 当前模块分组、模块列表和模块说明。
[OUTPUT]: 液态胶囊模块切换：白底分组与页面一致，选中模块分离成靛蓝椭圆，以液态颈部相连，切换时液态分合；只列已启用模块。
[POS]: 仅 App 顶栏使用，桌面端显示；窄屏在抽屉中切换。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed} from 'vue'
const props=defineProps({group:String,modules:Array,description:Object})
const name=m=>m.badge==='PDA'?'平台入口':m.label
const list=computed(()=>props.modules.filter(m=>m.page))
const at=computed(()=>list.value.findIndex(m=>m.badge===props.group))
// 每个模块是独立形状：与选中模块相邻或位于两端时圆角收口，其余与邻居拼接成一条胶囊
const shape=i=>{
 const last=list.value.length-1,on=i===at.value
 return {on,l:on||i===0||i-1===at.value,r:on||i===last||i+1===at.value}
}
</script>
<template>
<nav class="module-switch" aria-label="模块切换">
 <div class="ms-goo">
 <svg aria-hidden="true" width="0" height="0" class="absolute"><defs><filter id="module-goo">
  <feGaussianBlur in="SourceGraphic" stdDeviation="7" result="blur"/>
  <feColorMatrix in="blur" mode="matrix" values="1 0 0 0 0  0 1 0 0 0  0 0 1 0 0  0 0 0 26 -11" result="goo"/>
  <feFlood flood-color="#fff"/>
  <feComposite in2="goo" operator="in" result="neck"/>
  <feMerge><feMergeNode in="neck"/><feMergeNode in="SourceGraphic"/></feMerge>
 </filter></defs></svg>
 <template v-for="(m,i) in list" :key="m.badge">
  <a :href="'#/'+m.page" class="ms-seg" :class="shape(i)" :aria-current="group===m.badge?'page':undefined"
   :title="name(m)+' · '+description[m.badge]" :aria-label="name(m)"><span>{{m.badge}}</span></a>
 </template>
 </div>
</nav>
</template>
