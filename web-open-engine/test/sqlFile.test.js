/**
 * [INPUT]: 查询任务、测试账号、显式构造的旧文件与查询行。
 * [OUTPUT]: 验证自动带入、手填内容、折叠编辑、另建文件、重命名和执行时的正文边界。
 * [POS]: 使用独立内存存储，旧文件和新模板都不连接真实数据库。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import test from 'node:test'
import assert from 'node:assert/strict'
import {mock} from '../src/mock/mock.js'
import {runSql as execute} from '../src/mock/sqlrun.js'
import {commit} from '../src/store/ledger.js'
import {addTask,renameTask,saveTask,tasks} from '../src/store/queries.js'
import {
 createSQLFile,sqlHeader,sqlBody,withSQLBody,fileView,fileFields,alignChange,emptyChange
} from '../src/store/sqlFile.js'

const runSql=sql=>execute(sql,{resolveTable:code=>code==='dwd_order_detail'?{
 fields:[{field:'store_id'},{field:'order_id'}],
 rows:[1,2,3,4,1].map((store_id,order_id)=>({store_id,order_id}))
}:null})
const storage=new Map()
Object.defineProperty(globalThis,'localStorage',{value:{
 getItem:key=>storage.get(key)??null,
 setItem:(key,value)=>storage.set(key,value)
}})
const name='fix_20261228_order_amount.sql'
const created=new Date(2026,11,28,23,35)
const body='SELECT store_id, COUNT(order_id) AS cnt FROM dwd_order_detail GROUP BY store_id'
const fresh=createSQLFile(name,'测试账号',created,body)
const snapshot=id=>JSON.parse(storage.get('pda.tables.v7.queryTasks')).find(t=>t.id===id)

test('文件名、当前作者和本地日期自动带入，手填项不预造记录',()=>{
 const lines=fresh.split('\n')
 assert.equal(lines[0],'# ---------------------------------------------------------------------------')
 assert.deepEqual(lines.slice(1,6),[
  '# 文件   : '+name,'# 用途   : ','# 作者   : 测试账号','# 日期   : 2026-12-28','# 说明   : '
 ])
 assert.equal(lines[7],'# 变更记录:')
 assert.equal(lines[9],'# 序号 | 日期       | 变更人 | 变更类型 | 变更说明')
 assert.equal(lines[11],emptyChange)
 assert.equal(lines[11].replace(/[# |]/g,''),'')
 assert.equal(lines[12],lines[6])
 assert.equal(sqlBody(fresh),body)
 assert.equal(sqlHeader(fresh)+body,fresh)
 assert.match(createSQLFile('门店日结','李四',new Date(2027,0,2,0,15),''),/# 日期   : 2027-01-02\n/)
})

test('显示与折叠共用同一份原文，正文编辑保留手填注释和实际行号',()=>{
 const sql=fresh.replace('# 用途   : ','# 用途   : 核对门店')
 const header=sqlHeader(sql)
 const open=fileView(sql,header,false)
 assert.equal(open.text,sql)
 assert.equal(open.header,header)
 assert.equal(open.lineOffset,0)
 assert.equal(open.toFile(sql),sql)
 const folded=fileView(sql,header,true)
 assert.equal(folded.text,body)
 assert.equal(folded.header,'')
 assert.equal(folded.lineOffset,14)
 assert.equal(folded.toFile(folded.text),sql)
 assert.equal(folded.toFile('SELECT "门店"'),header+'SELECT "门店"')
 assert.equal(folded.toFile(''),header)
})

test('折叠按实际变更行数计算，空正文和普通注释可原样还原',()=>{
 const longer=sqlHeader(fresh).replace(emptyChange,emptyChange+'\n'+emptyChange)
 const view=fileView(longer,sqlHeader(longer),true)
 assert.equal(view.lineOffset,15)
 assert.equal(view.text,'')
 assert.equal(view.toFile(body),longer+body)
 const trimmed=longer.trimEnd()
 const empty=fileView(trimmed,sqlHeader(trimmed),true)
 assert.equal(empty.toFile(''),trimmed)
 assert.equal(empty.toFile(body),trimmed+'\n'+body)
 assert.equal(empty.lineOffset,14)
 const plain='-- 查询说明\n'+body
 const legacy=fileView(plain,sqlHeader(plain),true)
 assert.equal(legacy.lineOffset,0)
 assert.equal(legacy.text,plain)
 assert.equal(legacy.toFile(body),body)
})

test('目录创建时按最终名称写入一次，重命名和保存保留手填记录与原作者',()=>{
 const user=mock.currentUser.name
 try{
  mock.currentUser.name='创建人甲'
  const task=addTask('临时查询',name,body)
  const copy=addTask('临时查询',name,body)
  assert.notEqual(copy.id,task.id)
  assert.equal(copy.values[0],'fix_20261228_order_amount 2.sql')
  assert.ok(copy.values[2].includes('# 文件   : '+copy.values[0]+'\n'))
  const file=task.values[2].replace('# 用途   : ','# 用途   : 订单核对')
   .replace('# 说明   : ','# 说明   : 业务确认\n# 二次复核')
   .replace(emptyChange,'# 1    | 2026-12-29 | 复核人 | 修改     | 补充核对')
  mock.currentUser.name='操作人乙'
  saveTask(task.id,file)
  saveTask(task.id,file)
  assert.equal(snapshot(task.id).values[2],file)
  assert.match(file,/# 作者   : 创建人甲\n/)
  renameTask(task.id,'核对.sql')
  const renamed=snapshot(task.id).values[2]
  assert.equal(renamed,file.replace(name,'核对.sql'))
  assert.equal(sqlBody(renamed),body)
  assert.equal(runSql(renamed).rows.length,4)
  const history=addTask('临时查询','核对 · 历史',renamed)
  assert.equal((history.values[2].match(/# 变更记录:/g)||[]).length,1)
  assert.match(history.values[2],/# 作者   : 操作人乙\n/)
  assert.doesNotMatch(history.values[2],/二次复核|复核人/)
  assert.equal(sqlBody(history.values[2]),body)
  assert.equal(snapshot(task.id).values[2],renamed)
 }finally{mock.currentUser.name=user}
})

test('用途、说明和多行记录按 Tab 顺序定位，末列允许竖线',()=>{
 const row=alignChange('# 1 | 2026-12-28 | 李四 | 新建 | 门店 | 订单')
 assert.equal(row,'# 1    | 2026-12-28 | 李四   | 新建     | 门店 | 订单')
 const header=sqlHeader(fresh).replace(emptyChange,row+'\n'+emptyChange)
 const fields=fileFields(header)
 assert.deepEqual(fields.map(f=>header.slice(f.start,f.end).trim()),[
  '','','1','2026-12-28','李四','新建','门店 | 订单','','','','','',''
 ])
 assert.equal(fields.at(-1).start,header.length)
 assert.equal(fields.at(-1).key,'body')
})

test('AI 写入只替换正文，保留原有文件头，普通 SQL 和旧任务保持原样',()=>{
 const header=sqlHeader(fresh)
 const ai='-- 查询样例\nSELECT * FROM dwd_order_detail'
 assert.equal(withSQLBody(header,ai),header+ai)
 assert.equal(withSQLBody(header,createSQLFile('旧名称','作者',created,ai)),header+ai)
 assert.equal(sqlBody(ai),ai)
 assert.equal(sqlHeader('# 文件   : 非模板\n'+ai),'')
 assert.equal(sqlBody(createSQLFile('按天查询','作者',created,ai)),ai)
 assert.equal(runSql(header).ok,false)
 assert.equal(runSql('# 第一行\n'+body).ok,true)
 assert.equal(runSql(header+'DELETE FROM dwd_order_detail').ok,false)
 commit('queryTasks',{id:1,values:['历史文件','',body,'']})
 const old=tasks().find(t=>t.id===1)
 const original=old.values[2]
 renameTask(old.id,'旧查询')
 saveTask(old.id,original)
 assert.equal(snapshot(old.id).values[2],original)
})
