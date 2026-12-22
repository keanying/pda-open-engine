<!--
[INPUT]: 关键词、类型、等级和演示资产。
[OUTPUT]: 资产表格：悬停名称弹出详情、移开关闭，点击行打开详情侧栏，行内主操作、申请权限和收藏，按表格宽度隐藏次要列，分页贴底。
[POS]: 数据资产、我的资产和统一搜索共用，传递查询上下文。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref,watch,nextTick,onMounted,onUnmounted} from 'vue'
import {mock} from '../../mock/mock'
import {resources} from '../../mock/resources'
import {ui,go,startFlow} from '../../store/workspace'
const props=defineProps({groups:Array,tab:String,domain:String,kind:String,query:String})
const emit=defineEmits(['reset'])
// 清空筛选：统一搜索清空全局条件，目录页交给父组件清空自己的筛选
function reset(){if(props.tab)return emit('reset');Object.assign(ui,{type:'全部',keyword:'',level:'',domains:[],owner:'',access:'全部'})}
const page=ref(1),size=ref(10)
const favorites=ref(JSON.parse(localStorage.getItem('pda.favorites')||'[]'))
function favorite(x){favorites.value=favorites.value.includes(x.name)?favorites.value.filter(n=>n!==x.name):[...favorites.value,x.name];localStorage.setItem('pda.favorites',JSON.stringify(favorites.value))}
const results=computed(()=>props.tab?mock.search(props.query,props.kind,'').filter(x=>
 props.groups.includes(x.domain)&&(!props.domain||x.domain===props.domain)&&({'已收藏':favorites.value.includes(x.name),'我负责的':x.owner==='林晓','我创建的':x.owner==='林晓'&&x.type!=='字段','已获权':x.level==='F1'||ui.records.some(r=>r.name===x.name&&r.status==='已通过')}[props.tab]??true)
 ):mock.search(ui.keyword,ui.type,ui.level).filter(x=>
 (!ui.domains.length||ui.domains.includes(x.domain))&&x.owner.includes(ui.owner.trim())&&(ui.access==='全部'||x.access===ui.access)))
watch(results,()=>page.value=1)
const visible=computed(()=>results.value.slice((page.value-1)*size.value,page.value*size.value))
function open(item,target){if(item.type==="API"){ui.endpoint=item.values;ui.path=item.code;ui.method=item.values[2]}ui.asset=item.name;go(target)}
const primary=item=>item.type==='API'?['接口文档','documentation']:item.type==='标签'?['用标签分析','analysis']:['模型查询','modelQuery']
const look={标签:['fa-tag','bg-brand-500'],模型:['fa-table','bg-sky-500'],字段:['fa-table-columns','bg-teal-500'],API:['fa-code','bg-slate-800']}
const source={标签:'definition',模型:'models',API:'endpoints'}
// 表格「属性」列展示的属性：标签取类型/模型/状态，模型取类型/来源/状态，API 取方法/版本/状态
const extras=item=>{
 const key=source[item.type]; if(!key||!item.values)return []
 const pick={definition:[2,3,6],models:[1,4,6],endpoints:[2,3,4]}[key]
 return pick.map(i=>[resources[key].columns[i],item.values[i]]).filter(([,v])=>v)
}
const attributes=item=>{
 const key=source[item.type]
 const base=[['类型',item.type],['编码',item.code],['安全等级',item.level],['数据域',item.domain],['负责人',item.owner],['权限状态',item.access]]
 const more=key&&item.values?resources[key].columns.map((c,i)=>[c,item.values[i]]).filter(([c,v],i)=>i>0&&v&&!base.some(([b])=>b===c)&&c!=='口径'):[]
 return [...base,...more]
}
// 悬停弹窗：停留在名称上片刻后打开，显示在名称下方（空间不足时在上方）；弹窗不拦截鼠标，移开名称即关闭
const tip=ref(null),tipEl=ref()
let openTimer=0
function enter(item,e){
 clearTimeout(openTimer)
 const rect=e.currentTarget.getBoundingClientRect()
 openTimer=setTimeout(async()=>{
  const width=320
  tip.value={item,style:{top:rect.bottom+8+'px',left:Math.max(12,Math.min(rect.left,innerWidth-width-12))+'px',width:width+'px'}}
  await nextTick()
  const h=tipEl.value?.offsetHeight||0
  if(tip.value&&rect.bottom+8+h>innerHeight-12)tip.value.style.top=Math.max(12,rect.top-8-h)+'px'
 },220)
}
function leave(){clearTimeout(openTimer);tip.value=null}
const detail=ref(null)
function show(item){clearTimeout(openTimer);tip.value=null;detail.value=item}
const hide=()=>{clearTimeout(openTimer);tip.value=null}
const esc=e=>{if(e.key==='Escape')detail.value=null}
onMounted(()=>{
 addEventListener('scroll',hide,true);addEventListener('keydown',esc)
})
onUnmounted(()=>{clearTimeout(openTimer);removeEventListener('scroll',hide,true);removeEventListener('keydown',esc)})
</script>
<template>
<section id="results" class="panel flex flex-col min-w-0" @click.stop>
 <div class="flex flex-wrap items-center gap-2 px-4 pt-4 pb-3 text-sm text-slate-500">
  <h2 class="font-semibold text-slate-900">资产列表</h2><span class="text-xs text-slate-400">{{results.length}}</span>
  <span v-if="!props.tab&&ui.level" class="pill">{{ui.level}}</span>
  <span v-if="!props.tab&&ui.keyword" class="pill gap-1">关键词：{{ui.keyword}}<button class="ml-0.5 text-brand-500 hover:text-brand-700" aria-label="清除关键词" @click.stop="ui.keyword=''"><i aria-hidden="true" class="fa-solid fa-xmark text-10"></i></button></span>
 </div>
 <div class="asset-wrap overflow-x-auto px-4">
 <table v-if="results.length" class="semi-table asset-table w-full text-sm">
  <thead><tr><th class="text-left">名称</th><th class="text-left c-type">类型</th><th class="text-left c-level">等级</th><th class="text-left c-desc">说明</th><th class="text-left c-attr">属性</th><th class="text-left c-owner">负责人</th><th class="text-left c-domain">数据域</th><th class="text-left c-access">权限状态</th><th class="text-right">操作</th></tr></thead>
  <tbody>
   <tr v-for="item in visible" :key="item.type+item.name" tabindex="0" :aria-label="'查看'+item.name+'详情'" class="cursor-pointer" @click="show(item)" @keydown.enter.prevent="show(item)">
    <td><div class="c-name flex items-center gap-2.5" @mouseenter="enter(item,$event)" @mouseleave="leave">
     <span aria-hidden="true" class="grid place-items-center w-7 h-7 shrink-0 rounded-md text-white text-xs" :class="look[item.type][1]"><i class="fa-solid" :class="look[item.type][0]"></i></span>
     <span class="min-w-0"><b class="cell-link block truncate font-medium">{{item.name}}</b><code class="block truncate text-11 text-slate-400">{{item.code}}</code></span>
    </div></td>
    <td class="c-type"><span class="pill">{{item.type}}</span></td>
    <td class="c-level"><span class="pill !bg-slate-100 !text-slate-600">{{item.level}}</span></td>
    <td class="c-desc max-w-[16rem]"><span class="cell-text block truncate" :title="item.description">{{item.description}}</span></td>
    <td class="c-attr max-w-[14rem]"><span class="block truncate text-xs text-slate-500" :title="extras(item).map(([k,v])=>k+'：'+v).join('　')">{{extras(item).map(([,v])=>v).join(' · ')||'—'}}</span></td>
    <td class="c-owner"><UserCell :name="item.owner"/></td>
    <td class="c-domain whitespace-nowrap text-slate-600">{{item.domain}}</td>
    <td class="c-access"><StatusTag :text="item.access"/></td>
    <td class="c-ops text-right whitespace-nowrap"><div class="inline-flex items-center gap-3">
     <button class="op" @click.stop="open(item,primary(item)[1])">{{primary(item)[0]}}</button>
     <button v-if="item.access!=='可直接使用'" class="op" @click.stop="open(item,'apply')">申请权限</button>
     <button class="op-icon" :class="favorites.includes(item.name)?'!text-amber-500':''" :aria-label="favorites.includes(item.name)?'取消收藏':'收藏'" :title="favorites.includes(item.name)?'取消收藏':'收藏'" @click.stop="favorite(item)"><i aria-hidden="true" :class="favorites.includes(item.name)?'fa-solid fa-star':'fa-regular fa-star'"></i></button>
    </div></td>
   </tr>
  </tbody>
 </table>
 </div>
 <EmptyState v-if="!results.length" text="没有找到匹配的资产" :hint="props.tab?'换个关键词，或调整业务域、数据域和类型':'换个关键词，或调整左侧筛选条件'"><button class="minor" @click.stop="reset">清空筛选</button></EmptyState>
 <Pager class="px-4" v-model:page="page" v-model:size="size" :total="results.length" :sizes="[10,20,50]" unit="个"/>
 <Teleport to="body">
  <div v-if="tip" ref="tipEl" role="tooltip" class="pointer-events-none fixed z-50 rounded-xl bg-white p-4 text-sm shadow-xl ring-1 ring-slate-200" :style="tip.style">
   <div class="flex items-center gap-2"><b class="text-slate-900">{{tip.item.name}}</b><span class="pill">{{tip.item.type}} · {{tip.item.level}}</span></div>
   <code class="block mt-1 text-xs text-slate-400">{{tip.item.code}}</code>
   <p class="mt-2 text-slate-600 leading-relaxed">{{tip.item.description}}</p>
   <dl class="mt-3 grid grid-cols-[auto_1fr] gap-x-3 gap-y-1.5 text-xs"><template v-for="[k,v] in attributes(tip.item).slice(3)" :key="k"><dt class="text-slate-400">{{k}}</dt><dd class="text-slate-700 break-words">{{v}}</dd></template></dl>
   <p class="mt-3 text-11 text-slate-400">点击行查看完整详情</p>
  </div>
 </Teleport>
 <Teleport to="body">
  <div v-if="detail" class="fixed inset-0 z-50" @click.stop>
   <button class="absolute inset-0 bg-slate-900/30" aria-label="关闭详情" @click="detail=null"></button>
   <aside role="dialog" aria-modal="true" :aria-label="detail.name+' 详情'" class="absolute right-0 top-0 h-full w-[30rem] max-w-full bg-white shadow-2xl flex flex-col">
    <header class="flex items-start gap-3 p-5 border-b border-slate-100">
     <span aria-hidden="true" class="grid place-items-center w-10 h-10 shrink-0 rounded-lg text-white" :class="look[detail.type][1]"><i class="fa-solid" :class="look[detail.type][0]"></i></span>
     <div class="min-w-0 flex-1"><h2 class="text-lg font-semibold text-slate-900 break-words">{{detail.name}}</h2><code class="text-xs text-slate-400">{{detail.code}}</code></div>
     <button class="op-icon" aria-label="关闭" @click="detail=null"><i aria-hidden="true" class="fa-solid fa-xmark"></i></button>
    </header>
    <div class="flex-1 overflow-y-auto p-5 space-y-5 text-sm">
     <section><h3 class="text-xs font-medium text-slate-400 mb-2">说明</h3><p class="text-slate-700 leading-relaxed">{{detail.description}}</p></section>
     <section><h3 class="text-xs font-medium text-slate-400 mb-2">基本信息</h3>
      <dl class="grid grid-cols-[6rem_1fr] gap-y-2.5"><template v-for="[k,v] in attributes(detail)" :key="k"><dt class="text-slate-500">{{k}}</dt><dd class="text-slate-800 break-words"><StatusTag v-if="k==='权限状态'||k==='状态'" :text="v"/><UserCell v-else-if="k==='负责人'" :name="v"/><template v-else>{{v}}</template></dd></template></dl>
     </section>
     <section v-if="detail.values&&source[detail.type]==='definition'"><h3 class="text-xs font-medium text-slate-400 mb-2">口径</h3><p class="rounded-lg bg-slate-50 p-3 text-slate-700">{{detail.values[5]}}</p></section>
    </div>
    <footer class="flex flex-wrap gap-2 p-4 border-t border-slate-100">
     <button class="primary" @click="open(detail,primary(detail)[1])">{{primary(detail)[0]}}</button>
     <button v-if="detail.type!=='API'" class="minor" @click="startFlow('new',{source:detail.type==='标签'?'标签':'数据模型',name:detail.name+' 接口',asset:detail.name})">创建 API</button>
     <button class="minor" @click="open(detail,'apply')">申请权限</button>
     <button v-if="detail.type==='标签'" class="minor" @click="open(detail,'lineage')">查看血缘</button>
     <button class="minor ml-auto" @click="favorite(detail)">{{favorites.includes(detail.name)?'取消收藏':'收藏'}}</button>
    </footer>
   </aside>
  </div>
 </Teleport>
</section>
</template>
