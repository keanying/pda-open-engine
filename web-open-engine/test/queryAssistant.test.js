/**
 * [INPUT]: fixtures 显式提供测试目录。AI小数本地规则、SQL 着色器的语句边界和订单样例查询。
 * [OUTPUT]: 验证追问、修改、纠错、结果口径、多语句定位和提问示例的来源。
 * [POS]: 使用内存存储。只在测试中执行生成的 SQL。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import { installRecords } from './fixtures.js'
import test from 'node:test'
import assert from 'node:assert/strict'
import {assist,runSql} from '../src/mock/sqlrun.js'
import {firstSQLSource,statementAt} from '../src/components/editor/sqlLanguage.js'

const storage=new Map()
Object.defineProperty(globalThis,'localStorage',{value:{
 getItem:key=>storage.get(key)??null,
 setItem:(key,value)=>storage.set(key,value)
}})
installRecords()

test('对话示例只按当前语句选表，忽略注释、常量和前一条语句',()=>{
 const sql="SELECT * FROM codes; SELECT 'FROM other' FROM /* 样例 */ `day_trade`"
 assert.equal(firstSQLSource(statementAt(sql,sql.length).sql),'day_trade')
 assert.equal(firstSQLSource("SELECT 'FROM other' /* FROM hidden */"),'')
 assert.equal(firstSQLSource('SELECT 1 FROM (SELECT city FROM region) r'),'region')
 assert.equal(firstSQLSource('SELECT * FROM '),'')
})

test('光标定位跳过注释、引号和参数内的分号，保留说明与其他语句',()=>{
 const first="SELECT 'a;''b', \"x;y\", "+'`a;b`, ${a;b}'
 const second='SELECT * FROM dwd_order_detail LIMIT 2'
 const prefix='-- 导出前检查；; \n'+first+';\n/* 说明; */\n# 统计;\n  '
 const file=prefix+second+';   \n'
 assert.equal(statementAt(file,0).sql,first)
 assert.equal(statementAt(file,file.indexOf(';\n/*')).sql,first)
 const target=statementAt(file,prefix.length+5)
 assert.equal(statementAt(file,file.indexOf(';\n/*')+1).sql,first)
 assert.deepEqual(target,{start:prefix.length,sql:second,multiple:true})
 assert.deepEqual(statementAt(file,file.length),target)
 assert.equal(statementAt('-- 说明;',0).sql,'')
 assert.equal(statementAt('',0).multiple,false)
 assert.equal(statementAt('SELECT 1;   ',1).multiple,false)
})

test('缺少口径和维度时先追问，无法识别的要求不覆盖正文',()=>{
 const query=assist('帮我查一下数据')
 assert.ok(query.ask)
 assert.equal(query.sql,undefined)
 const metric=assist('订单数',query.ctx)
 assert.ok(metric.options.includes('按门店'))
 assert.equal(metric.sql,undefined)
 const grouped=assist('按门店',metric.ctx)
 assert.match(grouped.sql,/GROUP BY store_id/)
 assert.equal(assist('解释说明',grouped.ctx,grouped.sql).sql,undefined)
 assert.equal(assist('前 0',grouped.ctx).sql,undefined)
 const dim=assist('每个渠道')
 assert.ok(dim.options.includes('订单数'))
 assert.equal(dim.sql,undefined)
 assert.match(assist('订单数',dim.ctx).sql,/GROUP BY channel/)
})

test('连续修改维度、条件和排名，SQL 分行且能运行，前一轮上下文可还原',()=>{
 const first=assist('各门店支付成功的实付金额')
 assert.match(first.sql,/^SELECT\n  store_id,\n  SUM\(pay_amt\) AS pay_amt_sum\nFROM /)
 const second=assist('改成按渠道',first.ctx,first.sql)
 const third=assist('只看小程序',second.ctx,second.sql)
 const ranked=assist('取前 3',third.ctx,third.sql)
 assert.match(ranked.sql,/WHERE pay_status = 'SUCCESS'\n  AND channel = '小程序'/)
 assert.match(ranked.sql,/GROUP BY channel\nORDER BY pay_amt_sum DESC\nLIMIT 3$/)
 assert.equal(runSql(ranked.sql).ok,true)
 assert.deepEqual(runSql(ranked.sql).columns,['channel','pay_amt_sum'])
 assert.equal(first.ctx.filters.length,1)
 assert.equal(first.ctx.dim[1],'store_id')
 const all=assist('取消排名',ranked.ctx)
 assert.doesNotMatch(all.sql,/CLOSED|LIMIT/)
 assert.doesNotMatch(assist('只看退款',all.ctx).sql,/SUCCESS/)
 assert.doesNotMatch(assist('去掉筛选条件',all.ctx).sql,/WHERE/)
 assert.match(assist('实付金额前 3 的门店').sql,/LIMIT 3$/)
})

test('能从当前语句继续修改，保留抽样上限和已有筛选',()=>{
 const sample=assist('只看支付成功',null,'SELECT * FROM dwd_order_detail LIMIT 100')
 assert.match(sample.sql,/WHERE pay_status = 'SUCCESS'\nLIMIT 100/)
 const second=assist('只看小程序',null,sample.sql)
 assert.match(second.sql,/pay_status = 'SUCCESS'\n  AND channel = '小程序'/)
 assert.equal(runSql(second.sql).ok,true)
 const initial=assist('各渠道的会员数')
 const change=assist('改成按门店',null,initial.sql)
 assert.match(change.sql,/COUNT\(DISTINCT member_id\)/)
 assert.match(change.sql,/GROUP BY store_id/)
})

test('仅修复可识别的查询列与分组，保留有效的筛选和排序',()=>{
 const broken="SELECT store_id, SUM(pay_amount) AS pay_amt_sum, FROM dwd_order_detail WHERE pay_status = 'SUCCESS' ORDER BY pay_amt_sum DESC LIMIT 3"
 const fixed=assist('检查并修正当前 SQL',null,broken)
 assert.match(fixed.sql,/SUM\(pay_amt\) AS pay_amt_sum FROM/)
 assert.match(fixed.sql,/WHERE pay_status = 'SUCCESS'\nGROUP BY store_id\s+ORDER BY pay_amt_sum DESC LIMIT 3/)
 assert.equal(runSql(fixed.sql).ok,true)
 assert.equal(assist('检查 SQL',null,fixed.sql).sql,undefined)
 for(const sql of ['SELECT * FROM unknown_table','DELETE FROM dwd_order_detail',"SELECT 'sum(pay_amount)' FROM dwd_order_detail",'SELECT unsupported FROM dwd_order_detail']){
  assert.equal(assist('修复 SQL',null,sql).sql,undefined)
 }
})

test('明确替换原维度和筛选，保留用户设置的别名',()=>{
 const source="SELECT store_id, SUM(pay_amt) AS amount FROM dwd_order_detail WHERE pay_status = 'REFUND' GROUP BY store_id ORDER BY amount DESC"
 const grouped=assist('把门店改成渠道',null,source)
 assert.match(grouped.sql,/GROUP BY channel/)
 assert.match(grouped.sql,/ORDER BY amount DESC/)
 const paid=assist('把退款改为支付成功',grouped.ctx,grouped.sql)
 assert.doesNotMatch(paid.sql,/REFUND/)
 assert.match(paid.sql,/pay_status = 'SUCCESS'/)
 assert.equal(runSql(paid.sql).ok,true)
 const change=assist('把实付金额换成订单数',null,paid.sql)
 assert.match(change.sql,/COUNT\(order_id\) AS order_cnt/)
 assert.match(change.sql,/GROUP BY channel/)
 assert.equal(runSql(change.sql).ok,true)
})
