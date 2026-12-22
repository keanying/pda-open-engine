<!--
[INPUT]: 列定义、样例数据、业务动作与本地列表接口。
[OUTPUT]: Semi 风格列表：检索、筛选、排序、状态标签、头像、空状态、贴底分页、操作收纳和记录弹窗；名称点击、新增和行操作可由父组件接管，可覆盖下拉选项、展示值，工具栏插槽可加按钮，可高亮当前打开的行。
[POS]: 按资源标识共享列表，日志只读。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,watch,onMounted,onUnmounted} from 'vue'
import {resources} from '../../mock/resources'
import {list,commit} from '../../store/ledger'
import {ui,go,startFlow} from '../../store/workspace'
// onOpen / onCreate：父组件接管名称点击和新增（如 API 目录打开详情抽屉、新增进入创建流程）；scope：父组件限定可见行（如按目录）
// onAction(动作,行) 返回 true 表示父组件已处理；options 覆盖弹窗下拉选项；display(值数组,列号) 覆盖单元格展示（含等级标签）；active 高亮行名称；creatable=false 隐藏新增按钮（模型只来自数据源采集）；flagFor(值数组) 在名称后显示红色异常标记；actionsFor(值数组) 按行给出操作（模型管理：待确认行多「确认划分」）
const props=defineProps({source:String,title:String,columns:Array,seed:Array,actions:Array,readonly:Boolean,onOpen:Function,onCreate:Function,scope:Function,createText:String,onAction:Function,options:Object,display:Function,active:String,creatable:{type:Boolean,default:true},actionsFor:Function,flagFor:Function})
const rows=list(props.source,props.seed)
const keyword=ref(''),page=ref(1),size=ref(5),sort=ref(-1),direction=ref(1)
const dialog=ref(),mode=ref(''),draft=ref({}),error=ref(''),filter=ref('')
const index=computed(()=>props.columns.findIndex(x=>/状态|类型|等级|角色|分类|方式/.test(x)))
const options=computed(()=>[...new Set(rows.map(r=>r.values[index.value]).filter(Boolean))])
const scoped=computed(()=>props.scope?rows.filter(r=>props.scope(r.values)):rows)
const filtered=computed(()=>{
 const result=scoped.value.filter(r=>(!filter.value||r.values[index.value]===filter.value)&&r.values.join(' ').toLowerCase().includes(keyword.value.trim().toLowerCase()))
 if(sort.value>=0)result.sort((a,b)=>direction.value*String(a.values[sort.value]).localeCompare(String(b.values[sort.value]),'zh',{numeric:true}))
 return result
})
const last=computed(()=>Math.max(1,Math.ceil(filtered.value.length/size.value)))
const visible=computed(()=>filtered.value.slice((page.value-1)*size.value,page.value*size.value))
watch([keyword,size,filter,()=>props.scope],()=>page.value=1)
watch(last,n=>page.value=Math.min(page.value,n))
function reset(){keyword.value=filter.value='';page.value=1;sort.value=-1}
function show(action,row){
 error.value=''
 mode.value=action
 draft.value=row?JSON.parse(JSON.stringify(row)):{values:props.columns.map((c,i)=>i===0?'':variants(c)?.[0]||({版本:'v1',状态:'草稿',负责人:'林晓',路径:'/api/v1/'}[c]||''))}
 if(props.source==='plans'&&!row)draft.value.sql=ui.sql
 if(action==='复制'){delete draft.value.id;draft.value.values[0]+=' 副本';mode.value='新增'}
 dialog.value.showModal()
}
const editing=computed(()=>['新增','编辑'].includes(mode.value))
const choices={方式:['全量','增量'],必填:['是','否'],位置:['Query','Body','Header'],展示方式:['脱敏','明文','不可见'],等级:['F1','F2','F3','F4'],方法:['GET','POST'],期限:['7 日','30 日','90 日','N 年']}
const status={'取消':'已取消','撤销':'已撤销','结束会话':'已结束','重试':'成功','重跑':'成功','立即运行':'成功','采集':'采集成功','测试连接':'正常','标为已读':'已读','发布':'已发布','提交审核':'审核中','下线':'已下线','通过':'已通过','驳回':'已驳回','关闭告警':'已关闭','吊销':'已吊销','续期':'已续期','标记误报':'误报','启用':'启用','停用':'停用','撤回':'已撤回','订阅':'已订阅','确认':'已确认','轮换凭证':'已轮换','共享':'已共享'}
// 个别资源的状态名不同：标签停用后为「已停用」
const statusBy={definition:{停用:'已停用'}}
const target=a=>statusBy[props.source]?.[a]||status[a]
function variants(label){
 if(props.columns[0]===label)return null
 if(props.options?.[label])return props.options[label]
 if(label==='角色'||label==='业务域'){
  const key=label==='角色'?'roles':'business'
  return list(key,resources[key].seed).map(r=>r.values[0])
 }
 if(label==='类型')return [...new Set(props.seed.map(r=>r[props.columns.indexOf(label)]))]
 return choices[label]
}
function createAs(type){
 show('新增')
 draft.value.values[props.columns.indexOf('类型')]=type
}
function readAll(){
 for(const row of [...rows])if(row.values[2]!=='已读')commit(props.source,{...row,values:[...row.values.slice(0,2),'已读']})
}
function save(){
 if(mode.value==="详情")return dialog.value.close()
 const r=draft.value
 if(editing.value){
  r.values=r.values.map(x=>x.trim())
  if(!r.values[0])return error.value='请填写'+props.columns[0]
  if(props.source==='endpoints'&&!/^\/[^\s]+$/.test(r.values[1]))return error.value='请填写以 / 开头的接口路径'
  if(rows.some(x=>x.id!==r.id&&x.values[0]===r.values[0]))return error.value='名称已存在，请使用其他名称'
  if(props.source==='plans')r.sql=r.sql||ui.sql
  if(props.source==='definition'&&!r.values[1])r.values[1]='TAG_'+Date.now()
  if(props.source==='definition'&&r.values[1]&&rows.some(x=>x.id!==r.id&&x.values[1]===r.values[1]))return error.value='标签编码重复'
  r.id??=Date.now()
 }else if(mode.value!=='删除'){
  const i=props.columns.findIndex(x=>/状态|连接|结果/.test(x))
  const val=target(mode.value)||mode.value
  if(i>=0)r.values[i]=val
  else r.flag=val
  if(mode.value==='共享')r.values[2]='销售数据组'
  if(mode.value==='轮换凭证')r.values[0]='mock_'+Date.now()
 }
 commit(props.source,r,mode.value==='删除')
 if(mode.value==='新增')reset()
 if(!options.value.includes(filter.value))filter.value=''
 dialog.value.close()
}
function use(r,action){
 const route={分析:'analysis',查询:'modelQuery',调试:'debug',文档:'documentation',配置:'request',授权:'modelAccess',申请:'apply',打开:'sql','创建 API':'api'}
 if(props.source==='endpoints'&&['配置','调试'].includes(action)){
  ui.endpoint=r.values;ui.path=r.values[1];ui.method=r.values[2]
  return startFlow('edit',{name:r.values[0],source:'标签',step:action==='配置'?'request':'debug'})
 }
 if(action==='创建 API')return startFlow('new',{name:r.values[0]+' 接口',asset:r.values[0]})
 if(route[action]){
  ui.asset=r.values[0]
  if(action==='分析')ui.metrics=[r.values[0]]
  if(action==='打开'&&r.sql)ui.sql=r.sql
  if(props.source==='endpoints'){ui.endpoint=r.values;ui.path=r.values[1];ui.method=r.values[2]}
  go(route[action]);return
 }
 show(action,r)
}
const once=['重试','重跑','立即运行','采集','测试连接','续期','轮换凭证']
const stateIndex=computed(()=>props.columns.findIndex(x=>/状态|连接|结果/.test(x)))
const people=computed(()=>props.columns.map((c,i)=>i>0&&/负责人|用户|申请人|所有者|操作人|成员/.test(c)))
function ops(r){
 const done=a=>!once.includes(a)&&target(a)&&r.values[stateIndex.value]===target(a)
 const all=[...(props.actionsFor?.(r.values)||props.actions||[]).filter(a=>!done(a)),...(props.readonly?['详情']:['编辑'])]
 const tail=props.readonly?[]:['删除']
 if(all.length+tail.length<=3)return {inline:[...all,...tail],more:[]}
 return {inline:all.slice(0,2),more:[...all.slice(2),...tail]}
}
const menu=ref(null)
function toggle(r,e){
 if(menu.value?.id===r.id)return menu.value=null
 const b=e.currentTarget.getBoundingClientRect()
 const up=b.bottom+240>innerHeight
 menu.value={id:r.id,row:r,style:{top:up?'auto':b.bottom+4+'px',bottom:up?innerHeight-b.top+4+'px':'auto',right:innerWidth-b.right+'px'}}
}
function run(r,a){menu.value=null;if(props.onAction?.(a,r))return;['编辑','删除','详情'].includes(a)?show(a,r):use(r,a)}
function close(e){if(menu.value&&!e.target.closest?.('[data-menu]'))menu.value=null}
const dismiss=()=>{menu.value=null}
function order(i){direction.value=sort.value===i?-direction.value:1;sort.value=i;page.value=1}
onMounted(()=>{
 document.addEventListener('click',close,true)
 window.addEventListener('scroll',dismiss,true)
 window.addEventListener('resize',dismiss)
 if(props.source==='definition'&&ui.editTag){
  const tag=rows.find(r=>r.id===ui.editTag)
  ui.editTag=null
  if(tag)show('编辑',tag)
 }
 // 从模型字段新建标签：预填模型和名称，基础标签直接对应字段
 if(props.source==='definition'&&ui.newTag){
  const {model,name,field}=ui.newTag
  ui.newTag=null
  show('新增')
  const v=draft.value.values
  v[props.columns.indexOf('模型')]=model
  if(name)v[0]=name
  if(field){v[props.columns.indexOf('类型')]='基础';v[props.columns.indexOf('口径')]='直接引用字段 '+field}
 }
})
onUnmounted(()=>{
 document.removeEventListener('click',close,true)
 window.removeEventListener('scroll',dismiss,true)
 window.removeEventListener('resize',dismiss)
})
defineExpose({show})
</script>
<template>
<section class="panel ledger flex flex-col" :data-source="source">
 <div v-if="source==='definition'" class="grid gap-3 sm:grid-cols-3 xl:grid-cols-5 mb-4">
  <button v-for="(type,i) in variants('类型')" :key="type" class="text-left bg-slate-50 hover:bg-brand-50 rounded-lg px-3 py-2.5 text-sm" @click.stop="createAs(type)">
   <i class="fa-solid mr-2 text-brand-500" :class="['fa-table','fa-code','fa-link','fa-filter','fa-tags'][i]"></i>
   新建{{type}}{{source==='definition'?'标签':''}}
  </button>
 </div>
 <div class="flex flex-wrap items-center gap-2 mb-3">
  <h2 class="font-semibold text-base text-slate-900 mr-auto">{{title}} <small class="text-xs text-slate-400 font-normal">{{scoped.length}}</small></h2>
  <button v-if="source==='messages'" class="minor" @click.stop="readAll">全部标为已读</button>
  <label class="search-box"><i aria-hidden="true" class="fa-solid fa-magnifying-glass"></i><input v-model="keyword" type="search" :aria-label="'查询'+title" placeholder="输入关键词查询"></label>
  <select v-if="index>=0" v-model="filter" class="control" :aria-label="columns[index]"><option value="">全部{{columns[index]}}</option><option v-for="o in options" :key="o">{{o}}</option></select>
  <button class="minor" @click.stop="reset">重置</button>
  <slot name="toolbar"/>
  <button v-if="!readonly&&creatable" class="primary" @click.stop="onCreate?onCreate():show('新增')"><i aria-hidden="true" class="fa-solid fa-plus text-xs"></i>{{createText||'新增'+title}}</button>
 </div>
 <div class="overflow-x-auto">
  <table class="semi-table">
   <thead><tr><th v-for="(c,i) in columns" :key="i" :aria-sort="sort===i?(direction===1?'ascending':'descending'):undefined"><button class="sort" @click.stop="order(i)">{{c}}<i aria-hidden="true" class="fa-solid" :class="sort!==i?'fa-sort':direction===1?'fa-sort-up':'fa-sort-down'"></i></button></th><th>操作</th></tr></thead>
   <tbody><tr v-for="r in visible" :key="r.id" :class="{'is-active':active&&r.values[0]===active}">
    <td v-for="(v,i) in r.values" :key="i" :data-label="columns[i]">
     <template v-if="i===0"><button @click.stop="onOpen?onOpen(r.values):show('详情',r)" class="cell-link" :title="v">{{v}}</button><small v-if="r.flag" class="pill ml-2">{{r.flag}}</small><small v-if="flagFor?.(r.values)" class="pill ml-2 !bg-rose-50 !text-rose-600 whitespace-nowrap"><i aria-hidden="true" class="fa-solid fa-triangle-exclamation mr-1"></i>{{flagFor(r.values)}}</small></template>
     <StatusTag v-else-if="i===stateIndex" :text="v"/>
     <span v-else-if="i===index&&v" class="pill">{{display?.(r.values,i)??v}}</span>
     <UserCell v-else-if="people[i]&&v" :name="v"/>
     <span v-else class="cell-text" :title="display?.(r.values,i)??v">{{display?.(r.values,i)??(v||'—')}}</span>
    </td>
    <td data-label="操作"><div class="flex items-center gap-3">
     <button v-for="a in ops(r).inline" :key="a" class="op" :class="{'op-danger':a==='删除','op-muted':a==='详情'}" @click.stop="run(r,a)">{{a}}</button>
     <button v-if="ops(r).more.length" data-menu class="op-icon" aria-label="更多" title="更多" aria-haspopup="menu" :aria-expanded="menu?.id===r.id" @click.stop="toggle(r,$event)"><i aria-hidden="true" class="fa-solid fa-ellipsis"></i></button>
    </div></td>
   </tr></tbody>
  </table>
  <EmptyState v-if="!visible.length" :text="scoped.length?'没有找到匹配的记录':(scope?'「'+title+'」下暂无记录':'暂无数据')" :hint="scoped.length?'换个关键词，或清空筛选条件':''"><button v-if="scoped.length" class="minor" @click.stop="keyword='';filter=''">清空筛选</button></EmptyState>
 </div>
 <div v-if="menu" data-menu role="menu" class="fixed z-50 min-w-[7.5rem] rounded-lg bg-white p-1 text-sm shadow-lg ring-1 ring-slate-200" :style="menu.style">
  <button v-for="a in ops(menu.row).more" :key="a" role="menuitem" class="block w-full rounded-md px-3 py-1.5 text-left hover:bg-slate-100" :class="a==='删除'?'text-rose-600':'text-slate-700'" @click.stop="run(menu.row,a)">{{a}}</button>
 </div>
 <Pager v-model:page="page" v-model:size="size" :total="filtered.length" :sizes="[3,5,10,20]"/>
 <dialog ref="dialog" class="p-6 rounded-3xl w-[560px] max-w-[94vw]" @click.stop :aria-label="mode+title">
  <form @submit.prevent="save">
   <h2 class="text-lg font-semibold mb-4">{{mode}} · {{title}}</h2>
   <div v-if="editing" class="grid gap-x-4 sm:grid-cols-2">
    <label v-for="(c,i) in columns" :key="i" class="text-sm">{{c}}{{i===0?' *':''}}
     <select v-if="variants(c)" v-model="draft.values[i]" class="field" required><option value="" disabled>请选择</option><option v-for="o in variants(c)" :key="o">{{o}}</option></select>
     <input v-else class="field" v-model="draft.values[i]" :required="!i" maxlength="160">
    </label>
    <label class="col-span-full" v-if="source==='plans'">查询定义<textarea class="field" v-model="draft.sql" rows="5"></textarea></label>
   </div>
   <dl v-else-if="mode==='详情'"><div v-for="(c,i) in columns" :key="i" class="py-2 border-b break-words"><span class="text-slate-500 mr-4">{{c}}</span>{{draft.values[i]||'—'}}</div><pre class="whitespace-pre-wrap">{{draft.sql}}</pre></dl>
   <p v-else>确认对「{{draft.values?.[0]}}」执行{{mode}}？{{mode==='删除'?'删除后无法恢复。':''}}</p>
   <p role="alert" class="text-rose-600">{{error}}</p>
   <div class="flex justify-end gap-3 mt-5"><button type="button" class="minor" @click="dialog.close()">{{mode==='详情'?'关闭':'取消'}}</button><button v-if="mode!=='详情'" class="primary" :class="{'!bg-rose-600':mode==='删除'}">{{editing?'保存':'确认'+mode}}</button></div>
  </form>
 </dialog>
</section>
</template>
