<!--
[INPUT]: v-model 原文、sqlFile 的文件头视图、CodeBlock 着色层、JetBrains Mono 等宽样式和 PDQ 编辑接口。
[OUTPUT]: 行号与正文同步滚动。当前行跟随光标和选区方向。文件头在行号旁折叠，用 Tab 切换字段，用回车续写变更行。AI小数按正文偏移替换语句，复用原生撤销。
[POS]: 仅 PDQ 可编辑文件允许折叠。折叠只改变显示范围，向父级回传完整原文。标签和 API 共用普通编辑模式。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,nextTick,onUpdated,onBeforeUnmount,onMounted,useId} from 'vue'
import CodeBlock from './CodeBlock.vue'
import {catalog,catalogError,loadCatalog,formatSQL} from './sqlTools.js'
import {suggestSQL,completeSQL} from './sqlLanguage.js'
import {positionPopup} from '../base/floating.js'
import {fileView,fileFields,emptyChange,alignChange,sqlBody} from '../../store/sqlFile.js'

const props=defineProps({modelValue:String,fileHeader:{type:String,default:''},language:{type:String,default:'sql'},readonly:Boolean,label:{type:String,default:'SQL'}})
const emit=defineEmits(['update:modelValue','run'])
const code=ref(),ta=ref(),gutter=ref(),menu=ref()
const editable=computed(()=>!props.readonly&&props.language==='sql')
const canFold=computed(()=>editable.value&&!!props.fileHeader)
const folded=ref(false)
const view=computed(()=>fileView(props.modelValue||'',props.fileHeader,folded.value))
const lines=computed(()=>view.value.text.split('\n').length)
const activeLine=ref(0)
const foldLabel=computed(()=>folded.value?'展开文件注释':'收起文件注释')
const update=text=>emit('update:modelValue',view.value.toFile(text))
const notice=ref(''),formatting=ref(false)
const listId=useId(),completion=ref(null),active=ref(0)
let timer,observer,frame,inserting=false

function message(text){
 clearTimeout(timer)
 notice.value=text
 timer=setTimeout(()=>notice.value='',3000)
}
// 行号按原文件显示，背景按可见正文定位。反向框选时光标在选区开头。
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
 const first=fileFields(props.fileHeader).find(f=>f.key==='purpose')
 if(first&&first.start===first.end)nextTick(()=>selectField(first))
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

// --- 查询文件头。直接编辑注释，切换字段不改动 SQL。 ---
// 折叠时只编辑正文。保留正文选区，文件头内的光标移到正文开头。
async function toggleHeader(){
 if(!canFold.value)return
 const el=ta.value
 const shift=props.fileHeader.length*(folded.value?1:-1)
 const start=Math.max(0,el.selectionStart+shift),end=Math.max(0,el.selectionEnd+shift)
 const {selectionDirection,scrollTop,scrollLeft}=el
 const previousOffset=view.value.lineOffset
 dismiss()
 folded.value=!folded.value
 await nextTick()
 if(el!==ta.value)return
 el.focus({preventScroll:true})
 el.setSelectionRange(start,end,selectionDirection)
 const delta=previousOffset-view.value.lineOffset
 el.scrollTop=scrollTop?Math.max(0,scrollTop+delta*parseFloat(getComputedStyle(el).lineHeight)):0
 el.scrollLeft=scrollLeft
 sync()
}
function selectField(field){
 const el=ta.value
 if(!field||!el)return
 dismiss()
 el.focus({preventScroll:true})
 el.setSelectionRange(field.start,field.end)
 const line=el.value.slice(0,field.start).split('\n').length-1
 const style=getComputedStyle(el)
 const height=parseFloat(style.lineHeight),top=line*height+parseFloat(style.paddingTop)
 if(top<el.scrollTop||top+height>el.scrollTop+el.clientHeight)el.scrollTop=Math.max(0,top-height)
 el.scrollLeft=0
 sync()
}
// 在末条变更说明末尾按回车，补齐列宽并选中新行的序号。
function appendChange(header,caret){
 const last=fileFields(header).findLast(f=>f.key==='change')
 if(!last||caret!==last.end)return false
 const start=header.lastIndexOf('\n',caret-1)+1
 const row=header.slice(start,caret)
 if(row.split('|').length<5)return false
 const line=alignChange(row)+'\n'
 const pos=start+line.length
 replace(start,caret,line+emptyChange,pos+2)
 nextTick(()=>selectField(fileFields(props.fileHeader).find(f=>f.key==='change'&&f.start>=pos)))
 return true
}
function tabField(start,back){
 const header=props.fileHeader,fields=fileFields(header)
 const target=back?fields.findLast(f=>f.end<start):fields.find(f=>f.start>start)
 if(!target)return false
 const cell=fields.find(f=>f.key==='change'&&f.start<=start&&start<=f.end)
 if(!back&&cell&&header[cell.end]==='\n'){
  const first=header.lastIndexOf('\n',cell.start)+1
  const row=header.slice(first,cell.end),aligned=alignChange(row)
  if(aligned!==row){
   const shift=aligned.length-row.length
   target.start+=shift
   target.end+=shift
   replace(first,cell.end,aligned,target.start,target.end)
  }
 }
 selectField(target)
 return true
}
// 全选后输入或粘贴保留当前文件头。说明中粘贴多行时逐行补 #。
function beforeInput(e){
 const el=e.target,offset=view.value.header.length
 if(offset&&el.selectionStart===0&&el.selectionEnd>=offset)el.setSelectionRange(offset,el.selectionEnd)
}
function paste(e){
 const header=view.value.header,el=e.target
 if(!props.fileHeader||!e.clipboardData)return
 const start=el.selectionStart,end=el.selectionEnd
 const text=e.clipboardData.getData('text/plain').replace(/\r\n?/g,'\n')
 if(start<=header.length&&end===el.value.length){
  e.preventDefault()
  const body=sqlBody(text)
  replace(header.length,end,body,header.length+body.length)
 }else if(end<header.trimEnd().length&&text.includes('\n')){
  e.preventDefault()
  const lines=text.replace(/\n(?!#)/g,'\n# ')
  replace(start,end,lines,start+lines.length)
 }
}

async function format(){
 const el=ta.value
 if(!editable.value||formatting.value||!el?.value.trim())return
 dismiss()
 const original=el.value,selected=el.selectionEnd>el.selectionStart
 const start=Math.max(view.value.header.length,selected?el.selectionStart:0)
 const end=selected?el.selectionEnd:original.length
 if(end<=start)return message('仅格式化 SQL 正文')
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
 const header=view.value.header
 if(header&&(start<header.length||e.shiftKey&&start===header.length)&&e.key==='Tab'){
  if(tabField(start,e.shiftKey))e.preventDefault()
  return
 }
 if(e.key==='Enter'&&el.selectionEnd<header.trimEnd().length){
  e.preventDefault()
  if(!e.shiftKey&&start===el.selectionEnd&&appendChange(header,start))return
  replace(start,el.selectionEnd,'\n# ',start+3)
  return
 }
 if(!e.shiftKey&&e.key==='Tab'){
  e.preventDefault()
  replace(start,el.selectionEnd,'  ',start+2)
 }else if(e.key==='Enter'&&editable.value){
  const line=el.value.slice(0,start).split('\n').pop()
  const indent=line.match(/^[ \t]*/)[0]+(line.trimEnd().endsWith('(')?'  ':'')
  if(indent){e.preventDefault();replace(start,el.selectionEnd,'\n'+indent,start+1+indent.length)}
 }
}
// AI 只使用正文的偏移量。与手动格式化共用一次可撤销的编辑。
function bodyCaret(){
 const el=ta.value
 const caret=el.selectionDirection==='backward'?el.selectionStart:el.selectionEnd
 return Math.max(0,caret-view.value.header.length)
}
function editBody(start,length,text){
 const input=ta.value
 if(!editable.value||!input||input.value!==view.value.text)return false
 const offset=view.value.header.length+start
 // 用户删掉文件头末尾的空行时，先补回 SQL 与注释之间的分隔。
 const header=view.value.header
 const prefix=header&&!header.endsWith('\n')?'\n\n':''
 replace(offset,offset+length,prefix+text,offset+prefix.length)
 selectField({start:offset+prefix.length,end:offset+prefix.length})
 return true
}
defineExpose({bodyCaret,editBody,focus:()=>ta.value?.focus(),format,formatting})
</script>
<template>
<div class="sql-editor relative" :style="{'--active-line':activeLine}">
 <div ref="gutter" class="sql-gutter" :class="{'has-header':canFold}">
  <div v-for="n in lines" :key="n" class="relative" :class="{current:n===activeLine+1}">
   <span aria-hidden="true">{{n+view.lineOffset}}</span>
   <button v-if="n===1&&canFold" type="button" class="fold-header" v-tip="foldLabel"
    :aria-expanded="!folded" :aria-label="foldLabel" @mousedown.prevent @click="toggleHeader">
    <i aria-hidden="true" class="fa-solid" :class="folded?'fa-chevron-right':'fa-chevron-down'"></i>
   </button>
  </div>
 </div>
 <div class="relative min-w-0 flex-1">
  <CodeBlock ref="code" class="sql-layer" aria-hidden="true" :language="language" :text="view.text + '\n'"/>
  <textarea ref="ta" class="sql-input" :value="view.text" :readonly="readonly" :aria-label="label" spellcheck="false" autocomplete="off" autocorrect="off" autocapitalize="off"
   :aria-autocomplete="editable?'list':undefined" :aria-controls="completion?listId:undefined" :aria-activedescendant="completion?listId+'-'+active:undefined"
   :aria-keyshortcuts="editable?'Control+Space Alt+Shift+F':undefined"
   @focus="trackLine" @selectionchange="trackLine"
   @paste="paste" @beforeinput="beforeInput" @input="input" @scroll="sync" @keydown="key" @pointerdown="dismiss" @blur="dismiss"></textarea>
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
.sql-gutter.has-header{padding-right:17px}
.fold-header{position:absolute;top:0;right:-17px;width:16px;height:100%;display:grid;place-items:center;color:#a3b4ca;font-size:10px;border-radius:3px}
.fold-header:hover,.fold-header:focus-visible{background:#414672;color:white;outline-offset:-2px}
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
