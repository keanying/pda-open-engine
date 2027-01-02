/**
 * [INPUT]: PDQ 文件、已完成的问数与口径摘要。本机追问可传正文核对上轮草稿。
 * [OUTPUT]: 按文件恢复对话。取最近两问和上一份方案。纯模型追问仅返回已写入且未改动的 AI 草稿。
 * [POS]: SqlAssistant 与离线 QueryAssistant 共用。查询行、血缘图、工具命中项、附带原文和撤销缓存不写入记录。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {summary} from './metricLineage.js'

function entry(turn){
  const {question,ask,model,draft,written,groups,columns,headers,steps,sqlNotice,catalog}=turn
  const {query,measures}=turn.context||turn
  const explanation=turn.lineage?summary(turn.lineage):turn.explanation
  return {question,ask:ask||turn.text,model,draft,written,query,measures,groups,columns,headers,steps,sqlNotice,explanation,catalog}
}

// 留出 SQL 正文和文件头空间。按完整问答截取，避免持久化未写完的 SQL。
export function conversation(turns,start,scope='',mode='assistant'){
  const saved=[]
  let remaining=192*1024,offset=0
  for(let i=turns.length-1;i>=0&&saved.length<100;i--){
    const t=turns[i]
    if(!t.question?.trim()||!(t.query||t.draft||t.ask||t.text||t.lineage||t.explanation||t.catalog))continue
    const raw=JSON.stringify(entry(t))
    remaining-=new TextEncoder().encode(raw).length
    if(remaining<0)break
    saved.unshift(JSON.parse(raw))
    if(i<start)offset++
  }
  return {mode,scope,start:offset,turns:saved}
}

export function restoreChat(chat,mode){
  if(chat?.mode!==mode||!Array.isArray(chat.turns))return {turns:[],start:0,scope:''}
  return JSON.parse(JSON.stringify(chat))
}

export function followUp(turns,start,body=''){
  const recent=turns.slice(start).filter(t=>t.ask||t.draft||t.query||t.lineage||t.explanation||t.catalog).slice(-2)
  const prior=recent.at(-1)
  const previous=prior?.query?{query:prior.query,measures:prior.measures}:prior?.context
  const result={history:recent.map(t=>t.question),previous}
  if(!previous&&prior?.written&&prior.draft&&prior.draft===body.trim()&&[...prior.draft].length<=4000){
    result.priorSQL=prior.draft
  }
  return result
}
