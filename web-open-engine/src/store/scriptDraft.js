/**
 * [INPUT]: 账号、SQL 表单、弹窗、业务标识、转入查询和接口修订号。editorSave 提供延迟保存和快捷键。
 * [OUTPUT]: apiDraftSource 取查询编号或转入原文。useScriptDraft 校验来源与修订号，拒绝覆盖新修订的草稿。clear 仅清除本次草稿。
 * [POS]: PDD 和 PDT 共用。草稿独立于接口与标签列表，不执行校验、发布或状态变更。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {ref,watch} from 'vue'
import {scoped} from './identity.js'
import {useEditorSave} from './editorSave.js'

// 本机和 DLC 转入时没有快照编号，用转入原文区分同名查询。
export function apiDraftSource(preset){
 if(preset?.queryId)return preset.queryId
 if(preset?.kind==='sql'&&preset.sql)return preset.sql
}

function parseDraft(text){
 try{return JSON.parse(text)}catch{return null}
}

export function useScriptDraft(form,mode,dialog,identity,source,revision){
 const key=scoped('pda.sqlDraft.v1.'+JSON.stringify(identity))
 const active=()=>form[mode]==='sql'
 // 沿用原查询标识字段。同一入口始终复用一个存储键。
 const serialize=()=>JSON.stringify({...form,__queryId:source,__revision:revision})
 const initial=serialize()
 const conflict=ref('')
 let saved
 try{
  const text=localStorage.getItem(key)
  const draft=parseDraft(text)
  if(draft?.[mode]==='sql'&&draft.__queryId===source&&draft.__revision===revision&&typeof draft.sql==='string'){
   for(const k of Object.keys(form))if(Object.hasOwn(draft,k))form[k]=draft[k]
   saved=text
  }
 }catch{/* 存储不可读时仍可编辑。下一次写入失败时显示重试。 */}

 // 切换来源时只写入最后一份 SQL 表单，避免混入可视化配置。
 let pending=saved
 const editor=useEditorSave(()=>{
  if(revision!==undefined){
   const latest=parseDraft(localStorage.getItem(key))?.__revision
   conflict.value=latest>revision?'其他窗口已保存新修订的草稿。请复制当前 SQL 后再放弃旧草稿。':''
   if(conflict.value)throw Error(conflict.value)
  }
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
 return {...editor,clear,conflict}
}
