<!--
[INPUT]: 页面目录、共享导航和工作区状态。
[OUTPUT]: 按模块显示独立导航，提供全局搜索和记录入口。
[POS]: 统一图表清理、快捷键和演示数据入口。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,defineAsyncComponent,ref,onMounted,onUnmounted,watch} from 'vue'
import {routes,menus} from './routes'
import {ui,go} from './workspace'
import {charts} from './charts'
import {list} from './ledger'
import {resources} from './resources'
import Actions from './Actions.vue'

const unread=computed(()=>list('messages',resources.messages.seed).filter(r=>r.values[2]==='未读').length)
const pages=import.meta.glob('./pages/*.vue')
const views=Object.fromEntries(routes.map(({page})=>[page,defineAsyncComponent(pages['./pages/'+page+'.vue'])]))
const resolve=()=>routes.find(r=>r.page===location.hash.slice(2))||routes[0]
const route=ref(resolve()),group=computed(()=>route.value.group)
const drawer=ref(false), search=ref(), actions=ref(), sidebar=ref()
const moduleName=computed(()=>menus.PDA.find(m=>m.badge===group.value)?.label||'数据平台引擎')
const pageName=computed(()=>menus[group.value].find(m=>m.page===route.value.page)?.label||route.value.title)
const pending=computed(()=>ui.records.filter(r=>r.kind.endsWith('申请')&&r.status==='审批中').length)
function globalSearch(){
 Object.assign(ui,{type:'全部',level:'',owner:'',domains:[],access:'全部'})
 ui.search()
}
const description={PDT:'数据资产管理',PDD:'数据服务化',PDQ:'数据自助消费',PDS:'数据安全治理'}
let plots=[]
function clearPlots(){plots.forEach(dispose=>dispose());plots=[]}
async function renderCharts(){
 const page=route.value.page
 if(!charts[page])return
 const {default:Plotly}=await import('plotly.js-basic-dist-min')
 if(route.value.page!==page)return
 charts[page]((id,...args)=>{
  const el=document.getElementById(id)
  if(!el)return
  Plotly.newPlot(el,...args)
  plots.push(()=>Plotly.purge(el))
 })
}
function change(){
 clearPlots()
 route.value=resolve()
 drawer.value=false
 window.scrollTo(0,0)
}
watch(route,r=>{document.title=pageName.value+' · 数据平台引擎'},{immediate:true})
watch(group,()=>{if(sidebar.value)sidebar.value.scrollTop=0})
function hotkey(e){
 if((e.metaKey||e.ctrlKey)&&e.key==='k'){e.preventDefault();search.value.focus()}
 if(e.key==='Escape')drawer.value=false
 if((e.metaKey||e.ctrlKey)&&e.key==='Enter'&&route.value.page==='sql')actions.value.query()
}
onMounted(()=>{window.addEventListener('hashchange',change);window.addEventListener('keydown',hotkey)})
onUnmounted(()=>{clearPlots();window.removeEventListener('hashchange',change);window.removeEventListener('keydown',hotkey)})
</script>
<template>
<div class="flex min-h-screen">
 <button v-if="drawer" aria-label="关闭菜单" class="fixed inset-0 z-30 bg-slate-900/30 lg:hidden" @click="drawer=false"></button>
 <div class="w-[228px] lg:w-[206px] shrink-0 pl-4 py-4 fixed lg:static z-40 lg:block" :class="{'hidden':!drawer}">
  <aside id="sidebar" ref="sidebar" class="sticky top-4 flex flex-col h-[calc(100vh-2rem)] rounded-[28px] bg-brand-500 text-white/80 shadow-xl shadow-brand-500/25 overflow-y-auto">
   <div v-if="group==='PDA'" class="flex items-center gap-3 px-5 pt-6 pb-4">
    <i aria-hidden="true" class="fa-solid fa-cubes-stacked bg-white rounded-2xl text-brand-500 p-3"></i>
    <div><b class="text-white text-[15px]">数据平台引擎</b><div class="text-[11px] text-white/70 font-mono">PDA · V1.0</div></div>
   </div>
   <div v-else class="px-4 pt-5 pb-2">
    <a href="#/home" class="text-xs hover:text-white"><i aria-hidden="true" class="fa-solid fa-arrow-left mr-2"></i>返回数据平台引擎</a>
    <div class="mt-3 flex items-center gap-3">
     <span class="p-3 bg-white text-brand-600 rounded-2xl font-mono font-bold text-xs">{{group}}</span>
     <div><b class="text-white">{{moduleName}}</b><div class="text-[11px]">{{description[group]}}</div></div>
    </div>
   </div>
   <nav class="px-3 pb-4 text-sm">
    <template v-for="m in menus[group]" :key="m.section||m.label">
     <div v-if="m.section" class="px-3 mt-3 mb-2 text-[11px] text-white/65">{{m.section}}</div>
     <a v-else :href="m.page?'#/'+m.page:undefined" @click="drawer=false" class="flex items-center gap-3 px-3 py-2 rounded-2xl"
      :class="[route.page===m.page?'bg-white text-brand-600 font-semibold shadow-sm':'hover:bg-white/10',!m.page?'opacity-60 cursor-not-allowed':'']">
      <i v-if="m.icon" :class="m.icon"></i><span v-else class="px-1.5 py-1 rounded-lg text-[10px] bg-white/15 font-mono">{{m.badge}}</span>
      {{m.label}}<small v-if="!m.page" class="ml-auto">首版预留</small>
      <small v-else-if="m.icon&&m.badge" class="ml-auto px-2 bg-white/20 rounded-full">{{m.page==='review'?pending:m.badge}}</small>
     </a>
    </template>
   </nav>
   <div v-if="group==='PDA'" class="mt-auto m-4 bg-white/10 rounded-2xl p-4 text-xs leading-5"><b class="text-white">API 服务范围</b><p>首版 · 仅内网提供</p>外网连通后，外部应用凭有效调用凭证访问已授权接口。</div>
  </aside>
 </div>
 <div class="flex flex-col min-w-0 flex-1">
  <header class="topbar h-20 bg-canvas/95 backdrop-blur flex items-center justify-between gap-3 px-4 sm:px-6 sticky top-0 z-20">
   <button class="lg:hidden" aria-label="导航" @click="drawer=true"><i aria-hidden="true" class="fa-solid fa-bars"></i></button>
   <div class="hidden lg:flex min-w-0 items-center gap-2 text-sm text-slate-500">
    <span class="shrink-0">{{moduleName}}</span>
    <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] text-slate-400"></i>
    <span class="truncate font-medium text-slate-800">{{pageName}}</span>
   </div>
   <form class="min-w-0 flex-1 max-w-xl bg-white flex items-center px-4 h-11 rounded-2xl gap-2 shadow-sm" role="search" @submit.prevent="globalSearch">
    <button aria-label="搜索"><i aria-hidden="true" class="fa-solid fa-magnifying-glass text-slate-400"></i></button>
    <input ref="search" aria-label="全局搜索" type="search" v-model="ui.keyword" class="min-w-0 flex-1 outline-none text-sm" placeholder="搜索模型、字段、标签、API">
    <kbd class="hidden md:block text-xs text-slate-400">Ctrl K</kbd>
   </form>
   <div class="flex items-center gap-3">
    <button class="hidden xl:grid place-items-center bg-white rounded-2xl w-10 h-10 text-slate-600" title="服务状态" aria-label="服务状态" @click="actions.status()"><i aria-hidden="true" class="fa-solid fa-heart-pulse"></i></button>
    <a href="#/messages" aria-label="消息中心" class="relative bg-white w-10 h-10 rounded-2xl grid place-items-center"><i aria-hidden="true" class="fa-regular fa-bell"></i><span class="absolute -top-1 -right-1 bg-coral-500 text-xs rounded-full text-white px-1.5" v-if="unread">{{unread}}</span></a>
    <button @click="actions.records()" class="flex items-center gap-2 text-left" title="我的记录" aria-label="我的记录">
     <span class="rounded-full bg-brand-100 text-brand-700 p-2 text-sm"><i aria-hidden="true" class="fa-solid fa-user w-5 text-center"></i></span>
     <span class="hidden md:block text-sm">林晓<small class="block text-slate-500">开发 · 销售数据组</small></span>
    </button>
   </div>
  </header>
  <Actions ref="actions" :route="route"/>
  <div @click="actions.handle($event)" @submit.prevent>
   <component :is="views[route.page]" :key="route.page" @vue:mounted="renderCharts"/>
  </div>
 </div>
</div>
</template>
