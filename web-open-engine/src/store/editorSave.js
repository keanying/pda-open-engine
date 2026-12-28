/**
 * [INPUT]: 调用方提供同步写入函数和快捷键作用范围。
 * [OUTPUT]: useEditorSave 合并修改并提供重试。handleSaveShortcut 限定保存按键。flushEditors 在路由切换前写入。
 * [POS]: PDQ 查询文件与 PDD、PDT 的 SQL 草稿共用。保存不触发执行或发布。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {ref,onScopeDispose} from 'vue'

export const SAVE_DELAY=800
const editors=new Set()

export function flushEditors(){
 return [...editors].every(flush=>flush())
}

export function handleSaveShortcut(e,save){
 if(e.defaultPrevented||e.altKey||e.shiftKey||!(e.ctrlKey||e.metaKey))return
 if(e.key?.toLowerCase()!=='s')return
 e.preventDefault()
 if(!e.repeat&&!e.isComposing)save()
}

export function useEditorSave(write,ownsShortcut){
 const state=ref('')
 let timer

 function reset(){
  clearTimeout(timer)
  state.value=''
 }
 function schedule(){
  clearTimeout(timer)
  state.value='pending'
  timer=setTimeout(flush,SAVE_DELAY)
 }
 function persist(next){
  clearTimeout(timer)
  try{
   write()
   state.value=next
   return true
  }catch{
   // 浏览器禁用存储或空间不足时，保留编辑区的内容供重试。
   state.value='failed'
   return false
  }
 }
 function flush(){
  if(state.value!=='pending'&&state.value!=='failed')return true
  return persist('auto')
 }
 const save=()=>persist('manual')

 function keydown(e){
  if(ownsShortcut(e.target))handleSaveShortcut(e,save)
 }
 function visibility(){if(document.hidden)flush()}
 function leaving(e){
  if(flush())return
  e.preventDefault()
  e.returnValue=true
 }
 editors.add(flush)
 window.addEventListener('keydown',keydown)
 window.addEventListener('blur',flush)
 window.addEventListener('pagehide',flush)
 window.addEventListener('beforeunload',leaving)
 document.addEventListener('visibilitychange',visibility)
 onScopeDispose(()=>{
  editors.delete(flush)
  flush()
  window.removeEventListener('keydown',keydown)
  window.removeEventListener('blur',flush)
  window.removeEventListener('pagehide',flush)
  window.removeEventListener('beforeunload',leaving)
  document.removeEventListener('visibilitychange',visibility)
 })
 return {state,schedule,reset,save,flush}
}
