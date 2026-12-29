<!--
[INPUT]: canExport 在提交前复核导出资格。CodeBlock 渲染代码。路由、共享工作区和当前账号的本地授权记录。v-choice 选择API 请求方法。
[OUTPUT]: 查询预览、草稿编辑和头像打开的记录弹窗。
[POS]: 标签等跨模块入口按操作名跳转。演示审批仅改变本地记录。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {canExport} from '../../store/identity'
import CodeBlock from '../editor/CodeBlock.vue'
import {ref,watch,computed} from 'vue'
import {ui,go,startFlow} from '../../store/workspace'
import Records from '../approval/Records.vue'
import {approvalChain,assetLevel,maxLevel,fieldLevel,plainAllowed,hasPlain,PLAIN_PERIODS,MAX_YEARS,grant} from '../../mock/catalog'
import {preview} from '../../mock/queries'
import {commit,list} from '../../store/ledger'
import {resources} from '../../mock/resources'
import {mock} from '../../mock/mock'


const props=defineProps({route:Object})
const dialog=ref(),mode=ref(''),form=ref({}),rows=ref([]),notice=ref('')
const page=computed(()=>props.route.page)
let timer, run=0
function tip(text){
 notice.value=text
 clearTimeout(timer)
 timer=setTimeout(()=>notice.value='',3200)
}
function open(name){
 mode.value=name
 if(!dialog.value.open)dialog.value.showModal()
}
function records(){open('我的记录')}
function close(){dialog.value.close()}
function jump(id){close();go(id)}
// 「创建 API / 转为 API」统一进入新建流程，并按当前页面预选数据来源
function createApi(){
 close()
 const source=props.route.group==='PDQ'?(page.value==='sql'?'自定义 SQL':page.value==='modelQuery'?'数据模型':'PDQ 查询方案'):['models'].includes(page.value)?'数据模型':'标签'
 startFlow('new',{source,name:ui.asset?ui.asset+' 接口':'',asset:ui.asset})
}
watch(page,()=>{close();notice.value=''})
function edit(kind,record){
 form.value=record ? {...record} : {
  kind,page:page.value,name:ui.asset|| (kind==='API'?'门店销售汇总接口':props.route.title),
  status:'草稿',detail:page.value==='sql'?ui.sql:kind==='查询方案'?ui.statement:'',method:ui.method,path:ui.path
 }
 open('编辑'+kind)
}
function save(){
 if(!form.value.name.trim())return tip('请填写名称')
 ui.save({...form.value,status:'草稿',time:new Date().toLocaleString()})
 records()
}
function apply(){
 const permission=page.value==='apply'
 if(!permission&&!canExport())return tip('请联系平台管理员授权导出')
 const reason=permission?ui.reason:ui.exportReason
 const fields=ui.asset==='平台运营报表'?['指标','数值','环比']:ui.fields
 if(!permission&&!fields.length)return tip('请至少选择一个字段')
 if(permission&&!ui.scope.trim())return tip('请填写数据范围')
 if(!reason.trim())return tip('请填写使用用途')
 if(permission && !ui.operations.length)return tip('请选择申请操作')
 if(permission && ui.period==='N 年' && (!Number.isInteger(ui.years)||ui.years<1||ui.years>MAX_YEARS))return tip('授权年数须为 1～'+MAX_YEARS+' 年')
 const plainAsk=permission&&ui.operations.includes('明文')
 const plainFields=permission?(plainAsk?[...ui.plainFields]:[]):(ui.asset==='平台运营报表'?[]:ui.exportPlain.filter(f=>fields.includes(f)))
 if(plainAsk&&!plainFields.length)return tip('请选择要申请明文的字段')
 if(plainFields.some(f=>!plainAllowed(fieldLevel(f))))return tip('F4 字段不可申请明文')
 if(plainAsk&&!PLAIN_PERIODS.includes(ui.period))return tip('明文授权期限只能选 7 日或 30 日')
 if(!permission&&plainFields.length)ui.records=mock.list()
 const missing=permission?[]:plainFields.filter(f=>!hasPlain(ui.records,f))
 if(missing.length)return tip('明文导出须先获得「'+missing.join('、')+'」的明文查看权限')
 const period=ui.period==='N 年'?ui.years+' 年':ui.period
 // 按资产等级生成审批链：F1 访问免审批直接生效，其余从第一级开始
 const kind=permission?'权限申请':'导出申请',level=maxLevel(assetLevel(ui.asset||(permission?'支付金额合计':'门店支付人数趋势')),...plainFields.map(fieldLevel))
 const auto=!approvalChain(kind,level,plainFields.length>0).length
 ui.save({kind,level,...(permission?{applicant:ui.applicant,operations:[...ui.operations],scope:ui.scope}:{}),plain:plainFields,step:0,period:permission?period:undefined,...(auto?grant({kind,period},[],new Date()):{}),page:page.value,status:auto?'已通过':'审批中',reason,report:!permission&&ui.asset==='平台运营报表'?ui.report:null,fields:permission?null:[...fields],format:ui.format,
 name:ui.asset|| (permission?'支付金额合计':'门店支付人数趋势'),
 detail:(permission?[ui.applicant,ui.operations.join('、')+(plainFields.length?'（明文：'+plainFields.join('、')+'）':''),ui.scope,period].join(' · '):[ui.format,fields.join('、')+(plainFields.length?'（明文：'+plainFields.join('、')+'）':'')].join(' · '))+' · '+reason})
 if(permission)ui.reason='';else ui.exportReason=''
 records()
}
async function query(){
 const sql=page.value==='sql'?ui.sql:''
 if(page.value==='sql'&&!sql.trim())return tip('请填写 SQL')
 const source=page.value, id=++run
 try{
  const result=sql?await mock.query(sql):preview(source,ui)
  if(id!==run)return
  rows.value=result
  if(source!==page.value)return
  ui.save({kind:'查询',status:'成功',name:ui.asset||props.route.title,page:source,detail:sql||ui.statement,count:result.length})
  open('模拟查询结果')
 }catch(error){tip(error.message)}
}
function resume(row){
 ui.asset=row.name
 if(row.page==='apply')ui.reason=row.reason||row.detail
 if(row.page==='export'){ui.exportReason=row.reason||row.detail;if(row.report)ui.report=row.report;else if(row.fields)ui.fields=[...row.fields];ui.format=row.format||'CSV'}
 if(row.page==='sql')ui.sql=row.detail
 jump(row.page)
}
const links={
 '用标签分析':'analysis','新建 SQL 查询':'sql','创建 API':'api','新建 API':'api',
 '申请权限':'apply','续期':'apply','修改范围后重新提交':'apply','重新申请':'apply',
 'SQL 模式':'sql','模型模式':'modelQuery','标签模式':'analysis','成果复用':'reuse',
 '转为 API 草稿':'api','转为 API':'api','下一步：返回配置':'response','查看申请':'approvals',
 '申请导出 Excel / CSV':'export','图表':'results','去 PDQ 处理':'history',
 '编辑新版本':'definition','添加标签':'tags','查看生成 SQL':'sql','查看 SQL':'sql',
 '更换方案':'plans','查看详情':'catalog','接口调试':'debug'
}
function handle(event){
 const el=event.target.closest('button')
 if(!el||el.disabled)return
 const label=el.textContent.trim().replace(/\s+/g,' ')
 const recent=el.closest('[id^=recent-]')?.id
 if(/^recent-\d/.test(recent))return go(['','analysis','api','tags','sql','models'][recent.slice(-1)])
 if(el.closest('#filters')){
  if(/^F[1-4]$/.test(label)){ui.level=ui.level===label?'':label;return}
  if(label==='重置'){ui.type='全部';ui.keyword='';ui.level='';ui.domains=[];ui.owner='';ui.access='全部';return}
 }
 if(page.value==='definition' && /^(基础|统计|组合|规则|SQL)\s*标签/.test(label))return edit(label.match(/^(基础|统计|组合|规则|SQL)/)[0]+'标签')
 if(label==='取消'&&page.value==='sql'){run++;return tip('已取消执行')}
 if(label==='试算'||label==='计算')return query()
 if(label==='查看 SQL'||label==='查看生成 SQL')ui.sql=ui.statement
 if(label==='查询')return go('modelQuery')
 if(label==='申请明文'){ui.operations=['明文'];ui.plainFields=[];return go('apply')}
 if(label==='导出报表'){ui.asset='平台运营报表';ui.report=[...document.querySelectorAll('#kpis>div')].map(el=>el.innerText.split('\n'));return go('export')}
 if(['重试','取消'].includes(label)&&page.value==='home'){
  const key=el.closest('tr')?.id
  const tasks=list('tasks',resources.tasks.seed)
  const row=tasks.find(r=>r.id===Number(key?.split('-')[1]))
  if(!row)return go('tasks')
  const state=label==='取消'?'已取消':'成功'
  commit('tasks',{id:row.id,values:[...row.values.slice(0,3),state]})
  return go('tasks')
 }
 if(['通知下游负责人','批量通知负责人'].includes(label)){
  const messages=list('messages',resources.messages.seed)
  commit('messages',{id:Date.now(),values:[label+' · '+(ui.asset||props.route.title),'提醒','未读']})
  return tip('已在本地消息中心生成提醒')
 }
 if(label==='搜索')return ui.search()
 if(label==='提交申请'||label==='提交审批')return apply()

 if(/^运行(查询| |$)/.test(label))return query()
 if(label==='发送测试请求'||label==='发送'||label==='生成示例')return open('模拟响应')
 if(label==='保存方案'||label==='保存为方案')return edit('查询方案')
 if(label==='保存草稿'&&['apply','export'].includes(page.value)){
  ui.save({kind:'申请',status:'草稿',page:page.value,name:ui.asset||props.route.title,detail:page.value==='apply'?ui.reason:ui.exportReason})
  return records()
 }
 if(label==='保存草稿'||label==='保存')return edit(props.route.group==='PDD'?'API':props.route.title)
 if(label==='格式化'){ui.sql=ui.sql.replace(/\s+(FROM|WHERE|JOIN|GROUP BY|ORDER BY)\b/gi,'\n$1');return}
 if(['创建 API','新建 API','转为 API 草稿','转为 API'].includes(label))return createApi()
 if(links[label]&&links[label]!==page.value){
  if(page.value==='home')ui.asset=''
  if(page.value==='tags')ui.asset=el.closest('#tag-detail')?.querySelector('h2')?.textContent||ui.asset
  return go(links[label])
 }
 if(/^(新建|添加|登记|订阅|调整额度)/.test(label))return edit(label.split('选择')[0].slice(0,14))
 if(['通过','驳回','撤回','调整范围后通过','下载'].includes(label))return records()
 if(label==='对比')document.getElementById('diff')?.scrollIntoView({block:'center'})
}
defineExpose({records,query,handle})
</script>

<template>
 <div v-if="ui.asset && ['analysis','apply','modelQuery','export'].includes(page)" class="mx-6 mb-2 p-3 rounded-xl bg-brand-50 text-brand-700 text-sm">
  来源资产 · {{ui.asset}} <button class="ml-3" @click="ui.asset=''">清除</button>
 </div>
 <dialog ref="dialog" class="rounded-3xl p-6 w-[570px] max-w-[94vw] text-slate-800 shadow-xl" @click.self="close">
  <div class="flex justify-between items-center mb-4"><h2 class="font-semibold text-lg">{{mode}}</h2><button class="minor" @click="close">关闭</button></div>
  <p class="mb-4 text-xs text-slate-500">本地演示 · 不发送真实请求，不授予真实权限。</p>
  <Records v-if="mode==='我的记录'" @resume="resume" @edit="edit"/>
  <form v-else-if="mode.startsWith('编辑')" @submit.prevent="save">
   <label>名称<input required v-model="form.name" class="field"></label>
   <template v-if="form.kind==='API'">
    <label>请求方法<select v-choice v-model="form.method" class="field"><option>POST</option><option>GET</option></select></label>
    <label>接口路径<input required pattern="/.*" v-model="form.path" class="field"></label>
   </template>
   <label>说明或查询定义<textarea v-model="form.detail" rows="4" class="field"></textarea></label>
   <button class="primary">确认保存</button>
  </form>
  <div v-else-if="mode==='模拟查询结果'">
   <p class="text-xs text-slate-500">示例数据，未执行真实 SQL</p>
   <p v-if="!rows.length" class="my-5">没有符合条件的记录，请调整筛选条件。</p><table v-else class="w-full text-sm my-4 text-left"><thead><tr><th v-for="key in Object.keys(rows[0])" :key="key">{{key}}</th></tr></thead>
    <tbody><tr v-for="(r,i) in rows" :key="i"><td v-for="(v,k) in r" :key="k" class="py-3 border-b">{{v}}</td></tr></tbody>
   </table>
   <div class="flex flex-wrap gap-2"><button v-if="canExport()" class="primary" @click="jump('export')">申请导出</button><button class="minor" @click.stop="createApi">转为 API 草稿</button><button class="minor" @click="edit('查询方案')">保存方案</button></div>
  </div>
  <CodeBlock v-else class="sql-block !text-xs" language="json" :text="JSON.stringify({code:200,data:[{storeId:'SH001',amount:38620}]},null,2)"/>
  <p v-if="notice" role="status" class="mt-2 text-brand-600">{{notice}}</p>
 </dialog>
 <div v-if="notice" role="status" class="fixed bottom-6 left-1/2 -translate-x-1/2 px-5 py-3 bg-slate-900 text-white rounded-2xl z-50">{{notice}}</div>
</template>
