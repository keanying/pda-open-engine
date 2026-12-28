/**
 * [INPUT]: 文件名、创建人、本地创建日期和代码原文。
 * [OUTPUT]: 生成文件头、定位手填字段、对齐变更列。fileView 在完整文件与折叠正文之间转换。
 * [POS]: PDQ 查询和 PDG 脚本共用 # 注释。注释保存在原文中，不另存表单副本。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
const top='# ---------------------------------------------------------------------------'
const rule='# ----------------------------------------------------------------------------'
const file='# 文件   : '
const purpose='# 用途   : '
const note='# 说明   : '
const history=[
 rule,'# 变更记录:',rule,
 '# 序号 | 日期       | 变更人 | 变更类型 | 变更说明',
 '# -----|------------|--------|----------|-------------------------------------'
].join('\n')
export const emptyChange='#      |            |        |          | '
const singleLine=value=>value.replace(/[\r\n]+/g,' ').trim()
const pad=n=>String(n).padStart(2,'0')

export function createSQLFile(name,author,created,sql){
 const date=[created.getFullYear(),pad(created.getMonth()+1),pad(created.getDate())].join('-')
 return [
  top,file+singleLine(name),purpose,'# 作者   : '+singleLine(author),'# 日期   : '+date,
  note,history,emptyChange,rule,'',sqlBody(sql)
 ].join('\n')
}

// 只识别完整的文件头。普通注释、标签说明、SQL 字面量都属于原正文。
export function sqlHeader(sql){
 // Shell 的解释器声明必须留在第一行，且随文件头一起排除在正文之外。
 const start=sql.startsWith('#!')?sql.indexOf('\n')+1:0
 if(!sql.startsWith(top+'\n'+file,start))return ''
 const table=sql.indexOf('\n'+history+'\n')
 if(table<0)return ''
 const end=sql.indexOf('\n'+rule,table+history.length)
 if(end<0)return ''
 const last=end+1+rule.length
 if(sql[last]&&sql[last]!=='\n')return ''
 if(sql.slice(0,last).split('\n').some(line=>!line.startsWith('#')))return ''
 return sql.slice(0,last+(sql.startsWith('\n\n',last)?2:sql[last]==='\n'?1:0))
}
export function sqlBody(sql){
 return sql.slice(sqlHeader(sql).length)
}

// 折叠只隐藏文件头。编辑时按原文拼回，保留注释、空行和真实行号。
export function fileView(sql,header,folded){
 const hidden=folded?header:''
 const prefix=hidden&&!hidden.endsWith('\n')?hidden+'\n':hidden
 return {
  text:sql.slice(hidden.length),
  header:folded?'':header,
  lineOffset:prefix.split('\n').length-1,
  toFile:text=>text?prefix+text:hidden
 }
}
export function renameSQLFile(sql,name){
 if(!sqlHeader(sql))return sql
 const first=sql.indexOf('\n'+file)+1
 return sql.slice(0,first)+file+singleLine(name)+sql.slice(sql.indexOf('\n',first))
}
export function withSQLBody(header,sql){
 if(!header)return sql
 return header.replace(/\n*$/,'\n\n')+sqlBody(sql)
}

// Tab 离开变更行时补齐列宽。保留用户输入的内容及最后一列中的竖线。
export function alignChange(row){
 const values=row.slice(1).split('|')
 if(values.length<5)return row
 const columns=[4,10,6,8].map((width,i)=>{
  const text=values[i].trim()
  const used=Array.from(text).reduce((n,c)=>n+(/[^\x00-\xff]/.test(c)?2:1),0)
  return text+' '.repeat(Math.max(width-used,0))
 })
 return '# '+columns.join(' | ')+' | '+values.slice(4).join('|').trimStart()
}

// Tab 顺序为用途、说明、每条变更的五列、正文。偏移与编辑器共用 UTF-16 单位。
export function fileFields(header){
 if(!header)return []
 const fields=[]
 for(const [key,prefix] of [['purpose',purpose],['note',note]]){
  const pos=header.indexOf('\n'+prefix.trimEnd())
  if(pos===-1)continue
  const first=pos+1+prefix.trimEnd().length
  const end=header.indexOf('\n',first)
  fields.push({key,start:first+(header[first]===' '?1:0),end})
 }
 let pos=header.indexOf(history)+history.length+1
 const footer=header.lastIndexOf(rule)
 while(pos<footer){
  const end=header.indexOf('\n',pos)
  const row=header.slice(pos,end)
  let start=1,column=0
  for(let i=1;i<=row.length;i++){
   if(i!==row.length&&(row[i]!=='|'||column===4))continue
   const value=row.slice(start,i)
   const first=start+(value.startsWith(' ')?1:0)
   const last=i-(row[i]==='|'&&value.endsWith(' ')?1:0)
   fields.push({key:'change',start:pos+first,end:pos+Math.max(first,last)})
   column++
   start=i+1
  }
  pos=end+1
 }
 fields.push({key:'body',start:header.length,end:header.length})
 return fields
}
