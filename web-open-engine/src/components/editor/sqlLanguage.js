/**
 * [INPUT]: PDQ 下发的词条、SQL 原文和光标位置。
 * [OUTPUT]: 词表索引、着色区间、HTML 着色、补全和光标所在的语句范围。firstSQLSource 仅为提问示例识别来源。sqlCode 保留原行列供校验与参数绑定使用。
 * [POS]: 即席查询、普通 SQL 编辑器、AI小数和 PDD 共用词法边界。词表由 PDQ 下发。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export function compileCatalog(terms){
 const keywords=new Set(),functions=new Set()
 for(const item of terms){
  const name=item.name.toUpperCase()
  if(item.kind==='function')functions.add(name)
  else if(item.kind==='keyword')for(const word of name.split(' '))keywords.add(word)
 }
 return {terms,keywords,functions}
}

// 先匹配注释、引号和参数，再处理数字与单词。输入一半的文字也保留原样。
const tokens=/;|--[^\r\n]*|#(?!\{)[^\r\n]*|\/\*[\s\S]*?(?:\*\/|$)|'(?:''|\\[\s\S]|[^'\\])*(?:'|\\?$)|"(?:""|\\[\s\S]|[^"\\])*(?:"|\\?$)|`(?:``|\\[\s\S]|[^`\\])*(?:`|\\?$)|[$#]\{[^}]*\}?|(?::|@@?|\$)[\w.]+|(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?|[\p{L}_][\p{L}\p{M}\p{N}_$]*/gu
const escapeHTML=s=>s.replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;')
function literalType(token){
 if(/^--|^#(?!\{)|^\/\*/.test(token))return 'c'
 if(/^['"`]/.test(token))return 's'
 if(/^[\d.]/.test(token))return 'n'
}

// 保持行列位置，避免跨行注释两侧的可选条件合并为一行。
export function sqlCode(text,maskStrings=false){
 return text.replace(tokens,word=>{
  const type=literalType(word)
  if(type==='c'||maskStrings&&type==='s')return word.replace(/[^\r\n]/g,' ')
  return word
 })
}

// 只为本地示例找首个表名，不绑定查询范围。忽略注释、字符串和子查询外的括号。
export function firstSQLSource(text){
 let start
 for(const match of text.matchAll(tokens)){
  const word=match[0]
  if(start!==undefined&&text.slice(start,match.index).trim())start=undefined
  if(literalType(word)==='c'){
   if(start!==undefined)start=match.index+word.length
   continue
  }
  if(start!==undefined&&/^(?:[a-z_]\w*|`[a-z_]\w*`)$/i.test(word)){
   return word.replaceAll('`','')
  }
  start=/^(?:from|join)$/i.test(word)?match.index+word.length:undefined
 }
 return ''
}

export function* sqlTokens(text,catalog){
 for(const match of text.matchAll(tokens)){
  const word=match[0],start=match.index,end=start+word.length
  let type=literalType(word)
  if(!type&&text[start-1]!=='.'&&text[end]!=='.'){
   const name=word.toUpperCase()
   if(catalog.functions.has(name)&&/^\s*\(/.test(text.slice(end)))type='f'
   else if(catalog.keywords.has(name))type='k'
  }
  if(type)yield {start,end,type}
 }
}

export function highlightSQL(text,catalog){
 let html='',last=0
 for(const {start,end,type} of sqlTokens(text,catalog)){
  html+=escapeHTML(text.slice(last,start))
  html+='<span class="tk-'+type+'">'+escapeHTML(text.slice(start,end))+'</span>'
  last=end
 }
 return html+escapeHTML(text.slice(last))
}

// 分号只在字符串、注释和占位符外分隔语句。保留每条语句前的说明和原分号。
export function statementAt(body,caret){
 const statements=[]
 let start=0
 function collect(end){
  const part=body.slice(start,end),sql=part.trim()
  if(sql)statements.push({start:start+part.length-part.trimStart().length,sql,end})
  start=end+1
 }
 for(const match of body.matchAll(tokens)){
  const word=match[0]
  if(word===';')collect(match.index)
  else if(literalType(word)==='c'&&!body.slice(start,match.index).trim())start=match.index+word.length
 }
 collect(body.length)
 const target=statements.find(s=>caret<=s.end||(caret===s.end+1&&/\s/.test(body[caret]||'')))||statements.at(-1)
 return {start:target?.start??body.length,sql:target?.sql??'',multiple:statements.length>1}
}

function protectedPosition(text,at){
 for(const m of text.matchAll(tokens)){
  if(m.index>=at)break
  const word=m[0],end=m.index+word.length
  if(at>end)continue
  const type=literalType(word)
  if(type==='c')return at<end||!word.endsWith('*/')
  if(type==='s')return at<end||word.length===1||word.at(-1)!==word[0]
  if(/^[:@$#]/.test(word))return true
 }
 return false
}

export function suggestSQL(text,at,catalog,manual=false){
 const prefix=text.slice(0,at)
 const word=prefix.match(/[\p{L}\p{N}_$]+$/u)?.[0]||''
 const start=at-word.length
 if(!catalog.terms.length||(!manual&&word.length<2)||/[.:@$]/.test(text[start-1]||'')||protectedPosition(text,at))return null
 const end=at+(text.slice(at).match(/^[\p{L}\p{N}_$]+/u)?.[0].length||0)
 const upper=word.toUpperCase()
 const items=[]
 for(const term of catalog.terms){
  const name=term.name.toUpperCase()
  if(!name.startsWith(upper))continue
  if(!manual&&word===name&&term.kind==='keyword')continue
  items.push(term)
 }
 if(!items.length)return null
 return {start,end,items}
}

// 保留已有括号和分隔符。函数有参数时将光标放在括号内。
export function completeSQL(text,{start,end},item){
 const tail=text.slice(end)
 let insert=item.name,caret=start+insert.length
 if(item.kind==='function'){
  const existing=tail.match(/^\s*\(/)
  if(existing)caret+=existing[0].length
  else{
   insert+='()'
   caret+=item.signature===item.name+'()'?2:1
  }
 }else if(!/^[\s,;)]/.test(tail)){
  insert+=' '
  caret++
 }
 return {start,end,insert,caret}
}
