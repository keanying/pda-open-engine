/**
 * [INPUT]: 平台登录身份、本地存储和演示资产。
 * [OUTPUT]: 提供当前平台账号、检索和试算。检索限定已授权资产。按登录账号读写草稿与审批记录。
 * [POS]: 仅模拟业务，不执行 SQL 或向外部服务提交数据。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {resources} from './resources.js'
import {list,commit} from '../store/ledger.js'
import {tagDomain,assetAccess,fieldModel} from './catalog.js'
const examples = [
 ['支付金额合计','标签','TAG_PAY_AMT_SUM','F2','支付成功订单的实付金额合计，不含退款冲减。'],
 ['订单明细模型','模型','dwd_order_detail','F2','订单编号、门店、支付时间、支付金额及订单状态。'],
 ['实付金额','字段','pay_amt','F2','订单明细模型中的单笔支付金额。'],
 ['门店支付金额日汇总接口','API','store-summary','F2','按门店和日期查询支付金额。'],
 ['会员首单支付金额','标签','TAG_FIRST_PAY','F3','会员首次支付成功订单的金额。'],
 ['支付人数','标签','TAG_PAY_USER_CNT','F2','支付成功的去重人数。'],
 ['客单价','标签','TAG_AVG_ORDER_AMT','F2','支付金额合计除以支付人数。'],
 ['门店档案','模型','dim_store','F1','门店名称、区域与营业状态。'],
 ['大额订单','标签','TAG_BIG_ORDER_FLAG','F1','单笔实付金额达到 1000 元。'],
 ['手机号','字段','buyer_mobile','F3','会员联系电话，默认脱敏展示。'],
 ['会员档案','模型','dim_member','F3','会员注册日期与脱敏联系方式。'],
 ['订单数','标签','TAG_ORDER_COUNT','F1','订单编号去重计数。']
].map(([name,type,code,level,description],index)=>({
 name,type,code,level,description,
 owner:index%3?'林晓':'王振宇',
 domain: ['会员档案','手机号','会员首单支付金额'].includes(name)?'会员行为域':name.includes('支付')?'支付数据域':'订单数据域'
}))

function assets(){
 const result=examples.filter(r=>r.type==='字段'&&fieldModel(r.code))
 for(const [key,type] of Object.entries({definition:'标签',models:'模型',endpoints:'API'})){
  for(const {values:v} of list(key,resources[key].seed)){
   if(key==='models'&&!canModel(v[1]) || key==='definition'&&!canTag(v[1]) ||
      key==='endpoints'&&identity.user&&!canModule('PDD'))continue
   const [name]=v
   const sample=examples.find(e=>e.name===name)
   const level=key==='definition'?v[4]:key==='models'?v[5]:'F2'
   result.push({name,type,values:v,code:v[1],level,
    domain:key==='models'?(v[7]==='待确认'||!v[4]?'未划分':v[4]):key==='definition'?tagDomain(name)||'未划分':sample?.domain||'订单数据域',owner:key==='endpoints'?v[5]:sample?.owner||'林晓',
    description:key==='definition'?v[5]:key==='models'?'物理表模型 · '+v[2]+'.'+v[1]:v[2]+' '+v[1]})
  }
 }
 return result
}
// v3：申请记录带期限与授权时间（period、approvedAt、expiresAt、renewOf）
import {identity,rolesOf,scoped,canModel,canTag,canModule} from '../store/identity.js'
const key = scoped('pda.mock.v3')
// 「会员手机号」7 日授权 6 天前通过，明天到期，用于演示到期提醒和续期
const ago=d=>new Date(Date.now()-d*864e5).toISOString()
const seedRecords=()=>[{id:101,name:'支付金额合计',kind:'权限申请',level:'F2',step:0,period:'30 日',page:'apply',reason:'门店分析',detail:'查询 · 华东区门店 · 30 日',time:'06-17',status:'审批中'},{id:102,name:'门店支付人数趋势',kind:'导出申请',level:'F2',step:1,trail:[{time:'06-16 10:20',comment:'用于运营月报，同意'}],page:'export',reason:'运营月报',detail:'CSV · 门店、支付人数 · 运营月报',fields:['门店','支付人数'],format:'CSV',time:'06-16',status:'审批中'},{id:103,name:'会员手机号',kind:'权限申请',level:'F3',step:2,period:'7 日',approvedAt:ago(6),expiresAt:ago(-1),trail:[{time:'06-15 16:05',comment:''},{time:'06-15 17:30',comment:''}],page:'apply',reason:'查看脱敏号码',detail:'脱敏查询 · 7 日',time:'06-15',status:'已通过'}]
export const mock = {
 currentUser:identity.user?{name:identity.user.name,role:rolesOf(identity.user),team:identity.mode==='demo'?'本机演示':'数据平台'}:{name:'林晓',role:'开发',team:'销售数据组'},
 search(term,type,level,records=this.list()) {
  return assets().map(item=>({...item,access:assetAccess(item,records)})).filter(item=>(type==='全部'||type===item.type) && (!level||item.level===level)
   && Object.values(item).join(' ').toLowerCase().includes(term.trim().toLowerCase()))
 },
 list(){
  const saved=localStorage.getItem(key)
  const rows=saved?JSON.parse(saved):(identity.user?.managed||identity.mode&&identity.mode!=='demo'?[]:seedRecords())
  return rows.map(r=>r.kind?.endsWith('申请')&&!r.applicantName?{...r,applicantName:this.currentUser.name}:r)
 },
 remove(id){
  const rows=this.list().filter(row=>row.id!==id)
  localStorage.setItem(key,JSON.stringify(rows))
  return rows
 },
 save(entry){
  const data={id:Date.now(),time:new Date().toLocaleString(),...entry}
  if(data.kind?.endsWith('申请'))data.applicantName??=this.currentUser.name
  const source={API:'endpoints',查询方案:'plans',查询:'history'}[data.kind]
  if(source){
   list(source,resources[source].seed)
   const values=source==='endpoints'?[data.name,data.path,data.method,'v1',data.status,this.currentUser.name]:
    source==='plans'?[data.name,data.page==='sql'?'SQL':'标签','本人',this.currentUser.name]:
    resources.history.columns.map(c=>/时间/.test(c)?data.time:/状态/.test(c)?data.status:c==='行数'?String(data.count??2):c==='模式'?(data.page==='sql'?'SQL':'可视化'):/耗时/.test(c)?'0.25s':data.name)
   commit(source,{id:data.id,values,sql:data.detail})
  }
  localStorage.setItem(key,JSON.stringify([data,...this.list().filter(row=>row.id!==data.id)]))
  return this.list()
 },
 async query(sql){
  if(sql && !/^\s*(select|with)\b/i.test(sql))throw Error('仅支持只读查询')
  await new Promise(resolve=>setTimeout(resolve,250))
  return sql ? [{store_id:'SH001',repurchase_users:136},{store_id:'HZ002',repurchase_users:98}] :
   [{门店:'上海静安店',支付人数:268,支付金额合计:38620},{门店:'杭州西湖店',支付人数:196,支付金额合计:27490}]
 }
}
