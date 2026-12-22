/**
 * [INPUT]: 演示 API 路径与参数编排、返回配置样例。
 * [OUTPUT]: 按接口路径给出请求参数、请求头和返回字段（含来源指标）。
 * [POS]: API 目录详情抽屉使用；未登记的路径回落到门店销售汇总接口样例。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {resources} from './resources.js'
// 请求参数：[参数名, 位置, 类型, 必填, 说明]；返回字段：[字段, 来源指标, 类型, 展示方式]
const specs={
 '/api/v1/sales/store-daily':{
  params:[['storeIds','Body','string[]','是','门店编号列表，≤ 200 个'],['payDate','Body','date','是','支付日期，按日汇总'],['pageSize','Query','int','否','每页条数，1–500']],
  response:[['storeId','门店 · 维度','string','明文'],['payDate','支付日期 · 维度','date','明文'],['payAmount','支付金额合计 · 标签','decimal','明文'],['payUsers','支付人数 · 标签','int','明文'],['avgOrderAmt','客单价 · 标签','decimal','明文']]},
 '/api/v1/member/first':{
  params:[['memberId','Query','string','是','会员编号'],['channel','Query','string','否','首单渠道：APP / 小程序 / 门店']],
  response:[['memberId','会员 · 维度','string','脱敏'],['firstPayDate','首单支付日期 · 字段','date','明文'],['firstPayAmount','单笔实付金额 · 标签','decimal','明文'],['channel','渠道 · 维度','string','明文']]},
 '/api/v1/goods':{
  params:[['skuIds','Query','string[]','是','商品编码列表'],['warehouse','Query','string','否','仓库编码']],
  response:[['skuId','商品 · 维度','string','明文'],['skuName','商品名称 · 字段','string','明文'],['stock','可用库存 · 字段','int','明文'],['updatedAt','更新时间 · 字段','datetime','明文']]},
 '/api/v1/points':{
  params:[['memberIds','Body','string[]','是','会员编号列表，≤ 100 个'],['asOf','Body','date','否','积分截止日期']],
  response:[['memberId','会员 · 维度','string','脱敏'],['points','可用积分 · 字段','int','明文'],['level','会员等级 · 标签','string','明文'],['expireAt','积分到期日 · 字段','date','明文']]},
 '/api/v1/orders':{
  params:[['orderNo','Query','string','否','订单号，精确匹配'],['storeId','Query','string','否','门店编号'],['dateRange','Query','object','是','下单日期范围，≤ 90 天'],['pageNo','Query','int','否','页码'],['pageSize','Query','int','否','每页条数，1–500']],
  response:[['orderNo','订单 · 维度','string','明文'],['storeId','门店 · 维度','string','明文'],['payAmount','单笔实付金额 · 标签','decimal','明文'],['buyerMobile','买家手机号 · 字段','string','脱敏'],['payTime','支付时间 · 字段','datetime','明文']]}
}
const metric={storeId:'门店 · 维度',payDate:'支付日期 · 维度',payAmount:'支付金额合计 · 标签',payUsers:'支付人数 · 标签',city:'城市 · 维度',region:'大区 · 维度'}
const fallback={
 params:resources.api.seed.map(([name,pos,type,req,rule])=>[name,pos,type,req,rule==='非空'?'不能为空':'选填']),
 response:resources.response.seed.map(([field,,type,display])=>[field,metric[field]||field,type,display])
}
export function apiSpec(path){return {...(specs[path]||fallback),headers:resources.request.seed}}
