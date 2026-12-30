/**
 * [INPUT]: 当前账号、ledger 提供列表、最新存储快照和单条写入。mock.currentUser 和 sqlFile 提供文件头。
 * [OUTPUT]: 无业务数据的账号从 SELECT 1 开始。维护三级文件夹、查询文件和选中项。另一窗口改过同一文件时另存副本。
 * [POS]: 查询文件全文存在 queryTasks。仅选中项使用 sessionStorage，避免不同窗口互相切换文件。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {list,readList,writeList,commit} from './ledger.js'
import {mock} from '../mock/mock.js'
import {createSQLFile,renameSQLFile} from './sqlFile.js'
export const MAX_QUERY_DEPTH=3
const minimal=!!identity.user && (identity.user.managed || (!identity.user.data?.allModels && !identity.user.data?.models?.length))
const dirSeed=minimal?[['临时查询']]:[['销售分析'],['销售分析/门店'],['销售分析/门店/日报'],['会员分析'],['临时查询']]
const taskSeed=minimal?[['我的查询','临时查询',createSQLFile('我的查询',mock.currentUser.name,new Date(),'SELECT 1'),'']]:[
 ['门店实付金额排行','销售分析/门店',"-- 各门店支付成功的实付金额，降序\nSELECT store_id, SUM(pay_amt) AS pay_amt_sum\nFROM dwd_order_detail\nWHERE pay_status = 'SUCCESS'\nGROUP BY store_id\nORDER BY pay_amt_sum DESC",'06-17 10:20'],
 ['门店日报 · 订单数','销售分析/门店/日报',"SELECT store_id, COUNT(order_id) AS order_cnt\nFROM dwd_order_detail\nGROUP BY store_id",'06-17 09:02'],
 ['渠道会员数','会员分析',"SELECT channel, COUNT(DISTINCT member_id) AS member_cnt\nFROM dwd_order_detail\nGROUP BY channel\nORDER BY member_cnt DESC",'06-16 18:40'],
 ['订单明细抽样','临时查询',"SELECT *\nFROM dwd_order_detail\nLIMIT 20",'06-16 15:11'],
]
const now=(d=new Date())=>{return `${String(d.getMonth()+1).padStart(2,'0')}-${String(d.getDate()).padStart(2,'0')} ${d.toTimeString().slice(0,5)}`}
export const dirs=()=>list('queryDirs',dirSeed)
export const tasks=()=>list('queryTasks',taskSeed)
const latestTasks=()=>readList('queryTasks',taskSeed)
import {identity,scoped} from './identity.js'
const selectionKey=scoped('pda.query.current')
export function activeTaskId(){
 let id
 try{id=Number(sessionStorage.getItem(selectionKey))}catch{/* 禁用会话存储时打开首项。 */}
 return tasks().find(t=>t.id===id)?.id??tasks()[0]?.id??0
}
export function rememberTask(id){
 try{sessionStorage.setItem(selectionKey,String(id))}catch{/* 选中项不影响文件保存。 */}
}
export const depthOf=p=>p?p.split('/').length:0
const leaf=p=>p.split('/').pop()
// 树：文件夹节点 {path,name,depth,dirs,tasks}
export function queryTree(){
 const node=p=>({path:p,name:p?leaf(p):'',depth:depthOf(p),dirs:dirs().filter(d=>{const v=d.values[0];return v.startsWith(p?p+'/':'')&&depthOf(v)===depthOf(p)+1}).map(d=>node(d.values[0])),tasks:tasks().filter(t=>t.values[1]===p)})
 return node('')
}
export const dirEmpty=p=>!dirs().some(d=>d.values[0].startsWith(p+'/'))&&!tasks().some(t=>t.values[1]===p)
export function addDir(parent,name){
 const path=(parent?parent+'/':'')+name.trim()
 if(!name.trim()||name.includes('/'))return '名称不能为空，也不能包含 /'
 if(depthOf(path)>MAX_QUERY_DEPTH)return `文件夹最多 ${MAX_QUERY_DEPTH} 层`
 if(dirs().some(d=>d.values[0]===path))return '已有同名文件夹'
 commit('queryDirs',{id:Date.now(),values:[path]});return ''
}
export function renameDir(path,name){
 const to=path.split('/').slice(0,-1).concat(name.trim()).join('/')
 if(!name.trim()||name.includes('/'))return '名称不能为空，也不能包含 /'
 if(to!==path&&dirs().some(d=>d.values[0]===to))return '已有同名文件夹'
 const swap=v=>v===path?to:v.startsWith(path+'/')?to+v.slice(path.length):v
 for(const d of [...dirs()])if(d.values[0]===path||d.values[0].startsWith(path+'/'))commit('queryDirs',{...d,values:[swap(d.values[0])]})
 const rows=latestTasks()
 for(const row of rows)row.values[1]=swap(row.values[1])
 writeList('queryTasks',rows)
 return ''
}
export function removeDir(path){if(!dirEmpty(path))return '文件夹里还有内容';const d=dirs().find(x=>x.values[0]===path);if(d)commit('queryDirs',d,true);return ''}
export function addTask(folder,name='未命名查询',sql=minimal?'SELECT 1':'SELECT *\nFROM dwd_order_detail\nLIMIT 100'){
 return createTask(latestTasks(),folder,name,(n,created)=>createSQLFile(n,mock.currentUser.name,created,sql))
}
function createTask(rows,folder,name,content){
 const created=new Date()
 const base=name.replace(/[\r\n]+/g,' ').trim()||'未命名查询'
 const ext=base.match(/\.sql$/i)?.[0]||''
 const stem=base.slice(0,base.length-ext.length)
 let n=base,id=created.getTime()
 for(let i=2;rows.some(t=>t.values[0]===n&&t.values[1]===folder);i++)n=stem+' '+i+ext
 while(rows.some(t=>t.id===id))id++
 const text=content(n,created)
 const row={id,values:[n,folder,text,now(created)]}
 commit('queryTasks',row,false,rows)
 rememberTask(id)
 return row
}
export function saveTask(id,sql){
 const previous=tasks().find(t=>t.id===id)
 if(!previous)return
 // 合并到最新列表，保护其他标签页编辑的文件。同一文件发生冲突时保留两份。
 const rows=latestTasks(),current=rows.find(t=>t.id===id)
 const [name,folder,text]=(current||previous).values
 if(!current||(text!==previous.values[2]&&text!==sql)){
  const copy=name.replace(/(\.sql)?$/i,' · 副本$1')
  return createTask(rows,folder,copy,n=>renameSQLFile(sql,n))
 }
 const row={...current,values:[name,folder,sql,now()]}
 commit('queryTasks',row,false,rows)
 return row
}
export function renameTask(id,name){
 const rows=latestTasks(),t=rows.find(x=>x.id===id)
 if(!t||!name.trim())return
 const [,folder,sql,updated]=t.values
 commit('queryTasks',{...t,values:[name.trim(),folder,renameSQLFile(sql,name),updated]},false,rows)
}
export function removeTask(id){
 const rows=latestTasks(),t=rows.find(x=>x.id===id)
 if(t)commit('queryTasks',t,true,rows)
}
