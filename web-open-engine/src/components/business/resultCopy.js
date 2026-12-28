/**
 * [INPUT]: 已展示的字段、行或当前页数据。
 * [OUTPUT]: toTSV 转义分隔符。writeClipboard 在浏览器确认复制后返回。
 * [POS]: 查询结果和历史共用。只接收当前可见的数据，不回查原始表。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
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
 document.body.append(buffer)
 try{
  buffer.select()
  if(!document.execCommand?.('copy'))throw new Error('复制不可用')
 }finally{
  buffer.remove()
  previous?.focus({preventScroll:true})
 }
}
