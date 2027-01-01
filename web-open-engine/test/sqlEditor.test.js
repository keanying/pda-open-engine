/**
 * [INPUT]: 模块权限、SQL 词表和补全、SQL 与 JSON 着色、结果复制工具和 Vue 作用域。
 * [OUTPUT]: 验证补全、引号和运算符原文、着色、表格转义及剪贴板成功、失败和过期反馈。
 * [POS]: 使用内存写入函数验证复制行为，测试不访问系统剪贴板。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import test from 'node:test'
import assert from 'node:assert/strict'
import {compileCatalog,suggestSQL,completeSQL,highlightSQL} from '../src/components/editor/sqlLanguage.js'
import {highlightJson} from '../src/components/editor/highlightJson.js'
import {identity} from '../src/store/identity.js'
import {loadCatalog,formatSQL,catalogError} from '../src/components/editor/sqlTools.js'
import {effectScope} from 'vue'
import {toTSV,useCopyFeedback} from '../src/components/data/resultCopy.js'

const select={name:'SELECT',kind:'keyword'}
const udf={name:'TEAM_TOTAL',kind:'function',signature:'TEAM_TOTAL(expr)'}
const now={name:'NOW',kind:'function',signature:'NOW()'}
const group={name:'GROUP BY',kind:'keyword'}
const catalog=compileCatalog([select,udf,now,group])
const plainText=html=>html.replace(/<\/?span[^>]*>/g,'').replaceAll('&lt;','<').replaceAll('&gt;','>').replaceAll('&amp;','&')
const suggest=(s,at=s.length,manual=false)=>suggestSQL(s,at,catalog,manual)
const insert=(s,at=s.length)=>{
 const c=suggest(s,at)
 const {start,end,insert,caret}=completeSQL(s,c,c.items[0])
 return [s.slice(0,start)+insert+s.slice(end),caret]
}

test('补全和高亮只使用服务端返回的词条',()=>{
 assert.equal(suggestSQL('sel',3,compileCatalog([]),true),null)
 assert.equal(highlightSQL('SELECT',compileCatalog([])),'SELECT')
 assert.equal(suggest('s'),null)
 assert.deepEqual(suggest('s',1,true).items,[select])
 assert.deepEqual(suggest('',0,true).items,[select,udf,now,group])
 assert.deepEqual(suggest('TEa').items,[udf])
 assert.equal(suggest('SELECT'),null)
 assert.match(highlightSQL('team_total(x)',catalog),/class="tk-f">team_total</)
 assert.equal(highlightSQL('team_total, t.select',catalog),'team_total, t.select')
 assert.equal(highlightSQL('group by',catalog),'<span class="tk-k">group</span> <span class="tk-k">by</span>')
})

test('同名词在函数调用和关联语句中使用不同着色',()=>{
 const terms=compileCatalog([{name:'LEFT JOIN',kind:'keyword'},{name:'LEFT',kind:'function'}])
 const html=highlightSQL('left(name, 1) left join t',terms)
 assert.match(html,/class="tk-f">left</)
 assert.match(html,/class="tk-k">left</)
})

test('按光标补全整个单词，已有空格、括号及其余 SQL 保持原样',()=>{
 assert.deepEqual(insert('sel'),['SELECT ',7])
 assert.deepEqual(insert('seLext x',3),['SELECT x',6])
 assert.deepEqual(insert('gr'),['GROUP BY ',9])
 assert.deepEqual(insert('SELECT te'),['SELECT TEAM_TOTAL()',18])
 assert.deepEqual(insert('SELECT te(x)',9),['SELECT TEAM_TOTAL(x)',18])
 assert.deepEqual(insert('SELECT no'),['SELECT NOW()',12])
})

test('不在引号、注释、限定字段和参数中补全',()=>{
 for(const text of ["'sel","'a''sel'","'a\\'sel",'"sel','`sel','-- sel','# sel','/* sel','t.sel',':sel','@sel','`a`.sel','$'+'{sel','#{sel}']){
  const at=text.indexOf('sel')+3
  assert.equal(suggest(text,at,true),null,text)
 }
 for(const text of ["'a' sel",'-- text\nsel','/* text */ sel','`t` sel'])assert.deepEqual(suggest(text).items,[select])
})

test('高亮保留空白、未闭合内容和转义字符，不插入 HTML',()=>{
 const source="select '<b>&''x' -- <img> SELECT\n  /* a\nb */ 名称, 1e-3, 'select"
 const result=highlightSQL(source,catalog)
 assert.doesNotMatch(result,/<img>|<b>/)
 assert.equal(result.match(/class="tk-k"/g).length,1)
 assert.equal(plainText(result),source)
})

test('SQL 高亮逐字保留双引号、转义、空字符串和中英文标点',()=>{
 const quoted=['"order_id"','"门店"','"a""b"','"a\\"b"','""',"''","'“中文”与＂全角＂'",'`字段`','"未闭合']
 for(const text of quoted){
  assert.equal(highlightSQL(text,catalog),'<span class="tk-s">'+text+'</span>')
 }
})

test('SQL 函数分段着色仍保留括号、标点、连续运算符和混排空白',()=>{
 const source=[
  '-- 门店汇总 / 日期：${bizdate}',
  'SELECT\tTEAM_TOTAL("pay_amt") AS "实付金额", NOW()',
  "WHERE a <= 10 AND b >= 1 AND c != '' AND d <> 'A&B';"
 ].join('\n')
 const html=highlightSQL(source,catalog)
 assert.ok(html.includes('<span class="tk-f">TEAM_TOTAL</span>(<span class="tk-s">"pay_amt"</span>)'))
 assert.equal(plainText(html),source)
})

test('JSON 请求体的键、值和转义双引号在高亮后保持原文',()=>{
 const source=JSON.stringify({'门店':'"编号"','empty':'','message':'“双引号”'})
 const result=highlightJson(source)
 assert.equal(plainText(result),source)
 assert.ok(result.includes('<span class="tk-f">"门店"</span>'))
})

test('复制保留脱敏值、零值和空格，按表格格式转义引号、制表符与换行',()=>{
 assert.equal(toTSV([['名称','手机号','数量','日期'],['上海','138****6789',0,null]]),'名称\t手机号\t数量\t日期\n上海\t138****6789\t0\t')
 assert.equal(toTSV([['A\tB','"x"','a\nb','  保留  ',false]]),'"A\tB"\t"""x"""\t"a\nb"\t  保留  \tfalse')
 assert.equal(toTSV([]),'')
})

test('确认写入后才显示成功，之前的异步结果不能覆盖新提示',async t=>{
 const scope=effectScope()
 t.after(()=>scope.stop())
 let finish
 const write=text=>text==='slow'?new Promise(resolve=>finish=resolve):Promise.reject(new Error('denied'))
 const {copy,notice,failed}=scope.run(()=>useCopyFeedback(write))
 const first=copy('slow','字段名')
 assert.equal(notice.value,'')
 await copy('denied','本行')
 assert.equal(failed.value,true)
 assert.equal(notice.value,'复制失败')
 finish()
 await first
 assert.equal(notice.value,'复制失败')
})

test('复制提示只说明范围，切页和卸载清除状态',async()=>{
 const scope=effectScope()
 let result
 const {copy,notice,reset}=scope.run(()=>useCopyFeedback(value=>{result=value}))
 await copy(()=>0,'单元格')
 assert.equal(result,'0')
 assert.equal(notice.value,'已复制单元格')
 reset()
 assert.equal(notice.value,'')
 const pending=copy('test')
 scope.stop()
 await pending
 assert.equal(notice.value,'')
})

test('SQL 工具 · 单独授权数据服务或标签中心时不请求即席分析',async t=>{
 const calls=[]
 const user=identity.user
 t.after(()=>{identity.user=user})
 t.mock.method(globalThis,'fetch',async(path,options)=>{
  if(path==='/runtime-config.json')return Response.json({api:'/api'})
  calls.push([path,options.headers['X-PDA-Account']])
  return Response.json(path.endsWith('/catalog')?[select]:{sql:'SELECT :scenic'})
 })
 identity.user={id:'author',modules:['PDD']}
 await Promise.all([loadCatalog(),loadCatalog()])
 assert.equal(catalogError.value,false)
 for(const mod of ['PDD','PDT','PDQ']){
  identity.user={id:mod,modules:[mod]}
  assert.equal(await formatSQL('select :scenic'),'SELECT :scenic')
 }
 assert.deepEqual(calls,[
  ['/api/pdd/sql/catalog','author'],['/api/pdd/sql/format','PDD'],
  ['/api/pdt/sql/format','PDT'],['/api/pdq/sql/format','PDQ']
 ])
})
