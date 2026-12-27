/**
 * [INPUT]: ledger 本地列表。
 * [OUTPUT]: 即席查询的文件夹与查询任务：queryDirs（行值 [路径]，路径用 / 分隔，最多 3 层）、queryTasks（行值 [名称, 所在文件夹路径, SQL, 更新时间]）；queryTree 组装成树，addDir / renameDir / removeDir（只有空文件夹可删）/ addTask / saveTask / renameTask / removeTask。
 * [POS]: PDQ 即席查询左侧导航使用。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {list,commit} from './ledger.js'
export const MAX_QUERY_DEPTH=3
const dirSeed=[['销售分析'],['销售分析/门店'],['销售分析/门店/日报'],['会员分析'],['临时查询']]
const taskSeed=[
 ['门店实付金额排行','销售分析/门店',"-- 各门店支付成功的实付金额，降序\nSELECT store_id, SUM(pay_amt) AS pay_amt_sum\nFROM dwd_order_detail\nWHERE pay_status = 'SUCCESS'\nGROUP BY store_id\nORDER BY pay_amt_sum DESC",'06-17 10:20'],
 ['门店日报 · 订单数','销售分析/门店/日报',"SELECT store_id, COUNT(order_id) AS order_cnt\nFROM dwd_order_detail\nGROUP BY store_id",'06-17 09:02'],
 ['渠道会员数','会员分析',"SELECT channel, COUNT(DISTINCT member_id) AS member_cnt\nFROM dwd_order_detail\nGROUP BY channel\nORDER BY member_cnt DESC",'06-16 18:40'],
 ['订单明细抽样','临时查询',"SELECT *\nFROM dwd_order_detail\nLIMIT 20",'06-16 15:11'],
]
const now=()=>{const d=new Date();return `${String(d.getMonth()+1).padStart(2,'0')}-${String(d.getDate()).padStart(2,'0')} ${d.toTimeString().slice(0,5)}`}
export const dirs=()=>list('queryDirs',dirSeed)
export const tasks=()=>list('queryTasks',taskSeed)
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
 for(const t of [...tasks()])if(t.values[1]===path||t.values[1].startsWith(path+'/'))commit('queryTasks',{...t,values:t.values.map((v,i)=>i===1?swap(v):v)})
 return ''
}
export function removeDir(path){if(!dirEmpty(path))return '文件夹里还有内容';const d=dirs().find(x=>x.values[0]===path);if(d)commit('queryDirs',d,true);return ''}
export function addTask(folder,name='未命名查询',sql='SELECT *\nFROM dwd_order_detail\nLIMIT 100'){
 let n=name,i=2;while(tasks().some(t=>t.values[0]===n&&t.values[1]===folder))n=name+' '+i++
 const row={id:Date.now(),values:[n,folder,sql,now()]};commit('queryTasks',row);return row
}
export function saveTask(id,sql){const t=tasks().find(x=>x.id===id);if(t)commit('queryTasks',{...t,values:[t.values[0],t.values[1],sql,now()]})}
export function renameTask(id,name){const t=tasks().find(x=>x.id===id);if(t&&name.trim())commit('queryTasks',{...t,values:[name.trim(),...t.values.slice(1)]})}
export function removeTask(id){const t=tasks().find(x=>x.id===id);if(t)commit('queryTasks',t,true)}
