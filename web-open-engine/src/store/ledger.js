/**
[INPUT]: 登录账号与建号来源、浏览器存储和设计稿样例。
[OUTPUT]: list 复用响应式列表。readList 读取快照。commit 写单条变更，writeList 整批写入。
[POS]: 仅修改本地演示记录。
[PROTOCOL]: Update this header on change, then check AGENTS.md
*/
import {reactive} from 'vue'
import {identity,scoped} from './identity.js'
const cache=reactive({})
// v7：数据域可嵌套（增加「上级」列，最多 5 层），标签可单独移动文件夹（tagDirs）；旧版本地记录不再沿用
const prefix=scoped('pda.tables.v7.')
export function readList(key,seed=[]){
 if(identity.user?.managed && ['history','tasks','messages'].includes(key))seed=[]
 return JSON.parse(localStorage.getItem(prefix+key)||'null')??seed.map((values,i)=>({id:i+1,values}))
}
export function list(key,seed=[]){
 if(!cache[key])cache[key]=readList(key,seed)
 return cache[key]
}
export function commit(key,row,remove=false,base=list(key)){
 const next=base.filter(r=>r.id!==row.id)
 if(!remove)next.splice(Math.max(0,base.findIndex(r=>r.id===row.id)),0,row)
 writeList(key,next)
}
export function writeList(key,next){
 localStorage.setItem(prefix+key,JSON.stringify(next))
 const rows=list(key)
 rows.splice(0,rows.length,...next)
}
export function download(name,content,type='application/json'){
 const link=document.createElement('a')
 link.href=URL.createObjectURL(new Blob([content],{type}))
 link.download=name
 link.click()
 setTimeout(()=>URL.revokeObjectURL(link.href),1000)
}
