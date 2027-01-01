/**
 * [INPUT]: 真实目录的模型状态、字段快照、维度别名和多层标签公式。
 * [OUTPUT]: 验证来源去重、缺列、变型、循环、口径转换及整数范围外的金额。
 * [POS]: 用纯数据核对共享标签目录。数据库和调度由 pdtScenarios.js 验证。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {test} from 'node:test'
import assert from 'node:assert/strict'
import {lineage,groupDomains,jobStatus,canEditModel} from '../src/modules/pdt/pdtAssets.js'
import {definitionFromSql,definitionSql} from '../src/components/data/metricPlan.js'

const table={code:'orders',revision:1,business:'景区',domain:'交易',columns:[{name:'price',type:'DECIMAL(22,2)'}]}
const total={code:'total',body:{model:'orders',field:'price',aggregate:'SUM',schema:{price:'DECIMAL(22,2)'}}}
const net={code:'net',body:{formula:{left:'total',op:'-',right:'refund'}}}
const refund={code:'refund',body:{...total.body,filters:[{field:'returned',op:'=',value:'1'}]}}
const book={metrics:[net,total,refund],names:{total:'支付金额',refund:'退款金额'}}

test('共享标签 · 公式沿用可见来源并传递上游列变化',()=>{
  const [formula,,item]=lineage(book,[table])
  assert.deepEqual(formula.sources,['orders'])
  assert.equal(formula.expression,'支付金额 - 退款金额')
  assert.equal(formula.issue,'')
  assert.match(item.expression,/1 项筛选/)
  for(const columns of [[],[{name:'price',type:'DOUBLE'}]]){
    assert.equal(lineage(book,[{...table,columns}])[0].issue,'字段变化')
  }
  assert.equal(lineage(book,[{...table,status:'missing'}])[0].issue,'来源缺失')
  assert.equal(lineage({metrics:[net,total]},[table])[0].issue,'依赖不可用')
  assert.equal(lineage({metrics:[net,total],reviewMetrics:[{...refund,problem:'需复核单位'}]},[table])[0].issue,'需复核单位')
  assert.equal(lineage({metrics:[net,total,{...net,code:'refund'}]},[table])[0].issue,'依赖不可用')
})

test('物理表 · 同名数据域按业务域分开，未采集的表不计入',()=>{
  const marked=groupDomains([table,{...table,code:'history'},{...table,code:'sales',business:'票务'},{code:'other'}])
  assert.equal(marked.length,2)
  assert.deepEqual(marked.find(g=>g.business==='景区').codes,['orders','history'])
  assert.equal(canEditModel({editable:true,status:'missing'}),false)
  assert.equal(canEditModel({editable:true,status:'changed'}),true)
})

test('计算任务 · 停用、权限和版本状态优先于上一次刷新',()=>{
  const ready={query:{},refresh:{state:'ready'}}
  assert.equal(jobStatus(ready),'计算成功')
  assert.equal(jobStatus({...ready,stale:true}),'需复核')
  assert.equal(jobStatus({...ready,query:null}),'无数据权限')
  assert.equal(jobStatus({...ready,disabled:true}),'已停用')
  assert.equal(jobStatus({...ready,refresh:{state:'scope_changed'}}),'范围已变更')
})

test('SQL 定义 · 保留维度别名、精确小数、转义引号和去重计数',()=>{
  const fields=[{field:'city',name:'city'},{field:'sold_on',name:'period'}]
  const parse=sql=>definitionFromSql('buyers','orders',sql,fields)
  const m=parse("SELECT city, sold_on, COUNT(DISTINCT buyer) FROM orders WHERE price >= 9007199254740993.17 AND city != 'O''Neil' GROUP BY city,sold_on")
  assert.equal(m.aggregate,'COUNT_DISTINCT')
  assert.deepEqual(m.filters.map(f=>f.value),['9007199254740993.17',"O'Neil"])
  assert.deepEqual(m.dimensions,{city:'city',period:'sold_on'})
  assert.deepEqual(parse(definitionSql(m,fields)),m)
  assert.throws(()=>parse('SELECT city, SUM(price) FROM orders GROUP BY sold_on'),/当前单表/)
  assert.throws(()=>parse('SELECT SUM(price) FROM other'),/当前单表/)
  assert.throws(()=>parse('SELECT SUM(price) FROM orders; DELETE FROM orders'),/当前单表/)
})
