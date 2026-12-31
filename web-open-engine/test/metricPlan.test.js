/**
 * [INPUT]: 独立物理字段、组合公式、筛选和查询草稿。
 * [OUTPUT]: 验证维度交集、别名约束、任务回填和独立查询参数。
 * [POS]: 只验证浏览器组装的请求。服务端使用 Go 测试核对结果。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {test} from 'node:test'
import assert from 'node:assert/strict'
import {baseDefinition,commonKeys,inspectMetrics,dimensionMap,queryBody,queryDraft} from '../src/components/data/metricPlan.js'

const catalog=[
  {code:'paid',body:{dimensions:{store:'store_id',day:'payment_dt',channel:'channel'}}},
  {code:'refund',body:{dimensions:{store:'shop',day:'refund_dt'}}},
  {code:'net',body:{formula:{left:'paid',right:'refund',op:'-'}}},
  {code:'ratio',body:{formula:{left:'net',right:'paid',op:'/'}}}
]

test('按逻辑维度名求交集，组合公式递归展开，缺少依赖或循环时拒绝',()=>{
  assert.deepEqual(commonKeys(catalog,['paid']),['store','day','channel'])
  assert.deepEqual(commonKeys(catalog,['ratio','paid']),['store','day'])
  assert.deepEqual(inspectMetrics(catalog.map((m,i)=>({...m,revision:i+1})),['net']).versions,{paid:1,refund:2,net:3})
  assert.throws(()=>commonKeys(catalog.slice(1),['ratio']),/依赖/)
  assert.throws(()=>commonKeys([...catalog,{code:'paid',body:{formula:{left:'ratio',right:'refund'}}}],['net']),/循环/)
})

test('只从单表个人标签导入结构化常量与维度，拒绝自动合并未确认关联',()=>{
  const spec={fn:'SUM',field:'amount',grain:'store,day',filter:"status = 'ok' AND amount >= 20"}
  const d=baseDefinition('paid','payment',spec)
  assert.deepEqual(d.dimensions,{store:'store',day:'day'})
  assert.deepEqual(d.filters,[{field:'status',op:'=',value:'ok'},{field:'amount',op:'>=',value:'20'}])
  assert.throws(()=>baseDefinition('paid','payment',{...spec,join:{model:'refund'}}),/单模型/)
  assert.throws(()=>dimensionMap([{field:'shop',name:'store'},{field:'id',name:'store '}]),/唯一/)
})

test('切换指标后保留冲突以提示调整，不丢弃原分组和条件',()=>{
  const query={metrics:['net'],group:['day','channel'],periods:{day:'month'},where:{store:['A','B']}}
  const draft=queryDraft(query)
  const keys=commonKeys(catalog,draft.metrics)
  assert.throws(()=>queryBody(draft,keys),/channel/)
  draft.group.pop()
  draft.filters[0].value+='\nA'
  assert.deepEqual(queryBody(draft,keys),{...query,group:['day']})
  assert.equal(query.group.length,2)
  draft.filters.push({key:'store',value:'C'})
  assert.throws(()=>queryBody(draft,keys),/只能筛选一次/)
})

test('分组为空时可回填总计查询，未选择输出列时拒绝',()=>{
  assert.throws(()=>queryBody(queryDraft(),[]),/至少/)
  assert.deepEqual(queryBody(queryDraft({metrics:['paid'],group:[]}),[]),{metrics:['paid'],group:[],periods:{},where:{}})
})
