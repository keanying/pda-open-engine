/**
 * [INPUT]: 授权后的节点与维度、方向边、版本、层级返回值和 PDD 调用字段。
 * [OUTPUT]: 验证归属提示、连线编排、粒度限制、上卷路径、下钻范围、发布参数、预览批次优先级、路径去重和旧版隔离。
 * [POS]: 纯函数覆盖画布和查询表单，真实数据库与 HTTP 路径由 Go 回归。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {test} from 'node:test'
import assert from 'node:assert/strict'
import {computed,reactive} from 'vue'
import {edgeIssues,layerDraft,newEdge,orderNodes,hierarchyBody,suggestEdges,layoutNodes,edgeCurve,endpoints,port} from '../src/components/data/hierarchy.js'
import {hierarchyOptions,planHierarchy,hierarchyGrouping,hierarchyColumns,goToLevel,previewNavigation,resultPage,scopeForPublication,publishedLevels,examplePage,examplePosition,exampleRequest} from '../src/components/data/hierarchyQuery.js'
import {inspectMetrics,queryBody} from '../src/components/data/metricPlan.js'

test('归属检查区分空目录、空码行、冲突下级和相邻层缺口',()=>{
  assert.equal(edgeIssues({rows:0}), '对照表无可见记录')
  assert.equal(edgeIssues({rows:5,emptyRows:0,invalidParents:0,missingNext:0}), '')
  assert.equal(edgeIssues({rows:10,emptyRows:2,invalidParents:3,missingNext:1}),
    '下级码为空 2 行，上级为空或不唯一 3 个，未衔接下一层 1 个')
})

const concepts=[
  ['site','景区',[['ticket','site_id'],['refund','scenic_id']]],
  ['city','城市',[['region','city_id'],['target','city_id']]],
  ['province','省份',[['region','province_id']]]
].map(([code,name,fields])=>({code,revision:2,body:{
  name,bindings:fields.map(([model,field])=>({model,field})),kind:'entity'
}}))
const index=new Map(concepts.map(c=>[c.code,c]))
const code='geo', name='景区行政层级'
const nodes=['site','city','province']
const edges=[
  {from:'site',to:'city',via:{model:'region',from:'site_id',to:'city_id'}},
  {from:'city',to:'province',via:{model:'region',from:'city_id',to:'province_id'}}
]
const definition=hierarchyBody({code,name,nodes,edges},index)
const chain={code,revision:3,body:definition}
const book={concepts,hierarchies:[chain]}
const metrics=[
  {code:'paid',body:{model:'ticket',dimensions:{site:'site_id',channel:'channel'}}},
  {code:'refund',body:{model:'refund',dimensions:{site:'scenic_id'}}},
  {code:'net',body:{formula:{left:'paid',right:'refund',op:'-'}}},
  {code:'goal',body:{model:'target',dimensions:{city:'city_id'}}}
]
const ref={code,revision:3,level:'province',finest:'site'}

test('连线按业务方向排序，不受节点位置、添加或点击顺序影响',()=>{
  assert.deepEqual(orderNodes([...nodes].reverse(),[...edges].reverse()),nodes)
  assert.deepEqual(definition.levels.map(l=>l.revision),[2,2,2])
  assert.ok(!('via' in definition.levels[2]))
  const draft=layerDraft(chain)
  draft.edges[0].via.from='changed'
  assert.equal(chain.body.levels[0].via.from,'site_id')
  assert.deepEqual(orderNodes(nodes,edges),nodes)
  assert.equal(layoutNodes(nodes,false)[1].y,0)
  assert.ok(layoutNodes(nodes,true)[1].y>0)
  assert.ok(edgeCurve({x:0,y:0},{x:60,y:10},false).d.includes('C'))
})

test('宽屏长路径折返并保持下到上的箭头，窄屏沿纵向连线',()=>{
  const wide=layoutNodes(Array.from('abcdefgh'),false)
  assert.equal(wide[3].x,wide[4].x)
  assert.ok(wide[7].x<wide[4].x)
  assert.deepEqual(endpoints(wide[3],wide[4],false),['bottom','top'])
  assert.deepEqual(endpoints(wide[4],wide[5],false),['left','right'])
  const narrow=layoutNodes(Array.from('abc'),true)
  assert.deepEqual(endpoints(narrow[0],narrow[1],true),['bottom','top'])
  assert.ok(port(narrow[1],'top',7).y<narrow[1].y)
})

test('重复、自环、闭环、歧义分支、断开和无效字段在提交前拦截',()=>{
  for(const pair of [['site','site'],['site','city'],['province','site'],['site','county'],['other','city']])
    assert.throws(()=>newEdge(edges,...pair))
  assert.throws(()=>orderNodes(nodes,edges.slice(0,1)),/一条/)
  assert.throws(()=>orderNodes(nodes.slice(1),edges),/移除/)
  const d=layerDraft(chain)
  d.edges[1].via.to='city_id'
  assert.throws(()=>hierarchyBody(d,index),/字段/)
  assert.throws(()=>orderNodes(['a','b','c','d','e','f','g','h','i'],[]),/8/)
})

test('只推荐可见的同表字段，采用前不修改关系定义',()=>{
  const fields={region:['site_id','city_id','province_id'],wrong:['site_id']}
  assert.deepEqual(suggestEdges(fields,concepts[0],concepts[1]),[edges[0].via])
  assert.deepEqual(suggestEdges({region:['site_id']},concepts[0],concepts[1]),[])
  const blank=newEdge([],'site','city')
  assert.equal(blank.via.model,'')
})

test('跨来源从共同可达粒度起步，不能把城市目标分派到景区',()=>{
  const info=inspectMetrics(metrics,['net','goal'],concepts)
  const [o]=hierarchyOptions(book,info.dependencies)
  assert.equal(o.floor,1)
  assert.deepEqual(o.limiting,['goal'])
  assert.match(planHierarchy(o,ref).error,/城市/)
  const selection=planHierarchy(o,{...ref,finest:''})
  assert.equal(selection.query.finest,'city')
  assert.deepEqual(selection.allowed.map(l=>l.code),['province','city'])
  assert.match(planHierarchy(o,{...ref,level:'site',finest:'city'}).error,/默认/)
  assert.match(hierarchyOptions(book,[{code:'x',body:{model:'misc'}}])[0].error,/缺少/)
})

test('层级独占节点分组，保留其他筛选。层级失效后不能自动套用原始字段',()=>{
  const info=inspectMetrics(metrics,['paid'],concepts)
  const [o]=hierarchyOptions(book,info.dependencies)
  const result=hierarchyGrouping(info,planHierarchy(o,ref),concepts)
  assert.deepEqual(result.keys,['channel'])
  assert.deepEqual(result.filterKeys,['province','city','site','channel'])
  const draft={metrics:['paid'],group:[],periods:{},filters:[{key:'province',value:'贵州'}]}
  assert.deepEqual(queryBody(draft,result.keys,result.filterKeys).where,{province:['贵州']})
  draft.group=['site']
  assert.throws(()=>queryBody(draft,result.keys,result.filterKeys),/调整/)
  assert.equal(hierarchyOptions({...book,hierarchies:[{...chain,stale:true}]}).length,0)
  assert.match(planHierarchy(undefined,ref).error,/停用/)
})

test('限制到省份时不能把宽表的城市字段换成另一列名开放',()=>{
  const list=structuredClone(metrics)
  list[0].body.dimensions.town='city_id'
  const widened=structuredClone(book)
  widened.hierarchies[0].body.levels[0].via={model:'ticket',from:'site_id',to:'city_id'}
  widened.concepts.push({code:'other_city',revision:1,body:{name:'城市别名',kind:'entity',bindings:[{model:'ticket',field:'city_id'}]}})
  const info=inspectMetrics(list,['paid'],widened.concepts)
  const [o]=hierarchyOptions(widened,info.dependencies)
  const grouped=hierarchyGrouping(info,planHierarchy(o,{...ref,finest:'province'}),widened.concepts)
  assert.deepEqual(grouped.keys,['channel'])
  assert.deepEqual(grouped.filterKeys,['province','channel'])
})

test('逐行下钻带齐上级。上卷依次移除当前层和该层下级',()=>{
  const levels=publishedLevels(book,ref)
  const view={level:'province',levels}
  const row={province:'贵州',city:'贵阳',site:'A',net:13000}
  assert.deepEqual(goToLevel(view,'city',row),{level:'city',path:{province:'贵州'}})
  Object.assign(view,goToLevel(view,'site',row))
  assert.deepEqual(hierarchyColumns(view),['province','city','site'])
  assert.deepEqual(view.path,{province:'贵州',city:'贵阳'})
  assert.deepEqual(goToLevel(view,'city'),{level:'city',path:{province:'贵州'}})
  assert.deepEqual(goToLevel(view,'province'),{level:'province',path:{}})
})

test('下钻后翻回第一页保留路径和批次，主动重新查询才清空',()=>{
  const hierarchy={level:'site',path:{province:'贵州',city:'贵阳'}}
  const data={hierarchy,batch:'batch1'}
  assert.deepEqual(resultPage(data),{page:1})
  assert.deepEqual(resultPage(data,1),{page:1,...hierarchy,batch:'batch1'})
  assert.deepEqual(resultPage({hierarchy},2),{page:2,...hierarchy})
  assert.deepEqual(resultPage({batch:'batch2'},1),{page:1,batch:'batch2'})
  const up={level:'city',path:{province:'贵州'}}
  assert.deepEqual(resultPage(data,1,up),{page:1,...up,batch:'batch1'})
})

test('开放筛选只取声明的维度，空值省略，保留多值且按字节判断上限',()=>{
  const service={code:'totals',mode:'realtime',parameters:['site','day']}
  const request=values=>exampleRequest(service,{level:'city'},1,20,values)
  assert.deepEqual(request({site:'A\nB\nA',other:'C',day:'  '}),{
    apiId:'totals',level:'city',page:1,pageSize:20,params:{site:['A','B']}
  })
  assert.equal(request({site:''}).params,undefined)
  assert.throws(()=>request({site:'景'.repeat(171)}),/512/)
  assert.throws(()=>request({site:Array.from({length:101},(_,i)=>i).join('\n')}),/100/)
  service.query={where:Object.fromEntries(Array.from({length:24},(_,i)=>['key'+i,['ok']]))}
  assert.throws(()=>request({site:'A'}),/24/)
})

test('预览按整条路径给出下钻入口，同一路径跨月只展示一次',()=>{
  const levels=publishedLevels(book,ref)
  const view={level:'city',levels,up:'province',down:'site'}
  const rows=[
    {province:'北区',city:'同名',month:'2026-08'},
    {province:'北区',city:'同名',month:'2026-09'},
    {province:'南区',city:'同名',month:'2026-09'},
    {province:'北区',city:null}
  ]
  const {up,options}=previewNavigation(view,rows)
  assert.deepEqual(up,{level:'province',name:levels[0].name,path:{}})
  assert.deepEqual(options.map(o=>o.path),[{province:'北区',city:'同名'},{province:'南区',city:'同名'}])
  assert.deepEqual(previewNavigation(),{})
  const finest={level:'site',levels,up:'city',path:options[0].path}
  assert.deepEqual(previewNavigation(finest,[]),{up:{name:levels[1].name,level:'city',path:{province:'北区'}}})
})

test('固定接口预览后沿用响应批次。未预览时才取目录批次。实时接口不传批次',()=>{
  const service={mode:'materialized',refresh:{batch:'fixed-1'}}
  const pinned='as-read'
  for(const mode of ['scheduled','materialized','precomputed']){
    const captured={...service,code:'regional',mode}
    const request=exampleRequest(captured,{level:'city',path:{province:'贵州'}},1,20,{},pinned)
    assert.deepEqual(request,{apiId:'regional',level:'city',path:{province:'贵州'},page:1,pageSize:20,batch:pinned})
    assert.equal(examplePage(captured,2,20,pinned).batch,pinned)
    assert.equal(examplePage({mode},2,20,pinned).batch,pinned)
  }
  assert.equal(examplePage({mode:'realtime'},1,20,pinned).batch,undefined)
  assert.deepEqual(examplePage(service,1,20),{page:1,pageSize:20})
  assert.deepEqual(examplePage(service,2,20),{page:2,pageSize:20,batch:'fixed-1'})
  assert.deepEqual(examplePage({mode:'realtime'},2,20),{page:2,pageSize:20})
  assert.throws(()=>examplePage({mode:'precomputed'},2,20),/暂无可用批次/)
  for(const n of [0,1.5,10001,''])assert.throws(()=>examplePage(service,n,50),/页码/)
  for(const n of [0,1.5,501,''])assert.throws(()=>examplePage(service,1,n),/行数/)
})

test('首次输入上级编码与清空时同步更新调用示例',()=>{
  const values=reactive(Object.create(null))
  const levels=publishedLevels(book,ref)
  const nav=computed(()=>examplePosition({hierarchy:ref},levels,'site',values))
  assert.equal(nav.value.path.city,'CITY_CODE')
  values.city='贵阳'
  assert.equal(nav.value.path.city,'贵阳')
  values.city=''
  assert.equal(nav.value.path.city,'CITY_CODE')
})

test('转为接口保留已下钻的范围，固定任务不能无提示扩大范围',()=>{
  const query={hierarchy:ref,where:{channel:['app']}}
  const view={level:'city',path:{province:'贵州'}}
  const api=scopeForPublication({query},view)
  assert.deepEqual(api.query.where,{channel:['app'],province:['贵州']})
  assert.equal(api.query.hierarchy.level,'city')
  assert.equal(query.hierarchy.level,'province')
  assert.deepEqual(query.where,{channel:['app']})
  assert.throws(()=>scopeForPublication({job:{code:'daily'}},view),/全部范围/)
  assert.deepEqual(examplePosition(api.query,publishedLevels(book,ref),'site'),{level:'site',path:{province:'贵州',city:'CITY_CODE'}})
  const levels=publishedLevels(book,ref)
  const path={province:'贵州',city:'贵阳'}
  assert.deepEqual(examplePosition(api.query,levels,'site',{province:'云南',city:'贵阳'}),{level:'site',path})
  assert.deepEqual(examplePosition(api.query,levels,'city',path),{level:'city',path:{province:'贵州'}})
  assert.deepEqual(examplePosition(api.query,levels,'province',path),{level:'province'})
  assert.equal(publishedLevels(book,{...ref,revision:2}).length,0)
  assert.deepEqual(publishedLevels(book,{...ref,finest:'city'}).map(l=>l.code),['province','city'])
})
