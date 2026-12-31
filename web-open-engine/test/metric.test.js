/**
 * [INPUT]: 仅测试进程导入的订单样例和本机标签定义。
 * [OUTPUT]: 核对多维聚合、过滤、重算、关联唯一性及 API 投影。
 * [POS]: PDT 与 PDD 共用验算，不向空库注入记录。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {test} from 'node:test'
import assert from 'node:assert/strict'
import {installRecords} from './fixtures.js'
import {parseSql,saveTag,specSql,previewSpec} from '../src/mock/catalog.js'
import {groupMetric} from '../src/mock/metric.js'
import {fieldsOf,tagPlan,previewEnvelope,saveApi,apiSpecOf,callApi,createApiKey} from '../src/mock/apiService.js'
const storage=new Map()
globalThis.localStorage={getItem:k=>storage.get(k)??null,setItem:(k,v)=>storage.set(k,v),removeItem:k=>storage.delete(k)}
installRecords()
const model='订单明细模型', tag='门店分渠道实付'
const sql="SELECT store_id, channel, SUM(pay_amt) AS tag_value FROM dwd_order_detail WHERE pay_status = 'SUCCESS' GROUP BY store_id, channel"
const raw={mode:'sql',sql}
saveTag([tag,'STORE_CHANNEL','SQL',model,'F2','成功支付','已发布'],raw,8811)
const source={kind:'tag',models:[model],tags:[tag],joins:[]}
const spec={source,fields:fieldsOf(source),params:[],method:'POST',paging:true}

test('多字段 SQL、可视化定义、预览和调试以完整维度组合为键',()=>{
 const def=parseSql(sql)
 assert.equal(def.grain,'store_id,channel')
 assert.deepEqual(parseSql(specSql(def,model)),def)
 assert.deepEqual(previewSpec(raw,model).filter(r=>r.key.startsWith('SH001')),[
  {key:'SH001 / 小程序',value:'268.00'},{key:'SH001 / 外卖平台',value:'1,280.00'}])
 const fields=[...spec.fields].reverse()
 const saved=apiSpecOf(saveApi({name:'分渠道',path:'/api/v1/store/channel',method:'POST',spec:{...spec,fields},status:'已发布'},1))
 const headers={xpftkey:createApiKey()}
 const send=page=>callApi({headers,method:'POST',body:{apiId:saved.id,page,pageSize:1}})
 assert.equal(send(1).code,0)
 const data=Array.from({length:send(1).total},(_,i)=>send(i+1).data[0])
 assert.deepEqual(data.filter(r=>r.store_id==='SH001').map(r=>[r.channel,r[tag]]),[['外卖平台','1,280.00'],['小程序','268.00']])
 assert.throws(()=>previewEnvelope({...spec,fields:fields.slice(0,1)}),/保留完整/)
})
test('混合粒度须确认共同分组，按原始明细重算，参数先于聚合',()=>{
 const mixed={...source,tags:[tag,'支付金额合计']}
 assert.match(tagPlan(mixed).issue,/粒度不一致/)
 mixed.dimensions=['store_id']
 const fields=fieldsOf(mixed)
 const data=previewEnvelope({...spec,source:mixed,fields}).data
 assert.equal(data.find(r=>r.store_id==='SH001')[tag],'1,548.00')
 const params=[{name:'via',field:'channel',type:'string',nullable:false}]
 const saved=apiSpecOf(saveApi({name:'过滤',path:'/api/v1/store/via',method:'POST',spec:{...spec,source:mixed,fields,params},status:'已发布'},1))
 const res=callApi({headers:{xpftkey:createApiKey()},method:'POST',body:{apiId:saved.id,via:'小程序'}})
 assert.equal(res.data.find(r=>r.store_id==='SH001')[tag],'268.00')
})
test('分组键不拼接字符串。重复关联和无法解释的 SQL 明确失败',()=>{
 const table={fields:['a','b','v'].map(field=>({field})),rows:[['x|y','z',1],['x','y|z',2]]}
 const def={grain:['a','b'],fn:'SUM',field:'v'}
 assert.equal(groupMetric(def,table).buckets.size,2)
 assert.throws(()=>groupMetric({...def,join:{key:'a',on:'a'}},table,{...table,rows:[...table.rows,...table.rows]}),/匹配多行/)
 assert.equal(parseSql(sql+' HAVING SUM(pay_amt)>1'),null)
 assert.equal(parseSql(sql.replace('GROUP BY','OR 1=1 GROUP BY')),null)
 assert.equal(parseSql(sql.replace('store_id, channel, SUM','store_id, SUM')),null)
})
