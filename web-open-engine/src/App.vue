<!--
[INPUT]: pages/<模块>/ 页面目录、共享导航和工作区状态。
[OUTPUT]: 浅色圆角悬浮、可收起的侧栏和独立导航，顶栏以模块代码切换全部模块，提供全局搜索和记录入口。
[POS]: 统一图表清理、快捷键和演示数据入口。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,defineAsyncComponent,ref,onMounted,onUnmounted,watch} from 'vue'
import {routes,menus} from './router/routes'
import {ui,go} from './store/workspace'
import {charts} from './mock/charts'
import {list} from './store/ledger'
import {resources} from './mock/resources'
import Actions from './components/shell/Actions.vue'

const unread=computed(()=>list('messages',resources.messages.seed).filter(r=>r.values[2]==='未读').length)
const pages=import.meta.glob('./pages/*/*.vue')
const views=Object.fromEntries(routes.map(({page,group})=>[page,defineAsyncComponent(pages[`./pages/${group.toLowerCase()}/${page}.vue`])]))
const resolve=()=>routes.find(r=>r.page===location.hash.slice(2))||routes[0]
const route=ref(resolve()),group=computed(()=>route.value.group)
const drawer=ref(false), picker=ref(false), search=ref(), actions=ref(), sidebar=ref()
const collapsed=ref(localStorage.getItem('pda.sidebar')==='mini')
const mini=computed(()=>collapsed.value&&!drawer.value)
watch(collapsed,v=>localStorage.setItem('pda.sidebar',v?'mini':'full'))
const isModule=m=>m.badge&&!m.icon
const modules=[{badge:'PDA',label:'数据平台引擎',page:'home'},...menus.PDA.filter(isModule)]
const nav=computed(()=>group.value==='PDA'?menus.PDA.filter(m=>!isModule(m)&&m.section!=='业务模块'):menus[group.value])
const moduleName=computed(()=>menus.PDA.find(m=>m.badge===group.value)?.label||'数据平台引擎')
const pageName=computed(()=>menus[group.value].find(m=>m.page===route.value.page)?.label||route.value.title)
const pending=computed(()=>ui.records.filter(r=>r.kind.endsWith('申请')&&r.status==='审批中').length)
function globalSearch(){
 Object.assign(ui,{type:'全部',level:'',owner:'',domains:[],access:'全部'})
 ui.search()
}
const description={PDA:'平台入口',PDK:'首版预留',PDT:'数据资产管理',PDD:'数据服务化',PDQ:'数据自助消费',PDS:'数据安全治理'}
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
 picker.value=false
 window.scrollTo(0,0)
}
watch(route,r=>{document.title=pageName.value+' · 数据平台引擎'},{immediate:true})
watch(group,()=>{if(sidebar.value)sidebar.value.scrollTop=0})
function hotkey(e){
 if((e.metaKey||e.ctrlKey)&&e.key==='k'){e.preventDefault();search.value.focus()}
 if(e.key==='Escape'){drawer.value=false;picker.value=false}
 if((e.metaKey||e.ctrlKey)&&e.key==='Enter'&&route.value.page==='sql')actions.value.query()
}
onMounted(()=>{window.addEventListener('hashchange',change);window.addEventListener('keydown',hotkey)})
onUnmounted(()=>{clearPlots();window.removeEventListener('hashchange',change);window.removeEventListener('keydown',hotkey)})
</script>
<template>
<div class="flex min-h-screen" :style="{'--side':mini?'calc(76px * var(--z))':'calc(228px * var(--z))'}">
 <button v-if="drawer" aria-label="关闭菜单" class="fixed inset-0 z-30 bg-slate-900/30 lg:hidden" @click="drawer=false"></button>
 <button v-if="picker" aria-label="关闭模块切换" tabindex="-1" class="fixed inset-0 z-40 cursor-default" @click="picker=false"></button>
 <div class="shrink-0 fixed top-0 left-0 z-40 h-[100dvh] py-3 pl-3 lg:sticky lg:self-start transition-[width] duration-200"
  :class="[drawer?'block':'hidden lg:block',mini?'w-[calc(76px*var(--z))]':'w-[244px] lg:w-[calc(228px*var(--z))]']">
  <aside id="sidebar" class="flex flex-col h-full rounded-[16px] bg-white shadow-sm ring-1 ring-slate-900/5" :class="{mini}">
   <a href="#/home" class="flex items-center gap-2.5 h-14 shrink-0 border-b border-slate-100 rounded-t-[16px]" :class="mini?'justify-center':'px-4'" title="数据平台引擎">
    <span class="grid place-items-center w-8 h-8 shrink-0 rounded-lg bg-brand-500 text-white"><i aria-hidden="true" class="fa-solid fa-cubes-stacked text-sm"></i></span>
    <span v-if="!mini" class="min-w-0 leading-tight"><b class="block text-15 text-slate-900">数据平台引擎</b><small class="text-11 text-slate-400 font-mono">PDA · V1.0</small></span>
   </a>
   <div class="relative shrink-0 pt-3 pb-1 lg:hidden" :class="mini?'px-2':'px-3'">
    <button type="button" class="flex w-full items-center gap-2.5 rounded-xl border border-slate-200 text-left hover:bg-slate-50" :class="mini?'justify-center p-1.5':'px-2.5 py-2'"
     :title="'切换模块 · 当前：'+moduleName" aria-haspopup="menu" :aria-expanded="picker" @click="picker=!picker">
     <span class="grid place-items-center w-8 h-8 shrink-0 rounded-lg bg-brand-50 text-brand-600 font-mono font-bold text-10">{{group}}</span>
     <span v-if="!mini" class="min-w-0 flex-1 leading-tight"><b class="block truncate text-sm text-slate-800">{{moduleName}}</b><small class="text-11 text-slate-500">{{description[group]}}</small></span>
     <i v-if="!mini" aria-hidden="true" class="fa-solid fa-chevron-down text-10 text-slate-400 transition-transform" :class="{'rotate-180':picker}"></i>
    </button>
    <div v-if="picker" role="menu" class="absolute z-50 rounded-xl bg-white p-1.5 shadow-xl ring-1 ring-slate-200" :class="mini?'left-full top-3 ml-2 w-60':'left-3 right-3 top-full mt-1'">
     <div class="px-2.5 pt-1.5 pb-1 text-11 text-slate-400">切换模块</div>
     <component :is="m.page?'a':'div'" v-for="m in modules" :key="m.badge" role="menuitem" :href="m.page?'#/'+m.page:undefined" @click="picker=false"
      class="flex items-center gap-2.5 rounded-lg px-2.5 py-2" :class="!m.page?'opacity-50 cursor-not-allowed':group===m.badge?'bg-brand-50':'hover:bg-slate-50'">
      <span class="grid place-items-center w-8 h-8 shrink-0 rounded-lg font-mono font-bold text-10" :class="group===m.badge?'bg-brand-500 text-white':'bg-slate-100 text-slate-500'">{{m.badge}}</span>
      <span class="min-w-0 flex-1 leading-tight"><b class="block text-sm" :class="group===m.badge?'text-brand-700':'text-slate-800'">{{m.label}}</b><small class="text-11 text-slate-500">{{description[m.badge]}}</small></span>
      <i v-if="group===m.badge" aria-hidden="true" class="fa-solid fa-check text-xs text-brand-500"></i>
     </component>
    </div>
   </div>
   <nav ref="sidebar" class="flex-1 overflow-y-auto overflow-x-hidden py-2 text-sm" :class="mini?'px-2':'px-3'" aria-label="模块导航">
    <template v-for="m in nav" :key="m.section||m.label">
     <div v-if="m.section&&mini" class="mx-2 my-2.5 border-t border-slate-100"></div>
     <div v-else-if="m.section" class="px-2.5 mt-4 mb-1 text-11 font-medium text-slate-400 first:mt-1">{{m.section}}</div>
     <a v-else :href="m.page?'#/'+m.page:undefined" @click="drawer=false" :title="mini?m.label:undefined" :aria-current="route.page===m.page?'page':undefined"
      class="group relative flex items-center gap-2.5 h-9 rounded-lg" :class="[mini?'justify-center':'px-2.5',route.page===m.page?'bg-brand-50 text-brand-700 font-medium':'text-slate-600 hover:bg-slate-100 hover:text-slate-900',!m.page?'opacity-50 cursor-not-allowed':'']">
      <span v-if="route.page===m.page" class="absolute top-2 bottom-2 w-[3px] rounded-r bg-brand-500" :class="mini?'-left-2':'-left-3'"></span>
      <i v-if="m.icon" aria-hidden="true" :class="[m.icon,'text-center',route.page===m.page?'text-brand-500':'text-slate-400 group-hover:text-slate-500']"></i>
      <span v-else class="px-1 py-0.5 rounded text-10 bg-slate-100 font-mono">{{m.badge}}</span>
      <span v-if="!mini" class="truncate">{{m.label}}</span>
      <small v-if="!m.page&&!mini" class="ml-auto text-slate-400">首版预留</small>
      <template v-else-if="m.icon&&m.badge">
       <span v-if="mini" class="absolute top-1.5 right-2 w-1.5 h-1.5 rounded-full bg-coral-500"></span>
       <small v-else class="ml-auto min-w-[1.25rem] px-1.5 rounded-full text-center text-11 leading-5" :class="route.page===m.page?'bg-brand-100 text-brand-700':'bg-slate-100 text-slate-500'">{{m.page==='review'?pending:m.badge}}</small>
      </template>
     </a>
    </template>
   </nav>
   <div v-if="group==='PDA'&&!mini" class="mx-3 mb-2 shrink-0 rounded-xl bg-slate-50 p-3 text-11 leading-5 text-slate-500"><b class="text-slate-700">API 服务范围 · 首版仅内网</b><p>外网连通后，外部应用凭有效调用凭证访问已授权接口。</p></div>
   <button type="button" class="hidden lg:flex items-center gap-2.5 h-11 shrink-0 rounded-b-[16px] border-t border-slate-100 text-xs text-slate-500 hover:text-slate-800 hover:bg-slate-50" :class="mini?'justify-center':'px-5'"
    :title="mini?'展开侧栏':'收起侧栏'" :aria-label="mini?'展开侧栏':'收起侧栏'" @click="collapsed=!collapsed">
    <i aria-hidden="true" class="fa-solid" :class="mini?'fa-angles-right':'fa-angles-left'"></i><span v-if="!mini">收起侧栏</span>
   </button>
  </aside>
 </div>
 <div class="flex flex-col min-w-0 flex-1">
  <header class="topbar h-14 mt-3 bg-canvas/90 backdrop-blur flex items-center justify-between gap-3 px-4 sm:px-6 sticky top-0 z-20">
   <button class="lg:hidden w-9 h-9 rounded-lg hover:bg-white" aria-label="导航" @click="drawer=true"><i aria-hidden="true" class="fa-solid fa-bars"></i></button>
   <nav class="hidden lg:flex shrink-0 items-center gap-0.5 rounded-xl bg-white p-1 shadow-sm ring-1 ring-slate-900/5" aria-label="模块切换">
    <component :is="m.page?'a':'span'" v-for="m in modules" :key="m.badge" :href="m.page?'#/'+m.page:undefined" :aria-current="group===m.badge?'page':undefined"
     :title="(m.badge==='PDA'?'平台入口':m.label)+' · '+description[m.badge]" :aria-label="m.badge==='PDA'?'平台入口':m.label" :aria-disabled="!m.page||undefined"
     class="flex items-center h-8 px-3 rounded-lg whitespace-nowrap" :class="group===m.badge?'bg-brand-50 text-brand-700 font-medium':m.page?'text-slate-600 hover:bg-slate-100 hover:text-slate-900':'text-slate-300 cursor-not-allowed'">
     <span class="font-mono text-xs tracking-wide">{{m.badge}}</span>
    </component>
   </nav>
   <form class="min-w-0 flex-1 lg:flex-none lg:w-[22rem] lg:ml-auto bg-white shadow-sm ring-1 ring-slate-900/5 flex items-center px-3 h-9 rounded-lg gap-2 focus-within:ring-2 focus-within:ring-brand-200" role="search" @submit.prevent="globalSearch">
    <button aria-label="搜索"><i aria-hidden="true" class="fa-solid fa-magnifying-glass text-slate-400"></i></button>
    <input ref="search" aria-label="全局搜索" type="search" v-model="ui.keyword" class="min-w-0 flex-1 bg-transparent outline-none text-sm" placeholder="搜索模型、字段、标签、API">
    <kbd class="hidden md:block rounded border border-slate-200 bg-white px-1.5 text-11 text-slate-400">Ctrl K</kbd>
   </form>
   <div class="flex items-center gap-1.5">
    <button class="hidden xl:grid place-items-center rounded-lg w-9 h-9 text-slate-500 hover:bg-white" title="服务状态" aria-label="服务状态" @click="actions.status()"><i aria-hidden="true" class="fa-solid fa-heart-pulse"></i></button>
    <a href="#/messages" aria-label="消息中心" class="relative w-9 h-9 rounded-lg grid place-items-center text-slate-500 hover:bg-white"><i aria-hidden="true" class="fa-regular fa-bell"></i><span class="absolute top-0.5 right-0.5 bg-coral-500 text-10 leading-4 rounded-full text-white px-1" v-if="unread">{{unread}}</span></a>
    <button @click="actions.records()" class="ml-1 flex items-center gap-2 rounded-lg py-1 pl-1 pr-2 text-left hover:bg-white" title="我的记录" aria-label="我的记录">
     <span class="grid place-items-center w-8 h-8 rounded-full bg-brand-100 text-brand-700 text-sm"><i aria-hidden="true" class="fa-solid fa-user"></i></span>
     <span class="hidden md:block text-sm leading-tight">林晓<small class="block text-11 text-slate-500">开发 · 销售数据组</small></span>
    </button>
   </div>
  </header>
  <Actions ref="actions" :route="route"/>
  <div class="pt-3" @click="actions.handle($event)" @submit.prevent>
   <component :is="views[route.page]" :key="route.page" @vue:mounted="renderCharts"/>
  </div>
 </div>
</div>
</template>
