/**
 * [INPUT]: PDQ 的当前文件、问数答复及口径摘要。仅取已完成的回复。
 * [OUTPUT]: 按文件恢复对话。新对话保留旧记录，追问仅带当前对话最近两问和上一份方案。
 * [POS]: SqlAssistant 与离线 QueryAssistant 共用。查询行、血缘图、附带的原文和撤销缓存不写入记录。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {summary} from './metricLineage.js'

function entry(turn){
  const {question,ask,model,draft,written,groups,columns,headers,steps,sqlNotice}=turn
  const {query,measures}=turn.context||turn
  const explanation=turn.lineage?summary(turn.lineage):turn.explanation
  return {question,ask:ask||turn.text,model,draft,written,query,measures,groups,columns,headers,steps,sqlNotice,explanation}
}

// 留出 SQL 正文和文件头空间。按完整问答截取，避免持久化未写完的 SQL。
export function conversation(turns,start,scope='',mode='assistant'){
  const saved=[]
  let remaining=192*1024,offset=0
  for(let i=turns.length-1;i>=0&&saved.length<100;i--){
    const t=turns[i]
    if(!t.question?.trim()||!(t.query||t.draft||t.ask||t.text||t.lineage||t.explanation))continue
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

export function followUp(turns,start){
  const recent=turns.slice(start).filter(t=>t.ask||t.draft||t.query||t.lineage||t.explanation).slice(-2)
  const prior=recent.at(-1)
  return {
    history:recent.map(t=>t.question),
    previous:prior?.query?{query:prior.query,measures:prior.measures}:prior?.context
  }
}
