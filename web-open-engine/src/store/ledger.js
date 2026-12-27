/**
[INPUT]: 浏览器存储和设计稿样例。
[OUTPUT]: 共享列表与编辑、删除、状态变更接口。
[POS]: 仅修改本地演示记录。
[PROTOCOL]: Update this header on change, then check AGENTS.md
*/
import {reactive} from 'vue'
const cache=reactive({})
// v7：数据域可嵌套（增加「上级」列，最多 5 层），标签可单独移动文件夹（tagDirs）；旧版本地记录不再沿用
const prefix='pda.tables.v7.'
export function list(key,seed=[]){
 if(!cache[key])cache[key]=JSON.parse(localStorage.getItem(prefix+key)||'null')??seed.map((values,i)=>({id:i+1,values}))
 return cache[key]
}
export function commit(key,row,remove=false){
 const rows=list(key)
 const next=rows.filter(r=>r.id!==row.id)
 if(!remove)next.splice(Math.max(0,rows.findIndex(r=>r.id===row.id)),0,row)
 localStorage.setItem(prefix+key,JSON.stringify(next))
 rows.splice(0,rows.length,...next)
}
export function download(name,content,type='application/json'){
 const link=document.createElement('a')
 link.href=URL.createObjectURL(new Blob([content],{type}))
 link.download=name
 link.click()
 setTimeout(()=>URL.revokeObjectURL(link.href),1000)
}
