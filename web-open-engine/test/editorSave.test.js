/**
 * [INPUT]: editorSave、scriptDraft 和 queries。从空目录创建文件，使用 Vue 作用域、可控时钟和内存存储。
 * [OUTPUT]: 验证保存时机、快捷键、重试和查询文件对话隔离。核对转入 SQL 与接口修订。检查旧窗口写入与清理。
 * [POS]: Web 编辑器测试。独立进程模拟浏览器事件，不触发运行、审批或发布。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import test from 'node:test'
import assert from 'node:assert/strict'
import {effectScope,reactive,ref} from 'vue'
import {useEditorSave,flushEditors,SAVE_DELAY} from '../src/store/editorSave.js'
import {apiDraftSource,useScriptDraft} from '../src/store/scriptDraft.js'
import {activeTaskId,rememberTask,addTask,saveTask,renameTask,removeTask,tasks} from '../src/store/queries.js'

globalThis.window=new EventTarget()
globalThis.document=new EventTarget()
for(const name of ['localStorage','sessionStorage']){
 const data=new Map()
 Object.defineProperty(globalThis,name,{value:{
  getItem:key=>data.get(key)??null,
  setItem:(key,value)=>data.set(key,value),
  removeItem:key=>data.delete(key)
 }})
}
function mount(t,setup){
 const scope=effectScope()
 t.after(()=>scope.stop())
 return {editor:scope.run(setup),stop:()=>scope.stop()}
}
function shortcut(options={}){
 const e=Object.assign(new Event('keydown',{cancelable:true}),{key:'s',ctrlKey:true,...options})
 window.dispatchEvent(e)
 return e.defaultPrevented
}

test('停止输入后仅写一次。手动保存和撤销待保存状态都取消计时器',t=>{
 t.mock.timers.enable({apis:['setTimeout']})
 let writes=0
 const {editor}=mount(t,()=>useEditorSave(()=>writes++,()=>true))
 editor.schedule()
 t.mock.timers.tick(SAVE_DELAY-1)
 editor.schedule()
 t.mock.timers.tick(SAVE_DELAY-1)
 assert.equal(writes,0)
 assert.equal(editor.state.value,'pending')
 t.mock.timers.tick(1)
 assert.equal(writes,1)
 assert.equal(editor.state.value,'auto')
 editor.schedule()
 assert.ok(shortcut())
 assert.equal(editor.state.value,'manual')
 t.mock.timers.tick(SAVE_DELAY)
 editor.schedule()
 editor.reset()
 t.mock.timers.tick(SAVE_DELAY)
 assert.equal(writes,2)
})

test('仅当前编辑器响应 Ctrl+S 或 Command+S，退出后释放快捷键',t=>{
 let active=false,writes=0
 const {stop}=mount(t,()=>useEditorSave(()=>writes++,()=>active))
 assert.equal(shortcut(),false)
 active=true
 assert.equal(shortcut({key:'Enter'}),false)
 assert.equal(shortcut({shiftKey:true}),false)
 assert.equal(shortcut({altKey:true}),false)
 assert.ok(shortcut({repeat:true}))
 assert.ok(shortcut({isComposing:true}))
 assert.ok(shortcut({ctrlKey:false,metaKey:true,key:'S'}))
 assert.equal(writes,1)
 stop()
 assert.equal(shortcut(),false)
})

test('切换文件、失焦、页面隐藏和退出都立即写入，不重复写',t=>{
 let writes=0
 const {editor,stop}=mount(t,()=>useEditorSave(()=>writes++,()=>true))
 editor.schedule()
 assert.ok(editor.flush())
 window.dispatchEvent(new Event('blur'))
 assert.equal(writes,1)
 editor.schedule()
 document.hidden=true
 document.dispatchEvent(new Event('visibilitychange'))
 document.hidden=false
 editor.schedule()
 window.dispatchEvent(new Event('pagehide'))
 editor.schedule()
 assert.ok(flushEditors())
 editor.schedule()
 stop()
 assert.equal(writes,5)
})

test('写入失败时拦截切页和刷新，保留修改供重试',t=>{
 let full=true
 const {editor}=mount(t,()=>useEditorSave(()=>{if(full)throw Error('空间不足')},()=>true))
 editor.schedule()
 assert.equal(flushEditors(),false)
 assert.equal(editor.state.value,'failed')
 const leaving=new Event('beforeunload',{cancelable:true})
 window.dispatchEvent(leaving)
 assert.ok(leaving.defaultPrevented)
 full=false
 assert.ok(editor.save())
 assert.equal(editor.state.value,'manual')
 assert.ok(flushEditors())
})

test('PDQ 按标签页记住文件。空正文可保存，删除后不恢复旧任务',()=>{
 assert.equal(activeTaskId(),0)
 const first=addTask('','第一个查询.sql').id
 const {id}=addTask('临时查询','保存测试.sql')
 assert.equal(activeTaskId(),id)
 rememberTask(first)
 assert.equal(activeTaskId(),first)
 rememberTask(id)
 saveTask(id,'')
 assert.equal(tasks().find(t=>t.id===id).values[2],'')
 removeTask(id)
 saveTask(id,'旧正文')
 assert.equal(activeTaskId(),first)
 assert.ok(!tasks().some(t=>t.id===id))
})

test('同名查询按文件编号隔离对话。保存和改名保留，删除后重建无旧对话',()=>{
 const a=addTask('甲','月报'),b=addTask('乙','月报')
 const chat={mode:'assistant',start:0,turns:[{question:'月报金额',ask:'已确认'}]}
 saveTask(a.id,'SELECT 1',chat)
 saveTask(b.id,'SELECT 2')
 renameTask(a.id,'经营月报')
 saveTask(a.id,'SELECT 3')
 assert.deepEqual(tasks().find(t=>t.id===a.id).chat,chat)
 assert.ok(!tasks().find(t=>t.id===b.id).chat)
 removeTask(a.id)
 assert.ok(!addTask('甲','经营月报').chat)
})

test('两窗口交替保存不同查询时，保留另一窗口的原文',()=>{
 const other=addTask('临时查询','另一个窗口.sql')
 const own=addTask('临时查询','本窗口.sql')
 const key='pda.tables.v7.queryTasks'
 const rows=JSON.parse(localStorage.getItem(key))
 rows.find(t=>t.id===other.id).values[2]='SELECT 44'
 localStorage.setItem(key,JSON.stringify(rows))
 saveTask(own.id,'SELECT 55')
 const stored=JSON.parse(localStorage.getItem(key))
 assert.equal(stored.find(t=>t.id===other.id).values[2],'SELECT 44')
 assert.equal(stored.find(t=>t.id===own.id).values[2],'SELECT 55')
})

test('同一文件已被另一窗口修改时另存副本。保留手填注释并同步副本文件名',()=>{
 const task=addTask('临时查询','写入冲突.sql')
 const key='pda.tables.v7.queryTasks'
 const rows=JSON.parse(localStorage.getItem(key))
 rows.find(t=>t.id===task.id).values[2]='SELECT 1'
 localStorage.setItem(key,JSON.stringify(rows))
 const sql=task.values[2].replace('# 说明   : ','# 说明   : 原样保留')
 const copy=saveTask(task.id,sql)
 assert.equal(activeTaskId(),copy.id)
 assert.equal(copy.values[0],'写入冲突 · 副本.sql')
 assert.equal(copy.values[2],sql.replace('写入冲突.sql',copy.values[0]))
 assert.equal(tasks().find(t=>t.id===task.id).values[2],'SELECT 1')
})

function open(t,identity,mode='kind',preset,revision){
 const form=reactive({[mode]:'sql',name:'原名',sql:preset?.sql??'SELECT 1',params:[{name:'id'}]})
 const dialog=ref({open:true})
 const session=mount(t,()=>useScriptDraft(form,mode,dialog,identity,apiDraftSource(preset),revision))
 return {form,...session}
}

for(const [entry,id] of Object.entries({离线编辑:['api',12],新建:['api','new','model','','']})){
 test('PDD '+entry+'恢复空 SQL、名称和嵌套表单。其他接口和 PDT 不读取这份草稿',t=>{
  const a=open(t,id)
  a.form.name='未提交'
  a.form.sql=''
  a.form.params[0].name='storeId'
  assert.ok(shortcut())
  a.stop()
  const b=open(t,id)
  assert.equal(b.editor.state.value,'restored')
  assert.equal(b.form.sql,'')
  assert.equal(b.form.name,'未提交')
  assert.equal(b.form.params[0].name,'storeId')
  assert.equal(open(t,['api',13]).form.name,'原名')
  assert.equal(open(t,['tag',12],'mode').form.name,'原名')
  assert.ok(b.editor.clear())
 })
}

test('PDD 仅恢复同一修订的草稿。旧窗口清理不影响新版',t=>{
 const load=revision=>open(t,['api','tickets'],'kind',undefined,revision)
 const legacy=load()
 legacy.form.sql='SELECT 0'
 legacy.stop()
 const old=load(2)
 assert.equal(old.form.sql,'SELECT 1')
 old.form.sql='SELECT 2'
 old.form.name='旧名称'
 old.form.params[0].name='oldId'
 old.editor.flush()
 assert.deepEqual(load(2).form,old.form)
 const current=load(3)
 assert.equal(current.editor.state.value,'')
 assert.deepEqual(current.form,{kind:'sql',sql:'SELECT 1',name:'原名',params:[{name:'id'}]})
 current.form.sql='SELECT 3'
 current.editor.flush()
 assert.ok(old.editor.clear())
 assert.equal(load(3).form.sql,'SELECT 3')
})

test('PDD 旧修订窗口关闭时自动保存，不覆盖新修订的本机草稿',t=>{
 const load=revision=>open(t,['api','orders'],'kind',undefined,revision)
 const old=load(2)
 const current=load(3)
 current.form.sql='SELECT 333'
 current.stop()
 old.form.sql='SELECT 2222'
 assert.equal(old.editor.flush(),false)
 assert.equal(old.editor.state.value,'failed')
 old.stop()
 assert.equal(load(3).form.sql,'SELECT 333')
})

test('PDT 切回可视化前保留脚本快照。提交或放弃后不再写回',t=>{
 const id=['tag','new','订单明细']
 const a=open(t,id,'mode')
 a.form.sql='SELECT '
 a.form.mode='visual'
 a.form.name='可视化名称'
 a.stop()
 const b=open(t,id,'mode')
 assert.equal(b.form.sql,'SELECT ')
 assert.equal(b.form.name,'原名')
 b.form.sql='SELECT 2'
 assert.ok(b.editor.clear())
 b.stop()
 const c=open(t,id,'mode')
 assert.equal(c.form.sql,'SELECT 1')
 assert.equal(c.editor.state.value,'')
})

test('本机与 DLC 同名查询未带编号时，仅恢复相同 SQL 的草稿',t=>{
 const load=sql=>open(t,['api','new','sql','','订单'],'kind',{kind:'sql',sql})
 const first=load('SELECT 1')
 first.form.sql='SELECT 111'
 first.stop()
 assert.equal(load('SELECT 1').form.sql,'SELECT 111')
 assert.equal(load('SELECT 2').form.sql,'SELECT 2')
})

test('PDQ 同名查询重跑时带入新 SQL。旧窗口清理时保留新草稿',t=>{
 const id=['api','new','sql','','门票','pdq']
 const load=queryId=>open(t,id,'kind',{kind:'sql',queryId,sql:'SELECT 1'})
 const a=load('first')
 a.form.sql='SELECT 2'
 a.editor.flush()
 const b=load('second')
 assert.equal(b.form.sql,'SELECT 1')
 b.form.sql='SELECT 3'
 b.editor.flush()
 assert.ok(a.editor.clear())
 const again=load('second')
 assert.equal(again.form.sql,'SELECT 3')
 assert.equal(load('first').form.sql,'SELECT 1')
 assert.ok(again.editor.clear())
})
