/**
 * [INPUT]: 测试专用工作区、字段、标签和 API 定义。
 * [OUTPUT]: 在测试进程的内存列表注入明确选定的零售场景。
 * [POS]: 仅显式导入的用例载入。浏览器入口与正式业务代码不依赖本文件。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import tables from '../../shared/samples/pdq.json' with { type:'json' }
import definitions from '../../shared/samples/tags.json' with { type:'json' }
import { installCatalog, specs, tablesBySource as sources } from '../src/store/catalog.js'
import { resources } from '../src/mock/resources.js'
import { list } from '../src/store/ledger.js'
import { DRIFT } from '../src/mock/catalog.js'

const lists={
  domains: [
    ["订单数据域","D_ORDER","销售业务域","王振宇","订单、订单明细与退款","*_order_*",""],
    ["支付数据域","D_PAY","销售业务域","王振宇","支付流水与对账","*_pay_*",""],
    ["门店数据域","D_STORE","销售业务域","王振宇","门店档案、库存与日汇总","*_store*",""],
    ["会员档案域","D_MEMBER","会员业务域","林晓","会员基础信息","dim_member*",""],
    ["会员行为域","D_EVENT","会员业务域","林晓","会员浏览、下单与互动行为","*_member_event*",""],
    ["商品数据域","D_GOODS","产品业务域","林晓","商品与品类","*_goods*",""],
    ["退款子域","D_REFUND","销售业务域","王振宇","订单退款与售后","*_refund*","订单数据域"]
  ],
  business: [
    ["销售业务域","B_SALES","王振宇","订单、支付与门店经营"],
    ["会员业务域","B_MEMBER","林晓","会员资料与会员行为"],
    ["产品业务域","B_GOODS","林晓","商品、品类与价格"],
    ["供应链业务域","B_SUPPLY","林晓","采购、仓储与物流"]
  ],
  models: [
    ["订单明细模型","dwd_order_detail","订单源库","销售业务域","订单数据域","F2","9","已确认","正常"],
    ["支付流水","dwd_pay_flow","交易集群","销售业务域","支付数据域","F2","7","已确认","正常"],
    ["门店档案","dim_store","门店分析库","销售业务域","门店数据域","F1","6","已确认","正常"],
    ["会员档案","dim_member","会员主库","会员业务域","会员档案域","F3","7","已确认","正常"],
    ["会员行为日志","dwd_member_event","会员数仓","会员业务域","会员行为域","F2","5","已确认","正常"],
    ["商品明细","dim_goods","商品库","产品业务域","商品数据域","F1","5","已确认","正常"],
    ["门店日汇总","ads_store_daily","门店分析库","销售业务域","门店数据域","F1","5","已确认","正常"],
    ["订单退款","ods_order_refund","订单源库","销售业务域","订单数据域","F2","5","待确认","正常"],
    ["门店库存","ods_store_stock","门店分析库","销售业务域","门店数据域","F1","5","待确认","正常"],
    ["积分导入临时表","tmp_points_import","会员数仓","","","F2","4","未划分","正常"],
    ["会员标签旧表","dim_member_tag_old","会员主库","会员业务域","会员档案域","F2","6","已确认","正常"]
  ],
  endpoints: [
    ["门店支付金额日汇总","/api/v1/sales/store-daily","POST","v2","已发布","王振宇"],
    ["会员首单支付","/api/v1/member/first","GET","v1","草稿","林晓"],
    ["门店销售汇总","/api/v1/sales/summary","POST","v2","已发布","王振宇"],
    ["商品库存","/api/v1/goods","GET","v1","草稿","林晓"],
    ["会员积分","/api/v1/points","POST","v2","已发布","王振宇"],
    ["订单查询","/api/v1/orders","GET","v1","草稿","林晓"]
  ],
  masking: [
    ["手机号","F2","部分遮盖","138****0000"],
    ["身份证号","F4","替换","3201**********0018"],
    ["姓名","F3","部分遮盖","林*"],
    ["地址","F4","替换","南京市玄武区****"],
    ["邮箱","F2","部分遮盖","li***@example.com"],
    ["银行卡号","F4","替换","6222 **** **** 3108"]
  ],
  definition: definitions
}
const tablesBySource={
 订单源库:[['dwd_order_detail','订单明细','1,284,330'],['ods_order_refund','订单退款','86,214'],['dwd_order_coupon','订单优惠券','412,087','F2','6']],
 交易集群:[['dwd_pay_flow','支付流水','2,031,775']],
 门店分析库:[['dim_store','门店档案','312'],['ods_store_stock','门店库存','48,902'],['ads_store_daily','门店日汇总','95,140']],
 会员主库:[['dim_member','会员档案','628,401']],
 会员数仓:[['dwd_member_event','会员行为日志','12,860,224'],['tmp_points_import','积分导入临时表','3,120']],
 商品库:[['dim_goods','商品明细','8,812'],['ods_sku_price','商品价格','52,604','F1','4']]
}
const tagFieldMap={
 支付金额合计:['pay_amt','pay_status','pay_time'],支付人数:['member_id','pay_status'],客单价:['pay_amt','member_id','pay_status'],
 大额订单:['pay_amt'],复购人数:['member_id','pay_time'],单笔实付金额:['pay_amt']
}
const seedSpecs={
 支付金额合计:{mode:'visual',fn:'SUM',field:'pay_amt',grain:'store_id',filter:"pay_status = 'SUCCESS'"},
 支付人数:{mode:'visual',fn:'COUNT_DISTINCT',field:'member_id',grain:'store_id',filter:"pay_status = 'SUCCESS'"},
 客单价:{mode:'visual',fn:'AVG',field:'pay_amt',grain:'store_id',filter:"pay_status = 'SUCCESS'"},
 大额订单:{mode:'visual',fn:'FLAG',field:'pay_amt',grain:'',filter:'pay_amt >= 1000'},
 复购人数:{mode:'sql',sql:"SELECT store_id, COUNT(DISTINCT member_id) AS repurchase_users\nFROM dwd_order_detail\nWHERE pay_status = 'SUCCESS'\nGROUP BY store_id"}
}
export const legacyJoin = {source:{kind:'model',models:['订单明细模型','会员档案'],joins:[{model:'会员档案',left:'member_id',right:'member_id'}]},params:[{name:'memberId',type:'string',nullable:false,desc:'会员编号',field:'member_id'}],paging:false}

installCatalog({
  models:Object.fromEntries(lists.models.map(([name,code,source,,,level])=>[code,{name,level,source,fields:tables[code]?.fields.map(([field])=>field)||[]}])),
  tags:Object.fromEntries(definitions.map(([name,code])=>[code,name]))
})
Object.assign(specs,tables)
for(const source of Object.keys(sources))delete sources[source]
Object.assign(sources,tablesBySource)
Object.assign(DRIFT,{dwd_order_detail:{added:[['coupon_amt','优惠金额','DECIMAL(12,2)','订单使用优惠券抵扣的金额']],removed:['channel'],retyped:[['pay_amt','DECIMAL(12,2)','VARCHAR(20)']]}})
for(const [name,values] of Object.entries(lists))resources[name].seed=values

export function installRecords(){
  for(const [name,values] of Object.entries(lists))list(name,values)
  for(const row of list('definition')){
    const name=row.values[0]
    row.spec={...seedSpecs[name],fields:tagFieldMap[name]||[]}
  }
  const apis=list('endpoints')
  apis[0].spec={source:{kind:'model',models:['订单明细模型'],joins:[]}}
  apis[1].spec=legacyJoin
  apis[2].spec={source:{kind:'model',models:['门店日汇总'],joins:[]}}
  apis[2].values[0]='门店日报接口'
  list('plans').push(...[1,2].map(id=>({id,values:['分析'+id,'SQL'],sql:'SELECT * FROM dwd_order_detail'})))
  list('apiSubs',[['API000001'],['API000003']])
}
