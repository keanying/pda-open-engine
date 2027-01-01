/**
 * [INPUT]: 账号领域树、授权资产的负责人、模型状态、字段快照、标签公式和 PDQ 文件树模板。
 * [OUTPUT]: 验证领域合并、分享标识与授权边界。核对来源、列变化、循环、口径转换和精确金额。校验双向关系、解释和问数版本。
 * [POS]: 用内存数据核对 PDT 资产与 PDQ 文件。数据库和调度由 pdtScenarios.js 验证。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {test} from 'node:test'
import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import {compile,createSSRApp} from 'vue'
import {parse} from 'vue/compiler-sfc'
import {renderToString} from 'vue/server-renderer'
import {identity,isShared,canModel,canTag} from '../src/store/identity.js'
import {lineage,groupDomains,mergeDomainTree,jobStatus,canEditModel,assetFlag} from '../src/modules/pdt/pdtAssets.js'
import {calculation,checkIntent,followMetric,metricIntent,rule,sourceSQL,summary} from '../src/components/data/metricLineage.js'
import {definitionFromSql,definitionSql} from '../src/components/data/metricPlan.js'

const table={code:'orders',revision:1,business:'景区',domain:'交易',columns:[{name:'price',type:'DECIMAL(22,2)'}]}
const total={code:'total',body:{model:'orders',field:'price',aggregate:'SUM',schema:{price:'DECIMAL(22,2)'}}}
const net={code:'net',body:{formula:{left:'total',op:'-',right:'refund'}}}
const refund={code:'refund',body:{...total.body,filters:[{field:'returned',op:'=',value:'1'}]}}
const book={metrics:[net,total,refund],names:{total:'支付金额',refund:'退款金额'}}

test('资产 · 分享标识保留异常信息，不增加数据或编辑权限',t=>{
  const before=identity.user
  t.after(()=>{identity.user=before})
  identity.user={id:'alice',data:{models:['orders'],tags:['total']}}
  const other={...table,owner:'bob',editable:false}
  assert.equal(assetFlag({...table,owner:'alice'}),'')
  assert.equal(assetFlag({status:'available',revision:0}),'')
  assert.equal(assetFlag(other),'已分享')
  assert.equal(assetFlag({...other,issue:'字段变化'}),'已分享 · 字段变化')
  assert.equal(assetFlag({owner:'alice',issue:'字段变化'}),'字段变化')
  assert.equal(isShared({shared:true}),true)
  assert.equal(isShared({...other,shared:false}),false)
  assert.equal(isShared(other,null),false)
  assert.equal(canEditModel(other),false)
  assert.equal(canModel('history'),false)
  assert.equal(canTag('refund'),false)
})

test('PDQ · 同一文件夹仅标记显式分享的 SQL 文件',async()=>{
  const source=readFileSync(new URL('../src/modules/pdq/QueryTree.vue',import.meta.url),'utf8')
  const render=compile(parse(source).descriptor.template.content)
  const rows=[undefined,false,'true',true].map((shared,id)=>({
    key:id,type:'task',depth:1,task:{id,owner:'bob',shared,values:['文件'+id]}
  }))
  const app=createSSRApp({render,setup:()=>({rows,modelValue:0,isRename:()=>false,err:''})})
  for(const name of ['ContextMenu','DropdownItem','DropdownDivider'])app.component(name,()=>null)
  app.directive('tip',{})
  const html=await renderToString(app)
  assert.doesNotMatch(html,/个人目录|共享目录/)
  assert.equal(html.replace(/<[^>]*>|\s/g,''),'文件0文件1文件2文件3已分享')
})

test('标签 · 公式沿用可见来源并传递上游列变化',()=>{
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

test('数据领域 · 保留空业务域，按业务域合并同名数据域且不改写账号目录',()=>{
  const folders=[
    {name:'仓储',children:[]},
    {name:'景区',children:[{name:'经营',children:[{name:'交易',children:[]}]}]}
  ]
  const before=structuredClone(folders)
  const groups=groupDomains([table,{...table,business:'票务',code:'sales'}])
  const {roots,nodes}=mergeDomainTree(folders,groups)
  assert.deepEqual(roots.find(r=>r.name==='仓储').codes,[])
  assert.deepEqual(nodes.get('b:景区').children.map(d=>d.name),['经营'])
  for(const key of ['b:景区','d:经营','d:交易'])assert.deepEqual(nodes.get(key).codes,['orders'])
  assert.deepEqual(nodes.get('b:票务').children.map(d=>[d.name,d.codes]),[['交易',['sales']]])
  assert.deepEqual(folders,before)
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

test('组合口径区分同名来源。分母为零与缺行补零的含义分开',()=>{
  const view={focus:{kind:'metric',name:'完成率',code:'ratio'},upstream:[{name:'成交',code:'sold'},{name:'成交',code:'plan'}],
    definition:{formula:{left:'sold',op:'/',right:'plan'}},downstream:[],versions:{sold:1,plan:2,ratio:3},
    sources:[{code:'orders',field:'paid'},{code:'target',field:'amount'}],uses:[{historical:true},{name:'日汇总'}]}
  assert.equal(calculation(view),'完成率 = 成交（sold） ÷ 成交（plan）')
  const text=summary(view).join('\n')
  assert.match(text,/分母为 0/)
  assert.match(text,/orders\.paid、target\.amount/)
  assert.match(text,/任务与 API · 日汇总/)
  assert.match(text,/1 项历史/)
  assert.match(rule({formula:{op:'-',zeroMissing:true}}),/缺行时按 0/)
  const next=followMetric(view)
  assert.deepEqual(next.query.metrics,['ratio'])
  assert.equal(followMetric(view,next),next)
  assert.equal(followMetric({focus:{kind:'model'}},next),undefined)
  const intent=metricIntent(view)
  checkIntent(intent,{query:next.query})
  checkIntent(intent,{lineage:view})
  assert.throws(()=>checkIntent(intent,{query:{versions:{...view.versions,sold:2}}}),/口径不一致/)
  assert.throws(()=>checkIntent(intent,{draft:'SELECT 1'}),/口径不一致/)
})

test('模型口径使用物理列名、去重和固定条件生成 SQL 示例',()=>{
  const definition={model:'orders',field:'buyer',aggregate:'COUNT_DISTINCT',dimensions:{city:'city_id'},filters:[{field:'brand',op:'=',value:"it's"}]}
  assert.equal(sourceSQL(definition),"SELECT city_id, COUNT(DISTINCT buyer) AS tag_value\nFROM orders\nWHERE brand = 'it''s'\nGROUP BY city_id")
  assert.match(rule(definition),/重新去重/)
  assert.equal(calculation({focus:{name:'买家'},definition}),'买家 = 去重计数（orders.buyer）')
})
