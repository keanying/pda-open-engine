<!--
[INPUT]: 本人申请跳转 PDS。路由、共享工作区和当前账号的本地草稿。v-choice 选择API 请求方法。
[OUTPUT]: 旧查询入口跳转即席查询。编辑草稿和查看记录。
[POS]: 标签等跨模块入口按操作名跳转。任务操作由来源页面完成。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,watch,computed} from 'vue'
import {ui,go,startFlow} from '../../store/workspace'
import Records from '../approval/Records.vue'


const props=defineProps({route:Object})
const dialog=ref(),mode=ref(''),form=ref({}),notice=ref('')
const page=computed(()=>props.route.page)
let timer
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
  kind,page:page.value,name:ui.asset||props.route.title,
  status:'草稿',detail:page.value==='sql'?ui.sql:kind==='查询方案'?ui.statement:'',method:ui.method,path:ui.path
 }
 open('编辑'+kind)
}
function save(){
 if(!form.value.name.trim())return tip('请填写名称')
 ui.save({...form.value,status:'草稿',time:new Date().toLocaleString()})
 records()
}
function query(){go('query')}
function resume(row){
 ui.asset=row.name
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
 if(el.closest('#filters')){
  if(/^F[1-4]$/.test(label)){ui.level=ui.level===label?'':label;return}
  if(label==='重置'){ui.type='全部';ui.keyword='';ui.level='';ui.domains=[];ui.owner='';ui.access='全部';return}
 }
 if(page.value==='definition' && /^(基础|统计|组合|规则|SQL)\s*标签/.test(label))return edit(label.match(/^(基础|统计|组合|规则|SQL)/)[0]+'标签')
 if(label==='试算'||label==='计算')return query()
 if(label==='查看 SQL'||label==='查看生成 SQL')ui.sql=ui.statement
 if(label==='查询')return go('modelQuery')
 if(['重试','取消'].includes(label)&&page.value==='home')return go('tasks')
 if(label==='搜索')return ui.search()

 if(/^运行(查询| |$)/.test(label))return query()
 if(label==='发送测试请求'||label==='发送'||label==='生成示例')return go('endpoints')
 if(label==='保存方案'||label==='保存为方案')return edit('查询方案')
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
 <div v-if="ui.asset && ['analysis','modelQuery'].includes(page)" class="mx-6 mb-2 p-3 rounded-xl bg-brand-50 text-brand-700 text-sm">
  来源资产 · {{ui.asset}} <button class="ml-3" @click="ui.asset=''">清除</button>
 </div>
 <dialog ref="dialog" class="rounded-3xl p-6 w-[570px] max-w-[94vw] text-slate-800 shadow-xl" @click.self="close">
  <div class="flex justify-between items-center mb-4"><h2 class="font-semibold text-lg">{{mode}}</h2><button class="minor" @click="close">关闭</button></div>
  <Records v-if="mode==='我的记录'" @resume="resume" @edit="edit" @requests="jump('approvals')"/>
  <form v-else-if="mode.startsWith('编辑')" @submit.prevent="save">
   <label>名称<input required v-model="form.name" class="field"></label>
   <template v-if="form.kind==='API'">
    <label>请求方法<select v-choice v-model="form.method" class="field"><option>POST</option><option>GET</option></select></label>
    <label>接口路径<input required pattern="/.*" v-model="form.path" class="field"></label>
   </template>
   <label>说明或查询定义<textarea v-model="form.detail" rows="4" class="field"></textarea></label>
   <button class="primary">确认保存</button>
  </form>
  <p v-if="notice" role="status" class="mt-2 text-brand-600">{{notice}}</p>
 </dialog>
 <div v-if="notice" role="status" class="fixed bottom-6 left-1/2 -translate-x-1/2 px-5 py-3 bg-slate-900 text-white rounded-2xl z-50">{{notice}}</div>
</template>
