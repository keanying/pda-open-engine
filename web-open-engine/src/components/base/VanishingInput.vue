<!--
[INPUT]: placeholders 提供轮换提示。multiline 启用多行发送。live 嵌入表单实时筛选。v-model 可保留未提交的文本。
[OUTPUT]: submit 返回去掉两端空白的文本。focus() 聚焦输入框。实时筛选提供清空按钮，普通单行搜索提交时播放消散动效。
[POS]: 顶栏搜索、资产筛选和 PDQ 的 AI小数共用。仅顶栏显示 Ctrl K。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,onMounted,onUnmounted,ref} from 'vue'
// kbd：是否显示 Ctrl K 提示（只有顶栏全局搜索绑定了快捷键）
const props=defineProps({
 placeholders:{type:Array,default:()=>['搜索']},
 label:{type:String,default:'搜索'},
 live:Boolean,
 kbd:Boolean,
 multiline:Boolean
})
const emit=defineEmits(['submit'])
const text=defineModel({type:String,default:''})
const index=ref(0),vanishing=ref(false),composing=ref(false),input=ref(),canvas=ref()
const reduced=matchMedia('(prefers-reduced-motion: reduce)')
let rotate=0,frame=0
function start(){clearInterval(rotate);rotate=setInterval(()=>{if(!document.hidden)index.value=(index.value+1)%props.placeholders.length},3000)}
onMounted(start)
onUnmounted(()=>{clearInterval(rotate);cancelAnimationFrame(frame)})
const ready=computed(()=>!composing.value&&!vanishing.value&&!!text.value.trim())
// 把当前文字画到画布上取样成粒子，从右向左依次散开淡出
function vanish(value){
 const el=input.value,c=canvas.value
 if(!el||!c||reduced.matches)return
 const ratio=devicePixelRatio||1,w=el.offsetWidth,h=el.offsetHeight
 c.width=w*ratio;c.height=h*ratio
 const ctx=c.getContext('2d')
 const style=getComputedStyle(el)
 ctx.scale(ratio,ratio)
 ctx.font=style.font;ctx.fillStyle=style.color;ctx.textBaseline='middle'
 const x0=parseFloat(style.paddingLeft)-el.scrollLeft
 ctx.fillText(value,x0,h/2)
 const data=ctx.getImageData(0,0,c.width,c.height).data
 const dots=[]
 for(let y=0;y<c.height;y+=2)for(let x=0;x<c.width;x+=2){
  const i=(y*c.width+x)*4
  if(data[i+3]>110)dots.push({x:x/ratio,y:y/ratio,r:1.1,vx:0,vy:0,a:1,c:`rgb(${data[i]},${data[i+1]},${data[i+2]})`})
 }
 if(!dots.length)return
 const right=Math.max(...dots.map(d=>d.x)),left=Math.min(...dots.map(d=>d.x))
 let edge=right
 vanishing.value=true
 const tick=()=>{
  edge-=Math.max(4,(right-left)/28)
  ctx.clearRect(0,0,w,h)
  let alive=0
  for(const d of dots){
   if(d.x>edge){
    if(!d.vx){d.vx=Math.random()*2.2+.6;d.vy=(Math.random()-.5)*1.8}
    d.x+=d.vx;d.y+=d.vy;d.a-=.035;d.r=Math.max(0,d.r-.012)
   }
   if(d.a<=0)continue
   alive++
   ctx.globalAlpha=d.a;ctx.fillStyle=d.c;ctx.fillRect(d.x,d.y,d.r*1.6,d.r*1.6)
  }
  ctx.globalAlpha=1
  if(alive)frame=requestAnimationFrame(tick)
  else{ctx.clearRect(0,0,w,h);vanishing.value=false}
 }
 frame=requestAnimationFrame(tick)
}
// 中文输入法用回车确认候选词时，保留浏览器默认行为。
function sendOnEnter(event){
 if(composing.value||event.isComposing||event.keyCode===229)return
 event.preventDefault()
 if(!event.repeat)submit()
}
function submit(){
 if(!ready.value)return
 const value=text.value.trim()
 if(props.live){emit('submit',value);return}
 if(!props.multiline)vanish(text.value)
 text.value=''
 emit('submit',value)
}
function clearSearch(){
 text.value=''
 input.value?.focus()
}
function searchKey(event){
 if(event.key==='Enter' && props.live)sendOnEnter(event)
 if(event.key==='Escape' && text.value && !event.isComposing){
  event.preventDefault()
  event.stopPropagation()
  text.value=''
 }
}
defineExpose({focus:()=>input.value?.focus()})
</script>
<template>
<component :is="live?'div':'form'" class="vanish-input" :class="{'vi-multiline':multiline,'vi-live':live}" :role="multiline?undefined:'search'" @click.self="input?.focus()" @submit.prevent="submit">
 <i aria-hidden="true" class="fa-solid fa-magnifying-glass vi-icon"></i>
 <textarea v-if="multiline" ref="input" v-model="text" rows="1" class="vi-field" :aria-label="label" enterkeyhint="send"
  @compositionstart="composing=true" @compositionend="composing=false" @blur="composing=false" @keydown.enter.exact="sendOnEnter"></textarea>
 <template v-else>
  <input ref="input" v-model="text" type="search" :aria-label="label" autocomplete="off" class="vi-field" :class="{'text-transparent':vanishing}" @keydown="searchKey">
  <canvas ref="canvas" aria-hidden="true" class="vi-canvas" :class="{on:vanishing}"></canvas>
 </template>
 <div v-if="!text&&!vanishing&&!composing" class="vi-placeholder" aria-hidden="true">
  <Transition name="vi-ph" mode="out-in"><span :key="index" class="block truncate">{{placeholders[index]}}</span></Transition>
 </div>
 <kbd v-if="kbd&&!text&&!multiline" class="vi-kbd">Ctrl K</kbd>
 <button v-if="live && text" type="button" class="vi-submit ready" aria-label="清空搜索" @click="clearSearch">
  <i aria-hidden="true" class="fa-solid fa-xmark"></i>
 </button>
 <button v-else :type="live?'button':'submit'" class="vi-submit" :class="{ready}" :disabled="!ready" :aria-label="multiline?'发送':'搜索'" v-tip="multiline?'Enter 发送，Shift + Enter 换行':''">
  <i aria-hidden="true" class="fa-solid fa-arrow-right"></i>
 </button>
</component>
</template>
<style scoped>
.vi-live .vi-field {padding-right:2.6rem}
.vi-live .vi-placeholder {right:2.6rem}
.vi-live .vi-field::-webkit-search-cancel-button{display:none}
</style>
