/**
 * [INPUT]: mock/catalog 的模型、字段与样例行；用户输入的 SQL 或自然语言需求。
 * [OUTPUT]: runSql 在模型样例行上执行只读 SQL（SELECT 列 / 聚合 FROM 表 [WHERE，含 IN / NOT IN 列表] [GROUP BY] [ORDER BY] [LIMIT]），返回列、行和查询日志；highlight 把 SQL 转成带语法着色的 HTML；assist 模拟 AI 辅助查询：从需求识别指标、维度、条件和 TopN 写出 SQL，需求不清楚时追问，可在上一轮基础上继续修改。
 * [POS]: PDQ 即席查询、查询历史和 PDD 的模拟 SQL API 共用；只在浏览器里模拟，不连接数据库，也不调用外部模型。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {models,modelSpec,M} from './catalog.js'

const num=v=>{const n=Number(String(v??'').replace(/,/g,''));return v===''||v==null||isNaN(n)?null:n}
const fmt2=n=>n.toLocaleString('en-US',{minimumFractionDigits:2,maximumFractionDigits:2})
const KW=/\b(SELECT|FROM|WHERE|AND|OR|NOT|GROUP|BY|ORDER|LIMIT|AS|ON|JOIN|LEFT|RIGHT|INNER|DESC|ASC|DISTINCT|CASE|WHEN|THEN|ELSE|END|IN|LIKE|IS|NULL|HAVING|WITH|UNION|ALL)\b/gi
const FN=/\b(SUM|COUNT|AVG|MAX|MIN|ROUND|DATE|COALESCE|IFNULL|CONCAT|SUBSTR|DATE_FORMAT)(?=\s*\()/gi

// 语法着色：先转义，再按注释 / 字符串 / 数字 / 函数 / 关键字着色
export function highlight(sql){
 const esc=s=>s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;')
 return (sql||'').split(/('(?:[^']|'')*'|--[^\n]*)/).map(part=>{
  if(part.startsWith('--'))return `<span class="tk-c">${esc(part)}</span>`
  if(part.startsWith("'"))return `<span class="tk-s">${esc(part)}</span>`
  return esc(part).replace(/\b(\d+(?:\.\d+)?)\b/g,'<span class="tk-n">$1</span>').replace(FN,'<span class="tk-f">$1</span>').replace(KW,m=>`<span class="tk-k">${m}</span>`)
 }).join('')+'\n'
}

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

// 执行只读 SQL；返回 {ok, columns, rows, log, ms, table, model}
export function runSql(sql,{user='林晓'}={}){
 const log=[],start=Date.now()
 const at=s=>new Date(start+s).toTimeString().slice(0,8)
 const add=(level,text,s=0)=>log.push({time:at(s),level,text})
 const fail=e=>{add('ERROR',e);return {ok:false,columns:[],rows:[],log,ms:0,error:e}}
 add('INFO',`查询已提交 · 提交人 ${user} · 只读会话`)
 const clean=(sql||'').replace(/--[^\n]*/g,'').replace(/\s+/g,' ').trim().replace(/;$/,'')
 if(!clean)return fail('SQL 为空')
 if(!/^select\b/i.test(clean))return fail('只支持只读查询（SELECT），已拒绝执行')
 const m=clean.replace(/'(?:''|[^'])*'|\b[A-Za-z_]\w*\.([A-Za-z_]\w*)/g,(token,field)=>field||token).match(/^select (.+?) from (\w+)(?: (?:as )?(?!where\b|group\b|order\b|limit\b)\w+)?(?: where (.+?))?(?: group by (.+?))?(?: order by (.+?))?(?: limit (\d+))?$/i)
 if(!m)return fail('语法解析失败：支持 SELECT … FROM 表 [WHERE] [GROUP BY] [ORDER BY] [LIMIT]')
 const [,sel,tname,where,group,order,limit]=m
 const t=table(tname)
 if(!t)return fail(`表 ${tname} 不存在，或你没有它的查询权限`)
 add('INFO',`解析完成：目标表 ${tname}（模型「${t.model}」· ${t.level}）`,1)
 add('INFO',`权限校验通过：按 ${user} 的授权范围执行，${t.level} 数据遵循 PDS 脱敏规则`,1)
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
  if(masked.length)add('WARN',`字段 ${masked.join('、')} 为脱敏字段，按脱敏值返回；查看明文需在 PDS 申请`,1)
  let rows=t.rows
  if(where){const cs=where.split(/\s+AND\s+/i);rows=rows.filter(r=>cs.every(c=>cond(c,f=>r[f])));add('INFO',`扫描 ${t.rows.length} 行，过滤条件 ${cs.length} 条，命中 ${rows.length} 行`,1)}
  else add('INFO',`扫描 ${t.rows.length} 行`,1)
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
   add('INFO',`聚合完成：${keys.length?'按 '+keys.join('、')+' 分组 '+out.length+' 组':'整表 1 组'}，指标 ${items.filter(i=>i.agg).map(i=>i.name).join('、')||'—'}`,1)
  }else out=rows.map(r=>items.map(i=>r[i.field]??''))
  if(order){
   const [col,dir]=order.trim().split(/\s+/),idx=items.findIndex(i=>i.name===col||i.field===col)
   if(idx<0)throw new Error('排序字段不在结果中：'+col)
   const d=/desc/i.test(dir||'')?-1:1
   out=[...out].sort((a,b)=>{const x=num(a[idx]),y=num(b[idx]);return (x!=null&&y!=null?x-y:String(a[idx]).localeCompare(String(b[idx])))*d})
   add('INFO',`按 ${col} ${d<0?'降序':'升序'}排序`,1)
  }
  if(limit){out=out.slice(0,Number(limit))}
  const ms=12+rows.length*3+items.length*2
  add('INFO',`返回 ${out.length} 行 · 耗时 ${ms}ms · 结果已缓存 10 分钟`,2)
  return {ok:true,columns:items.map(i=>i.name),rows:out,log,ms,table:tname,model:t.model}
 }catch(e){return fail(e.message)}
}

// ---------- AI 辅助查询（本地规则模拟） ----------
const METRICS=[[/客单价|平均(金额|实付)?|均值/,'AVG(pay_amt)','avg_pay_amt','客单价（平均实付金额）'],[/金额|实付|销售额|GMV|营收/i,'SUM(pay_amt)','pay_amt_sum','实付金额合计'],[/人数|会员数|用户数|买家数/,'COUNT(DISTINCT member_id)','member_cnt','支付会员数'],[/件数|商品数|销量/,'SUM(goods_cnt)','goods_cnt_sum','商品件数'],[/订单数|单量|多少单|笔数/,'COUNT(order_id)','order_cnt','订单数']]
const DIMS=[[/门店/,'store_id','门店'],[/渠道/,'channel','下单渠道'],[/状态/,'pay_status','支付状态'],[/会员(?!数)/,'member_id','会员'],[/(按|每)(天|日)|日期/,'pay_time','支付时间']]
const FILTERS=[[/(支付)?成功|已支付/,"pay_status = 'SUCCESS'",'支付成功'],[/退款/,"pay_status = 'REFUND'",'退款'],[/关闭|取消/,"pay_status = 'CLOSED'",'已关闭'],[/小程序/,"channel = '小程序'",'小程序'],[/外卖/,"channel = '外卖平台'",'外卖平台'],[/门店渠道|线下|到店/,"channel = '门店'",'门店渠道']]
const TABLE='dwd_order_detail'
export function assist(text,prev){
 const s=(text||'').trim()
 const ctx=prev?{...prev,filters:[...prev.filters]}:{metric:null,dim:null,filters:[],top:0}
 if(/重新|清空|重来/.test(s))Object.assign(ctx,{metric:null,dim:null,filters:[],top:0})
 const metric=METRICS.find(([re])=>re.test(s));if(metric)ctx.metric=metric
 const dim=DIMS.find(([re])=>re.test(s));if(dim)ctx.dim=dim
 if(/不分组|整体|总计|汇总/.test(s))ctx.dim=null
 if(/不过滤|全部状态|去掉(条件|过滤)/.test(s))ctx.filters=[]
 for(const f of FILTERS)if(f[0].test(s)&&!ctx.filters.some(x=>x[1]===f[1])){ctx.filters=ctx.filters.filter(x=>x[1].split(' ')[0]!==f[1].split(' ')[0]);ctx.filters.push(f)}
 const top=s.match(/(?:前|top\s*)(\d+)/i);if(top)ctx.top=Number(top[1])
 if(/全部|不限|取消排名/.test(s))ctx.top=0
 // 需求不清：缺指标时追问
 if(!ctx.metric){
  const asks=dim?`按${dim[2]}统计哪个指标？`:'想统计哪个指标？按什么维度看？'
  return {ask:asks+'目前可以查订单明细模型（dwd_order_detail）上的数据。',options:dim?['实付金额合计','订单数','支付会员数','客单价']:['各门店实付金额合计','各渠道订单数','支付成功的会员数','实付金额前 3 的门店'],ctx}
 }
 if(!ctx.dim&&!prev&&!/整体|总计|汇总/.test(s)){
  return {ask:`「${ctx.metric[3]}」要按什么维度看？`,options:['按门店','按渠道','按支付状态','整体汇总'],ctx}
 }
 const [,expr,alias,label]=ctx.metric
 const cols=[ctx.dim?ctx.dim[1]:'',`${expr} AS ${alias}`].filter(Boolean)
 const lines=[`-- ${ctx.dim?'按'+ctx.dim[2]+'统计':'整体'}${label}${ctx.filters.length?'（'+ctx.filters.map(f=>f[2]).join('、')+'）':''}${ctx.top?'，取前 '+ctx.top:''}`,`SELECT ${cols.join(', ')}`,`FROM ${TABLE}`]
 if(ctx.filters.length)lines.push('WHERE '+ctx.filters.map(f=>f[1]).join('\n  AND '))
 if(ctx.dim)lines.push('GROUP BY '+ctx.dim[1])
 if(ctx.top||ctx.dim)lines.push(`ORDER BY ${alias} DESC`)
 if(ctx.top)lines.push('LIMIT '+ctx.top)
 const sql=lines.join('\n')
 const said=[ctx.dim?`按${ctx.dim[2]}分组`:'不分组',`统计${label}`,...ctx.filters.map(f=>'只看'+f[2]),ctx.top?`按结果降序取前 ${ctx.top}`:''].filter(Boolean).join('，')
 return {sql,reply:`已写好查询：${said}。可以直接运行，也可以接着说「改成按渠道」「只看小程序」「取前 3」继续修改。`,ctx}
}
