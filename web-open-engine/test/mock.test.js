/**
[INPUT]: fixtures 显式提供测试目录。Node 测试框架、列表接口与本地查询。
[OUTPUT]: 回归验证样例数据、搜索、筛选、标签授权、审批、模型预划分、下游依赖、来源变化、目录和标签计算。
[POS]: 使用进程内存储，测试不修改用户数据。
[PROTOCOL]: Update this header on change, then check AGENTS.md
*/
import { installRecords } from './fixtures.js'
import {test} from 'node:test'
import assert from 'node:assert/strict'
import {runSql} from '../src/mock/sqlrun.js'
import {list,commit} from '../src/store/ledger.js'
import {resources} from '../src/mock/resources.js'
import {mock} from '../src/mock/mock.js'
import {approvalChain,approvalNodes,plainAllowed,hasQuery,hasPlain,addPeriod,expiryState,grant,matchDomain,modelsIn,syncTables,models,M,tagIssue,modelIssue,setSource,sourceRefs,modelServices,modelSpec,tagValues,saveTag,specSql,parseSql,flatDomains,domainPath,moveTargets,folderEmpty,moveFolder,renameFolder,moveModel,tagDomain,moveTag} from '../src/mock/catalog.js'

const store=new Map()
Object.defineProperty(globalThis,'localStorage',{value:{
 getItem:key=>store.get(key)??null,
 setItem:(key,value)=>store.set(key,value)
}})
installRecords()
test('列表字段与样例列数一致',()=>{
 for(const [key,config] of Object.entries(resources)){
  assert.equal(key,config.source)
  config.seed.forEach(row=>assert.equal(row.length,config.columns.length,key))
 }
})
test('新增、编辑、删除同步到资产检索与本地存储',()=>{
 const rows=list('definition',resources.definition.seed)
 const initial=rows.length
 const row={id:999,values:['验收标签','TEST','基础','门店','F1','样例','已发布']}
 commit('definition',row)
 assert.equal(mock.search('验收标签','标签','F1').length,1)
 commit('definition',{...row,values:['新名称',...row.values.slice(1)]})
 assert.equal(mock.search('验收标签','标签','').length,0)
 assert.equal(mock.search('新名称','标签','').length,1)
 commit('definition',row,true)
 assert.equal(JSON.parse(store.get('pda.tables.v7.definition')).length,initial)
 assert.equal(mock.search('新名称','标签','').length,0)
})
test('模型下游不混入同一数据源的其他模型，数据源引用数仍汇总所有模型',()=>{
 const orders=modelServices('订单明细模型')
 assert.deepEqual(orders.map(r=>r.kind),['API','API','查询方案','查询方案'])
 assert.deepEqual(modelServices('订单退款'),[])
 const services=sourceRefs('订单源库').filter(r=>['API','查询方案'].includes(r.kind))
 assert.deepEqual(services,orders)
 assert.deepEqual(modelServices('门店库存'),[])
 assert.equal(modelServices('门店日汇总')[0].name,'门店日报接口')
})
test('申请记录不预填。显式提交后按编号更新查询范围',()=>{
 assert.deepEqual(mock.list(),[])
 const [record]=mock.save({kind:'权限申请',name:'支付金额合计',operations:['查询'],status:'审批中'})
 assert.equal(hasQuery(mock.list(),record.name),false)
 const records=mock.save({...record,status:'已通过'})
 assert.equal(hasQuery(records,record.name),true)
 assert.equal(hasQuery(records,'客单价'),false)
 assert.equal(records.filter(r=>r.id===record.id).length,1)
})
test('本地投影只读传入行，支持过滤、空结果和聚合',()=>{
 const data=[['上海',230],['上海',320],['杭州',580],['南京',1230]]
 const resolveTable=()=>({fields:[{field:'city'},{field:'amount'}],rows:data.map(([city,amount])=>({city,amount}))})
 const select=sql=>runSql(sql,{resolveTable})
 assert.deepEqual(select("SELECT city FROM tmp WHERE city='上海' AND amount>400").rows,[])
 assert.deepEqual(select("SELECT city FROM tmp WHERE city IN ('上海','杭州','南京')").rows,data.map(([v])=>[v]))
 assert.equal(select('SELECT SUM(amount) FROM tmp').rows[0][0],'2,360.00')
 assert.match(select('delete from tmp').error,/只读/)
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

test('多级文件夹：最多 5 层，有内容不能删，更名和移动同步模型与标签',()=>{
 assert.deepEqual(domainPath('退款子域'),['销售业务域','订单数据域','退款子域'])
 assert.equal(flatDomains().find(d=>d.name==='退款子域').depth,3)
 assert.equal(folderEmpty('d:订单数据域'),false)
 assert.equal(folderEmpty('d:退款子域'),true)
 assert.ok(!moveTargets('订单数据域').some(t=>t.key==='d:退款子域'),'不能移到自己的下级')
 moveFolder('退款子域','d:支付数据域')
 assert.deepEqual(domainPath('退款子域'),['销售业务域','支付数据域','退款子域'])
 renameFolder('d:支付数据域','支付域')
 assert.deepEqual(domainPath('退款子域'),['销售业务域','支付域','退款子域'])
 assert.ok(models().some(m=>m.values[M.domain]==='支付域'))
 moveTag('复购人数','门店数据域')
 assert.equal(tagDomain('复购人数'),'门店数据域')
 renameFolder('d:支付域','支付数据域')
})
test('标签计算：可视化与 SQL 定义都能生成口径并在数据阅览中算出样例值',()=>{
 const v=tagValues('支付金额合计','订单明细模型')
 assert.equal(v[0],'1,548.00','SH001 两笔成功订单 268 + 1280')
 assert.equal(v[3],'—','NJ003 只有退款订单')
 assert.deepEqual(tagValues('大额订单','订单明细模型').slice(0,3),['0','0','1'])
 assert.deepEqual(parseSql('SELECT store_id, COUNT(DISTINCT member_id) FROM t GROUP BY store_id'),{fn:'COUNT_DISTINCT',field:'member_id',grain:'store_id',filter:''})
 const spec={mode:'visual',fn:'MAX',field:'goods_cnt',grain:'channel',filter:''}
 assert.match(specSql(spec,'订单明细模型'),/SELECT channel, MAX\(goods_cnt\) AS tag_value\nFROM dwd_order_detail\nGROUP BY channel/)
 saveTag(['渠道最大件数','TAG_CH_MAX','统计','订单明细模型','F2','各渠道最大商品件数','草稿'],spec)
 assert.equal(tagValues('渠道最大件数','订单明细模型')[0],'3.00')
})
