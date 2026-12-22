/**
 * [INPUT]: 本地存储和演示资产。
 * [OUTPUT]: 提供搜索、试算、草稿和审批记录。
 * [POS]: 仅模拟业务，不执行 SQL 或向外部服务提交数据。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
const assets = [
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
 domain: ['会员档案','手机号','会员首单支付金额'].includes(name)?'会员行为域':name.includes('支付')?'支付数据域':'订单数据域',
 access:level==='F1'?'可直接使用':index===0?'审批中':'需申请'
}))

const key = 'pda.mock.v1'
export const mock = {
 search(term,type,level) {
  return assets.filter(item=>(type==='全部'||type===item.type) && (!level||item.level===level)
   && Object.values(item).join(' ').toLowerCase().includes(term.trim().toLowerCase()))
 },
 list(){ return JSON.parse(localStorage.getItem(key)||'[]') },
 save(entry){
  const data={id:Date.now(),time:new Date().toLocaleString(),...entry}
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
