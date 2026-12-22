/**
[INPUT]: Node 测试框架、列表接口与本地查询。。
[OUTPUT]: 回归验证样例数据、搜索、筛选、权限、审批规则、授权期限、模型预划分和来源变化。
[POS]: 使用进程内存储，测试不修改用户数据。。
[PROTOCOL]: Update this header on change, then check AGENTS.md
*/
import {test} from 'node:test'
import assert from 'node:assert/strict'
import {preview} from '../src/mock/queries.js'
import {list,commit} from '../src/store/ledger.js'
import {resources} from '../src/mock/resources.js'
import {mock} from '../src/mock/mock.js'
import {approvalChain,approvalNodes,plainAllowed,hasPlain,addPeriod,expiryState,grant,matchDomain,modelsIn,syncTables,models,M,tagIssue,modelIssue,setSource,modelSpec} from '../src/mock/catalog.js'

const store=new Map()
Object.defineProperty(globalThis,'localStorage',{value:{
 getItem:key=>store.get(key)??null,
 setItem:(key,value)=>store.set(key,value)
}})
test('列表字段与样例列数一致',()=>{
 for(const [key,config] of Object.entries(resources)){
  assert.equal(key,config.source)
  config.seed.forEach(row=>assert.equal(row.length,config.columns.length,key))
 }
})
test('新增、编辑、删除同步到统一搜索与本地存储',()=>{
 const rows=list('definition',resources.definition.seed)
 const initial=rows.length
 const row={id:999,values:['验收指标','TEST','基础','门店','F1','样例','已发布']}
 commit('definition',row)
 assert.equal(mock.search('验收指标','标签','F1').length,1)
 commit('definition',{...row,values:['新名称',...row.values.slice(1)]})
 assert.equal(mock.search('验收指标','标签','').length,0)
 assert.equal(mock.search('新名称','标签','').length,1)
 commit('definition',row,true)
 assert.equal(JSON.parse(store.get('pda.tables.v6.definition')).length,initial)
 assert.equal(mock.search('新名称','标签','').length,0)
})
test('审批记录按编号更新，查询权限改变指标输出',()=>{
 const ui={records:mock.list(),filters:[],metrics:['支付金额合计','支付人数']}
 assert.ok(!('支付金额合计' in preview('analysis',ui)[0]))
 const approval=ui.records.find(r=>r.kind==='权限申请'&&r.name==='支付金额合计')
 ui.records=mock.save({...approval,status:'已通过'})
 assert.equal(preview('analysis',ui)[0].支付金额合计,230)
 assert.equal(ui.records.filter(r=>r.id===approval.id).length,1)
})
test('模型过滤支持逻辑组、空结果和字段投影',()=>{
 const rules=[{field:'city',op:'=',value:'上海'},{field:'pay_amount',op:'>',value:'400'}]
 const ui={columns:['city'],filters:[{logic:'AND',rules}]}
 assert.deepEqual(preview('modelQuery',ui),[])
 ui.filters[0].logic='OR'
 assert.deepEqual(preview('modelQuery',ui).map(r=>r.city),['上海','上海','杭州','南京'])
 assert.equal(preview('aggregate',{measures:[{field:'pay_amount',op:'求和'}]})[0].结果,2360)
})
test('模拟 SQL 拒绝写操作',async()=>{
 await assert.rejects(mock.query('delete from sample'),/只读/)
})

test('审批链按申请类型和数据等级生成',()=>{
 assert.deepEqual(approvalChain('权限申请','F1'),[])
 assert.deepEqual(approvalChain('权限申请','F2'),['数据负责人'])
 assert.deepEqual(approvalChain('权限申请','F3'),['数据负责人','权限管理员'])
 assert.deepEqual(approvalChain('权限申请','F4'),['数据负责人','权限管理员','超级管理员'])
 assert.deepEqual(approvalChain('导出申请','F1'),['数据负责人'])
 assert.deepEqual(approvalChain('导出申请','F2'),['数据负责人','权限管理员'])
 assert.deepEqual(approvalChain('导出申请','F4'),['数据负责人','权限管理员','超级管理员'])
})
test('驳回在当前节点结束，后续节点不执行',()=>{
 const nodes=approvalNodes({name:'x',kind:'权限申请',level:'F4',status:'已驳回',step:1,rejectedAt:1,comment:'范围过大'})
 assert.deepEqual(nodes.map(n=>n.state),['done','done','rejected','skip','skip'])
 assert.equal(nodes[2].note,'范围过大')
})

test('明文：F2、F3 可申请，至少两级；明文导出加超级管理员',()=>{
 assert.deepEqual(['F1','F2','F3','F4'].map(plainAllowed),[false,true,true,false])
 assert.deepEqual(approvalChain('权限申请','F2',true),['数据负责人','权限管理员'])
 assert.deepEqual(approvalChain('权限申请','F3',true),['数据负责人','权限管理员'])
 assert.deepEqual(approvalChain('导出申请','F2',true),['数据负责人','权限管理员','超级管理员'])
 assert.deepEqual(approvalChain('导出申请','F3',true),['数据负责人','权限管理员','超级管理员'])
 const recs=[{kind:'权限申请',status:'已通过',plain:['手机号']},{kind:'权限申请',status:'审批中',plain:['姓名']}]
 assert.equal(hasPlain(recs,'手机号'),true)
 assert.equal(hasPlain(recs,'姓名'),false)
})

test('授权期限：从通过时起算，续期从原到期日顺延',()=>{
 const t=new Date('2026-12-01T00:00:00Z')
 assert.equal(addPeriod(t,'30 日').toISOString(),'2026-12-31T00:00:00.000Z')
 assert.equal(addPeriod(t,'3 年').toISOString(),'2029-12-01T00:00:00.000Z')
 const g=grant({kind:'权限申请',period:'30 日'},[],t)
 assert.equal(g.expiresAt,'2026-12-31T00:00:00.000Z')
 const old={id:1,expiresAt:'2026-12-05T00:00:00.000Z'}
 assert.equal(grant({kind:'权限申请',period:'7 日',renewOf:1},[old],t).expiresAt,'2026-12-12T00:00:00.000Z')
 const expired={id:2,expiresAt:'2026-11-20T00:00:00.000Z'}
 assert.equal(grant({kind:'权限申请',period:'7 日',renewOf:2},[expired],t).expiresAt,'2026-12-08T00:00:00.000Z')
 assert.equal(expiryState({period:'30 日',expiresAt:'2026-12-06T00:00:00Z'},t).state,'soon')
 assert.equal(expiryState({period:'7 日',expiresAt:'2026-12-03T00:00:00Z'},t).state,'ok')
 assert.equal(expiryState({period:'7 日',expiresAt:'2026-11-30T00:00:00Z'},t).state,'expired')
})

test('模型预划分：按数据域表名匹配，命中为待确认，确认前不进目录',()=>{
 assert.equal(matchDomain('ods_order_refund').domain,'订单数据域')
 assert.equal(matchDomain('dwd_member_event').domain,'会员行为域')
 assert.equal(matchDomain('tmp_points_import'),null)
 assert.ok(!modelsIn('订单数据域').some(m=>m.values[0]==='订单退款'))
 const r=syncTables()
 assert.deepEqual([r.added.sort(),r.pending,r.free],[['dwd_order_coupon','ods_sku_price'],1,1])
 const coupon=models().find(m=>m.values[M.table]==='dwd_order_coupon')
 assert.deepEqual([coupon.values[M.domain],coupon.values[M.assign]],['订单数据域','待确认'])
 assert.equal(syncTables().added.length,0)
})

test('来源变化：删表标来源已删除，删改字段只暂停引用它们的标签',()=>{
 const st=n=>models().find(m=>m.values[0]===n).values[M.src]
 assert.equal(st('会员标签旧表'),'来源已删除')
 assert.equal(st('订单明细模型'),'来源已变更')
 assert.ok(!modelsIn('会员档案域').some(m=>m.values[0]==='会员标签旧表')||st('会员标签旧表')==='来源已删除')
 assert.match(tagIssue('支付金额合计'),/pay_amt 类型已变更，暂停计算/)
 assert.equal(tagIssue('复购人数'),'')
 assert.deepEqual(modelIssue('订单明细模型').paused.sort(),['客单价','支付金额合计'])
 assert.ok(modelSpec('订单明细模型').fields.some(f=>f.field==='coupon_amt'&&f.change==='新增'))
 setSource('订单明细模型','已确认变更')
 assert.equal(tagIssue('支付金额合计'),'')
 assert.equal(modelIssue('订单明细模型'),null)
 setSource('会员标签旧表','已归档')
 assert.ok(!modelsIn('会员档案域').some(m=>m.values[0]==='会员标签旧表'))
 assert.equal(syncTables().deleted.length,0)
})
