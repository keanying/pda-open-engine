<!--
[INPUT]: 登录账号、PDS 本人申请、已读事件、有效资产和个人草稿。PDG 链接直达数据开发。
[OUTPUT]: 工作台页面：问候页头、模块概览、最近工作与待办。闲置资产指向平台运营。
[POS]: PDA 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {mock} from '../../mock/mock'
import {list} from '../../store/ledger'
import {resources} from '../../mock/resources'
const tasks=list('tasks',resources.tasks.seed)
import { ui, startFlow } from "../../store/workspace.js"
import {computed,onMounted} from 'vue'
import { canModule, can, mayApply } from '../../store/identity.js'
import { pending, requests, failure, notices, unread, markRead, refreshInbox as load, eventTime } from '../../store/inbox.js'
import { matchesTab } from '../../modules/pda/ownership.js'
import { tasks as queries, rememberTask } from '../../store/queries.js'
import { kinds, dateTime, states, assetName } from '../../modules/pds/requests.js'
import { go } from '../../store/workspace.js'
const full = canModule('PDA')
const mine = full ? '#/approvals' : '#/review'
function viewFavorite(item) {
 if(item.type==='API'){
  if(item.values[4]!=='已发布')return go('endpoints')
  ui.subscriptionTarget=item.code
  return go('subscriptions')
 }
 ui.keyword=item.code
 ui.type=item.type
 ui.level=ui.owner=''
 ui.domains=[]
 ui.access='全部'
 go('catalog')
}
function inspect(row) {
 if(row.state!=='pending') markRead([row])
 ui.requestFocus = row.id
 ui.requestBox = 'mine'
 go(mine.slice(2))
}
const today=new Date().toLocaleDateString('zh-CN',{month:'long',day:'numeric',weekday:'long'})
const failed=computed(()=>tasks.filter(t=>t.values[3]==='失败').length)
onMounted(load)
const assets = computed(() => mock.search('', '全部', '', ui.records))
const published = type => assets.value.filter(x=>x.type===type && x.values?.[type==='API'?4:6]==='已发布').length
const models = computed(()=>canModule('PDQ') && can('query') ? assets.value.filter(x=>x.type==='模型').length : 0)
const favorites = computed(() => assets.value.filter(x=>matchesTab(x,'已收藏',mock.currentUser.name)))
const recent = computed(() => {
 const files = canModule('PDQ') ? queries().filter(r=>r.values[3]).map(r=>({
    id:r.id, name:r.values[0], summary:r.values[1], time:r.values[3], kind:'查询'
 })) : []
 const drafts = assets.value.filter(x=>x.type==='API' && x.values[4]==='草稿' && x.owner===mock.currentUser.name)
   .map(x=>({id:x.code,name:x.name,summary:x.description,kind:'API 草稿'}))
 return [...files.sort((a,b)=>b.time.localeCompare(a.time)),...drafts].filter(x=>ui.recent==='全部'||x.kind===ui.recent).slice(0,5)
})
function resume(item) {
 if (item.kind==='API 草稿') return startFlow('edit',{name:item.name})
 ui.asset=ui.sql=''
 rememberTask(item.id)
 go('query')
}
const rejected=computed(()=>requests.value.filter(r=>r.state==='rejected'))
const expiring=computed(()=>requests.value.filter(r=>r.state==='approved' && r.until &&
  r.until-Date.now()<=86400000*(r.days<=7 ? 1 : 7)))
const todos=computed(()=>[...expiring.value,...rejected.value,...pending.value])
function hint(record){
 if(record.state==='approved')return dateTime(record.until)+' 到期'
 if(record.state==='rejected')return record.trail.at(-1)?.comment || '已驳回'
 return record.handlers.length ? '待 '+record.handlers.join('、')+' 处理' : '请联系超级管理员分配审批人'
}
</script>
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 space-y-4">
      <PageHeader>
        <template #title>你好，{{mock.currentUser.name}}</template>
        <template #desc>
          <i aria-hidden="true" class="fa-regular fa-calendar mr-1.5 text-slate-400"></i>{{today}} ·
          <a :href="mine" class="font-medium text-slate-800 hover:text-brand-600">{{pending.length}} 项申请审批中</a>、
          <template v-if="full"><a href="#/tasks" class="font-medium text-coral-500 hover:underline">{{failed}} 个任务失败</a>、</template>
          <a :href="mine" class="font-medium text-slate-800 hover:text-brand-600">{{expiring.length}} 项权限即将到期</a>
        </template>
        <div v-if="full" id="quick-actions" class="contents">
          <button class="minor"><i aria-hidden="true" class="fa-solid fa-tags"></i>用标签分析</button>
          <button class="minor"><i aria-hidden="true" class="fa-solid fa-terminal"></i>新建 SQL 查询</button>
          <button v-if="mayApply()" class="minor"><i aria-hidden="true" class="fa-solid fa-key"></i>申请权限</button>
          <button class="primary"><i aria-hidden="true" class="fa-solid fa-plus"></i>创建 API</button>
        </div>
      </PageHeader>
      <template v-if="full">
      <section id="module-entries" class="grid grid-cols-2 lg:grid-cols-3 2xl:grid-cols-6 gap-4">
        <a href="#/tags" class="panel group hover:ring-brand-200 transition">
          <div class="flex items-center gap-2.5"><span class="w-8 h-8 rounded-lg bg-brand-500 text-white grid place-items-center font-mono font-bold text-10">PDT</span><span class="font-semibold text-slate-900">标签中心</span><i aria-hidden="true" class="fa-solid fa-arrow-right ml-auto text-xs text-slate-300 group-hover:text-brand-500"></i></div>
          <div class="mt-3 flex items-baseline gap-2"><span class="text-2xl font-semibold text-slate-900 tracking-tight">{{published('标签')}}</span><span class="text-xs text-slate-500">已发布标签</span></div>
          <div class="mt-1 text-xs text-slate-500 truncate">标签定义 · 口径与血缘</div>
        </a>
        <a href="#/query" class="panel group hover:ring-brand-200 transition">
          <div class="flex items-center gap-2.5"><span class="w-8 h-8 rounded-lg bg-aqua-400 text-white grid place-items-center font-mono font-bold text-10">PDQ</span><span class="font-semibold text-slate-900">即席分析</span><i aria-hidden="true" class="fa-solid fa-arrow-right ml-auto text-xs text-slate-300 group-hover:text-brand-500"></i></div>
          <div class="mt-3 flex items-baseline gap-2"><span class="text-2xl font-semibold text-slate-900 tracking-tight">{{models}}</span><span class="text-xs text-slate-500">可查询模型</span></div>
          <div class="mt-1 text-xs text-slate-500 truncate">即席查询 · 历史与导出</div>
        </a>
        <a href="#/endpoints" class="panel group hover:ring-brand-200 transition">
          <div class="flex items-center gap-2.5"><span class="w-8 h-8 rounded-lg bg-[#5A8DF0] text-white grid place-items-center font-mono font-bold text-10">PDD</span><span class="font-semibold text-slate-900">数据服务</span><i aria-hidden="true" class="fa-solid fa-arrow-right ml-auto text-xs text-slate-300 group-hover:text-brand-500"></i></div>
          <div class="mt-3 flex items-baseline gap-2"><span class="text-2xl font-semibold text-slate-900 tracking-tight">{{published('API')}}</span><span class="text-xs text-slate-500">已发布 API</span></div>
          <div class="mt-1 text-xs text-slate-500 truncate">API 目录 · 订阅与调试</div>
        </a>
        <a :href="mine" class="panel group hover:ring-brand-200 transition">
          <div class="flex items-center gap-2.5"><span class="w-8 h-8 rounded-lg bg-coral-500 text-white grid place-items-center font-mono font-bold text-10">PDS</span><span class="font-semibold text-slate-900">安全中心</span><i aria-hidden="true" class="fa-solid fa-arrow-right ml-auto text-xs text-slate-300 group-hover:text-brand-500"></i></div>
          <div class="mt-3 flex items-baseline gap-2"><span class="text-2xl font-semibold text-slate-900 tracking-tight">{{todos.length}}</span><span class="text-xs text-slate-500">我的待办</span></div>
          <div class="mt-1 text-xs text-slate-500 truncate">待修改 {{rejected.length}} · 审批中 {{pending.length}} · 即将到期 {{expiring.length}}</div>
        </a>
        <a href="#/development" class="panel group hover:ring-brand-200 transition">
          <div class="flex items-center gap-2.5"><span class="w-8 h-8 rounded-lg bg-violet-500 text-white grid place-items-center font-mono font-bold text-10">PDG</span><span class="font-semibold text-slate-900">数据开发</span><i aria-hidden="true" class="fa-solid fa-arrow-right ml-auto text-xs text-slate-300 group-hover:text-brand-500"></i></div>
          <div class="mt-3 text-base font-semibold text-slate-900">进入数据开发</div>
          <div class="mt-1 text-xs text-slate-500">工作流 · 数据基线 · 数据运维</div>
        </a>
        <div class="rounded-card border border-dashed border-slate-300 p-4 text-slate-400">
          <div class="flex items-center gap-2.5"><span class="w-8 h-8 rounded-lg bg-slate-200 text-slate-500 grid place-items-center font-mono font-bold text-10">PDK</span><span class="font-semibold text-slate-500">知识服务</span></div>
          <div class="mt-3 text-xs leading-5">业务术语、知识库、分析案例</div>
          <div class="mt-1 text-xs">首版预留，后续启用</div>
        </div>
      </section>
      <section id="row-work" class="grid grid-cols-1 xl:grid-cols-3 gap-4">
        <div id="recent-work" class="xl:col-span-2 bg-white rounded-card shadow-sm shadow-slate-900/[0.04]">
          <div class="flex flex-wrap items-center justify-between gap-3 px-5 pt-5 pb-3">
            <div class="min-w-0">
              <h2 class="font-semibold text-slate-900">继续最近工作</h2>
              <p class="text-xs text-slate-500 mt-0.5">从上次使用的查询或 API 草稿继续</p>
            </div>
            <div class="flex shrink-0 whitespace-nowrap text-xs bg-canvas rounded-full p-1" id="recent-tabs">
              <button class="px-3 py-1.5 rounded-full" @click.stop="ui.recent='全部'" :class="ui.recent==='全部'?'bg-white shadow-sm text-slate-800':'text-slate-500'">全部</button>
              <button class="px-3 py-1.5 rounded-full" @click.stop="ui.recent='查询'" :class="ui.recent==='查询'?'bg-white shadow-sm text-slate-800':'text-slate-500'">查询</button>
              <button class="px-3 py-1.5 rounded-full" @click.stop="ui.recent='API 草稿'" :class="ui.recent==='API 草稿'?'bg-white shadow-sm text-slate-800':'text-slate-500'">API 草稿</button>
            </div>
          </div>
          <ul class="divide-y divide-slate-100">
            <li v-for="r in recent" :key="r.kind+r.id" class="px-5 py-4 flex items-center gap-4 hover:bg-slate-50">
              <span class="w-10 h-10 rounded-xl bg-brand-50 text-brand-600 grid place-items-center">
                <i class="fa-solid" :class="r.kind==='查询'?'fa-terminal':'fa-plug'"></i>
              </span>
              <div class="min-w-0 flex-1">
                <div class="font-medium truncate">{{r.name}} <span class="pill">{{ r.kind }}</span></div>
                <div class="text-xs text-slate-500 truncate mt-1">{{ r.summary }}</div>
              </div>
              <small class="text-slate-500">{{r.time}}</small>
              <button class="minor shrink-0" @click.stop="resume(r)">继续</button>
            </li>
            <li v-if="!recent.length" class="p-5 text-sm text-slate-500">暂无最近工作</li>
          </ul>
        </div>
        <div id="todos" class="bg-white rounded-card shadow-sm shadow-slate-900/[0.04] flex flex-col">
          <div class="flex items-center justify-between px-5 pt-5 pb-3">
            <h2 class="font-semibold text-slate-900">待办与提醒</h2>
            <a :href="mine" class="text-xs text-brand-600 hover:underline">审批中心 <i aria-hidden="true" class="fa-solid fa-arrow-right text-10"></i></a>
          </div>
          <div class="px-5 space-y-3 pb-5">
            <div v-for="r in todos.slice(0,4)" :key="r.id" class="p-4 rounded-2xl border border-slate-200">
              <div class="flex items-center justify-between text-xs text-slate-500">
                {{kinds[r.kind]}}<StatusTag :text="r.state==='approved'?'即将到期':states[r.state]"/>
              </div>
              <button class="op mt-1.5 text-sm font-medium break-all" @click.stop="inspect(r)">{{assetName(r)}}</button>
              <div class="mt-1 text-xs text-slate-500 break-words">{{hint(r)}}</div>
            </div>
            <p v-if="failure" role="alert" class="text-rose-600">{{ failure }} <button class="op" @click.stop="load">重试</button></p>
            <p v-else-if="!todos.length" class="text-sm py-4 text-slate-500">暂无待办与到期提醒</p>
          </div>

        </div>
      </section>
      <section id="row-tasks" class="grid grid-cols-1 xl:grid-cols-3 gap-4">
        <div id="task-center" class="xl:col-span-2 bg-white rounded-card shadow-sm shadow-slate-900/[0.04]">
          <div class="flex flex-wrap items-center justify-between gap-3 px-5 pt-5 pb-3">
            <div>
              <h2 class="font-semibold text-slate-900">任务中心</h2>
              <p class="text-xs text-slate-500 mt-0.5">汇总查询、计算与导出任务，失败可前往来源模块处理</p>
            </div>
            <div class="flex flex-wrap gap-1.5 text-11">
              <span v-for="status in ['排队中','运行中','成功','失败','已取消']" :key="status" class="pill">{{status}} {{tasks.filter(t=>t.values[3]===status).length}}</span>
            </div>
          </div>
          <div class="overflow-x-auto">
            <table class="w-full text-sm min-w-[640px]">
              <thead>
                <tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100">
                  <th class="font-medium px-5 py-2.5">任务</th>
                  <th class="font-medium px-3 py-2.5">类型</th>
                  <th class="font-medium px-3 py-2.5 w-48">进度</th>
                  <th class="font-medium px-3 py-2.5">提交时间</th>
                  <th class="font-medium px-5 py-2.5 text-right">操作</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-slate-100">
                <tr v-for="task in tasks.slice(0,5)" :key="task.id" :id="'task-'+task.id">
                  <td class="px-5 py-4 font-medium">{{task.values[0]}}</td>
                  <td>{{task.values[1]}} · {{task.values[2]}}</td>
                  <td><span class="pill">{{task.values[3]}}</span></td>
                  <td class="text-slate-500">{{task.id>100?new Date(task.id).toLocaleTimeString():'演示数据'}}</td>
                  <td class="text-right px-5"><button v-if="['运行中','失败'].includes(task.values[3])" class="text-brand-600">{{task.values[3]==='运行中'?'取消':'重试'}}</button>
                  <a v-else :href="task.values[2]==='导出'?'#/export':'#/tasks'" class="text-brand-600">查看</a></td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
        <div id="messages" class="bg-white rounded-card shadow-sm shadow-slate-900/[0.04]">
          <div class="flex items-center justify-between px-5 pt-5 pb-3">
            <h2 class="font-semibold text-slate-900">消息中心</h2>
            <span class="text-xs text-slate-500">{{unread}} 条未读</span>
          </div>
          <ul class="px-2 pb-3">
            <li v-for="(r,i) in notices.slice(0,4)" :key="r.id" :id="'msg-'+(i+1)">
              <button class="flex w-full flex-col text-left gap-1 p-3 rounded-xl hover:bg-slate-50" @click.stop="inspect(r)">
                <span class="text-sm text-slate-800">{{kinds[r.kind]}} · {{assetName(r)}}</span>
                <span class="text-11 text-slate-500">{{states[r.state]}} · {{dateTime(eventTime(r))}}</span>
              </button>
            </li>
            <li v-if="!notices.length" class="text-slate-500 p-3 text-sm">暂无申请消息</li>
          </ul>
        </div>
      </section>
      <section id="row-assets" class="grid grid-cols-1 xl:grid-cols-3 gap-4">
        <div id="favorites" class="xl:col-span-2 bg-white rounded-card shadow-sm shadow-slate-900/[0.04]">
          <div class="flex flex-wrap items-center justify-between gap-3 px-5 pt-5 pb-3">
            <div>
              <h2 class="font-semibold text-slate-900">我的收藏资产</h2>
              <p class="text-xs text-slate-500 mt-0.5">{{ favorites.length }} 项收藏</p>
            </div>
            <div class="flex items-center gap-3 text-11 text-slate-500">
              <span class="flex items-center gap-1"><span class="w-2 h-2 rounded-sm bg-emerald-500"></span>F1 公共</span>
              <span class="flex items-center gap-1"><span class="w-2 h-2 rounded-sm bg-sky-500"></span>F2 受限</span>
              <span class="flex items-center gap-1"><span class="w-2 h-2 rounded-sm bg-amber-500"></span>F3 敏感</span>
              <span class="flex items-center gap-1"><span class="w-2 h-2 rounded-sm bg-rose-500"></span>F4 高敏</span>
            </div>
          </div>
          <div class="overflow-x-auto">
            <table class="w-full text-sm min-w-[680px]">
              <thead>
                <tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100">
                  <th class="font-medium px-5 py-2.5">资产</th>
                  <th class="font-medium px-3 py-2.5">等级</th>
                  <th class="font-medium px-3 py-2.5">口径摘要</th>
                  <th class="font-medium px-3 py-2.5">权限状态</th>
                  <th class="font-medium px-5 py-2.5 text-right">可用操作</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-slate-100">
                <tr v-for="item in favorites.slice(0,5)" :key="item.type+item.code">
                  <td class="px-5 py-3">{{ item.name }}<small class="block text-slate-500">{{ item.code }}</small></td>
                  <td class="px-3 py-3">{{ item.level }}</td>
                  <td class="px-3 py-3">{{ item.description }}</td>
                  <td class="px-3 py-3">{{ item.type==='API'?item.values[4]:item.access }}</td>
                  <td class="px-5 py-3 text-right"><button class="op" @click.stop="viewFavorite(item)">查看</button></td>
                </tr>
                <tr v-if="!favorites.length"><td colspan="5" class="p-5 text-center text-slate-500">暂无收藏资产</td></tr>
              </tbody>
            </table>
          </div>
        </div>
        <div id="operations" class="panel">
          <div class="flex items-center justify-between">
            <h2 class="font-semibold text-slate-900">平台运营 · 近 7 日</h2>
            <a href="#/overview" class="text-xs text-brand-600 hover:underline">详情</a>
          </div>
          <div class="grid grid-cols-2 gap-3 mt-4">
            <div class="rounded-xl bg-slate-50 p-3">
              <div class="text-11 text-slate-500">活跃用户</div>
              <div class="text-lg font-semibold text-slate-900 mt-0.5">1,962 <span class="text-11 font-medium text-emerald-600">+8.4%</span></div>
            </div>
            <div class="rounded-xl bg-slate-50 p-3">
              <div class="text-11 text-slate-500">资产使用率</div>
              <div class="text-lg font-semibold text-slate-900 mt-0.5">71.3% <span class="text-11 font-medium text-emerald-600">+2.1</span></div>
            </div>
          </div>
          <div class="mt-5">
            <div class="text-xs font-medium text-slate-500 mb-2.5">热门标签 · 查询人数</div>
            <div class="space-y-2.5">
              <div id="hot-tag-1"><div class="flex justify-between text-xs"><span class="text-slate-700">支付金额合计</span><span class="text-slate-500 font-mono">842</span></div><div class="mt-1 h-1.5 bg-slate-100 rounded-full"><div class="h-1.5 rounded-full bg-violet-500 w-full"></div></div></div>
              <div id="hot-tag-2"><div class="flex justify-between text-xs"><span class="text-slate-700">支付人数</span><span class="text-slate-500 font-mono">716</span></div><div class="mt-1 h-1.5 bg-slate-100 rounded-full"><div class="h-1.5 rounded-full bg-violet-400 w-[85%]"></div></div></div>
              <div id="hot-tag-3"><div class="flex justify-between text-xs"><span class="text-slate-700">客单价</span><span class="text-slate-500 font-mono">503</span></div><div class="mt-1 h-1.5 bg-slate-100 rounded-full"><div class="h-1.5 rounded-full bg-violet-300 w-[60%]"></div></div></div>
            </div>
          </div>
          <div class="mt-5">
            <div class="text-xs font-medium text-slate-500 mb-2.5">热门 API · 调用量</div>
            <div class="space-y-2.5">
              <div id="hot-api-1"><div class="flex justify-between text-xs"><span class="text-slate-700 font-mono truncate pr-2">/sales/store-summary</span><span class="text-slate-500 font-mono">6.2M</span></div><div class="mt-1 h-1.5 bg-slate-100 rounded-full"><div class="h-1.5 rounded-full bg-emerald-500 w-full"></div></div></div>
              <div id="hot-api-2"><div class="flex justify-between text-xs"><span class="text-slate-700 font-mono truncate pr-2">/member/profile-tags</span><span class="text-slate-500 font-mono">4.1M</span></div><div class="mt-1 h-1.5 bg-slate-100 rounded-full"><div class="h-1.5 rounded-full bg-emerald-400 w-[66%]"></div></div></div>
            </div>
          </div>
          <div class="mt-5 p-3 rounded-xl border border-dashed border-slate-300 flex items-center gap-3">
            <i aria-hidden="true" class="fa-solid fa-box-archive text-slate-400"></i>
            <div class="text-xs text-slate-600 flex-1">闲置资产 <span class="font-semibold text-slate-800">37</span> 个 · 30 日无查询或调用</div>
            <a href="#/overview" class="text-xs text-brand-600 hover:underline shrink-0">查看闲置资产</a>
          </div>
        </div>
      </section>
      </template>
      <footer v-if="full" id="footer" class="pt-2 pb-4 text-11 text-slate-400 flex flex-wrap gap-x-4 gap-y-1 justify-between">
        <span>所有等级的数据导出均须审批 · 批准导出不自动解除字段脱敏</span>
        <span>PDA 数据平台引擎 · 规划稿 V1.0</span>
      </footer>
    </main>
</template>
