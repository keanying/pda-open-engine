<!--
[INPUT]: 统一环境选择与个人记录、会话和授权菜单、路由、模块图标、消息与编辑器保存。
[OUTPUT]: 浅色圆角悬浮、用圆角按钮收展的侧栏和独立导航，侧栏标题随模块切换，PDD 创建步骤高亮「API 目录」，顶栏用浅色图标条切换已启用模块（悬停显示模块名），抽屉在图标旁显示模块名和代码，在全局搜索旁提供全站环境入口和记录同步失败提示、系统健康悬浮卡片和记录入口。
[POS]: 受限页由 EmptyState 撑满主内容区，居中显示插画与管理员提示。浏览器标题由 index.html 固定。切页时清理图表。图表根据容器尺寸重排。窗口宽度跨过 1024px 时收起导航抽屉和模块菜单。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,defineAsyncComponent,ref,onMounted,onUnmounted,watch} from 'vue'
import {routes,aliases,menus} from './router/routes'
import {ui,go} from './store/workspace'
import {flushEditors} from './store/editorSave'
import {charts} from './mock/charts'
import { pending, unread, refreshInbox } from './store/inbox'
import {mock} from './mock/mock'
import {identity,leaveWorkspace,canPage,canModule,securityMenu,mayListMyReleases,mayRelease} from './store/identity'
import {serviceRequest} from './api/http'
import { recordIssue, flushRecords, backupRecords, discardRecords } from './store/records.js'
import EnvironmentSwitch from './components/shell/EnvironmentSwitch.vue'
import Status from './components/shell/Status.vue'
import SelectPanel from './components/base/SelectPanel.vue'
import Actions from './components/shell/Actions.vue'
import ModuleSwitch from './components/shell/ModuleSwitch.vue'
import ModuleIcon from './components/shell/ModuleIcon.vue'
import VanishingInput from './components/base/VanishingInput.vue'

const signingOut=ref(false)
async function logout(){
 if(signingOut.value||!flushEditors())return
 signingOut.value=true
 try{
  await leaveWorkspace()
  await serviceRequest(identity.service,'/session',{method:'DELETE'})
  location.reload()
 }catch(e){window.alert('退出未完成，'+e.message)}
 finally{signingOut.value=false}
}
const pages=import.meta.glob('./pages/*/*.vue')
const views=Object.fromEntries(routes.map(({page,group})=>[page,defineAsyncComponent(pages[`./pages/${group.toLowerCase()}/${page}.vue`])]))
// 旧页面标识按 aliases 跳到新页面（如 PDQ 的旧查询页 → 即席查询），并改写地址栏
function resolve(){
 const page=location.hash.slice(2)
 const to=page==='releases' && !mayRelease() && mayListMyReleases() ? 'review' : aliases[page]
 if(to) history.replaceState(null,'','#/'+to)
 return routes.find(r=>r.page===(to||page))||routes[0]
}
const route=ref(resolve()),group=computed(()=>route.value.group)
const drawer=ref(false), picker=ref(false), search=ref(), actions=ref(), sidebar=ref()
const collapsed=ref(localStorage.getItem('pda.sidebar')==='mini')
const mini=computed(()=>collapsed.value&&!drawer.value)
watch(collapsed,v=>localStorage.setItem('pda.sidebar',v?'mini':'full'))
const isModule=m=>m.badge&&!m.icon
const modules=[{badge:'PDA',label:'数据平台引擎',page:'home'},...menus.PDA.filter(isModule)]
const allowed=computed(()=>canPage(route.value))
const nav=computed(()=>{
 if(group.value==='PDS')return securityMenu(menus.PDS)
 if(group.value==='PDA')return menus.PDA.filter(m=>!isModule(m)&&m.section!=='业务模块'&&(canModule('PDA')||m.page==='home'))
  .map(m=>m.page==='approvals'?{...m,badge:pending.value.length}:m.page==='messages'?{...m,badge:unread.value}:m)
 return menus[group.value]
})
const contacts=identity.accessContacts.filter(name=>name!=='平台管理员' && name!=='管理员').join('、')
const administrator=contacts?'平台管理员（'+contacts+'）':'平台管理员'
const active=computed(()=>route.value.page==='projectQuery'?'development':route.value.page)
const moduleName=computed(()=>menus.PDA.find(m=>m.badge===group.value)?.label||'数据平台引擎')
const hints=['搜索模型、字段、标签、API','试试：支付金额合计','试试：订单明细模型','试试：buyer_mobile','试试：门店支付金额日汇总接口']
function openRecords(){
 if(!canModule('PDA') || !allowed.value)location.hash='/review'
 else actions.value?.records()
}
function globalSearch(keyword){
 ui.keyword=keyword
 ui.search()
}
const description={PDA:'平台入口',PDK:'首版预留',PDT:'数据资产管理',PDD:'数据服务化',PDQ:'数据自助消费',PDS:'数据安全治理',PDG:'开发与调度'}
let plots=[]
function clearPlots(){plots.forEach(dispose=>dispose());plots=[]}
async function renderCharts(){
 const page=route.value.page
 if(!allowed.value||!charts[page])return
 const {default:Plotly}=await import('plotly.js-basic-dist-min')
 if(route.value.page!==page)return
 charts[page]((id,...args)=>{
  const el=document.getElementById(id)
  if(!el)return
  Plotly.newPlot(el,...args)
  // 侧栏伸缩只改变容器宽度，不触发浏览器的 resize 事件。
  const observer=new ResizeObserver(()=>{
   if(el.clientWidth&&el.clientHeight)Plotly.Plots.resize(el)
  })
  observer.observe(el)
  plots.push(()=>{observer.disconnect();Plotly.purge(el)})
 })
}
function change(){
 if(!flushEditors()){
  history.replaceState(null,'','#/'+route.value.page)
  return
 }
 clearPlots()
 route.value=resolve()
 closeNav()
 window.scrollTo(0,0)
}
watch(group,()=>{if(sidebar.value)sidebar.value.scrollTop=0})
function hotkey(e){
 if((e.metaKey||e.ctrlKey)&&e.key==='k'){e.preventDefault();search.value?.focus()}
 if(e.key==='Escape')closeNav()
 if((e.metaKey||e.ctrlKey)&&e.key==='Enter'&&route.value.page==='sql')actions.value.query()
}
const desktop=matchMedia('(min-width:1024px)')
function closeNav(){drawer.value=false;picker.value=false}
function updateInbox(){
 if(canModule('PDA'))refreshInbox()
}
onMounted(()=>{
 updateInbox()
 window.addEventListener('focus',updateInbox)
 window.addEventListener('hashchange',change)
 window.addEventListener('keydown',hotkey)
 desktop.addEventListener('change',closeNav)
})
onUnmounted(()=>{
 clearPlots()
 window.removeEventListener('focus',updateInbox)
 window.removeEventListener('hashchange',change)
 window.removeEventListener('keydown',hotkey)
 desktop.removeEventListener('change',closeNav)
})
</script>
<template>
<div class="flex min-h-screen" :style="{'--side':mini?'calc(76px * var(--z))':'calc(184px * var(--z))'}">
 <button v-if="drawer" aria-label="关闭菜单" class="fixed inset-0 z-30 bg-slate-900/30 lg:hidden" @click="drawer=false"></button>
 <button v-if="picker" aria-label="关闭模块切换" tabindex="-1" class="fixed inset-0 z-40 cursor-default" @click="picker=false"></button>
 <div class="shrink-0 fixed top-0 left-0 z-40 h-[100dvh] py-3 pl-3 lg:sticky lg:self-start transition-[width] duration-200"
  :class="[drawer?'block':'hidden lg:block',mini?'w-[calc(76px*var(--z))]':'w-[244px] lg:w-[calc(184px*var(--z))]']">
  <aside id="sidebar" class="flex flex-col h-full rounded-[16px] bg-white shadow-sm ring-1 ring-slate-900/5" :class="{mini}">
   <a href="#/home" class="flex items-center gap-2.5 h-14 shrink-0 border-b border-slate-100 rounded-t-[16px]" :class="mini?'justify-center':'px-4'" :aria-label="moduleName" v-tip="mini?{text:moduleName,place:'right'}:''">
    <img src="../favicon.svg" alt="" class="w-8 h-8 shrink-0">
    <b v-if="!mini" class="min-w-0 truncate text-15 text-slate-900">{{moduleName}}</b>
   </a>
   <div class="relative shrink-0 pt-3 pb-1 lg:hidden" :class="mini?'px-2':'px-3'">
    <button type="button" class="flex w-full items-center gap-2.5 rounded-xl border border-slate-200 text-left hover:bg-slate-50" :class="mini?'justify-center p-1.5':'px-2.5 py-2'"
     v-tip="picker?'':'切换模块 · 当前：'+moduleName" aria-haspopup="menu" :aria-expanded="picker" @click="picker=!picker">
     <ModuleIcon :badge="group" class="w-8 h-8 shrink-0 rounded-lg bg-brand-50 text-brand-600"/>
     <span v-if="!mini" class="min-w-0 flex-1 leading-tight"><b class="block truncate text-sm text-slate-800">{{moduleName}}</b><small class="text-11 text-slate-500">{{group}} · {{description[group]}}</small></span>
     <i v-if="!mini" aria-hidden="true" class="fa-solid fa-chevron-down text-10 text-slate-400 transition-transform" :class="{'rotate-180':picker}"></i>
    </button>
    <div v-if="picker" role="menu" class="popup-panel absolute z-50 overflow-y-auto max-h-[calc(100dvh-10rem)] p-1.5" :class="mini?'left-full top-3 ml-2 w-60':'left-3 right-3 top-full mt-1'">
     <div class="px-2.5 pt-1.5 pb-1 text-11 text-slate-400">切换模块</div>
     <component :is="m.page?'a':'div'" v-for="m in modules" :key="m.badge" role="menuitem" :href="m.page?'#/'+m.page:undefined" @click="picker=false"
      class="flex items-center gap-2.5 rounded-lg px-2.5 py-2" :class="!m.page?'opacity-50 cursor-not-allowed':group===m.badge?'bg-brand-50':'hover:bg-slate-50'">
      <ModuleIcon :badge="m.badge" class="w-8 h-8 shrink-0 rounded-lg" :class="group===m.badge?'bg-brand-500 text-white':'bg-slate-100 text-slate-500'"/>
      <span class="min-w-0 flex-1 leading-tight"><b class="block text-sm" :class="group===m.badge?'text-brand-700':'text-slate-800'">{{m.label}}</b><small class="text-11 text-slate-500">{{m.badge}} · {{description[m.badge]}}</small></span>
      <i v-if="group===m.badge" aria-hidden="true" class="fa-solid fa-check text-xs text-brand-500"></i>
     </component>
    </div>
   </div>
   <nav ref="sidebar" class="flex-1 overflow-y-auto overflow-x-hidden py-2 text-sm" :class="mini?'px-2':'px-3'" aria-label="模块导航">
    <template v-for="m in nav" :key="m.section||m.label">
     <div v-if="m.section&&mini" class="mx-2 my-2.5 border-t border-slate-100"></div>
     <div v-else-if="m.section" class="px-2.5 mt-4 mb-1 text-11 font-medium text-slate-400 first:mt-1">{{m.section}}</div>
     <a v-else :href="m.page&&!m.disabled?'#/'+m.page:undefined" :aria-disabled="m.disabled?'true':undefined" @click="drawer=false" :aria-label="mini?m.label:undefined" v-tip="mini?{text:m.label+(m.disabled?'（'+m.disabled+'）':''),place:'right'}:m.disabled?{text:'历史功能，计算任务已并入「标签定义」，'+m.disabled,place:'right'}:''" :aria-current="active===m.page?'page':undefined"
      class="group relative flex items-center gap-2.5 h-9 rounded-lg" :class="[mini?'justify-center':'px-2.5',active===m.page?'bg-brand-50 text-brand-700 font-medium':'text-slate-600 hover:bg-slate-100 hover:text-slate-900',!m.page||m.disabled?'opacity-50 cursor-not-allowed':'']">
      <span v-if="active===m.page" class="absolute top-2 bottom-2 w-[3px] rounded-r bg-brand-500" :class="mini?'-left-2':'-left-3'"></span>
      <i v-if="m.icon" aria-hidden="true" :class="[m.icon,'text-center',active===m.page?'text-brand-500':'text-slate-400 group-hover:text-slate-500']"></i>
      <span v-else class="px-1 py-0.5 rounded text-10 bg-slate-100 font-mono">{{m.badge}}</span>
      <span v-if="!mini" class="truncate">{{m.label}}</span>
      <small v-if="(!m.page||m.disabled)&&!mini" class="ml-auto text-slate-400">{{m.disabled||'首版预留'}}</small>
      <template v-else-if="m.icon&&m.badge">
       <span v-if="mini" class="absolute top-1.5 right-2 w-1.5 h-1.5 rounded-full bg-coral-500"></span>
       <small v-else class="ml-auto min-w-[1.25rem] px-1.5 rounded-full text-center text-11 leading-5" :class="active===m.page?'bg-brand-100 text-brand-700':'bg-slate-100 text-slate-500'">{{m.badge}}</small>
      </template>
     </a>
    </template>
   </nav>
   <button type="button" class="panel-toggle hidden lg:flex" :class="{'icon-only':mini}" :aria-expanded="!mini"
     v-tip="mini?{text:'展开侧栏',place:'right'}:''" :aria-label="mini?'展开侧栏':'收起侧栏'" @click="collapsed=!collapsed">
    <i aria-hidden="true" class="fa-solid" :class="mini?'fa-angles-right':'fa-angles-left'"></i><span v-if="!mini">收起侧栏</span>
   </button>
  </aside>
 </div>
 <div class="flex flex-col min-w-0 flex-1">
  <header :class="canModule('PDA') ? 'max-sm:flex-wrap max-sm:h-auto max-sm:py-1' : ''" class="topbar h-14 mt-3 bg-canvas/90 backdrop-blur flex items-center justify-between gap-1 sm:gap-3 px-2 sm:px-6 sticky top-0 z-20">
   <button class="lg:hidden w-9 h-9 rounded-lg hover:bg-white" aria-label="导航" @click="drawer=true"><i aria-hidden="true" class="fa-solid fa-bars"></i></button>
   <ModuleSwitch class="hidden lg:flex" :group="group" :modules="modules" :description="description"/>
   <div v-if="group==='PDG' && allowed" id="pdg-site" class="flex items-center shrink-0"></div>
   <div class="ml-auto flex items-center gap-2 sm:gap-3 min-w-0 flex-1 lg:flex-initial" :class="canModule('PDA') ? 'max-sm:order-last max-sm:basis-full' : ''">
    <EnvironmentSwitch/>
    <VanishingInput v-if="canModule('PDA')" ref="search" kbd class="min-w-0 flex-1 lg:flex-initial lg:w-[24rem]" label="全局搜索" :placeholders="hints" @submit="globalSearch"/>
   </div>
   <div class="flex items-center gap-1.5 max-[360px]:gap-0 shrink-0 max-sm:ml-auto">
    <Status/>
    <a v-if="canModule('PDA')" href="#/messages" v-tip="'消息中心'" aria-label="消息中心" class="relative w-9 h-9 rounded-lg grid place-items-center text-slate-500 hover:bg-white"><i aria-hidden="true" class="fa-regular fa-bell"></i><span class="absolute top-0.5 right-0.5 bg-coral-500 text-10 leading-4 rounded-full text-white px-1" v-if="unread">{{unread}}</span></a>
    <button @click="openRecords" class="md:ml-1 flex items-center gap-2 rounded-lg p-1 md:pr-2 text-left hover:bg-white" v-tip="canModule('PDA')&&allowed?'我的记录':''" :aria-label="canModule('PDA')&&allowed?'我的记录':'登录账号'">
     <span class="grid place-items-center w-8 h-8 rounded-full bg-brand-100 text-brand-700 text-sm"><i aria-hidden="true" class="fa-solid fa-user"></i></span>
     <span class="hidden md:block text-sm leading-tight whitespace-nowrap truncate max-w-40">{{mock.currentUser.name}}<small class="block truncate text-11 text-slate-500">{{mock.currentUser.role}} · {{mock.currentUser.team}}</small></span>
    </button>
    <button v-if="identity.mode!=='gateway'" :disabled="signingOut" @click.stop="logout" aria-label="退出登录" v-tip="'退出登录'" class="w-8 h-8 rounded-lg hover:bg-white text-slate-500 hover:text-brand-600">
     <i aria-hidden="true" class="fa-solid fa-right-from-bracket"></i>
    </button>
   </div>
  </header>
  <div v-if="recordIssue" role="alert" class="mx-3 mt-2 px-3 py-2 rounded-lg bg-white text-rose-700 flex flex-wrap items-center gap-3">
   <span class="mr-auto">业务记录未同步 · {{ recordIssue }}</span>
   <button class="minor" @click="flushRecords().catch(()=>{})">重试</button>
   <button class="minor" @click="backupRecords">导出草稿</button>
   <button class="minor" @click="discardRecords">使用云端记录</button>
  </div>
  <SelectPanel/>
  <Actions v-if="allowed" ref="actions" :route="route"/>
  <div v-if="allowed" class="pt-3" @click="group!=='PDG'&&actions.handle($event)" @submit.prevent>
   <component :is="views[route.page]" :key="route.page" @vue:mounted="renderCharts"/>
  </div>
  <main v-else id="main" class="flex flex-1 min-w-0 px-4 sm:px-6 py-3">
   <EmptyState denied class="panel w-full grow" text="没有权限"
    :hint="'请联系'+administrator+'开通「'+(['PDA','PDS'].includes(group)?route.title:moduleName)+'」访问权限。'"/>
  </main>
 </div>
</div>
</template>
