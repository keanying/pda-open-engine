/**
 * [INPUT]: Vue 响应式状态、模块权限、api/http.js 同源请求和 sqlLanguage 的词表索引。
 * [OUTPUT]: loadCatalog 合并并发加载。formatSQL 仅在显式请求时发送待排版的文本。
 * [POS]: SQL 编辑器与只读代码块共用词表。加载失败时保留原文编辑并允许重试。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {shallowRef} from 'vue'
import {canModule} from '../../store/identity.js'
import {serviceJSON} from '../../api/http.js'
import {compileCatalog} from './sqlLanguage.js'

export const catalog=shallowRef(compileCatalog([]))
export const catalogError=shallowRef(false)
// 仅有数据服务或标签中心权限的账号也能使用编辑工具。
const editorService=()=>['PDQ','PDD','PDT'].find(code=>canModule(code))?.toLowerCase()||'pdq'
let pending
export function loadCatalog(){
 if(!pending){
  pending=serviceJSON(editorService(),'/sql/catalog').then(terms=>{
   if(!Array.isArray(terms)||!terms.length)throw new Error('SQL 词表为空')
   catalog.value=compileCatalog(terms)
   catalogError.value=false
  }).catch(()=>{
   pending=null
   catalogError.value=true
  })
 }
 return pending
}

export async function formatSQL(sql){
 const result=await serviceJSON(editorService(),'/sql/format',{sql})
 if(typeof result?.sql!=='string'||!result.sql.trim())throw new Error('未收到格式化结果，已保留原文')
 return result.sql
}
