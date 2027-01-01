/**
 * [INPUT]: 受信概念版本、独立物理字段、组合公式、筛选和查询草稿。
 * [OUTPUT]: 验证目录改版、下游引用、精确金额、时间来源粒度、维度交集、依赖顺序、映射范围、任务回填和独立查询参数、批次提示和层级分组。
 * [POS]: 只验证浏览器组装的请求。服务端使用 Go 测试核对结果。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {test} from 'node:test'
import assert from 'node:assert/strict'
import {candidates,conceptBody,conceptDraft,timeLimit,periodOptions,samplePeriod} from '../src/components/data/ontology.js'
import {planChanges,batchNotice,metricCell,groupLabels,dependentMetrics,groupingText,conceptVersions,baseDefinition,commonKeys,inspectMetrics,dimensionMap,queryBody,queryDraft} from '../src/components/data/metricPlan.js'

test('元补齐到分，保留精确原文、空值与其他单位',()=>{
  assert.equal(metricCell('9007199254740993.17','元'),'9007199254740993.17')
  assert.equal(metricCell('-17.8','元'),'-17.80')
  assert.equal(metricCell('1.2345','元'),'1.2345')
  assert.equal(metricCell('0','元'),'0.00')
  assert.equal(metricCell(null,'元'),'NULL')
  assert.equal(metricCell('27500','分'),'27500')
  assert.deepEqual(groupLabels({group:['constructor']},{}),{constructor:'constructor'})
})

test('日成交与月计划只提供月和年，单独查成交可以按日',()=>{
  const time={code:'date',name:'经营日期',kind:'time',space:'公历',meaning:'账期',bindings:[
    {model:'sales',field:'dt',space:'公历',grain:'day'},
    {model:'plan',field:'mon',space:'公历',grain:'month'}
  ]}
  const draft=conceptDraft({body:time})
  assert.deepEqual(conceptBody(draft),time)
  const models=time.bindings.map(({model,field})=>({code:model,revision:1,body:{model,dimensions:{dt:field}}}))
  const info=keys=>inspectMetrics(models,keys,[{code:'date',body:time}])
  const limit=keys=>timeLimit(info(keys).concepts.date.body)
  const both=info(['sales','plan'])
  assert.deepEqual(both.conflicts,[])
  assert.deepEqual(groupLabels({group:['date'],concepts:{date:1}},both.concepts),{date:'经营日期（月）'})
  assert.deepEqual(groupLabels({group:['date'],concepts:{date:1}},both.concepts,{date:'year'}),{date:'经营日期（年）'})
  assert.equal(limit(['sales']),'day')
  assert.deepEqual(periodOptions(limit(['sales','plan'])),[['month','月'],['year','年']])
  assert.equal(samplePeriod('month'),'2026-11')
  assert.equal(groupingText({group:['date']},{date:'month'}),'date（月）')
  draft.bindings[0].grain=''
  assert.throws(()=>conceptBody(draft),/所有时间来源/)
  draft.kind='entity'
  assert.equal('grain' in conceptBody(draft).bindings[1],false)
})

test('相同批次在任务目录和查询结果显示一致，层级结果不显示总计',()=>{
  assert.equal(groupingText({group:[]}), '总计')
  assert.equal(groupingText({hierarchy:{level:'city'},group:['dt'],periods:{dt:'month'}}),'city × dt（月）')
  assert.match(batchNotice('scope_changed','old'),/范围与批次不一致/)
  assert.match(batchNotice('running','old'),/上次成功/)
  assert.match(batchNotice('failed','old'),/上次成功/)
  assert.match(batchNotice('failed',''),/尚无可读/)
  assert.equal(batchNotice('ready','new'),'')
})

test('刷新仅报告已引用的版本，任务独立冻结，失效或隐藏的映射不可用',()=>{
  const book={
    metrics:[{code:'paid',revision:3},{code:'other',revision:5}],
    concepts:[{code:'day',revision:2,body:{disabled:true}}],
    hierarchies:[{code:'geo',revision:1,stale:true}],
    jobs:[{code:'daily',revision:3}]
  }
  const query={versions:{paid:2,net:1},concepts:{day:1},hierarchy:{code:'geo',revision:1}}
  assert.deepEqual(planChanges({query},book),['paid v2 → v3','net v1 → 不可用','概念 day v1 → 不可用','层级 geo v1 → 不可用'])
  assert.deepEqual(planChanges({job:{code:'daily',revision:3},query},book),[])
  assert.deepEqual(planChanges({job:{code:'daily',revision:1}},book),['任务 daily v1 → v3'])
  assert.deepEqual(planChanges({query:{versions:{paid:3}}},book),[])
  assert.deepEqual(planChanges({},book),[])
})

const catalog=[
  {code:'paid',body:{model:'payment',dimensions:{store:'store_id',day:'payment_dt',channel:'channel'}}},
  {code:'refund',body:{model:'refund',dimensions:{store:'shop',day:'refund_dt'}}},
  {code:'net',body:{formula:{left:'paid',right:'refund',op:'-'}}},
  {code:'ratio',body:{formula:{left:'net',right:'paid',op:'/'}}}
]

test('上游改版列出直接与间接引用，重复路径只显示一次',()=>{
  assert.deepEqual([...dependentMetrics(catalog,'refund')],['net','ratio'])
  assert.deepEqual([...dependentMetrics(catalog,'paid')],['net','ratio'])
  assert.deepEqual([...dependentMetrics(catalog,'ratio')],[])
  const loop=[...catalog,{code:'paid',body:{formula:{left:'ratio',right:'net'}}}]
  assert.deepEqual([...dependentMetrics(loop,'paid')],['net','ratio'])
})

const concepts=[['store','store_id','shop'],['day','payment_dt','refund_dt']].map(([code,pay,refund])=>({
  code,revision:2,body:{bindings:[{model:'payment',field:pay},{model:'refund',field:refund}]}
}))

test('跨模型同名不能自动对齐，只有已确认的映射参与查询',()=>{
  const before=inspectMetrics(catalog,['paid','refund'])
  assert.deepEqual(before.keys,[])
  assert.deepEqual(before.conflicts,['store','day'])
  const after=inspectMetrics(catalog,['ratio'],concepts)
  assert.deepEqual(conceptVersions(['store'],after.concepts),{store:2})
  const disabled=concepts.map(c=>({...c,body:{...c.body,disabled:true}}))
  assert.deepEqual(commonKeys(catalog,['ratio'],disabled),[])
})

test('计算口径按先基础后公式展示依赖，映射只列本次使用的模型',()=>{
  const store=concepts[0]
  const all={...store,body:{...store.body,bindings:[...store.body.bindings,{model:'traffic',field:'outlet'}]}}
  const query=inspectMetrics(catalog,['ratio','paid'],[all])
  assert.deepEqual(query.dependencies.map(m=>m.code),['paid','refund','net','ratio'])
  assert.deepEqual(query.concepts.store.body.bindings.map(b=>b.model),['payment','refund'])
  assert.equal(all.body.bindings.length,3)
  assert.deepEqual(conceptVersions(['channel','store','store'],query.concepts),{store:2})
})

test('候选字段只推荐，异码需指定对照，回填不会修改已发布版本',()=>{
  const d=conceptDraft()
  Object.assign(d,{code:'store',name:'门店',space:'门店码',meaning:'每家门店唯一编码'})
  const found=candidates({payment:['store_id','buyer'],refund:['shop'],other:['store']},catalog,d)
  assert.deepEqual(found.map(b=>b.field),['store_id','shop','store'])
  assert.deepEqual(d.bindings,[])
  d.bindings.push({...found[0],mode:'direct'},{...found[1],mode:'map',space:'商铺码'})
  assert.throws(()=>conceptBody(d),/对照表/)
  d.bindings[1].via={model:'codes',from:'shop',to:'store_id'}
  const body=conceptBody(d)
  const copy=conceptDraft({body})
  copy.bindings[1].via.from='changed'
  assert.equal(body.bindings[1].via.from,'shop')
  assert.equal(body.bindings[0].space,'门店码')
})

test('按逻辑维度名求交集，组合公式递归展开，缺少依赖或循环时拒绝',()=>{
  assert.deepEqual(commonKeys(catalog,['paid']),['store','day','channel'])
  assert.deepEqual(commonKeys(catalog,['ratio','paid'],concepts),['store','day'])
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
  const keys=commonKeys(catalog,draft.metrics,concepts)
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
