<!--
[INPUT]: 关键词、类型、等级和演示资产。
[OUTPUT]: 资产瀑布流卡片：悬停弹出详情、移开关闭，点击打开详情侧栏，分页贴底。
[POS]: 数据资产、我的资产和统一搜索共用，传递查询上下文。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref,watch,nextTick,onMounted,onUnmounted} from 'vue'
import {mock} from '../../mock/mock'
import {resources} from '../../mock/resources'
import {ui,go} from '../../store/workspace'
const props=defineProps({groups:Array,tab:String,domain:String,kind:String,query:String})
const page=ref(1),size=ref(12)
const favorites=ref(JSON.parse(localStorage.getItem('pda.favorites')||'[]'))
function favorite(x){favorites.value=favorites.value.includes(x.name)?favorites.value.filter(n=>n!==x.name):[...favorites.value,x.name];localStorage.setItem('pda.favorites',JSON.stringify(favorites.value))}
const results=computed(()=>props.tab?mock.search(props.query,props.kind,'').filter(x=>
 props.groups.includes(x.domain)&&(!props.domain||x.domain===props.domain)&&({'已收藏':favorites.value.includes(x.name),'我负责的':x.owner==='林晓','我创建的':x.owner==='林晓'&&x.type!=='字段','已获权':x.level==='F1'||ui.records.some(r=>r.name===x.name&&r.status==='已通过')}[props.tab]??true)
 ):mock.search(ui.keyword,ui.type,ui.level).filter(x=>
 (!ui.domains.length||ui.domains.includes(x.domain))&&x.owner.includes(ui.owner.trim())&&(ui.access==='全部'||x.access===ui.access)))
watch(results,()=>page.value=1)
const visible=computed(()=>results.value.slice((page.value-1)*size.value,page.value*size.value))
// 瀑布流：按容器宽度定列数，卡片依次放进当前最矮的一列（按内容长度估算高度）
const wrap=ref(),count=ref(4)
const columns=computed(()=>{
 const cols=Array.from({length:count.value},()=>({h:0,items:[]}))
 for(const item of visible.value){
  const col=cols.reduce((a,b)=>b.h<a.h?b:a)
  col.items.push(item)
  col.h+=150+extras(item).length*20+item.description.length*1.2+item.name.length*2
 }
 return cols
})
let observer
function open(item,target){if(item.type==="API"){ui.endpoint=item.values;ui.path=item.code;ui.method=item.values[2]}ui.asset=item.name;go(target)}
const primary=item=>item.type==='API'?['接口文档','documentation']:item.type==='标签'?['用标签分析','analysis']:['模型查询','modelQuery']
const look={标签:['fa-tag','bg-brand-500'],模型:['fa-table','bg-sky-500'],字段:['fa-table-columns','bg-teal-500'],API:['fa-code','bg-slate-800']}
const source={标签:'definition',模型:'models',API:'endpoints'}
// 卡片上额外展示的属性：标签取类型/模型/状态，模型取类型/来源/状态，API 取方法/版本/状态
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
// 悬停弹窗：停留片刻后打开，移出卡片且未进入弹窗时关闭
const tip=ref(null),tipEl=ref()
let openTimer=0,closeTimer=0
function enter(item,e){
 clearTimeout(closeTimer);clearTimeout(openTimer)
 const rect=e.currentTarget.getBoundingClientRect()
 openTimer=setTimeout(async()=>{
  const width=320,right=rect.right+12+width<innerWidth
  tip.value={item,style:{top:rect.top+'px',left:(right?rect.right+12:Math.max(12,rect.left-12-width))+'px',width:width+'px'}}
  await nextTick()
  const h=tipEl.value?.offsetHeight||0
  if(tip.value)tip.value.style.top=Math.max(12,Math.min(rect.top,innerHeight-h-12))+'px'
 },220)
}
function leave(){clearTimeout(openTimer);closeTimer=setTimeout(()=>tip.value=null,120)}
function keep(){clearTimeout(closeTimer)}
const detail=ref(null)
function show(item){clearTimeout(openTimer);tip.value=null;detail.value=item}
const hide=()=>{clearTimeout(openTimer);tip.value=null}
const esc=e=>{if(e.key==='Escape')detail.value=null}
onMounted(()=>{
 addEventListener('scroll',hide,true);addEventListener('keydown',esc)
 observer=new ResizeObserver(([e])=>{const min=parseFloat(getComputedStyle(document.documentElement).fontSize)*18;count.value=Math.max(1,Math.floor((e.contentRect.width+16)/(min+16)))})
 observer.observe(wrap.value)
})
onUnmounted(()=>{observer?.disconnect();clearTimeout(openTimer);clearTimeout(closeTimer);removeEventListener('scroll',hide,true);removeEventListener('keydown',esc)})
</script>
<template>
<section id="results" class="flex flex-col min-w-0" @click.stop>
 <p class="flex flex-wrap items-center gap-2 text-sm text-slate-500 mb-3">找到 {{results.length}} 个演示资产 {{props.tab?"":ui.level}}
  <span v-if="!props.tab&&ui.keyword" class="pill gap-1">关键词：{{ui.keyword}}<button class="ml-0.5 text-brand-500 hover:text-brand-700" aria-label="清除关键词" @click.stop="ui.keyword=''"><i aria-hidden="true" class="fa-solid fa-xmark text-10"></i></button></span>
 </p>
 <div ref="wrap" class="flex items-start gap-4">
  <div v-for="(col,c) in columns" :key="c" class="flex-1 min-w-0 space-y-4">
  <article v-for="item in col.items" :key="item.type+item.name" tabindex="0" role="button" :aria-label="'查看'+item.name+'详情'"
   class="asset-card group block cursor-pointer rounded-card bg-white p-4 shadow-sm ring-1 ring-slate-900/5 transition hover:shadow-md hover:ring-brand-200 focus-visible:ring-brand-500"
   @mouseenter="enter(item,$event)" @mouseleave="leave" @click="show(item)" @keydown.enter.prevent="show(item)">
   <div class="flex items-start gap-3">
    <span aria-hidden="true" class="grid place-items-center w-9 h-9 shrink-0 rounded-lg text-white text-sm" :class="look[item.type][1]"><i class="fa-solid" :class="look[item.type][0]"></i></span>
    <div class="min-w-0 flex-1">
     <h3 class="font-semibold text-slate-900 leading-snug break-words">{{item.name}}</h3>
     <div class="mt-1 flex flex-wrap items-center gap-1.5"><span class="pill">{{item.type}}</span><span class="pill !bg-slate-100 !text-slate-600">{{item.level}}</span></div>
    </div>
    <button class="op-icon -mr-1 -mt-1 shrink-0" :class="favorites.includes(item.name)?'!text-amber-500':''" :aria-label="favorites.includes(item.name)?'取消收藏':'收藏'" :title="favorites.includes(item.name)?'取消收藏':'收藏'" @click.stop="favorite(item)"><i aria-hidden="true" :class="favorites.includes(item.name)?'fa-solid fa-star':'fa-regular fa-star'"></i></button>
   </div>
   <p class="mt-3 text-sm text-slate-600 leading-relaxed">{{item.description}}</p>
   <dl v-if="extras(item).length" class="mt-3 grid gap-x-3 gap-y-1 text-xs" style="grid-template-columns:auto minmax(0,1fr)"><template v-for="[k,v] in extras(item)" :key="k"><dt class="text-slate-400">{{k}}</dt><dd class="text-slate-700 truncate">{{v}}</dd></template></dl>
   <div class="mt-3 pt-3 border-t border-slate-100 flex items-center gap-2 text-xs text-slate-500">
    <UserCell :name="item.owner"/><span class="truncate">· {{item.domain}}</span>
    <StatusTag class="ml-auto" :text="item.access"/>
   </div>
  </article>
  </div>
 </div>
 <EmptyState v-if="!results.length" text="暂无匹配的演示资产，请调整关键词或筛选条件"/>
 <Pager class="pager-card" v-model:page="page" v-model:size="size" :total="results.length" :sizes="[12,24,48]" unit="个"/>
 <Teleport to="body">
  <div v-if="tip" ref="tipEl" role="tooltip" class="fixed z-50 rounded-xl bg-white p-4 text-sm shadow-xl ring-1 ring-slate-200" :style="tip.style" @mouseenter="keep" @mouseleave="leave">
   <div class="flex items-center gap-2"><b class="text-slate-900">{{tip.item.name}}</b><span class="pill">{{tip.item.type}} · {{tip.item.level}}</span></div>
   <code class="block mt-1 text-xs text-slate-400">{{tip.item.code}}</code>
   <p class="mt-2 text-slate-600 leading-relaxed">{{tip.item.description}}</p>
   <dl class="mt-3 grid grid-cols-[auto_1fr] gap-x-3 gap-y-1.5 text-xs"><template v-for="[k,v] in attributes(tip.item).slice(3)" :key="k"><dt class="text-slate-400">{{k}}</dt><dd class="text-slate-700 break-words">{{v}}</dd></template></dl>
   <p class="mt-3 text-11 text-slate-400">点击卡片查看完整详情</p>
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
     <button v-if="detail.type!=='API'" class="minor" @click="open(detail,'api')">创建 API</button>
     <button class="minor" @click="open(detail,'apply')">申请权限</button>
     <button v-if="detail.type==='标签'" class="minor" @click="open(detail,'lineage')">查看血缘</button>
     <button class="minor ml-auto" @click="favorite(detail)">{{favorites.includes(detail.name)?'取消收藏':'收藏'}}</button>
    </footer>
   </aside>
  </div>
 </Teleport>
</section>
</template>
