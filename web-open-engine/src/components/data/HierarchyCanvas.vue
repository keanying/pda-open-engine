<!--
[INPUT]: 概念、草稿连线、归属检查提示、选中对象与通用画布视口。
[OUTPUT]: 显示上卷方向与关系状态。支持拖动、端口连线、键盘选点、定位、缩放及平移。
[POS]: PDT 的层级绘图层。按账号、环境、层级版本和方向记忆本标签页的坐标。由 MetricHierarchy 校验连线。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref,watch,onMounted,onBeforeUnmount,nextTick,useId} from 'vue'
import {useCanvasViewport,bounds} from '../base/canvasViewport.js'
import {layoutNodes,edgeCurve,orderNodes,endpoints,port} from './hierarchy.js'

const props=defineProps({nodes:Array,edges:Array,issues:Object,concepts:Map,selected:String,edge:String,editable:Boolean,viewKey:String})
const emit=defineEmits(['node','edge','connect'])
const vertical=ref(false),items=ref([]),pending=ref(''),target=ref(''),pointer=ref(null)
const marker=useId()
const {host,camera,point,world,fit,scale,zoom,pan,wheel,focus}=useCanvasViewport(items)
const transform=computed(()=>'translate('+camera.value.x+'px,'+camera.value.y+'px) scale('+scale.value+')')
const label=k=>props.concepts.get(k)?.body.name||k
const node=k=>items.value.find(n=>n.code===k)
const selected=k=>props.selected===k||props.edges.some(e=>props.edge===e.from&&(k===e.from||k===e.to))
let gesture, observer
const freePort=computed(()=>vertical.value?'bottom':'right')
const links=computed(()=>props.edges.flatMap(e=>{
  const a=node(e.from),b=node(e.to)
  if(!a||!b)return []
  const [exit,entry]=endpoints(a,b,vertical.value)
  const curve=edgeCurve(port(a,exit),port(b,entry,7),exit==='bottom'||exit==='top')
  return [{...e,...curve,exit,entry,issue:props.issues?.[e.from],ready:e.via.model&&e.via.from&&e.via.to&&e.via.from!==e.via.to}]
}))
const preview=computed(()=>pointer.value&&node(pending.value)
  ? edgeCurve(port(node(pending.value),freePort.value),node(target.value)?port(node(target.value),vertical.value?'top':'left'):pointer.value,vertical.value).d
  : '')
function cancelLink(){pending.value=target.value='';pointer.value=null;gesture=null}
let moved=false
function storageKey(key){
  return 'pda:hierarchy-layout:'+key+':'+(vertical.value?'vertical':'horizontal')
}
function remember(key) {
  if(!key)return
  try{
    if(moved)sessionStorage.setItem(storageKey(key),JSON.stringify(items.value.map(({code,x,y})=>({code,x,y}))))
    else sessionStorage.removeItem(storageKey(key))
  }catch{ /* 存储不可用时保留当前视图。 */ }
}
function reset(restore) {
  cancelLink()
  moved=false
  let ordered=props.nodes
  try{ordered=orderNodes(props.nodes,props.edges)}catch{ /* 未连通时按加入顺序排布。 */ }
  const layout=layoutNodes(ordered,vertical.value)
  if(restore&&props.viewKey){
    try{
      const data=JSON.parse(sessionStorage.getItem(storageKey(props.viewKey))||'null')
      const coords=layout.map(n=>data?.find(r=>r.code===n.code))
      if(coords.length&&coords.every(c=>[c?.x,c?.y].every(v=>Number.isFinite(v)&&Math.abs(v)<50000))){
        layout.forEach((n,i)=>{n.x=coords[i].x;n.y=coords[i].y})
        moved=true
      }
    }catch{ /* 坏数据不影响已保存的层级关系。 */ }
  }
  items.value=layout
  nextTick(fit)
}
function arrange(){
  reset(false)
  if(!props.editable)remember(props.viewKey)
}
watch([()=>props.nodes.join('|'),vertical,()=>props.viewKey],()=>reset(true),{immediate:true})
watch(()=>props.editable,cancelLink)
onMounted(()=>{
  observer=new ResizeObserver(()=>{vertical.value=host.value.clientWidth<620})
  observer.observe(host.value)
})
onBeforeUnmount(()=>observer?.disconnect())
function connect(from,to){
  cancelLink()
  if(from!==to)emit('connect',from,to)
}
function select(code) {
  if(pending.value&&props.editable)connect(pending.value,code)
  else emit('node',code)
}
function begin(k){
  if(pending.value===k)cancelLink()
  else {emit('node',k);pending.value=k}
}
function down(event,kind,item) {
  if(event.button!==0||!event.isPrimary)return
  if(kind==='node'&&pending.value)return
  const start=point(event)
  gesture={kind,item,start,prev:start,id:event.pointerId,moved:false}
}
function move(event){
  const g=gesture
  if(!g||event.pointerId!==g.id)return
  const now=point(event)
  if(!g.moved){
    if(Math.hypot(now.x-g.start.x,now.y-g.start.y)<4)return
    g.moved=true
    host.value.setPointerCapture(g.id)
    if(g.kind==='port')pending.value=g.item.code
  }
  if(g.kind==='port'){
    pointer.value=world(now)
    const hit=document.elementFromPoint(event.clientX,event.clientY)?.closest('[data-concept]')
    target.value=hit&&host.value.contains(hit)&&hit.dataset.concept!==g.item.code?hit.dataset.concept:''
  }else if(g.kind==='node'){
    g.item.x+=(now.x-g.prev.x)/scale.value
    g.item.y+=(now.y-g.prev.y)/scale.value
  }else{
    pan(camera.value.x+now.x-g.prev.x,camera.value.y+now.y-g.prev.y)
  }
  g.prev=now
}
function finish(event) {
  const g=gesture
  if(!g||g.id!==event.pointerId)return
  gesture=null
  if(!g.moved)return
  if(g.kind==='port'){
    if(target.value)connect(g.item.code,target.value)
    else cancelLink()
  }else if(g.kind==='node'){
    moved=true
    if(!props.editable)remember(props.viewKey)
    emit('node',g.item.code)
  }
}
function pickEdge(from){cancelLink();emit('edge',from)}
function scroll(event){
  if(event.ctrlKey||event.metaKey||event.shiftKey){event.preventDefault();wheel(event)}
}
function focusNode(k){if(node(k))focus(node(k))}
function focusEdge(from){
  const to=props.edges.find(e=>e.from===from)?.to
  const pair=[node(from),node(to)]
  if(!host.value||!pair.every(Boolean))return
  const all=bounds(items.value)
  if(all.w<=host.value.clientWidth-56&&all.h<=host.value.clientHeight-46)fit()
  else focus(bounds(pair))
}
defineExpose({reset,remember,focusNode,focusEdge})
</script>
<template>
 <div class="hc-frame" :class="{'is-vertical':vertical,'is-long':nodes.length>4}" @keydown.esc="pending&&($event.preventDefault(),$event.stopPropagation(),cancelLink())">
  <div ref="host" class="hc-stage" @pointerdown="down($event,'pan')" @pointermove="move" @pointerup="finish" @pointercancel="cancelLink" @wheel="scroll">
   <div v-if="!items.length" class="hc-empty">
    <svg viewBox="0 0 126 40" width="126" height="40" aria-hidden="true">
     <path d="M20 20H106" stroke="#8992b3" stroke-dasharray="4 3" />
     <g v-for="x in [19,63,107]" :key="x"><rect :x="x-13" y="7" width="26" height="26" rx="8" fill="#f0f1ff" stroke="#a4a9f3"/><circle :cx="x" cy="20" r="4" fill="#6467df"/></g>
    </svg>
    <strong>{{editable?'从下级概念开始':'暂无可见层级'}}</strong>
    <span v-if="editable">添加概念后，从一个节点的圆点拖到它的上级</span>
   </div>
   <div class="hc-world" :style="{transform}">
    <svg class="hc-arcs" width="1" height="1" aria-hidden="true">
     <defs>
      <marker v-for="(color,i) in ['#8895ab','#5559de','#bf791c']" :id="marker+'-'+i" :key="i" markerWidth="11" markerHeight="12" refX="10" refY="5" orient="auto" markerUnits="userSpaceOnUse">
       <path d="M0 0L10 5 0 10Z" :fill="color"/>
      </marker>
     </defs>
     <g v-for="l in links" :key="l.from" class="hc-line" :class="{chosen:edge===l.from,unbound:!l.ready,issue:!!l.issue}">
      <path class="hc-hit" :d="l.d" @pointerdown.stop @click.stop="pickEdge(l.from)"/>
      <path class="hc-wire" :d="l.d" :marker-end="'url(#'+marker+'-'+(l.issue?2:edge===l.from?1:l.ready?0:2)+')'"/>
     </g>
     <path v-if="preview" :d="preview" class="hc-draft"/>
    </svg>
    <button v-for="l in links" :key="'edge:'+l.from" type="button" class="hc-edge" :class="{chosen:edge===l.from,unbound:!l.ready,issue:!!l.issue}"
      :style="{left:l.x+'px',top:l.y+'px'}" :aria-label="label(l.from)+' 归属 '+label(l.to)" :aria-description="l.issue||undefined" :aria-pressed="edge===l.from"
      :title="l.issue||(l.ready?l.via.model+' · '+l.via.from+' → '+l.via.to:'选择对照字段')" @pointerdown.stop @click.stop="pickEdge(l.from)">
      {{l.issue?'需复核':l.ready?'多对一':'待配置'}}
    </button>
    <div v-for="n in items" :key="n.code" class="hc-item" :class="{chosen:selected(n.code),candidate:pending&&pending!==n.code,target:target===n.code,source:pending===n.code}"
      :style="{left:n.x+'px',top:n.y+'px',width:n.w+'px',height:n.h+'px'}" :data-concept="n.code">
     <button type="button" class="hc-node" :aria-label="'查看概念 '+label(n.code)" :aria-pressed="selected===n.code" @pointerdown.stop="down($event,'node',n)" @click.stop="select(n.code)" @dblclick="focusNode(n.code)">
      <span class="hc-icon"><i aria-hidden="true" class="fa-solid" :class="concepts.get(n.code)?.body.kind==='category'?'fa-layer-group':'fa-cube'"></i></span>
      <span class="hc-name"><b :title="label(n.code)">{{label(n.code)}}</b><span>{{n.code}}</span></span>
      <span class="hc-foot"><span class="truncate">{{concepts.get(n.code)?.body.space}}</span><span>{{concepts.get(n.code)?.body.disabled?'已停用':'v'+concepts.get(n.code)?.revision}}</span></span>
     </button>
     <span v-if="edges.some(e=>e.to===n.code)" class="hc-port-in" :class="links.find(e=>e.to===n.code)?.entry"/>
     <button v-if="editable&&!edges.some(e=>e.from===n.code)" class="hc-port" :class="freePort" type="button" :aria-label="'从'+label(n.code)+'连接上级'" :aria-pressed="pending===n.code"
       @pointerdown.stop="down($event,'port',n)" @click.stop="begin(n.code)" title="拖动或点击后选择上级">+</button>
     <span v-else-if="edges.some(e=>e.from===n.code)" class="hc-port-out" :class="links.find(e=>e.from===n.code)?.exit"/>
    </div>
   </div>
  </div>
  <div class="hc-legend" v-if="nodes.length">
   <span v-if="pending" role="status">请选择「{{label(pending)}}」的上级 <button type="button" class="op" @click="cancelLink">取消</button></span>
   <span v-else>沿箭头上卷 · 反向下钻</span>
  </div>
  <div v-if="nodes.length" class="hc-tools">
   <button type="button" aria-label="缩小画布" @click="zoom(scale/1.25)">−</button>
   <button type="button" title="还原缩放" @click="zoom(1)">{{Math.round(scale*100)}}%</button>
   <button type="button" aria-label="放大画布" @click="zoom(scale*1.25)">+</button>
   <button type="button" aria-label="适配画布" @click="fit"><i aria-hidden="true" class="fa-solid fa-expand"></i></button>
   <button type="button" @click="arrange">自动排列</button>
  </div>
 </div>
</template>
<style scoped src="./hierarchyCanvas.css"></style>
