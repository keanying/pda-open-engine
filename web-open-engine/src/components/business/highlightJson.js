/**
 * [INPUT]: JSON 文本，允许编辑中的不完整结构。
 * [OUTPUT]: highlightJson 转义原文后标注键、字符串、数字、布尔值与空值。
 * [POS]: CodeBlock 负责展示，参数校验仍由 API 模块执行。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
const token=/"(?:[^"\\]|\\.)*"(?:\s*:)?|\b(?:true|false|null)\b|-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?/g

export function highlightJson(text){
 const escaped=text.replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;')
 return escaped.replace(token,value=>{
  const key=value.endsWith(':')
  const type=key?'f':value.startsWith('"')?'s':/^-?\d/.test(value)?'n':'k'
  return '<span class="tk-'+type+'">'+(key?value.slice(0,-1):value)+'</span>'+(key?':':'')
 })
}
