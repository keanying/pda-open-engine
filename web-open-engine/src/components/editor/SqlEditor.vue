<!--
[INPUT]: SQL 或 JSON 原文、CodeBlock 着色层和 已授权模块的 SQL 编辑接口。
[OUTPUT]: 同步行号与着色层，提供 SQL 补全和格式化、请求体编辑与只读预览。
[POS]: 用于 PDD、PDT 表单和 PDQ 查询历史。查询文件由 QueryEditor 编辑。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,nextTick,onUpdated,onBeforeUnmount,onMounted,useId} from 'vue'
import CodeBlock from './CodeBlock.vue'
import {catalog,catalogError,loadCatalog,formatSQL} from './sqlTools.js'
import {suggestSQL,completeSQL} from './sqlLanguage.js'
import {positionPopup} from '../base/floating.js'

const props=defineProps({modelValue:String,language:{type:String,default:'sql'},readonly:Boolean,label:{type:String,default:'SQL'}})
const emit=defineEmits(['update:modelValue','run'])
const code=ref(),ta=ref(),gutter=ref(),menu=ref()
const editable=computed(()=>!props.readonly&&props.language==='sql')
const text=computed(()=>props.modelValue||'')
const lines=computed(()=>text.value.split('\n').length)
const activeLine=ref(0)
const update=value=>emit('update:modelValue',value)
const notice=ref(''),formatting=ref(false)
const listId=useId(),completion=ref(null),active=ref(0)
let timer,observer,frame,inserting=false

function message(text){
 clearTimeout(timer)
 notice.value=text
 timer=setTimeout(()=>notice.value='',3000)
}
// 反向选择时，当前行跟随选区开头。
function trackLine({target}){
 const caret=target.selectionDirection==='backward'?target.selectionStart:target.selectionEnd
 activeLine.value=target.value.slice(0,caret).split('\n').length-1
}
function sync(){
 const layer=code.value.$el,input=ta.value
 layer.scrollTop=gutter.value.scrollTop=input.scrollTop
 layer.scrollLeft=input.scrollLeft
}
onUpdated(sync)

// 浏览器在 input 之后才滚动长行。每帧同步一次，再按光标位置放置补全框。
function schedulePlacement(){
 if(completion.value&&!frame)frame=requestAnimationFrame(place)
}
function place(){
 frame=0
 if(!menu.value||!completion.value)return
 sync()
 const layer=code.value.$el
 const walker=document.createTreeWalker(layer,NodeFilter.SHOW_TEXT)
 let remaining=ta.value.selectionStart
 while(walker.nextNode()){
  const node=walker.currentNode
  if(remaining<node.length){
   const range=document.createRange()
   range.setStart(node,remaining)
   // 空行的折叠 Range 高度为 0。着色层末尾始终保留一个换行符。
   range.setEnd(node,remaining+1)
   const rect=range.getBoundingClientRect(),box=layer.getBoundingClientRect()
   if(!rect.height||rect.bottom<box.top||rect.top>box.bottom||rect.left<box.left-1||rect.left>box.right+1)return dismiss()
   if(!menu.value.matches(':popover-open'))menu.value.showPopover()
   positionPopup(menu.value,rect,{gap:6})
   return
  }
  remaining-=node.length
 }
 dismiss()
}
function dismiss(){completion.value=null}
function scroll(e){
 if(completion.value&&!menu.value?.contains(e.target))schedulePlacement()
}
onMounted(()=>{
 // 横向滚动条会占用编辑区高度，行号列按实际可见高度同步到末行。
 observer=new ResizeObserver(()=>{
  if(!ta.value)return
  gutter.value.style.height=ta.value.clientHeight+'px'
  sync()
  schedulePlacement()
 })
 observer.observe(ta.value)
 if(!editable.value)return
 window.addEventListener('scroll',scroll,true)
 window.addEventListener('resize',schedulePlacement)
})
onBeforeUnmount(()=>{
 clearTimeout(timer)
 cancelAnimationFrame(frame)
 observer?.disconnect()
 window.removeEventListener('scroll',scroll,true)
 window.removeEventListener('resize',schedulePlacement)
})

async function suggest(manual=false){
 const el=ta.value
 if(!editable.value||el.selectionStart!==el.selectionEnd)return dismiss()
 if(manual&&!catalog.value.terms.length)await loadCatalog()
 if(el!==document.activeElement)return
 completion.value=suggestSQL(el.value,el.selectionStart,catalog.value,manual)
 if(!completion.value){
  if(manual&&!catalogError.value)message('当前位置没有匹配的补全项')
  return
 }
 active.value=0
 await nextTick()
 if(menu.value)menu.value.scrollTop=0
 schedulePlacement()
}
function input(e){
 update(e.target.value)
 if(!inserting&&!e.isComposing&&e.inputType==='insertText')suggest()
 else dismiss()
}

// 经浏览器原生编辑操作写入，允许用户用 Ctrl + Z 撤销。
function replace(start,end,text,caret,selectionEnd=caret){
 const el=ta.value
 dismiss()
 el.focus({preventScroll:true})
 el.setSelectionRange(start,end)
 inserting=true
 try{
  if(!document.execCommand?.('insertText',false,text)){
   el.setRangeText(text,start,end,'end')
   update(el.value)
  }
 }finally{inserting=false}
 el.setSelectionRange(caret,selectionEnd)
}
function accept(index){
 const c=completion.value
 if(!c)return
 const {start,end,insert,caret}=completeSQL(ta.value.value,c,c.items[index])
 replace(start,end,insert,caret)
}

async function format(){
 const el=ta.value
 if(!editable.value||formatting.value||!el?.value.trim())return
 dismiss()
 const original=el.value,selected=el.selectionEnd>el.selectionStart
 const start=selected?el.selectionStart:0
 const end=selected?el.selectionEnd:original.length
 const fragment=original.slice(start,end)
 if(!fragment.trim())return message('选区中没有 SQL')
 formatting.value=true
 try{
  const formatted=await formatSQL(fragment)
  if(el!==ta.value)return
  if(original!==el.value)return message('SQL 已修改，已保留最新内容')
  const output=selected?fragment.replace(fragment.trim(),()=>formatted):formatted
  if(output!==fragment)replace(start,end,output,start,selected?start+output.length:start)
  else el.focus({preventScroll:true})
  message(output===fragment?'格式无需调整':selected?'选中 SQL 已格式化':'SQL 已格式化')
 }catch(e){
  if(el!==ta.value)return
  if(e.name==='TimeoutError')message('格式化超时，已保留原文')
  else if(e instanceof TypeError||e instanceof SyntaxError)message('格式化服务暂不可用，已保留原文')
  else message(e.message)
 }finally{formatting.value=false}
}
function key(e){
 if(e.isComposing||props.readonly)return
 if((e.ctrlKey||e.metaKey)&&e.key==='Enter'){
  e.preventDefault();dismiss();emit('run');return
 }
 if(editable.value&&e.altKey&&e.shiftKey&&e.code==='KeyF'){e.preventDefault();format();return}
 if(editable.value&&(e.ctrlKey||e.metaKey)&&e.code==='Space'){e.preventDefault();suggest(true);return}
 if(completion.value){
  if(e.key==='Escape'){e.preventDefault();e.stopPropagation();dismiss();return}
  if(e.key==='ArrowDown'||e.key==='ArrowUp'){
   e.preventDefault()
   const n=completion.value.items.length
   active.value=(active.value+(e.key==='ArrowDown'?1:-1)+n)%n
   menu.value.children[active.value]?.scrollIntoView({block:'nearest'})
   return
  }
  if(!e.shiftKey&&(e.key==='Tab'||e.key==='Enter')){e.preventDefault();accept(active.value);return}
  dismiss()
 }
 const el=e.target,start=el.selectionStart
 if(!e.shiftKey&&e.key==='Tab'){
  e.preventDefault()
  replace(start,el.selectionEnd,'  ',start+2)
 }else if(e.key==='Enter'&&editable.value){
  const line=el.value.slice(0,start).split('\n').pop()
  const indent=line.match(/^[ \t]*/)[0]+(line.trimEnd().endsWith('(')?'  ':'')
  if(indent){e.preventDefault();replace(start,el.selectionEnd,'\n'+indent,start+1+indent.length)}
 }
}
defineExpose({focus:()=>ta.value?.focus(),format,formatting})
</script>
<template>
<div class="sql-editor relative" :style="{'--active-line':activeLine}">
 <div ref="gutter" class="sql-gutter">
  <div v-for="n in lines" :key="n" class="relative" :class="{current:n===activeLine+1}">
   <span aria-hidden="true">{{n}}</span>
  </div>
 </div>
 <div class="relative min-w-0 flex-1">
  <CodeBlock ref="code" class="sql-layer" aria-hidden="true" :language="language" :text="text + '\n'"/>
  <textarea ref="ta" class="sql-input" :value="text" :readonly="readonly" :aria-label="label" spellcheck="false" autocomplete="off" autocorrect="off" autocapitalize="off"
   :aria-autocomplete="editable?'list':undefined" :aria-controls="completion?listId:undefined" :aria-activedescendant="completion?listId+'-'+active:undefined"
   :aria-keyshortcuts="editable?'Control+Space Alt+Shift+F':undefined"
   @focus="trackLine" @selectionchange="trackLine"
   @input="input" @scroll="sync" @keydown="key" @pointerdown="dismiss" @blur="dismiss"></textarea>
 </div>
 <div v-if="completion" ref="menu" popover="manual" :id="listId" class="sql-menu" role="listbox" aria-label="SQL 补全" @mousedown.prevent @click.stop>
  <div v-for="(item,i) in completion.items" :id="listId+'-'+i" :key="item.name" role="option" :aria-selected="i===active"
   class="sql-option" @mousemove="active=i" @click="accept(i)">
   <span class="kind" :class="item.kind==='function'?'text-sky-300':'text-violet-300'">{{item.kind==='function'?'函数':'关键字'}}</span>
   <code>{{item.signature||item.name}}</code><span class="text-slate-400 description">{{item.description}}</span>
  </div>
 </div>
 <div v-if="notice" role="status" class="editor-note">{{notice}}</div>
 <button v-else-if="editable&&catalogError" type="button" class="editor-note" @click.stop="loadCatalog()">词表加载失败 · 点击重试</button>
</div>
</template>
<style scoped>
.sql-menu{position:fixed;inset:auto;margin:0;padding:4px;width:32rem;max-width:calc(100vw - 16px);max-height:16rem;overflow:auto;overscroll-behavior:contain;scrollbar-width:thin;border:1px solid #464957;border-radius:8px;background:#262831;color:#e2e8f0;box-shadow:0 8px 24px #0003}
.sql-option{display:flex;align-items:center;gap:.65rem;padding:.5rem .65rem;border-radius:5px;cursor:pointer;font-size:12px;line-height:18px;white-space:nowrap}
.sql-option[aria-selected=true]{background:#414672}
.sql-option[aria-selected=true] .text-slate-400{color:#e2e8f0}
.sql-option code{margin-right:auto;font-size:13px}
.sql-option :is(code,.description){white-space:normal;overflow-wrap:anywhere}
.sql-option .description{text-align:right}
.kind{flex:none;width:3em;font-size:11px}
.editor-note{position:absolute;bottom:.75rem;right:.75rem;max-width:90%;padding:.375rem .75rem;border-radius:6px;background:#3a3e51;color:white;font-size:12px}
</style>
