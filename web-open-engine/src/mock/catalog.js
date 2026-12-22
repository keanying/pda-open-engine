/**
 * [INPUT]: 本地列表（业务域、数据域、数据源、模型、标签）与演示样例。
 * [OUTPUT]: 业务域→数据域树、数据源的表与被引用关系、模型字段与样例数据、标签引用的字段、任务日志、审批节点和消息正文。
 * [POS]: PDT 资产组织、PDA 任务 / 审批 / 消息详情共用的演示数据，只读计算，不写存储。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {resources} from './resources.js'
import {list} from '../store/ledger.js'

export const UNASSIGNED='未划分'
const rows=key=>list(key,resources[key].seed)

// ---------- 业务域 → 数据域 ----------
export function domainTree(){
 const domains=rows('domains')
 return rows('business').map(b=>({id:b.id,name:b.values[0],code:b.values[1],owner:b.values[2],note:b.values[3]||'',
  children:domains.filter(d=>d.values[2]===b.values[0]).map(d=>({id:d.id,name:d.values[0],code:d.values[1],business:d.values[2],owner:d.values[3],note:d.values[4]||''}))}))
}
export const businessOf=domain=>rows('domains').find(d=>d.values[0]===domain)?.values[2]||''

// ---------- 模型：列顺序见 resources.models.columns ----------
// 模型、表名、数据源、业务域、数据域、等级、字段数（模型只有物理表模型，每张表一个）
export const M={name:0,table:1,source:2,business:3,domain:4,level:5,count:6}
export const models=()=>rows('models')
export const modelRow=name=>models().find(m=>m.values[0]===name||m.values[1]===name)
export const modelsIn=domain=>models().filter(m=>m.values[M.domain]===domain)
export const tags=()=>rows('definition')
// 标签列：标签、编码、类型、模型、等级、口径、状态
export const tagsOf=model=>tags().filter(t=>t.values[3]===model)

// 字段：字段名、中文名、类型、说明；样例数据按字段顺序
const specs={
 dwd_order_detail:{fields:[
  ['order_id','订单编号','VARCHAR(32)','订单唯一编号，主键'],
  ['store_id','门店编号','VARCHAR(16)','下单门店，关联门店档案 dim_store'],
  ['member_id','会员编号','VARCHAR(20)','下单会员，非会员为空'],
  ['pay_time','支付时间','DATETIME','支付成功时间，作为支付类指标的时间口径'],
  ['pay_amt','实付金额','DECIMAL(18,2)','单笔订单实付金额，单位元，不含退款冲减'],
  ['pay_status','支付状态','VARCHAR(12)','SUCCESS 支付成功、REFUND 已退款、CLOSED 已关闭'],
  ['channel','下单渠道','VARCHAR(12)','小程序、门店、外卖平台'],
  ['goods_cnt','商品件数','INT','订单内商品件数'],
  ['buyer_mobile','手机号','VARCHAR(11)','下单人联系电话，F3 字段，默认脱敏展示']],
  rows:[
  ['O20250617001','SH001','M10086','2025-06-17 09:12','268.00','SUCCESS','小程序','3','138****1024'],
  ['O20250617002','HZ002','','2025-06-17 09:40','42.50','SUCCESS','门店','1','—'],
  ['O20250617003','SH001','M10231','2025-06-17 10:05','1,280.00','SUCCESS','外卖平台','6','139****7781'],
  ['O20250617004','NJ003','M10992','2025-06-17 10:21','88.00','REFUND','小程序','2','137****9024'],
  ['O20250617005','SZ004','M11003','2025-06-17 11:02','156.80','SUCCESS','门店','4','135****3386'],
  ['O20250617006','HZ002','M10421','2025-06-17 11:37','0.00','CLOSED','小程序','1','136****0571']]},
 dwd_pay_flow:{fields:[
  ['flow_id','流水号','VARCHAR(32)','支付流水唯一编号'],
  ['order_id','订单编号','VARCHAR(32)','关联订单明细'],
  ['pay_way','支付方式','VARCHAR(12)','微信、支付宝、银行卡、储值卡'],
  ['pay_amt','支付金额','DECIMAL(18,2)','本笔流水支付金额'],
  ['pay_time','支付时间','DATETIME','渠道回调成功时间'],
  ['refund_flag','是否退款','TINYINT','1 已退款，0 未退款'],
  ['settle_date','结算日期','DATE','与渠道对账的结算日']],
  rows:[
  ['P90001','O20250617001','微信','268.00','2025-06-17 09:12','0','2025-06-18'],
  ['P90002','O20250617002','支付宝','42.50','2025-06-17 09:40','0','2025-06-18'],
  ['P90003','O20250617003','微信','1,280.00','2025-06-17 10:05','0','2025-06-18'],
  ['P90004','O20250617004','储值卡','88.00','2025-06-17 10:21','1','2025-06-18']]},
 dim_store:{fields:[
  ['store_id','门店编号','VARCHAR(16)','门店唯一编号，主键'],
  ['store_name','门店名称','VARCHAR(64)','门店对外名称'],
  ['city','城市','VARCHAR(16)','门店所在城市'],
  ['region','区域','VARCHAR(16)','华东、华南等经营区域'],
  ['open_date','开业日期','DATE','门店开业日期'],
  ['status','营业状态','VARCHAR(8)','营业、停业、筹备']],
  rows:[
  ['SH001','上海 · 南京西路旗舰店','上海','华东','2019-05-01','营业'],
  ['HZ002','杭州 · 湖滨银泰店','杭州','华东','2020-09-18','营业'],
  ['NJ003','南京 · 新街口店','南京','华东','2021-03-06','营业'],
  ['SZ004','苏州 · 观前街店','苏州','华东','2022-11-11','停业']]},
 dim_member:{fields:[
  ['member_id','会员编号','VARCHAR(20)','会员唯一编号，主键'],
  ['reg_date','注册日期','DATE','会员注册日期'],
  ['level','会员等级','VARCHAR(8)','普通、银卡、金卡、黑金'],
  ['city','常驻城市','VARCHAR(16)','近 90 日下单最多的城市'],
  ['gender','性别','VARCHAR(4)','会员自填，可为空'],
  ['mobile','手机号','VARCHAR(11)','F3 字段，默认脱敏展示'],
  ['first_pay_date','首单日期','DATE','首次支付成功日期']],
  rows:[
  ['M10086','2023-02-14','金卡','上海','女','138****1024','2023-02-14'],
  ['M10231','2023-08-02','银卡','上海','男','139****7781','2023-08-05'],
  ['M10992','2024-01-19','普通','南京','—','137****9024','2024-03-01'],
  ['M11003','2024-06-30','黑金','苏州','女','135****3386','2024-06-30']]}
}
const generic=(row)=>{
 const t=row.values[M.table]
 return {fields:[['id','主键','BIGINT','记录主键'],['biz_date','业务日期','DATE','数据所属业务日期'],['name','名称','VARCHAR(64)',`${row.values[0]}名称`],['amount','数值','DECIMAL(18,2)','业务数值，按表注释解释'],['updated_at','更新时间','DATETIME','最近一次同步时间']],
  rows:[1,2,3].map(i=>[String(i),'2025-06-1'+(6+i%2),`${row.values[0]} ${i}`,(i*123.4).toFixed(2),'2025-06-18 06:0'+i]),generic:!specs[t]}
}
export function modelSpec(name){
 const row=modelRow(name); if(!row)return {fields:[],rows:[]}
 const s=specs[row.values[M.table]]||generic(row)
 return {...s,fields:s.fields.map(([field,cn,type,desc])=>({field,cn,type,desc,tag:fieldTag(row.values[0],field)}))}
}
// 字段所在模型：按字段名在已知模型中查找
export function fieldModel(field){return models().find(m=>(specs[m.values[M.table]]?.fields||[]).some(f=>f[0]===field))?.values[0]||''}
// 字段被哪些标签引用（模型的列就是指标：基础标签直接对应字段）
const tagFieldMap={
 支付金额合计:['pay_amt','pay_status','pay_time'],支付人数:['member_id','pay_status'],客单价:['pay_amt','member_id','pay_status'],
 大额订单:['pay_amt'],复购人数:['member_id','pay_time'],单笔实付金额:['pay_amt']
}
export const tagFields=name=>tagFieldMap[name]||[]
export function fieldTags(model,field){return tags().filter(t=>t.values[3]===model&&tagFields(t.values[0]).includes(field))}
function fieldTag(model,field){return fieldTags(model,field).find(t=>t.values[2]==='基础')?.values[0]||''}

// ---------- 数据源：表与被引用 ----------
// 数据源列：数据源、类型、地址、库名、连接、引用数、创建人、创建时间
const tablesBySource={
 订单源库:[['dwd_order_detail','订单明细','1,284,330'],['ods_order_refund','订单退款','86,214']],
 交易集群:[['dwd_pay_flow','支付流水','2,031,775']],
 门店分析库:[['dim_store','门店档案','312'],['ods_store_stock','门店库存','48,902'],['ads_store_daily','门店日汇总','95,140']],
 会员主库:[['dim_member','会员档案','628,401']],
 会员数仓:[['dwd_member_event','会员行为日志','12,860,224']],
 商品库:[['dim_goods','商品明细','8,812']]
}
export function sourceTables(source){
 return (tablesBySource[source]||[]).map(([table,cn,count])=>{const m=modelRow(table);return {table,cn,count,model:m?.values[0]||'',domain:m?.values[M.domain]||''}})
}
const extraRefs={订单源库:[['API','门店支付金额日汇总接口'],['API','会员首单支付金额'],['查询方案','门店支付金额 · 近 30 日'],['查询方案','复购校验.sql']],交易集群:[['查询方案','支付渠道对账']],门店分析库:[['API','门店日报接口']]}
export function sourceRefs(source){
 const ms=models().filter(m=>m.values[M.source]===source)
 const out=ms.map(m=>({kind:'模型',name:m.values[0],detail:m.values[M.table]+' · '+(m.values[M.domain]||UNASSIGNED),page:'models'}))
 for(const m of ms)for(const t of tagsOf(m.values[0]))out.push({kind:'标签',name:t.values[0],detail:t.values[2]+'标签 · 引用 '+m.values[0],page:'definition'})
 for(const [kind,name] of extraRefs[source]||[])out.push({kind,name,detail:kind==='API'?'PDD 已发布接口':'PDQ 查询方案',page:kind==='API'?'endpoints':'plans'})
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
  lines.push([s+=3,'WARN','上游分区 dt=2025-06-17 数据量较前日下降 62%，继续执行'])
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

// ---------- 审批节点 ----------
export function approvalNodes(r){
 const export_=r.kind==='导出申请'
 const nodes=[
  {name:'提交申请',who:'林晓',role:'申请人',note:r.reason?'用途：'+r.reason:''},
  {name:'数据负责人审批',who:'王振宇',role:'数据负责人',note:''},
  {name:'权限管理员审批',who:'周敏',role:'权限管理员',note:''},
  {name:export_?'生成文件':'授权生效',who:'系统',role:'自动',note:''}
 ]
 const st=r.status
 const done=st==='已通过'||/已撤销|已续期|可下载|生成中/.test(st)?4:st==='审批中'?1:st==='已驳回'?1:st==='已撤回'?1:0
 return nodes.map((n,i)=>{
  let state=i<done?'done':i===done?'current':'wait'
  if(i===0){state='done';n.time=r.time}
  if(st==='已驳回'&&i===1){state='rejected';n.note=r.comment||'用途说明不充分，请补充数据范围'}
  if(st==='已撤回'&&i===1){state='withdrawn';n.note='申请人已撤回'}
  if((st==='已驳回'||st==='已撤回')&&i>1)state='skip'
  if(state==='done'&&i>0){n.time=r.time;n.note=n.note||(i===3?(export_?'已按批准范围生成文件':'授权已生效，'+(r.detail?.match(/\d+\s*日|N 年/)?.[0]||'30 日')+'后到期'):'同意'+(r.comment&&i===2?'：'+r.comment:''))}
  if(state==='current')n.note='等待 '+n.who+' 处理'
  return {...n,state}
 })
}

// ---------- 消息正文与按类型的操作 ----------
const messageBody={
 审批已通过:['「支付金额合计」F2 查询权限申请已通过，授权 30 日，到期日 2025-07-17。','审批人：王振宇、周敏'],
 订单明细模型变更:['订单明细模型新增字段 coupon_amt（优惠金额），pay_amt 的口径说明已更新。','受影响：支付金额合计 v3、2 个 API、14 个查询方案'],
 权限到期提醒:['「会员手机号」脱敏查询权限将在 3 日后（2025-06-21）到期。','到期后相关查询将无法返回该字段，可提前申请续期。'],
 数据源异常:['数据源「会员主库」连接测试失败：连接超时（30s）。','最近一次成功采集：2025-06-17 23:00。依赖该数据源的 3 个模型可能无法更新。'],
 接口发布成功:['「门店支付金额日汇总接口」v2 已发布，订阅应用已收到变更通知。','发布人：王振宇'],
 版本回滚:['「会员首单支付」接口已从 v3 回滚到 v2。','原因：v3 返回字段 activeDays 与调用方约定不一致']
}
const actionsBy={
 审批:[['查看审批记录','approvals']],
 权限:[['申请续期','apply'],['查看审批记录','approvals']],
 资产:[['查看模型','models'],['查看受影响标签','definition']],
 异常:[['查看数据源','sources']],
}
export function messageDetail(values){
 const [title,kind]=values
 const body=messageBody[title]||[`${title}。`,'']
 let actions=actionsBy[kind]||[]
 if(/接口|回滚/.test(title))actions=[['查看 API 目录','endpoints']]
 return {title,kind,body,actions,time:'2025-06-18 09:'+String(10+title.length).padStart(2,'0')}
}
