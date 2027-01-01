/**
 * [INPUT]: 登录账号、表单、SQL 来源字段、弹窗、业务标识和可选的查询批次。editorSave 提供延迟保存和快捷键。
 * [OUTPUT]: useScriptDraft 只恢复同一入口和查询批次的本地草稿。clear 在正式提交或明确放弃后清理草稿。
 * [POS]: PDD 和 PDT 共用。草稿独立于接口与标签列表，不执行校验、发布或状态变更。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {watch} from 'vue'
import {scoped} from './identity.js'
import {useEditorSave} from './editorSave.js'

export function useScriptDraft(form,mode,dialog,identity,queryId){
 const key=scoped('pda.sqlDraft.v1.'+JSON.stringify(identity))
 const active=()=>form[mode]==='sql'
 // 查询编号只在草稿内容中比对。同一入口反复执行不增加存储键。
 const serialize=()=>JSON.stringify(queryId?{...form,__queryId:queryId}:form)
 const initial=serialize()
 let saved
 try{
  const text=localStorage.getItem(key)
  const draft=JSON.parse(text)
  if(draft?.__queryId===queryId&&draft?.[mode]==='sql'&&typeof draft.sql==='string'){
   for(const k of Object.keys(form))if(Object.hasOwn(draft,k))form[k]=draft[k]
   saved=text
  }
 }catch{/* 存储不可读时仍可编辑。下一次写入失败时显示重试。 */}

 // 切换来源时只写入最后一份 SQL 表单，避免混入可视化配置。
 let pending=saved
 const editor=useEditorSave(()=>{
  const text=active()?serialize():pending
  if(text!==saved){
   localStorage.setItem(key,text)
   saved=text
  }
 },target=>active()&&dialog.value?.open&&(target===window||target===document||dialog.value.contains(target)))
 if(saved)editor.state.value='restored'

 const stop=watch(()=>active()?serialize():null,(text,previous)=>{
  if(text===null){editor.flush();return}
  if(previous===null)return
  pending=text
  if(text===(saved??initial)){
   editor.reset()
   if(saved)editor.state.value='restored'
  }else editor.schedule()
 },{flush:'sync'})

 function clear(){
  try{
   if(saved&&localStorage.getItem(key)===saved)localStorage.removeItem(key)
  }catch{
   editor.state.value='failed'
   return false
  }
  stop()
  editor.reset()
  return true
 }
 return {...editor,clear}
}
