<!--
[INPUT]: 当前模块分组、模块列表和模块说明。
[OUTPUT]: 顶栏模块切换：白底与页面一致，当前模块显示为深色椭圆胶囊，其他模块为普通文字；切换时胶囊先拉伸再收拢到目标。
[POS]: 仅 App 顶栏使用，桌面端显示；窄屏在抽屉中切换。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,nextTick,onMounted,onUnmounted,ref,watch} from 'vue'
const props=defineProps({group:String,modules:Array,description:Object})
const name=m=>m.badge==='PDA'?'平台入口':m.label
const items={},track=ref(),pill=ref({opacity:0})
const box=badge=>{const el=items[badge];return el&&{left:el.offsetLeft,width:el.offsetWidth}}
const style=({left,width})=>({opacity:1,transform:`translateX(${left}px)`,width:width+'px'})
function place(){const b=box(props.group);pill.value=b?style(b):{opacity:0}}
let timer=0
// 液态切换：先拉伸覆盖起点和终点，再收拢到目标模块
watch(()=>props.group,async(to,from)=>{
 await nextTick()
 const a=box(from),b=box(to)
 clearTimeout(timer)
 if(!a||!b||matchMedia('(prefers-reduced-motion: reduce)').matches)return place()
 const left=Math.min(a.left,b.left)
 pill.value={...style({left,width:Math.max(a.left+a.width,b.left+b.width)-left}),stretch:true}
 timer=setTimeout(place,170)
})
let observer
onMounted(()=>{place();observer=new ResizeObserver(place);observer.observe(track.value)})
onUnmounted(()=>{clearTimeout(timer);observer?.disconnect()})
</script>
<template>
<nav ref="track" class="module-switch" aria-label="模块切换">
 <span class="ms-pill" aria-hidden="true" :style="pill"></span>
 <template v-for="m in modules" :key="m.badge">
  <a v-if="m.page" :ref="el=>items[m.badge]=el" :href="'#/'+m.page" class="ms-item" :class="{on:group===m.badge}" :aria-current="group===m.badge?'page':undefined"
   :title="name(m)+' · '+description[m.badge]" :aria-label="name(m)">{{m.badge}}</a>
  <span v-else class="ms-item off" aria-disabled="true" :title="name(m)+' · '+description[m.badge]" :aria-label="name(m)+'（首版预留）'">{{m.badge}}</span>
 </template>
</nav>
</template>
