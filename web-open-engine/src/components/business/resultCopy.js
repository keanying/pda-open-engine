/**
 * [INPUT]: 已展示的结果、调用方提供的文本、Vue 作用域和浏览器剪贴板。
 * [OUTPUT]: toTSV 转义分隔符。useCopyFeedback 仅显示最近一次写入的结果。
 * [POS]: QueryResults 和 CopyButton 共用写入、错误和自动收起逻辑。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {ref,onScopeDispose} from 'vue'

function field(value){
 const text=String(value??'')
 return /[\t\r\n"]/.test(text)?'"'+text.replaceAll('"','""')+'"':text
}
export function toTSV(rows){
 return rows.map(row=>row.map(field).join('\t')).join('\n')
}

export async function writeClipboard(text){
 if(navigator.clipboard?.writeText)return navigator.clipboard.writeText(text)
 // 内网 HTTP 页面可能没有 Clipboard API。
 const previous=document.activeElement
 const buffer=document.createElement('textarea')
 buffer.style.cssText='position:fixed;top:0;left:0;opacity:0;pointer-events:none'
 buffer.value=text
 const parent=previous?.closest('dialog[open]')||document.body
 parent.append(buffer)
 try{
  buffer.select()
  if(!document.execCommand?.('copy'))throw new Error('复制不可用')
 }finally{
  buffer.remove()
  previous?.focus({preventScroll:true})
 }
}

export function useCopyFeedback(write=writeClipboard){
 const notice=ref(''),failed=ref(false)
 let timer,sequence=0
 function reset(){
  sequence++
  clearTimeout(timer)
  notice.value=''
  failed.value=false
 }
 onScopeDispose(reset)
 async function copy(text,label=''){
  reset()
  const attempt=sequence
  try{
   const value=typeof text==='function'?text():text
   await write(String(value??''))
   if(attempt!==sequence)return
   notice.value='已复制'+label
  }catch{
   if(attempt!==sequence)return
   failed.value=true
   notice.value='复制失败'
  }
  timer=setTimeout(reset,1800)
 }
 return {copy,notice,failed,reset}
}
