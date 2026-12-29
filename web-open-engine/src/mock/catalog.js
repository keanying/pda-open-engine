/**
 * [INPUT]: PDS 数据授权、本地列表（业务域、数据域、数据源、模型、标签）与 shared/samples/pdq.json 中的脱敏样例。
 * [OUTPUT]: 按可读列生成模型查询。业务域→数据域树、模型的下游服务、数据源的表与汇总引用、模型字段与样例数据、标签引用的字段、任务日志、审批规则（按申请类型、数据等级和明文范围生成审批链，区分查询与 API 调用，校验有效期和导出资格）与节点和消息正文。
 * [POS]: 来源变化：syncTables 比对删表与结构变化，tagIssue / modelIssue 给出暂停计算的标签、受影响下游与通知对象。模型预划分：matchDomain / syncTables（规则配在数据域上，命中为待确认，确认后进目录）。授权期限：addPeriod / expiryState / grant（N 年最长 3 年，通过时起算，续期顺延）。PDT 资产组织、PDA 任务 / 审批 / 消息详情共用的演示数据，只读计算，不写存储。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import specs from '../../../shared/samples/pdq.json' with { type: 'json' }
import {resources} from './resources.js'
import {list,commit} from '../store/ledger.js'
import {identity,canField,canModel,canTag} from '../store/identity.js'

export const UNASSIGNED='未划分'
const rows=key=>list(key,resources[key].seed)

// ---------- 业务域 → 数据域文件夹（可嵌套，业务域算第 1 层，最多 MAX_DEPTH 层） ----------
// 数据域列：数据域、编码、业务域（所在根业务域）、负责人、说明、表名匹配、上级（上级数据域，空为直接挂在业务域下）
export const MAX_DEPTH=5
const D={name:0,code:1,business:2,owner:3,note:4,rule:5,parent:6}
const node=(d,depth)=>({id:d.id,name:d.values[D.name],code:d.values[D.code],business:d.values[D.business],owner:d.values[D.owner],note:d.values[D.note]||'',rule:d.values[D.rule]||'',parent:d.values[D.parent]||'',depth,children:[]})
export function domainTree(){
 const domains=rows('domains')
 const grow=(business,parent,depth)=>domains.filter(d=>d.values[D.business]===business&&(d.values[D.parent]||'')===parent).map(d=>{const n=node(d,depth);n.children=grow(business,n.name,depth+1);return n})
 return rows('business').map(b=>({id:b.id,name:b.values[0],code:b.values[1],owner:b.values[2],note:b.values[3]||'',depth:1,children:grow(b.values[0],'',2)}))
}
// 所有数据域（先序），可限定业务域；每项带 depth（业务域为 1）
export function flatDomains(business){
 const out=[],walk=list=>list.forEach(d=>{out.push(d);walk(d.children)})
 domainTree().filter(b=>!business||b.name===business).forEach(b=>walk(b.children))
 return out
}
export const findDomain=name=>flatDomains().find(d=>d.name===name)
export const businessOf=domain=>findDomain(domain)?.business||''
// 文件夹路径：[业务域, 数据域…]
export function domainPath(name){
 const d=findDomain(name); if(!d)return []
 const up=[]; for(let p=d;p;p=p.parent?findDomain(p.parent):null)up.unshift(p.name)
 return [d.business,...up]
}
// 数据域及其所有下级数据域的名称
export function subtree(name){const d=findDomain(name);const out=[];const walk=n=>{out.push(n.name);n.children.forEach(walk)};if(d)walk(d);return out}
const height=n=>1+Math.max(0,...n.children.map(height))
// 文件夹里的直接内容：下级文件夹、模型、标签（模型和标签都可单独移动到别的文件夹）
export function folderContent(key){
 const [k,name]=[key.slice(0,1),key.slice(2)]
 if(k==='b'){const b=domainTree().find(x=>x.name===name);return {folders:b?.children.length||0,models:0,tags:0}}
 const d=findDomain(name)
 return {folders:d?.children.length||0,models:modelsIn(name).length,tags:tagsIn(name).length}
}
export const folderEmpty=key=>{const c=folderContent(key);return !c.folders&&!c.models&&!c.tags}
// 移动文件夹的可选目标：业务域或数据域，排除自身及下级，且移动后不超过 MAX_DEPTH 层
export function moveTargets(name){
 const d=findDomain(name); if(!d)return []
 const own=subtree(name),h=height(d)
 return [...domainTree().map(b=>({key:'b:'+b.name,label:b.name,depth:1})),...flatDomains().filter(x=>!own.includes(x.name)).map(x=>({key:'d:'+x.name,label:domainPath(x.name).join(' › '),depth:x.depth}))]
  .filter(t=>t.depth+h<=MAX_DEPTH&&t.key!==(d.parent?'d:'+d.parent:'b:'+d.business))
}
const setDomain=(row,i,v)=>commit('domains',{...row,values:Object.assign([...row.values],{[i]:v})})
export function moveFolder(name,target){
 const row=rows('domains').find(r=>r.values[D.name]===name); if(!row)return
 const [k,t]=[target.slice(0,1),target.slice(2)]
 const business=k==='b'?t:findDomain(t).business
 const vals=[...row.values];vals[D.business]=business;vals[D.parent]=k==='b'?'':t
 commit('domains',{...row,values:vals})
 // 下级文件夹和其中的模型跟着换业务域
 for(const n of subtree(name)){
  const r=rows('domains').find(x=>x.values[D.name]===n);if(r&&r.values[D.business]!==business)setDomain(r,D.business,business)
  for(const m of models().filter(m=>m.values[M.domain]===n))commit('models',{...m,values:m.values.map((x,i)=>i===M.business?business:x)})
 }
}
// 更名：同步下级文件夹的「上级」、模型和标签的归属；业务域更名同步其下数据域和模型
export function renameFolder(key,to){
 const [k,from]=[key.slice(0,1),key.slice(2)]
 if(k==='b'){
  const b=rows('business').find(r=>r.values[0]===from);if(!b)return
  commit('business',{...b,values:b.values.map((x,i)=>i?x:to)})
  for(const r of rows('domains').filter(r=>r.values[D.business]===from))setDomain(r,D.business,to)
  for(const m of models().filter(m=>m.values[M.business]===from))commit('models',{...m,values:m.values.map((x,i)=>i===M.business?to:x)})
  return
 }
 const row=rows('domains').find(r=>r.values[D.name]===from);if(!row)return
 setDomain(row,D.name,to)
 for(const r of rows('domains').filter(r=>r.values[D.parent]===from))setDomain(r,D.parent,to)
 for(const m of models().filter(m=>m.values[M.domain]===from))commit('models',{...m,values:m.values.map((x,i)=>i===M.domain?to:x)})
 for(const t of list('tagDirs',[]).filter(t=>t.values[1]===from))commit('tagDirs',{...t,values:[t.values[0],to]})
}
// 移动模型 / 标签到别的数据域
export function moveModel(name,domain){const m=modelRow(name);if(m)commit('models',{...m,values:m.values.map((x,i)=>i===M.domain?domain:i===M.business?businessOf(domain):i===M.assign?'已确认':x)})}
export function moveTag(name,domain){
 const old=list('tagDirs',[]).find(t=>t.values[0]===name)
 commit('tagDirs',{id:old?.id||Date.now(),values:[name,domain]})
}

// ---------- 模型：列顺序见 resources.models.columns ----------
// 模型、表名、数据源、业务域、数据域、等级、字段数（模型只有物理表模型，每张表一个）
export const M={name:0,table:1,source:2,business:3,domain:4,level:5,count:6,assign:7,src:8}
export const models=()=>rows('models').filter(m=>canModel(m.values[M.table]))
export const modelRow=name=>models().find(m=>m.values[0]===name||m.values[1]===name)
// 目录只收已确认划分的模型；待确认的只在模型管理中出现
export const confirmed=m=>!!m.values[M.domain]&&m.values[M.assign]!=='待确认'&&m.values[M.src]!=='已归档'
export const modelsIn=domain=>models().filter(m=>m.values[M.domain]===domain&&confirmed(m))
// ---------- 模型预划分 ----------
// 规则配在数据域上（表名匹配，* 为通配，多条用逗号分隔）；一张表命中多个数据域时取匹配文字最长的一条。
// 命中的表标为「待确认」并带上建议的业务域 / 数据域，人工确认后才进入目录；未命中的为「未划分」。
const glob=p=>new RegExp('^'+p.trim().replace(/[.+?^${}()|[\]\\]/g,'\\$&').replace(/\*/g,'.*')+'$','i')
export function matchDomain(table){
 let best=null
 for(const d of flatDomains())for(const p of (d.rule||'').split(/[,，\s]+/).filter(Boolean)){
  const len=p.replace(/\*/g,'').length
  if(glob(p).test(table)&&(!best||len>best.len))best={business:d.business,domain:d.name,pattern:p,len}
 }
 return best
}
// ---------- 来源变化 ----------
// 同步时比对数据源：表被删 → 「来源已删除」，依赖标签暂停计算，数据负责人确认后归档（表恢复则自动取消）；
// 新增字段自动同步；字段被删或改类型 → 「来源已变更」，只有引用这些字段的标签暂停计算，负责人「确认变更」后恢复（引用已删字段的标签须改口径）。
// 通知数据域负责人（处理）和受影响标签、API、查询方案的负责人（影响），都进消息中心「资产」类。
export const DRIFT={dwd_order_detail:{added:[['coupon_amt','优惠金额','DECIMAL(12,2)','订单使用优惠券抵扣的金额']],removed:['channel'],retyped:[['pay_amt','DECIMAL(12,2)','VARCHAR(20)']]}}
const consumers={订单明细模型:[['API','门店支付金额日汇总接口'],['查询方案','门店支付金额 · 近 30 日']],会员标签旧表:[['API','会员标签画像'],['查询方案','会员分层月报']]}
export const SRC_BAD=['来源已删除','来源已变更']
const drifted=m=>DRIFT[m?.values[M.table]]&&['来源已变更','已确认变更'].includes(m?.values[M.src])
// 标签受来源影响的说明；空串表示正常
export function tagIssue(name){
 const t=tags().find(x=>x.values[0]===name),m=t&&modelRow(t.values[3])
 const st=m?.values[M.src]
 if(!st)return ''
 if(st==='来源已删除')return '来源表已删除，暂停计算'
 if(st==='已归档')return '来源模型已归档，停止计算'
 if(!drifted(m))return ''
 const d=DRIFT[m.values[M.table]],fs=tagFields(name)
 const gone=fs.filter(f=>d.removed.includes(f)),re=fs.filter(f=>d.retyped.some(r=>r[0]===f))
 if(st==='来源已变更'&&(gone.length||re.length))return '引用字段 '+[...gone.map(f=>f+' 已删除'),...re.map(f=>f+' 类型已变更')].join('、')+'，暂停计算'
 if(gone.length)return '引用字段 '+gone.join('、')+' 已删除，需修改口径'
 return ''
}
// 模型的来源问题：状态、变更明细、受影响的下游与通知对象
export function modelIssue(name){
 const m=modelRow(name),st=m?.values[M.src]
 if(!m||!SRC_BAD.includes(st))return null
 const d=st==='来源已变更'?DRIFT[m.values[M.table]]:null
 const owner=findDomain(m.values[M.domain])?.owner||'王振宇'
 const paused=tagsOf(name).filter(t=>tagIssue(t.values[0])).map(t=>t.values[0])
 return {state:st,table:m.values[M.table],source:m.values[M.source],changes:d?[...d.added.map(f=>['新增',f[0]+' '+f[2],'已自动同步']),...d.removed.map(f=>['删除',f,'']),...d.retyped.map(([f,a,b])=>['改类型',f+' '+a+' → '+b,''])]:[],
  paused,consumers:consumers[name]||[],owner,notified:[owner+'（数据负责人）',...(paused.length||(consumers[name]||[]).length?['林晓（下游负责人）']:[])]}
}
// 处理来源问题：确认变更 → 已确认变更；归档 → 已归档（移出目录，记录保留）
export function setSource(name,v){const m=modelRow(name);if(m)commit('models',{...m,values:m.values.map((x,i)=>i===M.src?v:x)})}
function notify(title){commit('messages',{id:Date.now()+Math.random(),values:[title,'资产','未读']})}
// 同步数据源表：把还没有登记为模型的表加入模型管理，并按规则预划分；同时比对已登记表的删除与结构变化
export function syncTables(){
 const out={added:[],pending:0,free:0,deleted:[],changed:[],restored:[]}
 const exist=new Set(Object.values(tablesBySource).flat().map(t=>t[0]))
 for(const m of models()){
  const st=m.values[M.src],t=m.values[M.table],set=v=>commit('models',{...m,values:m.values.map((x,i)=>i===M.src?v:x)})
  if(st==='已归档')continue
  if(!exist.has(t)){if(st!=='来源已删除'){set('来源已删除');out.deleted.push(m.values[0]);notify(m.values[0]+' 来源表已删除')}continue}
  if(st==='来源已删除'){set('正常');out.restored.push(m.values[0]);continue}
  if(DRIFT[t]&&st==='正常'){set('来源已变更');out.changed.push(m.values[0]);notify(m.values[0]+' 来源结构已变更')}
 }
 for(const [source,tables] of Object.entries(tablesBySource))for(const [table,cn,,level,count] of tables){
  if(modelRow(table))continue
  const hit=matchDomain(table)
  commit('models',{id:Date.now()+out.added.length,values:[cn,table,source,hit?.business||'',hit?.domain||'',level||'F2',String(count||5),hit?'待确认':'未划分','正常']})
  out.added.push(table);hit?out.pending++:out.free++
 }
 return out
}
export const tags=()=>rows('definition').filter(t=>canTag(t.values[1]))
// 标签列：标签、编码、类型、模型、等级、口径、状态
export const tagsOf=model=>tags().filter(t=>t.values[3]===model)
// 标签所在文件夹：单独移动过的按 tagDirs，否则跟随来源模型的数据域
export const tagDomain=name=>list('tagDirs',[]).find(t=>t.values[0]===name)?.values[1]||modelRow(tags().find(t=>t.values[0]===name)?.values[3]||'')?.values[M.domain]||''
export const tagsIn=domain=>tags().filter(t=>tagDomain(t.values[0])===domain)

// 字段：字段名、中文名、类型、说明；样例数据按字段顺序
const generic=(row)=>{
 const t=row.values[M.table]
 return {fields:[['id','主键','BIGINT','记录主键'],['biz_date','业务日期','DATE','数据所属业务日期'],['name','名称','VARCHAR(64)',`${row.values[0]}名称`],['amount','数值','DECIMAL(18,2)','业务数值，按表注释解释'],['updated_at','更新时间','DATETIME','最近一次同步时间']],
  rows:[1,2,3].map(i=>[String(i),'2025-06-1'+(6+i%2),`${row.values[0]} ${i}`,(i*123.4).toFixed(2),'2025-06-18 06:0'+i]),generic:!specs[t]||specs[t].generic}
}
// 按原始字段顺序先筛行再投影，过滤字段本身不必公开。
function visibleSpec(table, spec){
 const access=identity.user?.data
 const rule=access?.rows?.[table]
 if(!rule&&!access?.fields?.[table])return spec
 const index=rule?spec.fields.findIndex(f=>f.field===rule.field):-1
 const raw=rule?spec.rows.filter(row=>index>=0&&rule.values.includes(row[index])):spec.rows
 const columns=spec.fields.flatMap((f,i)=>canField(table,f.field)?[i]:[])
 return {...spec,fields:columns.map(i=>spec.fields[i]),rows:raw.map(row=>columns.map(i=>row[i]))}
}
export function modelSpec(name){
 const row=modelRow(name); if(!row)return {fields:[],rows:[]}
 const base=Object.hasOwn(specs,row.values[M.table])?specs[row.values[M.table]]:null
 const s=!base||base.generic?generic(row):base
 const fields=s.fields.map(([field,cn,type,desc])=>({field,cn,type,desc,tag:fieldTag(row.values[0],field)}))
 if(!drifted(row))return visibleSpec(row.values[M.table],{...s,fields})
 // 来源结构变化：新增字段已同步；删除、改类型的字段标出变化
 const d=DRIFT[row.values[M.table]]
 for(const f of fields){
  if(d.removed.includes(f.field))f.change='已删除'
  const r=d.retyped.find(x=>x[0]===f.field);if(r){f.change='改类型';f.was=r[1];f.type=r[2]}
 }
 return visibleSpec(row.values[M.table],{...s,fields:[...fields,...d.added.map(([field,cn,type,desc])=>({field,cn,type,desc,tag:null,change:'新增'}))],rows:s.rows.map(r=>[...r,...d.added.map(()=>'0.00')])})
}
// 已知模型和字段均来自本地目录。受限模型只向查询页投影可读字段。
export function modelSQL(name) {
 const row=modelRow(name)
 if(!row)return ''
 const table=row.values[M.table]
 const fields=identity.user?.data?.fields?.[table]
 return 'SELECT '+(fields ? fields.join(', ') : '*')+'\nFROM '+table+'\nLIMIT 100'
}
// 字段所在模型：按字段名在已知模型中查找
export function fieldModel(field){return models().find(m=>canField(m.values[M.table],field)&&(specs[m.values[M.table]]?.fields||[]).some(f=>f[0]===field))?.values[0]||''}
// 基础标签直接对应模型字段。其他标签按定义记录引用字段。
const tagFieldMap={
 支付金额合计:['pay_amt','pay_status','pay_time'],支付人数:['member_id','pay_status'],客单价:['pay_amt','member_id','pay_status'],
 大额订单:['pay_amt'],复购人数:['member_id','pay_time'],单笔实付金额:['pay_amt']
}
export const tagFields=name=>tagSpec(name)?.fields||tagFieldMap[name]||[]
// ---------- 标签定义（挂在模型上）：SQL 新建或可视化新建 ----------
// spec：{mode:'sql'|'visual', fn, field, grain, filter, join:{model,key,on}, sql, fields}
// fn：SUM / COUNT / COUNT_DISTINCT / AVG / MAX / MIN / FLAG（条件标记，满足过滤条件为 1）
export const TAG_FUNCS=[['SUM','求和'],['COUNT','计数'],['COUNT_DISTINCT','去重计数'],['AVG','平均值'],['MAX','最大值'],['MIN','最小值'],['FLAG','条件标记']]
const seedSpecs={
 支付金额合计:{mode:'visual',fn:'SUM',field:'pay_amt',grain:'store_id',filter:"pay_status = 'SUCCESS'"},
 支付人数:{mode:'visual',fn:'COUNT_DISTINCT',field:'member_id',grain:'store_id',filter:"pay_status = 'SUCCESS'"},
 客单价:{mode:'visual',fn:'AVG',field:'pay_amt',grain:'store_id',filter:"pay_status = 'SUCCESS'"},
 大额订单:{mode:'visual',fn:'FLAG',field:'pay_amt',grain:'',filter:'pay_amt >= 1000'},
 复购人数:{mode:'sql',sql:"SELECT store_id, COUNT(DISTINCT member_id) AS repurchase_users\nFROM dwd_order_detail\nWHERE pay_status = 'SUCCESS'\nGROUP BY store_id"}
}
export function tagSpec(name){const t=tags().find(x=>x.values[0]===name);return t?(t.spec||seedSpecs[name]||null):null}
// 由 spec 生成 SQL（可视化新建时预览，也是保存后的计算口径）
export function specSql(spec,model){
 const m=modelRow(model),table=m?.values[M.table]||'table'
 if(spec.mode==='sql')return spec.sql||''
 const j=spec.join?.model?modelRow(spec.join.model):null
 const col=f=>j&&!fieldsOf(model).includes(f)?'b.'+f:(j?'a.':'')+f
 const expr=spec.fn==='FLAG'?`CASE WHEN ${spec.filter||'1=1'} THEN 1 ELSE 0 END`:spec.fn==='COUNT_DISTINCT'?`COUNT(DISTINCT ${col(spec.field)})`:`${spec.fn}(${col(spec.field)})`
 const from=j?`${table} a\nLEFT JOIN ${j.values[M.table]} b ON a.${spec.join.key} = b.${spec.join.on}`:table
 const grain=spec.grain?col(spec.grain):''
 const where=spec.fn!=='FLAG'&&spec.filter?`\nWHERE ${spec.filter}`:''
 return `SELECT ${grain?grain+', ':''}${expr} AS tag_value\nFROM ${from}${where}${grain&&spec.fn!=='FLAG'?'\nGROUP BY '+grain:''}`
}
const fieldsOf=model=>modelSpec(model).fields.map(f=>f.field)
// 从 SQL 中识别函数、字段和粒度，用于数据阅览计算样例值
export function parseSql(sql){
 const fn=sql.match(/\b(SUM|COUNT|AVG|MAX|MIN)\s*\(\s*(DISTINCT\s+)?([\w.]+)\s*\)/i)
 const grain=sql.match(/GROUP\s+BY\s+([\w.]+)/i)?.[1]?.replace(/^\w+\./,'')||''
 const filter=sql.match(/WHERE\s+([\s\S]+?)(?:\s+GROUP\s+BY|$)/i)?.[1]?.trim()||''
 if(!fn)return null
 return {fn:fn[2]?'COUNT_DISTINCT':fn[1].toUpperCase(),field:fn[3].replace(/^\w+\./,''),grain,filter}
}
const num=v=>parseFloat(String(v).replace(/,/g,''))
// 过滤条件：支持 字段 = 'x' / 字段 >= 1000 等，用 AND 连接
function passes(filter,get){
 if(!filter)return true
 return filter.split(/\s+AND\s+/i).every(c=>{
  const m=c.match(/([\w.]+)\s*(>=|<=|!=|=|>|<)\s*'?([^']*)'?/);if(!m)return true
  const [,f,op,v]=m,x=get(f.replace(/^\w+\./,''));if(x===undefined)return true
  const [a,b]=isNaN(num(v))?[String(x),v]:[num(x),num(v)]
  return {'=':a==b,'!=':a!=b,'>':a>b,'<':a<b,'>=':a>=b,'<=':a<=b}[op]
 })
}
// 数据阅览里标签列的样例值：按粒度分组计算后回填到每一行（无粒度为整表值，条件标记逐行判断）
export const tagValues=(name,model)=>evalSpec(tagSpec(name),model)
// 按定义计算样例值（不写入存储，新建弹窗预览也用它）
export function evalSpec(raw,model){
 const s=modelSpec(model);if(!raw||!s.rows.length)return null
 const spec=raw.mode==='sql'?parseSql(raw.sql||''):raw;if(!spec)return s.rows.map(()=>'—')
 const idx=Object.fromEntries(s.fields.map((f,i)=>[f.field,i]))
 // 关联模型：按关联键取对方样例行
 const j=raw.join?.model?modelSpec(raw.join.model):null
 const jIdx=j?Object.fromEntries(j.fields.map((f,i)=>[f.field,i])):{}
 const getter=r=>f=>{if(f in idx)return r[idx[f]];if(j&&f in jIdx){const k=r[idx[raw.join.key]];const o=j.rows.find(x=>x[jIdx[raw.join.on]]===k);return o?o[jIdx[f]]:undefined}}
 if(spec.fn==='FLAG')return s.rows.map(r=>passes(spec.filter,getter(r))?'1':'0')
 const groups={}
 s.rows.forEach(r=>{const g=getter(r);const k=spec.grain?g(spec.grain):'*';if(!passes(spec.filter,g))return;(groups[k]||=[]).push(g(spec.field))})
 const calc=vals=>{
  const v=vals.filter(x=>x!==undefined&&x!==''&&x!=='—')
  if(spec.fn==='COUNT')return String(v.length)
  if(spec.fn==='COUNT_DISTINCT')return String(new Set(v).size)
  const n=v.map(num).filter(x=>!isNaN(x));if(!n.length)return '0'
  const r={SUM:n.reduce((a,b)=>a+b,0),AVG:n.reduce((a,b)=>a+b,0)/n.length,MAX:Math.max(...n),MIN:Math.min(...n)}[spec.fn]
  return r.toLocaleString('en-US',{minimumFractionDigits:2,maximumFractionDigits:2})
 }
 return s.rows.map(r=>{const g=getter(r);const k=spec.grain?g(spec.grain):'*';return groups[k]?calc(groups[k]):'—'})
}
// 预览：每行带粒度键（无粒度时用首列）
export function previewSpec(raw,model){
 const s=modelSpec(model),vals=evalSpec(raw,model);if(!vals)return []
 const spec=raw.mode==='sql'?parseSql(raw.sql||''):raw,gi=s.fields.findIndex(f=>f.field===spec?.grain)
 return s.rows.map((r,i)=>({key:gi>=0?r[gi]:r[0],value:vals[i]}))
}
// 保存标签：values 按 definition 列（标签、编码、类型、模型、等级、口径、状态），spec 为定义
export function saveTag(values,spec,id){
 const fields=[...new Set([spec.field,spec.grain,...(spec.filter||'').match(/[a-z_]+(?=\s*(>=|<=|!=|=|>|<))/g)||[]].filter(Boolean))]
 const row={id:id||Date.now(),values,spec:{...spec,fields}}
 commit('definition',row);return row
}
export function fieldTags(model,field){return tags().filter(t=>t.values[3]===model&&tagFields(t.values[0]).includes(field))}
function fieldTag(model,field){return fieldTags(model,field).find(t=>t.values[2]==='基础')?.values[0]||''}

// ---------- 数据源：表与被引用 ----------
// 数据源列：数据源、类型、地址、库名、连接、引用数、创建人、创建时间
const tablesBySource={
 订单源库:[['dwd_order_detail','订单明细','1,284,330'],['ods_order_refund','订单退款','86,214'],['dwd_order_coupon','订单优惠券','412,087','F2','6']],
 交易集群:[['dwd_pay_flow','支付流水','2,031,775']],
 门店分析库:[['dim_store','门店档案','312'],['ods_store_stock','门店库存','48,902'],['ads_store_daily','门店日汇总','95,140']],
 会员主库:[['dim_member','会员档案','628,401']],
 会员数仓:[['dwd_member_event','会员行为日志','12,860,224'],['tmp_points_import','积分导入临时表','3,120']],
 商品库:[['dim_goods','商品明细','8,812'],['ods_sku_price','商品价格','52,604','F1','4']]
}
export function sourceTables(source){
 const now=(tablesBySource[source]||[]).map(([table,cn,count])=>{const m=modelRow(table);return {table,cn,count,model:m?.values[0]||'',domain:m&&confirmed(m)?m.values[M.domain]:'',pending:m?.values[M.assign]==='待确认'?m.values[M.domain]:'',src:m?.values[M.src]||''}})
 const gone=models().filter(m=>m.values[M.source]===source&&m.values[M.src]==='来源已删除').map(m=>({table:m.values[M.table],cn:m.values[0],count:'—',model:m.values[0],domain:m.values[M.domain],pending:'',src:'来源已删除'}))
 return [...now,...gone]
}
// 服务按模型登记。浏览模型只看自身依赖，数据源列表汇总各模型的引用。
const serviceRefs={
 订单明细模型:[['API','门店支付金额日汇总接口'],['API','会员首单支付金额'],['查询方案','门店支付金额 · 近 30 日'],['查询方案','复购校验.sql']],
 支付流水:[['查询方案','支付渠道对账']],
 门店日汇总:[['API','门店日报接口']]
}
export function modelServices(model){
 return (serviceRefs[model]||[]).map(([kind,name])=>({
  kind,name,detail:kind==='API'?'PDD 已发布接口':'PDQ 查询方案',page:kind==='API'?'endpoints':'plans'
 }))
}
export function sourceRefs(source){
 const ms=models().filter(m=>m.values[M.source]===source)
 const out=ms.map(m=>({kind:'模型',name:m.values[0],detail:m.values[M.table]+' · '+(m.values[M.domain]||UNASSIGNED),page:'models'}))
 for(const m of ms)for(const t of tagsOf(m.values[0]))out.push({kind:'标签',name:t.values[0],detail:t.values[2]+'标签 · 引用 '+m.values[0],page:'definition'})
 for(const m of ms)out.push(...modelServices(m.values[M.name]))
 return out
}

// ---------- 任务日志 ----------
export function taskLog(name,kind,status){
 const base=new Date(2025,5,18,6,0,0).getTime()
 const t=s=>new Date(base+s*1000).toTimeString().slice(0,8)
 const lines=[[0,'INFO',`任务「${name}」已提交 · 类型 ${kind||'计算'} · 提交人 林晓`],[1,'INFO','进入执行队列，排队位置 1，预计等待 0s'],[2,'INFO','获取执行资源：计算队列 default · 并发 4'],[3,'INFO','校验权限：按申请人授权范围执行，F3 字段按脱敏策略输出']]
 let s=4
 const steps=kind==='导出'?['生成导出 SQL，字段 6 个，范围 华东区门店 · 近 30 日','分批读取 1/3：50,000 行','分批读取 2/3：50,000 行','分批读取 3/3：28,114 行','写入文件 销售报表.xlsx（4.2 MB）']:
  kind==='查询'?['解析 SQL：命中模型 订单明细模型、门店档案','下推过滤条件 pay_status = SUCCESS','扫描分区 dt=2025-05-19 ~ 2025-06-17（30 个）','聚合 group by store_id, pay_date']:
  ['读取上游 订单明细模型 分区 dt=2025-06-17','按口径计算：SUM(pay_amt) WHERE pay_status = SUCCESS','增量合并：新增 12,404 行，更新 318 行','写入结果表 tag_result_daily']
 for(const x of steps)lines.push([s+=Math.ceil(2+x.length%5),'INFO',x])
 if(status==='失败'){
  lines.push([s+=3,'WARN','连接 订单源库 响应缓慢（12s），继续等待'])
  lines.push([s+=2,'ERROR','执行失败：读取 ods_order_refund 超时（30s），连接 订单源库 127.0.0.1:3306 无响应'])
  lines.push([s+=1,'ERROR','已重试 3 次仍失败，任务终止。处理建议：检查数据源连接后点「重试」'])
 }else if(/运行|排队|进行/.test(status||'')){
  lines.push([s+=2,'INFO','执行中… 已完成 62%'])
 }else if(/取消/.test(status||'')){
  lines.push([s+=2,'WARN','用户 林晓 取消了任务，已释放执行资源'])
 }else{
  lines.push([s+=2,'INFO',`完成：耗时 ${s}s，输出 128,114 行`])
 }
 return lines.map(([sec,level,text])=>({time:t(sec),level,text}))
}

// ---------- 审批规则与节点 ----------
// 访问申请按数据等级递增：F1 免审批，F2 数据负责人，F3 再加权限管理员，F4 再加超级管理员。
// 导出申请（F1～F4 都要审批）：F1 由数据负责人审批；F2 及以上在同等级访问流程上补上权限管理员（已含则不重复）。
// 任一节点驳回即结束；修改后重新提交，从第一级重新审批。
export const APPROVERS={数据负责人:'王振宇',权限管理员:'周敏',超级管理员:'陈立'}
// 明文：只有 F2、F3 的脱敏字段可申请（F1 不脱敏，F4 不可申请）。
// 明文查看 / 查询至少「数据负责人 → 权限管理员」两级，期限只能选 7 日或 30 日；
// 明文导出在导出审批链后再加超级管理员，且申请人须已有该字段有效的明文查看权限。
const ACCESS={F1:[],F2:['数据负责人'],F3:['数据负责人','权限管理员'],F4:['数据负责人','权限管理员','超级管理员']}
const ORDER=['数据负责人','权限管理员','超级管理员']
const merge=(...lists)=>ORDER.filter(r=>lists.some(l=>l.includes(r)))
export const PLAIN_PERIODS=['7 日','30 日']
export const plainAllowed=level=>level==='F2'||level==='F3'
export function approvalChain(kind,level='F2',plain=false){
 const access=ACCESS[level]||ACCESS.F2
 if(kind!=='导出申请')return plain?merge(access,['数据负责人','权限管理员']):[...access]
 const exp=level==='F1'?['数据负责人']:merge(access,['权限管理员'])
 return plain?merge(exp,['超级管理员']):exp
}
const RANK={F1:1,F2:2,F3:3,F4:4}
export const maxLevel=(...ls)=>ls.filter(Boolean).reduce((a,b)=>RANK[b]>RANK[a]?b:a,'F1')
// 脱敏字段与等级：来自 PDS 字段脱敏，再补导出页用到的字段
export function maskedFields(){
 const seen=new Map(list('masking',resources.masking.seed).map(r=>[r.values[0],r.values[1]]))
 if(!seen.has('店长手机号'))seen.set('店长手机号','F3')
 return [...seen].map(([field,level])=>({field,level,allowed:plainAllowed(level)}))
}
export const fieldLevel=f=>maskedFields().find(x=>x.field===f)?.level||'F2'
// ---------- 授权期限 ----------
// N 年最长 3 年；期限从最后一级审批通过时开始计算；到期前 7 天提醒（7 日授权提前 1 天）；
// 续期即重新提交申请、按当前规则审批，通过后从原到期日顺延（已过期则从通过时起算）。
export const MAX_YEARS=3
const DAY=864e5
export function addPeriod(from,period){
 const d=new Date(from),m=String(period||'').match(/(\d+)\s*(日|年)/)
 if(!m)return new Date(d.getTime()+30*DAY)
 if(m[2]==='年'){d.setFullYear(d.getFullYear()+Number(m[1]));return d}
 return new Date(d.getTime()+Number(m[1])*DAY)
}
export const remindDays=period=>period==='7 日'?1:7
export const ymd=d=>{const x=new Date(d);return x.getFullYear()+'-'+String(x.getMonth()+1).padStart(2,'0')+'-'+String(x.getDate()).padStart(2,'0')}
export function expiryState(r,now=new Date()){
 if(!r?.expiresAt)return null
 const left=Math.ceil((new Date(r.expiresAt)-now)/DAY)
 return {date:ymd(r.expiresAt),left,state:left<=0?'expired':left<=remindDays(r.period)?'soon':'ok'}
}
// 审批通过时生成授权时间；续期从原授权未过期的到期日顺延
export function grant(r,records=[],now=new Date()){
 if(r.kind==='导出申请')return {approvedAt:now.toISOString(),expiresAt:addPeriod(now,'7 日').toISOString()}
 if(r.kind!=='权限申请')return {approvedAt:now.toISOString()}
 const old=r.renewOf&&records.find(x=>x.id===r.renewOf)
 const base=old?.expiresAt&&new Date(old.expiresAt)>now?new Date(old.expiresAt):now
 return {approvedAt:now.toISOString(),startsAt:base.toISOString(),expiresAt:addPeriod(base,r.period).toISOString()}
}
// ---------- 本地授权 ----------
export function recordStatus(r,now=new Date()){
 if(r.status!=='已通过')return r.status
 if(r.expiresAt&&!(new Date(r.expiresAt)>now))return '已过期'
 if(r.startsAt&&!(new Date(r.startsAt)<=now))return '待生效'
 return r.status
}
// 旧申请把主体和操作写在说明开头。用途和范围不参与授权判定。
function personal(r){
 return r.kind==='权限申请'&&(r.applicant?r.applicant==='用户':!/^(?:续期 · )*应用 · /.test(r.detail||''))
}
export function validGrant(r,now=new Date()){
 return personal(r)&&recordStatus(r,now)==='已通过'
}
function requested(r,operation){
 if(r.operations!=null)return Array.isArray(r.operations)&&r.operations.includes(operation)
 const head=(r.detail||'').replace(/^(?:(?:用户|续期) · )*/,'').split(' · ')[0]
 return head.replace(/（明文：.*?）/g,'').replace(/^脱敏查询/,'查询').split('、').includes(operation)
}
export function hasPlain(records,field,now=new Date()){
 return plainAllowed(fieldLevel(field))&&records.some(r=>validGrant(r,now)&&Array.isArray(r.plain)&&
  r.plain.includes(field)&&(r.operations==null||requested(r,'明文')))
}
export function hasQuery(records,name,now=new Date()){
 return records.some(r=>r.name===name&&validGrant(r,now)&&requested(r,'查询'))
}
export const assetOperation=item=>item.type==='API'?'API 调用':'查询'
export function assetAccess(item,records,now=new Date()){
 if(identity.user?.data){
  if(item.type==='模型')return canModel(item.code)?'可直接使用':'需申请'
  if(item.type==='标签')return canTag(item.code)?'可直接使用':'需申请'
  if(item.type==='字段')return fieldModel(item.code)?'可直接使用':'需申请'
 }
 if(item.level==='F1')return '可直接使用'
 const operation=assetOperation(item)
 let pending=false
 for(const r of records){
  if(r.name!==item.name||!personal(r)||!requested(r,operation))continue
  if(recordStatus(r,now)==='已通过')return '可直接使用'
  if(r.status==='审批中')pending=true
 }
 return pending?'审批中':'需申请'
}
export function inApprovalScope(r,scope){
 if(!scope)return true
 if(scope==='export')return r.kind==='导出申请'
 if(scope==='revoke')return r.kind==='权限申请'&&['已通过','已撤销'].includes(r.status)
 return r.kind==='权限申请'||r.kind==='导出申请'
}
export function approvalBlocker(r,records,now=new Date()){
 if(r.plain?.some(f=>!plainAllowed(fieldLevel(f))))return '字段等级已变化，无法提供明文'
 if(r.kind==='导出申请'&&r.plain?.some(f=>!hasPlain(records,f,now)))return '明文查看授权无效，请先重新申请'
 return ''
}
// 资产等级：标签、模型、字段按名称查找；导出报表等未登记的按 F2
const fieldLevels={实付金额:'F2',手机号:'F3',会员手机号:'F3',门店支付人数趋势:'F2',平台运营报表:'F1'}
export function assetLevel(name){
 return tags().find(t=>t.values[0]===name)?.values[4]||modelRow(name)?.values[M.level]||fieldLevels[name]||'F2'
}
export const recordLevel=r=>r.level||assetLevel(r.name)
export const recordChain=r=>approvalChain(r.kind,recordLevel(r),!!r.plain?.length)
export function approvalNodes(r){
 const export_=r.kind==='导出申请'
 const chain=recordChain(r),step=r.step||0,trail=r.trail||[]
 const st=r.status
 const finished=/已通过|已撤销|已续期|可下载|生成中/.test(st)
 const nodes=[{name:'提交申请',who:r.applicantName||'林晓',role:'申请人',note:r.reason?'用途：'+r.reason:'',time:r.time,state:'done'}]
 chain.forEach((role,i)=>{
  const n={name:role+'审批',who:APPROVERS[role],role,note:'',time:''}
  if(finished||i<step){n.state='done';n.time=trail[i]?.time||r.time;n.note='同意'+(trail[i]?.comment?'：'+trail[i].comment:'')}
  else if(i===step&&st==='审批中'){n.state='current';n.note='等待 '+n.who+' 处理'}
  else if(i===(r.rejectedAt??step)&&st==='已驳回'){n.state='rejected';n.time=r.decidedAt||'';n.note=r.comment||'请补充用途和数据范围'}
  else if(i===step&&st==='已撤回'){n.state='withdrawn';n.note='申请人已撤回'}
  else n.state=/已驳回|已撤回/.test(st)?'skip':'wait'
  nodes.push(n)
 })
 const last={name:export_?'生成文件':'授权生效',who:'系统',role:'自动',time:'',state:finished?'done':/已驳回|已撤回/.test(st)?'skip':'wait'}
 if(finished)last.note=export_?'已按批准范围生成文件':(chain.length?'授权已生效':'F1 数据免审批，提交即生效')+(r.expiresAt?'，'+ymd(r.startsAt||r.approvedAt||r.expiresAt)+' 起算，'+ymd(r.expiresAt)+' 到期':'')+(r.renewOf?'（续期，从原到期日顺延）':'')
 const status=recordStatus(r)
 if(status==='已撤销')last.note='授权已撤销'
 if(status==='已过期')last.note=export_?'文件已过期':'授权已过期'
 if(status==='待生效'){last.note='将在 '+ymd(r.startsAt)+' 生效';last.state='wait'}
 nodes.push(last)
 return nodes
}

// ---------- 消息正文与按类型的操作 ----------
const messageBody={
 审批已通过:['「支付金额合计」F2 查询权限申请已通过，授权 30 日，到期日 2025-07-17。','审批人：王振宇、周敏'],
 订单明细模型变更:['订单明细模型新增字段 coupon_amt（优惠金额），pay_amt 的口径说明已更新。','受影响：支付金额合计 v3、2 个 API、14 个查询方案'],
 权限到期提醒:['「会员手机号」脱敏查询权限将在 1 日后（'+ymd(Date.now()+DAY)+'）到期。','到期后相关查询将无法返回该字段。续期需重新审批，通过后从原到期日顺延。'],
 数据源异常:['数据源「会员主库」连接测试失败：连接超时（30s）。','最近一次成功采集：2025-06-17 23:00。依赖该数据源的 3 个模型可能无法更新。'],
 接口发布成功:['「门店支付金额日汇总接口」v2 已发布，订阅应用已收到变更通知。','发布人：王振宇'],
 版本回滚:['「会员首单支付」接口已从 v3 回滚到 v2。','原因：v3 返回字段 activeDays 与调用方约定不一致']
}
const actionsBy={
 审批:[['查看审批记录','approvals']],
 权限:[['去续期','approvals'],['查看审批记录','approvals']],
 资产:[['查看模型','models'],['查看受影响标签','definition']],
 异常:[['查看数据源','sources']],
}
export function messageDetail(values){
 const [title,kind]=values
 const hit=/^(.+?) 来源(表已删除|结构已变更)$/.exec(title)
 const issue=hit&&modelIssue(hit[1])
 const body=issue?[`模型「${hit[1]}」（${issue.source} · ${issue.table}）${issue.state==='来源已删除'?'的来源表在最近一次同步中未找到。':'的表结构有变化：'+issue.changes.map(c=>c[0]+' '+c[1]).join('；')+'。'}`,`暂停计算的标签：${issue.paused.join('、')||'无'}；受影响：${issue.consumers.map(c=>c[0]+'「'+c[1]+'」').join('、')||'无'}。已通知 ${issue.notified.join('、')}。`]:messageBody[title]||[`${title}。`,'']
 let actions=actionsBy[kind]||[]
 if(/接口|回滚/.test(title))actions=[['查看 API 目录','endpoints']]
 return {title,kind,body,actions,time:'2025-06-18 09:'+String(10+title.length).padStart(2,'0')}
}
