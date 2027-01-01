/**
 * [INPUT]: 当前账号可见的环境目录、sqlFile 正文与 sqlCode 的注释识别。测试可注入内存表。
 * [OUTPUT]: runSql 仅对可见行做本机只读预览。assist 依据当前语句与追问生成分行 SQL，或检查订单明细的投影和分组。
 * [POS]: 实际查询由 PDQ 服务执行。本机助手只在目录存在匹配字段时建议 SQL。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {models,modelSpec,M} from './catalog.js'
import {mock} from './mock.js'
import {sqlBody} from '../store/sqlFile.js'
import {sqlCode} from '../components/editor/sqlLanguage.js'

const num=v=>{const n=Number(String(v??'').replace(/,/g,''));return v===''||v==null||isNaN(n)?null:n}
const fmt2=n=>n.toLocaleString('en-US',{minimumFractionDigits:2,maximumFractionDigits:2})
function table(t){
 const m=models().find(r=>r.values[M.table]===t)
 if(!m)return null
 const s=modelSpec(m.values[0])
 return {model:m.values[0],level:m.values[M.level],fields:s.fields,rows:s.rows.map(r=>Object.fromEntries(s.fields.map((f,i)=>[f.field,r[i]])))}
}
const splitTop=s=>{const out=[];let d=0,cur='',q=false;for(const c of s){if(c==="'")q=!q;if(!q&&c==='(')d++;if(!q&&c===')')d--;if(!q&&d===0&&c===','){out.push(cur.trim());cur=''}else cur+=c};if(cur.trim())out.push(cur.trim());return out}
function cond(c,get){
 const membership=c.match(/^(\w+)\s+(NOT\s+)?IN\s*\((.+)\)$/i)
 if(membership){
  const [,field,negate,items]=membership
  const found=splitTop(items).some(value=>cond(field+' = '+value,get))
  return negate?!found:found
 }
 const m=c.match(/^(\w+)\s*(!=|<>|>=|<=|=|>|<|\s+LIKE\s+)\s*(.+)$/i)
 if(!m)throw new Error('无法识别的条件：'+c)
 const [,f,opRaw,raw]=m,op=opRaw.trim().toUpperCase(),v=raw.trim().replace(/^'|'$/g,'').replace(/''/g,"'"),x=get(f)
 if(x===undefined)throw new Error('字段不存在：'+f)
 if(op==='LIKE')return new RegExp('^'+v.replace(/[.*+?^${}()|[\]\\]/g,'\\$&').replace(/%/g,'.*')+'$','i').test(x)
 const a=num(x),b=num(v),both=a!=null&&b!=null
 return {'=':both?a===b:x===v,'!=':both?a!==b:x!==v,'<>':both?a!==b:x!==v,'>':both&&a>b,'<':both&&a<b,'>=':both&&a>=b,'<=':both&&a<=b}[op]
}

const cleanSQL=sql=>sqlCode(sqlBody(sql||'')).replace(/\s+/g,' ').trim().replace(/;$/,'')
const selectParts=clean=>clean.replace(/'(?:''|[^'])*'|\b[A-Za-z_]\w*\.([A-Za-z_]\w*)/g,(token,field)=>field||token).match(/^select (.+?) from (\w+)(?: (?:as )?(?!where\b|group\b|order\b|limit\b)\w+)?(?: where (.+?))?(?: group by (.+?))?(?: order by (.+?))?(?: limit (\d+))?$/i)

// 执行只读 SQL；返回 {ok, columns, rows, log, ms, table, model}
export function runSql(sql,{user=mock.currentUser.name,resolveTable}={}){
 const log=[],start=Date.now()
 const add=(level,text)=>log.push({time:new Date().toTimeString().slice(0,8),level,text})
 const fail=e=>{add('ERROR',e);return {ok:false,columns:[],rows:[],log,ms:Date.now()-start,error:e}}
 add('INFO',`本机预览 · ${user}`)
 const clean=cleanSQL(sql)
 if(!clean)return fail('SQL 为空')
 if(!/^select\b/i.test(clean))return fail('只支持只读查询（SELECT），已拒绝执行')
 const m=selectParts(clean)
 if(!m)return fail('语法解析失败：支持 SELECT … FROM 表 [WHERE] [GROUP BY] [ORDER BY] [LIMIT]')
 const [,sel,tname,where,group,order,limit]=m
 const t=resolveTable?.(tname)??table(tname)
 if(!t)return fail(`表 ${tname} 不存在，或你没有它的查询权限`)
 add('INFO',`解析完成：目标表 ${tname}（模型「${t.model}」· ${t.level}）`)
 try{
  const has=f=>t.fields.some(x=>x.field===f)
  // 选择项
  const items=splitTop(sel).map(s=>{
   const a=s.match(/^(.+?)\s+(?:as\s+)?(\w+)$/i)
   const expr=(a&&!/^\w+$/.test(s)?a[1]:s).trim(),alias=a&&!/^\w+$/.test(s)?a[2]:''
   if(expr==='*')return {star:true}
   let f=expr.match(/^(SUM|AVG|MAX|MIN|COUNT)\s*\(\s*(DISTINCT\s+)?(\*|\w+)\s*\)$/i)
   if(f){if(f[3]!=='*'&&!has(f[3]))throw new Error('字段不存在：'+f[3]);return {agg:f[1].toUpperCase(),distinct:!!f[2],field:f[3],name:alias||`${f[1].toLowerCase()}_${f[3]==='*'?'all':f[3]}`}}
   const r=expr.match(/^ROUND\s*\(\s*(SUM|AVG|MAX|MIN)\s*\(\s*(\w+)\s*\)\s*,\s*\d+\s*\)$/i)
   if(r){if(!has(r[2]))throw new Error('字段不存在：'+r[2]);return {agg:r[1].toUpperCase(),field:r[2],name:alias||r[1].toLowerCase()+'_'+r[2]}}
   if(/^\w+$/.test(expr)){if(!has(expr))throw new Error('字段不存在：'+expr);return {field:expr,name:alias||expr}}
   throw new Error('暂不支持的表达式：'+expr)
  }).flatMap(i=>i.star?t.fields.map(f=>({field:f.field,name:f.field})):[i])
  const masked=items.filter(i=>!i.agg&&/mobile|phone|id_no/.test(i.field)).map(i=>i.field)
  if(masked.length)add('WARN',`字段 ${masked.join('、')} 为脱敏字段，按脱敏值返回；查看明文需在 PDS 申请`)
  let rows=t.rows
  if(where){const cs=where.split(/\s+AND\s+/i);rows=rows.filter(r=>cs.every(c=>cond(c,f=>r[f])));add('INFO',`扫描 ${t.rows.length} 行，过滤条件 ${cs.length} 条，命中 ${rows.length} 行`)}
  else add('INFO',`扫描 ${t.rows.length} 行`)
  const keys=group?group.split(',').map(s=>s.trim()):[]
  keys.forEach(k=>{if(!has(k))throw new Error('分组字段不存在：'+k)})
  const aggs=items.some(i=>i.agg)
  let out
  if(aggs||keys.length){
   const groups=new Map()
   for(const r of rows){const k=keys.map(f=>r[f]).join('\u0001');if(!groups.has(k))groups.set(k,[]);groups.get(k).push(r)}
   if(!keys.length&&!groups.size)groups.set('',[])
   out=[...groups.values()].map(g=>items.map(i=>{
    if(!i.agg)return g[0]?.[i.field]??''
    const vals=i.field==='*'?g.map(()=>1):g.map(r=>r[i.field]).filter(v=>v!==''&&v!=null)
    if(i.agg==='COUNT')return String(i.distinct?new Set(vals).size:vals.length)
    const ns=vals.map(num).filter(n=>n!=null)
    if(!ns.length)return '—'
    const v={SUM:ns.reduce((a,b)=>a+b,0),AVG:ns.reduce((a,b)=>a+b,0)/ns.length,MAX:Math.max(...ns),MIN:Math.min(...ns)}[i.agg]
    return fmt2(v)
   }))
   add('INFO',`聚合完成：${keys.length?'按 '+keys.join('、')+' 分组 '+out.length+' 组':'整表 1 组'}，聚合列 ${items.filter(i=>i.agg).map(i=>i.name).join('、')||'—'}`)
  }else out=rows.map(r=>items.map(i=>r[i.field]??''))
  if(order){
   const [col,dir]=order.trim().split(/\s+/),idx=items.findIndex(i=>i.name===col||i.field===col)
   if(idx<0)throw new Error('排序字段不在结果中：'+col)
   const d=/desc/i.test(dir||'')?-1:1
   out=[...out].sort((a,b)=>{const x=num(a[idx]),y=num(b[idx]);return (x!=null&&y!=null?x-y:String(a[idx]).localeCompare(String(b[idx])))*d})
   add('INFO',`按 ${col} ${d<0?'降序':'升序'}排序`)
  }
  if(limit){out=out.slice(0,Number(limit))}
  const ms=Date.now()-start
  add('INFO',`返回 ${out.length} 行 · 耗时 ${ms}ms`)
  return {ok:true,columns:items.map(i=>i.name),rows:out,log,ms,table:tname,model:t.model}
 }catch(e){return fail(e.message)}
}

// ---------- AI小数（本地规则） ----------
const METRICS=[[/客单价|平均(金额|实付)?|均值/,'AVG(pay_amt)','avg_pay_amt','客单价（平均实付金额）'],[/金额|实付|销售额|GMV|营收/i,'SUM(pay_amt)','pay_amt_sum','实付金额合计'],[/人数|会员数|用户数|买家数/,'COUNT(DISTINCT member_id)','member_cnt','支付会员数'],[/件数|商品数|销量/,'SUM(goods_cnt)','goods_cnt_sum','商品件数'],[/订单数|单量|多少单|笔数/,'COUNT(order_id)','order_cnt','订单数']]
const DIMS=[[/门店(?!渠道)/,'store_id','门店'],[/(?<!门店)渠道/,'channel','下单渠道'],[/(?<!全部)状态/,'pay_status','支付状态'],[/会员(?!数)/,'member_id','会员'],[/(按|每)(天|日)|日期/,'pay_time','支付时间']]
const FILTERS=[[/(支付)?成功|已支付/,"pay_status = 'SUCCESS'",'支付成功'],[/退款/,"pay_status = 'REFUND'",'退款'],[/关闭|取消订单/,"pay_status = 'CLOSED'",'已关闭'],[/小程序/,"channel = '小程序'",'小程序'],[/外卖/,"channel = '外卖平台'",'外卖平台'],[/门店渠道|线下|到店/,"channel = '门店'",'门店渠道']]
// 仅对当前用户能读取全部必要字段的模型启用订单规则，多个候选时按当前语句选择。
const required=['store_id','channel','pay_status','member_id','pay_time','pay_amt','goods_cnt','order_id']
export function orderModel(sql=''){
 const from=selectParts(cleanSQL(sql))?.[2]
 const matches=models().filter(m=>{
  if(from && m.values[M.table]!==from)return false
  const columns=new Set(modelSpec(m.values[M.name]).fields.map(f=>f.field))
  return required.every(name=>columns.has(name))
 })
 return matches.length===1?matches[0].values[M.table]:''
}
const fresh=()=>({metric:null,dim:null,filters:[],top:0,total:false})
const examples=['各门店实付金额合计','各渠道订单数','支付成功的会员数','实付金额前 3 的门店']
const dimensions=['按门店','按渠道','按支付状态','整体汇总']
const compact=s=>s.replace(/\s+/g,'').toLowerCase()

// 仅识别匹配模型的简单投影。无法理解用户的表达式时不擅自重写。
function readQuery(sql,tableName){
 const parts=selectParts(cleanSQL(sql))
 if(!parts||parts[2]!==tableName)return
 const [,select,,where,group,order,limit]=parts
 const cols=splitTop(select)
 const ctx=fresh()
 const dim=DIMS.find(d=>d[1]===cols[0])
 if(dim&&cols.length===2)ctx.dim=dim
 else if(cols.length!==1)return
 const [expr,alias]=cols.at(-1).split(/\s+as\s+/i)
 ctx.metric=METRICS.find(m=>compact(m[1])===compact(expr))
 if(!ctx.metric&&select!=='*')return
 if(alias&&!/^[A-Za-z_]\w*$/.test(alias))return
 ctx.alias=alias
 ctx.detail=select==='*'
 if(group&&group!==ctx.dim?.[1])return
 if(order&&(!ctx.metric||order.toLowerCase()!==(alias||ctx.metric[2]).toLowerCase()+' desc'))return
 ctx.total=!!ctx.metric&&!ctx.dim
 ctx.top=Number(limit||0)
 for(const condition of where?.split(/\s+and\s+/i)||[]){
  const filter=FILTERS.find(f=>compact(f[1])===compact(condition))
  if(!filter)return
  ctx.filters.push(filter)
 }
 return ctx
}

// 只有能从当前投影唯一判断的错误才自动修正。字符串、注释与其他语句保持原文。
function checkQuery(sql,tableName){
 const parts=selectParts(cleanSQL(sql))
 if(!parts||parts[2]!==tableName||/--|#|\/\*|["']/.test(parts[1])){
  return {ask:'暂时无法确认这条语句的修改方式，已保留原文。请描述要统计的指标和维度。',options:examples}
 }
 const fixed=[]
 let candidate=sql.replace(/^(\s*select\s+)([\s\S]+?)(\s+from\s+)/i,(_,prefix,cols,from)=>{
  const projection=cols.replace(/,\s*$/,'').replace(/\b(sum|avg)\(\s*pay_amount\s*\)/ig,'$1(pay_amt)')
  if(projection!==cols)fixed.push('修正了查询列')
  return prefix+projection+from
 })
 const ctx=readQuery(candidate,tableName)
 if(!ctx)return {ask:'这条语句超出了订单模型的检查范围，已保留原文。',options:examples}
 if(ctx.dim&&!parts[4]){
  const clause='GROUP BY '+ctx.dim[1]
  candidate=candidate.replace(/(\s+order\s+by\s+[\s\S]*|\s+limit\s+\d+|$)$/i,tail=>'\n'+clause+tail)
  fixed.push('补全了 '+clause)
 }
 if(!fixed.length)return {reply:'已检查订单明细的查询列和分组，未发现可确定的错误。',ctx}
 return {sql:candidate,reply:fixed.join('，')+'。',ctx}
}

function writeQuery(ctx,tableName){
 const {metric,dim,filters,top}=ctx
 const alias=ctx.alias||metric?.[2]
 const cols=metric?[dim?.[1],metric[1]+' AS '+alias].filter(Boolean):['*']
 const lines=['SELECT','  '+cols.join(',\n  '),'FROM '+tableName]
 if(filters.length)lines.push('WHERE '+filters.map(f=>f[1]).join('\n  AND '))
 if(dim)lines.push('GROUP BY '+dim[1])
 if(metric&&(top||dim))lines.push('ORDER BY '+alias+' DESC')
 if(top)lines.push('LIMIT '+top)
 const summary=[metric?(dim?'按'+dim[2]+'统计':'汇总')+metric[3]:'查询订单明细']
 if(filters.length)summary.push('筛选条件：'+filters.map(f=>f[2]).join('、'))
 if(top)summary.push((metric?'按结果降序取前 ':'最多返回 ')+top+(metric?' 名':' 行'))
 const options=[dim?.[1]==='channel'?'改成按门店':'改成按渠道',filters.some(f=>f[2]==='小程序')?'去掉筛选条件':'只看小程序',top?'取消排名':'取前 3']
 return {sql:lines.join('\n'),reply:summary.join('\n'),options,ctx}
}

// 明确的新查询从空条件开始。追问优先延续当前语句，不复用其他文件的选择。
export function assist(text,prev,sql=''){
 const tableName=orderModel(sql)
 if(!tableName)return {ask:'未匹配到可用的订单模型，请核对当前环境的表和字段权限。已保留原文。'}
 const input=(text||'').trim()
 if(/检查|纠错|修复|修正|改错|报错/.test(input))return checkQuery(sql,tableName)
 // “把门店改成渠道”仅匹配目标维度。同一字段的筛选互相替换。
 const s=input.replace(/^.*(?:改成|改为|换成|换为)/,'')
 const metric=METRICS.find(([re])=>re.test(s))
 const dim=DIMS.find(([re])=>re.test(s))
 const filters=FILTERS.filter(([re])=>re.test(s))
 const total=/不分组|整体|总计|汇总/.test(s)&&!dim
 const clear=/不过滤|去掉(筛选)?(条件|过滤)|清空筛选/.test(s)
 const top=s.match(/(?:前\s*|top\s*)(\d+)/i)
 const noTop=/不限|取消排名|去掉排名|全部显示/.test(s)
 if(!metric&&!dim&&!filters.length&&!total&&!clear&&!top&&!noTop&&!/全部状态/.test(s)){
  return {ask:'想统计什么？可以指定门店、渠道或支付状态。',options:examples,ctx:prev}
 }
 if(top&&(!Number.isSafeInteger(Number(top[1]))||Number(top[1])<1)){
  return {ask:'要取前几名？请输入正整数。',options:['前 3','前 5','前 10'],ctx:prev}
 }
 const restart=/重新|重来|新查询/.test(input)
 const existing=!prev&&!restart&&(!metric||s!==input)?readQuery(sql,tableName):null
 const base=restart?null:prev||existing
 const ctx=base?{...base,filters:[...base.filters]}:fresh()
 if(metric){
  if(ctx.metric!==metric)ctx.alias=undefined
  ctx.metric=metric
  ctx.detail=false
 }
 if(dim){ctx.dim=dim;ctx.total=false}
 if(total){ctx.dim=null;ctx.total=true}
 if(clear)ctx.filters=[]
 if(/全部状态/.test(s))ctx.filters=ctx.filters.filter(f=>!f[1].startsWith('pay_status '))
 for(const f of filters){
  ctx.filters=ctx.filters.filter(x=>x[1].split(' ')[0]!==f[1].split(' ')[0])
  ctx.filters.push(f)
 }
 if(top)ctx.top=Number(top[1])
 if(noTop)ctx.top=0
 if(!ctx.metric){
  if(!ctx.dim&&!total&&(existing||ctx.detail)){
   ctx.detail=true
   return writeQuery(ctx,tableName)
  }
  return {ask:ctx.dim?'按'+ctx.dim[2]+'统计什么？':'想统计什么指标？',options:['实付金额合计','订单数','支付会员数','客单价'],ctx}
 }
 if(!ctx.dim&&!ctx.total){
  return {ask:'「'+ctx.metric[3]+'」要按什么维度看？',options:dimensions,ctx}
 }
 return writeQuery(ctx,tableName)
}
