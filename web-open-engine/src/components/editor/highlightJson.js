/**
 * [INPUT]: JSON 文本。高亮允许编辑中的片段，精确读取要求完整文档。
 * [OUTPUT]: 复用词法边界，给代码块着色或保留数字的原始文本。
 * [POS]: CodeBlock 展示标记。指标表格读取精确数字。接口校验独立执行。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
const token=/"(?:[^"\\]|\\.)*"(?:\s*:)?|\b(?:true|false|null)\b|-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?/g

// 接口 JSON 原文保留在调用方。只在表格副本中把数字转换为字符串，兼容未提供 reviver 上下文的浏览器。
export function parseJsonNumbersAsText(text){
 return JSON.parse(text.replace(token,value=>/^-?\d/.test(value)?'"'+value+'"':value))
}

export function highlightJson(text){
 const escaped=text.replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;')
 return escaped.replace(token,value=>{
  const key=value.endsWith(':')
  const type=key?'f':value.startsWith('"')?'s':/^-?\d/.test(value)?'n':'k'
  return '<span class="tk-'+type+'">'+(key?value.slice(0,-1):value)+'</span>'+(key?':':'')
 })
}
