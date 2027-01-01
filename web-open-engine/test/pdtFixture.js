/**
 * [INPUT]: 联调实例的 day_trade、PDS 授权和固定交易样例。
 * [OUTPUT]: 定义模型归属、日成交与差额标签、月度任务和接口编码。复用同一份独立对账 SQL。
 * [POS]: PDT 浏览器与 HTTP 联调共用。重复运行检查已有版本，不覆盖用户修改。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import assert from 'node:assert/strict'
import {sql} from './starrocksClient.js'

export const model={code:'day_trade',business:'景区经营',domain:'交易分析'}
export const daily={
  code:'pdt_daily_total',name:'每日城市成交额',unit:'元',model:'day_trade',modelRevision:1,
  aggregate:'SUM',field:'amount',dimensions:{city:'city',sold_on:'sold_on'}
}
export const gap={code:'pdt_plan_gap',name:'城市成交与计划差额',formula:{left:daily.code,op:'-',right:'budget'}}
export const job={code:'pdt_city_month',revision:1}
export const apiId='pdt_city_report'
export const precision={headers:{'X-PDA-Metric-Numbers':'text'}}
export const sample='9007199254740993.17'
export const getModel=async api=>(await api.get('pdt/metrics/models')).models.find(t=>t.code===model.code)

export function checkModel(item){
  assert.equal(item.status,'registered')
  assert.equal(item.owner,'alice')
  assert.equal(item.revision,1)
  for(const [key,value] of Object.entries(model))assert.equal(item[key],value)
  assert.deepEqual(item.columns.map(c=>c.name),['sold_on','city','amount'])
  assert.equal(item.columns.find(c=>c.name==='amount').type,'DECIMAL(22,2)')
}

export function checkTag(item,expected){
  assert.equal(item?.owner,'alice')
  assert.equal(item.revision,1)
  const {schema,filters,...definition}=item.body
  assert.equal(filters?.length||0,0)
  assert.deepEqual(definition,expected)
  if(expected.model)assert.deepEqual(schema,{amount:'DECIMAL(22,2)',city:'VARCHAR(64)',sold_on:'DATE'})
}

export function truth(){
  // 对计划与成交分别聚合。按城市和月份对齐，不能让同月的计划额随成交行数翻倍。
  const rows=sql(`SELECT d.city,d.m,d.total,p.total,d.total-p.total
FROM (SELECT city,DATE_FORMAT(sold_on,'%Y-%m') m,SUM(amount) total FROM day_trade GROUP BY city,DATE_FORMAT(sold_on,'%Y-%m')) d
JOIN (SELECT city,month_key,SUM(amount) total FROM month_plan GROUP BY city,month_key) p
ON d.city=p.city AND d.m=p.month_key ORDER BY d.city,d.m;`).split('\n').map(line=>line.split('\t'))
  assert.equal(rows.length,5)
  assert.deepEqual(rows.find(r=>r[0]==='贵阳'&&r[1]==='2026-11').slice(2),['200.01','220.00','-19.99'])
  assert.deepEqual(rows.find(r=>r[0]==='昆明').slice(2),[sample,'9007199254740993.10','0.07'])
  // 公式结果按平台的十进制约定去尾零。原始聚合列保留源表精度。
  return rows.map(([city,period,total,plan,delta])=>[city,period,total,plan,delta.replace(/(\.\d*?)0+$/,'$1').replace(/\.$/,'')])
}
