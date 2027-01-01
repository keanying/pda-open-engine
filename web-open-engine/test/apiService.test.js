/**
 * [INPUT]: fixtures 显式提供测试目录。PDD 的 API 规格、请求头、参数树、模型样例和内存存储。
 * [OUTPUT]: 验证按环境隔离的密钥、请求传递与 curl、关联、嵌套请求和接口文档。核对 SQL 注释两侧的可选筛选、参数绑定、返回字段裁剪、金额精度、JSON 高亮和旧规格兼容性。
 * [POS]: 使用 Node 测试框架隔离本地记录，不读取浏览器数据。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { installRecords, legacyJoin } from './fixtures.js'
import {highlightJson,parseJsonNumbersAsText} from '../src/components/editor/highlightJson.js'
import {test} from 'node:test'
import assert from 'node:assert/strict'
import {identity} from '../src/store/identity.js'
import {apiKey as readKey,revokeApiKey,API_KEY_HEADER,apiSpecOf,addSqlParams,callApi,createApiKey,curlOf,fieldsOf,joinError,joinText,previewEnvelope,sampleEnvelope,sampleArgs,saveApi} from '../src/mock/apiService.js'
import {copyParams,objectSchema,paramError,paramRows,validateArgs} from '../src/mock/apiParams.js'
import {resources} from '../src/mock/resources.js'

const storage=new Map()
Object.defineProperty(globalThis,'localStorage',{value:{
 getItem:key=>storage.get(key)??null,
 setItem:(key,value)=>storage.set(key,value),
 removeItem:key=>storage.delete(key)
}})
installRecords()
const apiKey=createApiKey()
const orderModel=()=>({kind:'model',models:['订单明细模型'],joins:[]})
const eq=(left,right=left)=>({left,right})
function publish(source,params=[]){
 const spec={source,params,paging:false,method:'POST',fields:fieldsOf(source)}
 const row=saveApi({name:'门店支付金额日汇总',path:'/api/v1/sales/store-daily',method:'POST',status:'已发布',spec},1)
 return apiSpecOf(row)
}
const headers={[API_KEY_HEADER]:apiKey}
const send=body=>callApi({headers,method:'POST',body:{apiId:'API000001',...body}})

test('同一账号的调试密钥按环境创建和撤销，旧密钥只归开发环境',t=>{
  const initial={...identity}
  t.after(()=>{Object.assign(identity,initial)})
  Object.assign(identity,{mode:'platform',user:{id:'test'},environment:'dev'})
  storage.set('pda.user.platform:test:pda.apiKey','existing')
  assert.equal(readKey(),'existing')
  identity.environment='pre'
  assert.equal(readKey(),'')
  const testKey=createApiKey()
  identity.environment='prod'
  assert.equal(readKey(),'')
  identity.environment='pre'
  assert.equal(readKey(),testKey)
  revokeApiKey()
  assert.equal(readKey(),'')
  identity.environment='dev'
  assert.equal(readKey(),'existing')
  identity.user={id:'other'}
  assert.equal(readKey(),'')
})

test('API Key 只从 xpftkey 请求头读取，apiId 留在请求参数中',()=>{
 const body=sampleArgs(publish(orderModel()))
 const request={method:'POST',body}
 assert.equal(callApi({...request,headers:{xpftkey:apiKey}}).code,0)
 assert.equal(callApi({...request,headers:{xpftkey:'invalid'}}).code,4011)
 assert.equal(callApi({...request,body:{...body,xpftkey:apiKey}}).code,4011)
 assert.equal(callApi({...request,headers,body:{}}).code,4041)
})

test('GET 和 POST 的 curl 都只在 xpftkey 请求头携带密钥',()=>{
 const args={apiId:'API000001',storeId:'SH001'}
 for(const method of ['GET','POST']){
  const curl=curlOf({apiKey,method,path:'/api/v1/sales/store-daily',args})
  assert.ok(curl.includes(`-H 'xpftkey: ${apiKey}'`))
  assert.equal(curl.split(apiKey).length,2)
  if(method==='GET')assert.ok(curl.includes('?apiId=API000001&storeId=SH001'))
  else{
   assert.ok(curl.includes("-H 'Content-Type: application/json'"))
   assert.ok(curl.includes(`-d '${JSON.stringify(args)}'`))
  }
 }
})

test('旧关联和无元素类型的历史数组可读，取消编辑不会污染原规格',()=>{
 const old=apiSpecOf({id:2,values:resources.endpoints.seed[1],spec:legacyJoin})
 assert.deepEqual(old.source.joins[0].conditions,[eq('member_id')])
 assert.equal(previewEnvelope(old).data[0].level,'金卡')
 const params=[{name:'values',type:'array',nullable:true}]
 assert.equal(validateArgs(copyParams(params),{values:[1,'B']},'POST'),null)
 const spec=publish({...orderModel(),joins:[{model:'支付流水',conditions:[eq('order_id')]}]},
  [{name:'obj',type:'object',children:[{name:'key',type:'number'}]}])
 const draft=apiSpecOf({id:1,values:resources.endpoints.seed[0],spec})
 draft.source.joins[0].conditions[0].left='store_id'
 draft.params[0].children[0].name='changed'
 assert.equal(spec.source.joins[0].conditions[0].left,'order_id')
 assert.equal(spec.params[0].children[0].name,'key')
})

test('每个 LEFT JOIN 独立按 AND 匹配，未匹配时保留主行',()=>{
 const source=orderModel()
 const payment={model:'支付流水',conditions:[eq('order_id'),eq('pay_amt')]}
 source.joins=[payment,{model:'会员档案',conditions:[eq('member_id')]}]
 assert.equal(joinError(source),'')
 assert.equal(joinText(payment),'order_id = order_id AND pay_amt = pay_amt')
 publish(source)
 const {data}=send({})
 assert.equal(data.length,6)
 assert.equal(data[0].flow_id,'P90001')
 assert.equal(data[0].level,'金卡')
 assert.equal(data[5].flow_id,'')
 payment.conditions[1]=eq('pay_amt','flow_id')
 publish(source)
 const mismatch=send({}).data[0]
 assert.equal(mismatch.flow_id,'')
 assert.equal(mismatch.level,'金卡')
 payment.conditions[1]=eq('order_id')
 assert.match(joinError(source),/重复/)
 payment.conditions[1]=eq('pay_amt','')
 assert.match(joinError(source),/第 2 个 ON 条件/)
 payment.conditions=[]
 assert.match(joinError(source),/添加 ON 条件/)
})

test('子参数只在同一级检查重名和空名，GET 保持简单类型',()=>{
 const params=[{name:'query',type:'object',children:[{name:'page',type:'number'}]}]
 const options={method:'POST',reserved:['page']}
 assert.equal(paramError(params,options),'')
 assert.match(paramError(params,{method:'GET'}),/POST/)
 assert.match(paramError(params[0].children,options),/默认参数/)
 params[0].children.push({name:' page ',type:'string'})
 assert.match(paramError(params,options),/query\.page 重复/)
 params[0].children[1].name=' '
 assert.match(paramError(params,options),/第 2 个参数名/)
 assert.equal(validateArgs([{name:'count',type:'number'}],{count:'5'},'GET'),null)
})

const filterParams=()=>[
 {name:'status',type:'array',itemType:'string',field:'pay_status',nullable:false},
 {name:'filter',type:'object',nullable:true,children:[
  {name:'counts',type:'array',itemType:'number',nullable:true,field:'goods_cnt'},
  {name:'pairs',type:'array',itemType:'object',nullable:false,children:[
   {name:'store',type:'string',field:'store_id',nullable:false},
   {name:'channel',type:'string',field:'channel',nullable:true}
  ]}
 ]}
]

test('POST 检查每一个元素，4001 和 4002 指出出错的数组下标与子字段',()=>{
 publish(orderModel(),filterParams())
 assert.equal(send({status:['SUCCESS']}).code,0)
 assert.equal(send({status:[]}).code,4001)
 const invalid=[
  [{status:['SUCCESS',1]},4002,'status[1]'],
  [{filter:'bad'},4002,'filter'],
  [{filter:{}},4001,'filter.pairs'],
  [{filter:{pairs:[{store:'SH001'},null]}},4002,'filter.pairs[1]'],
  [{filter:{pairs:[{store:'SH001'},{store:' '}]}},4001,'filter.pairs[1].store'],
  [{filter:{pairs:[{store:0}]}},4002,'filter.pairs[0].store'],
  [{filter:{counts:[3,'1']}},4002,'filter.counts[1]']
 ]
 for(const [body,code,path] of invalid){
  const result=send({status:['SUCCESS'],...body})
  assert.equal(result.code,code)
  assert.ok(result.msg.includes(path),result.msg)
 }
})

test('对象数组逐组匹配，数组支持 IN 和 NOT IN，数字与字符串独立校验',()=>{
 const params=filterParams()
 publish(orderModel(),params)
 const filter={counts:[1,3,6],pairs:[{store:'SH001',channel:'门店'},{store:'HZ002',channel:'小程序'}]}
 assert.equal(send({status:['SUCCESS'],filter}).code,3001)
 const matches=send({status:['SUCCESS','CLOSED'],filter})
 assert.deepEqual(matches.data.map(r=>r.order_id),['O20250617006'])
 params[0].op='!='
 publish(orderModel(),params)
 assert.equal(send({status:['CLOSED'],filter}).code,3001)
 assert.equal(send({status:['SUCCESS'],filter}).data.length,1)
})

test('保存的树与调试示例、参数路径、OpenAPI 嵌套类型和必填列表一致',()=>{
 const params=filterParams()
 params.push({name:'flags',type:'array',itemType:'bool',nullable:true})
 const spec=publish(orderModel(),params)
 const persisted=JSON.parse(storage.get('pda.tables.v7.endpoints')).find(r=>r.id===1)
 assert.deepEqual(apiSpecOf(persisted).params,spec.params)
 const args=sampleArgs(spec)
 assert.deepEqual(args.filter.pairs,[{store:'SH001',channel:'小程序'}])
 assert.deepEqual(args.filter.counts,[3])
 assert.deepEqual(args.flags,[true,false])
 assert.equal(send(args).code,0)
 assert.ok(paramRows(params).some(p=>p.path==='filter.pairs[].store'))
 const schema=objectSchema(params)
 assert.deepEqual(schema.required,['status'])
 assert.equal(schema.properties.flags.items.type,'boolean')
 const filter=schema.properties.filter
 assert.deepEqual(filter.required,['pairs'])
 assert.equal(filter.properties.counts.items.type,'number')
 assert.deepEqual(filter.properties.pairs.items.required,['store'])
})

test('SQL 识别对象、数组和对象数组，省略可选条件时仍应用其他筛选',()=>{
 const sql=[
  'SELECT store_id, channel FROM dwd_order_detail',
  'WHERE store_id IN (:filters.stores)',
  'AND pay_amt >= :filters.minAmt',
  'AND channel IN (:items[].channel)'
 ].join('\n')
 const params=[]
 addSqlParams(sql,params)
 addSqlParams(sql,params)
 assert.deepEqual(paramRows(params).map(p=>p.path),['filters','filters.stores','filters.minAmt','items','items[].channel'])
 publish({kind:'sql',sql},params)
 for(const stores of [['NJ003','SH001'],undefined]){
  const result=send({filters:{stores,minAmt:99.5},items:[{channel:'小程序'}]})
  assert.deepEqual(result.data,[{store_id:'SH001',channel:'小程序'}])
 }
})

test('SQL 参数忽略注释和引号内的冒号，本机预览保留行尾注释前的筛选',()=>{
 const sql=[
  'SELECT order_id FROM dwd_order_detail /* :page',
  '   :unused */',
  'WHERE order_id = :id # :pageSize',
  "AND channel <> 'it''s :literal' -- :apiId"
 ].join('\n')
 const params=[]
 addSqlParams(sql,params)
 assert.deepEqual(params.map(p=>p.name),['id'])
 publish({kind:'sql',sql},params)
 assert.deepEqual(send({id:'O20250617006'}).data,[{order_id:'O20250617006'}])
})

test('跨行注释两侧的参数各自可选。省略一项时保留另一项筛选',()=>{
 const sql='SELECT order_id FROM dwd_order_detail\nWHERE order_id=:id /* :page\n*/ AND channel=:channel'
 const params=[]
 addSqlParams(sql,params)
 publish({kind:'sql',sql},params)
 assert.deepEqual(send({id:'O20250617006'}).data,[{order_id:'O20250617006'}])
 assert.deepEqual(send({channel:'外卖平台'}).data,[{order_id:'O20250617003'}])
})

test('请求与响应高亮区分键、转义字符串、负数、布尔值和空值',()=>{
 const text=JSON.stringify({items:[{name:'门店 "一" <a>&',available:true,amount:-12.5,data:null}]},null,2)
 const html=highlightJson(text)
 for(const token of ['tk-f','tk-s','tk-n','tk-k'])assert.ok(html.includes(token))
 assert.ok(!html.includes('<a>'))
 assert.equal(html.replace(/<[^>]+>/g,''),text.replace('<a>&','&lt;a&gt;&amp;'))
})

test('编辑中的 JSON 保留缩进、不完整字段和换行',()=>{
 const text='{\n  "rows": [1e-5,\n'
 assert.equal(highlightJson(text).replace(/<[^>]+>/g,''),text)
})

test('请求与响应切换视图时只将数字字面量保留成文本',()=>{
 const raw=String.raw`{"9001":"-1.2e3","detail":"含 \"123\" 和 4.50","key":[null,false,true,0,-0.07,9007199254740993.17,1.2E-7]}`
 const text=parseJsonNumbersAsText(raw)
 assert.deepEqual(text,{'9001':'-1.2e3',detail:'含 "123" 和 4.50',key:[null,false,true,'0','-0.07','9007199254740993.17','1.2E-7']})
})

test('SQL 只返回已选字段，顺序与详情、OpenAPI 和预览一致',()=>{
 const source={kind:'sql',sql:'SELECT store_id, channel, pay_amt FROM dwd_order_detail'}
 const spec=publish(source)
 spec.fields=[spec.fields[2],spec.fields[0]]
 saveApi({name:'门店支付金额日汇总',path:'/api/v1/sales/store-daily',method:'POST',status:'已发布',spec},1)
 for(const result of [previewEnvelope(spec),send({}),sampleEnvelope(spec)]){
  assert.equal(result.code,0)
  assert.ok(result.data.length>0)
  for(const row of result.data)assert.deepEqual(Object.keys(row),['pay_amt','store_id'])
 }
 assert.throws(()=>previewEnvelope({...spec,fields:[{name:'missing'}]}),/返回字段已失效/)
})
