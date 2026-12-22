<!--
[INPUT]: 当前模块分组、模块列表和模块说明。
[OUTPUT]: 深色液态胶囊模块切换：圆形入口、模块代码胶囊、预留模块胶囊，高亮块滑动到当前模块。
[POS]: 仅 App 顶栏使用，桌面端显示；窄屏在抽屉中切换。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,nextTick,onMounted,onUnmounted,ref,watch} from 'vue'
const props=defineProps({group:String,modules:Array,description:Object})
const name=m=>m.badge==='PDA'?'平台入口':m.label
const active=computed(()=>props.modules.filter(m=>m.page))
const reserved=computed(()=>props.modules.filter(m=>!m.page))
const items={},track=ref(),pill=ref({opacity:0})
function place(){
 const el=items[props.group]
 if(!el){pill.value={...pill.value,opacity:0};return}
 pill.value={opacity:1,transform:`translateX(${el.offsetLeft}px)`,width:el.offsetWidth+'px'}
}
const index=computed(()=>active.value.findIndex(m=>m.badge===props.group))
let observer
watch(()=>props.group,()=>nextTick(place))
onMounted(()=>{place();observer=new ResizeObserver(place);observer.observe(track.value)})
onUnmounted(()=>observer?.disconnect())
</script>
<template>
<nav class="module-switch" aria-label="模块切换">
 <svg aria-hidden="true" width="0" height="0" class="absolute"><defs><filter id="module-goo">
  <feGaussianBlur in="SourceGraphic" stdDeviation="7" result="blur"/>
  <feColorMatrix in="blur" mode="matrix" values="1 0 0 0 0  0 1 0 0 0  0 0 1 0 0  0 0 0 26 -11" result="goo"/>
  <feComposite in="SourceGraphic" in2="goo" operator="atop"/>
 </filter></defs></svg>
 <a href="#/home" class="ms-dot" title="数据平台引擎 · 平台入口" aria-label="数据平台引擎首页"><i aria-hidden="true" class="fa-solid fa-cubes-stacked"></i></a>
 <div class="ms-cap">
  <div ref="track" class="ms-inner">
   <span class="ms-pill" aria-hidden="true" :style="pill"></span>
   <template v-for="(m,i) in active" :key="m.badge">
    <span v-if="i" class="ms-sep" :class="{hide:i===index||i-1===index}" aria-hidden="true"></span>
    <a :ref="el=>items[m.badge]=el" :href="'#/'+m.page" class="ms-item" :class="{on:group===m.badge}" :aria-current="group===m.badge?'page':undefined"
     :title="name(m)+' · '+description[m.badge]" :aria-label="name(m)">{{m.badge}}</a>
   </template>
  </div>
 </div>
 <div v-if="reserved.length" class="ms-cap">
  <div class="ms-inner">
   <span v-for="m in reserved" :key="m.badge" class="ms-item off" aria-disabled="true" :title="name(m)+' · '+description[m.badge]" :aria-label="name(m)+'（首版预留）'"><i aria-hidden="true" class="fa-solid fa-lock text-[0.6rem] mr-1.5"></i>{{m.badge}}</span>
  </div>
 </div>
</nav>
</template>
