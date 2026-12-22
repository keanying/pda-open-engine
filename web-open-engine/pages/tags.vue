<!--
[INPUT]: UX Pilot 的标签中心设计和工作区交互。
[OUTPUT]: 标签中心页面。
[POS]: PDT 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { computed, ref, watch } from 'vue'
import { ui } from "../workspace.js"
const term=ref(''), level=ref(''), state=ref(''), selected=ref(1)
import {list} from '../ledger'
import {resources} from '../resources'
const tags=computed(()=>list('definition',resources.definition.seed).map(({id,values:[name,code,type,model,level,description,status]})=>({
 id,name,code,type,level,description,status,model,version:id===1?'v3':'v1',owner:id===1?'王振宇':'林晓',date:'本地'
})))
const page=ref(1)
const filtered=computed(()=>tags.value.filter(t=>(ui.tag==='全部'||t.type===ui.tag)&&(!level.value||level.value===t.level)&&(!state.value||state.value===t.status)&&[t.name,t.code,t.owner].join(' ').toLowerCase().includes(term.value.trim().toLowerCase())))
watch(filtered,list=>{page.value=1;selected.value=list[0]?.id},{immediate:true})
const current=computed(()=>tags.value.find(t=>t.id===selected.value))
function use(page){if(page==='analysis')ui.metrics=[current.value.name];if(page==='definition')ui.editTag=selected.value;ui.asset=current.value.name;ui.jump(page)}
</script>
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <section id="page-head" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] px-6 py-5">
        <div class="flex flex-col md:flex-row md:items-center gap-4 md:justify-between">
          <div class="flex items-center gap-4">
            <span class="w-12 h-12 rounded-2xl bg-brand-500 text-white flex items-center justify-center shadow-md shadow-brand-500/30"><i aria-hidden="true" class="fa-solid fa-tags text-lg"></i></span>
            <div>
              <div class="text-xs text-slate-400">PDT 标签中心 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 标签目录</div>
              <h1 class="text-xl font-semibold text-slate-900 mt-0.5">标签目录</h1>
            </div>
          </div>
          <div class="flex gap-2">
            <a href="#/models" class="h-10 px-4 rounded-2xl bg-brand-50 text-brand-600 text-sm font-medium flex items-center"><i aria-hidden="true" class="fa-solid fa-table-cells mr-2"></i>新建模型</a>
            <a href="#/definition" class="h-10 px-4 rounded-2xl bg-brand-500 hover:bg-brand-600 text-white text-sm font-medium shadow-sm shadow-brand-500/30 flex items-center"><i aria-hidden="true" class="fa-solid fa-plus mr-2"></i>新建标签</a>
          </div>
        </div>
      </section>
      <div id="layout" class="grid grid-cols-1 lg:grid-cols-[232px_minmax(0,1fr)] gap-5">
        <aside id="domain-tree" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-4 self-start">
          <div class="flex items-center justify-between px-2 mb-3">
            <h2 class="text-sm font-semibold text-slate-900">业务域 / 数据域</h2>
            <button aria-label="添加" @click.stop="ui.jump('domains')" class="w-7 h-7 rounded-xl bg-brand-50 text-brand-600 text-xs"><i aria-hidden="true" class="fa-solid fa-plus"></i></button>
          </div>
          <div class="text-sm space-y-0.5">
            <div class="flex items-center gap-2 px-2 py-2 rounded-xl text-slate-800 font-medium"><i aria-hidden="true" class="fa-solid fa-chevron-down text-[10px] text-slate-400 w-3"></i><i aria-hidden="true" class="fa-solid fa-briefcase text-brand-500 text-xs"></i>销售业务域</div>
            <div class="ml-5 border-l border-slate-200 pl-2 space-y-0.5">
              <div class="flex items-center gap-2 px-2 py-2 rounded-xl bg-brand-500 text-white font-medium"><i aria-hidden="true" class="fa-regular fa-folder-open text-xs"></i>订单数据域<span class="ml-auto text-[10px] px-1.5 rounded-full bg-white/20">{{tags.length}}</span></div>
              <div class="flex items-center gap-2 px-2 py-2 rounded-xl text-slate-600 hover:bg-slate-50"><i aria-hidden="true" class="fa-regular fa-folder text-xs text-slate-400"></i>支付数据域<span class="ml-auto text-[10px] text-slate-400">42</span></div>
              <div class="flex items-center gap-2 px-2 py-2 rounded-xl text-slate-600 hover:bg-slate-50"><i aria-hidden="true" class="fa-regular fa-folder text-xs text-slate-400"></i>门店数据域<span class="ml-auto text-[10px] text-slate-400">31</span></div>
            </div>
            <div class="flex items-center gap-2 px-2 py-2 rounded-xl text-slate-800 font-medium mt-1"><i aria-hidden="true" class="fa-solid fa-chevron-down text-[10px] text-slate-400 w-3"></i><i aria-hidden="true" class="fa-solid fa-user-group text-aqua-500 text-xs"></i>会员业务域</div>
            <div class="ml-5 border-l border-slate-200 pl-2 space-y-0.5">
              <div class="flex items-center gap-2 px-2 py-2 rounded-xl text-slate-600 hover:bg-slate-50"><i aria-hidden="true" class="fa-regular fa-folder text-xs text-slate-400"></i>会员档案域<span class="ml-auto text-[10px] text-slate-400">58</span></div>
              <div class="flex items-center gap-2 px-2 py-2 rounded-xl text-slate-600 hover:bg-slate-50"><i aria-hidden="true" class="fa-regular fa-folder text-xs text-slate-400"></i>会员行为域<span class="ml-auto text-[10px] text-slate-400">64</span></div>
            </div>
            <div class="flex items-center gap-2 px-2 py-2 rounded-xl text-slate-800 font-medium mt-1"><i aria-hidden="true" class="fa-solid fa-chevron-right text-[10px] text-slate-400 w-3"></i><i aria-hidden="true" class="fa-solid fa-box text-coral-500 text-xs"></i>商品业务域</div>
            <div class="flex items-center gap-2 px-2 py-2 rounded-xl text-slate-800 font-medium"><i aria-hidden="true" class="fa-solid fa-chevron-right text-[10px] text-slate-400 w-3"></i><i aria-hidden="true" class="fa-solid fa-truck text-sky-500 text-xs"></i>供应链业务域</div>
          </div>
          <div class="mt-4 p-3 rounded-2xl bg-canvas/60">
            <div class="text-[11px] text-slate-500">订单数据域</div>
            <div class="mt-1 flex justify-between text-xs"><span class="text-slate-600">模型</span><span class="font-semibold text-slate-800">12</span></div>
            <div class="mt-1 flex justify-between text-xs"><span class="text-slate-600">标签</span><span class="font-semibold text-slate-800">{{tags.length}}</span></div>
            <div class="mt-1 flex justify-between text-xs"><span class="text-slate-600">数据负责人</span><span class="font-semibold text-slate-800">王振宇</span></div>
          </div>
        </aside>
        <div id="content" class="min-w-0 space-y-5">
          <section id="tag-list" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04]">
            <div class="flex flex-wrap items-center gap-3 px-5 pt-5 pb-4">
              <div class="flex flex-wrap gap-1.5" id="type-chips">
                <button class="text-xs px-3 py-2 rounded-xl" @click.stop="ui.tag='全部'" :class="ui.tag==='全部'?'bg-brand-500 text-white':'bg-slate-100'">全部 {{tags.length}}</button>
                <button class="text-xs px-3 py-2 rounded-xl" @click.stop="ui.tag='基础'" :class="ui.tag==='基础'?'bg-brand-500 text-white':'bg-slate-100'">基础 {{tags.filter(t=>t.type==='基础').length}}</button>
                <button class="text-xs px-3 py-2 rounded-xl" @click.stop="ui.tag='规则'" :class="ui.tag==='规则'?'bg-brand-500 text-white':'bg-slate-100'">规则 {{tags.filter(t=>t.type==='规则').length}}</button>
                <button class="text-xs px-3 py-2 rounded-xl" @click.stop="ui.tag='统计'" :class="ui.tag==='统计'?'bg-brand-500 text-white':'bg-slate-100'">统计 {{tags.filter(t=>t.type==='统计').length}}</button>
                <button class="text-xs px-3 py-2 rounded-xl" @click.stop="ui.tag='组合'" :class="ui.tag==='组合'?'bg-brand-500 text-white':'bg-slate-100'">组合 {{tags.filter(t=>t.type==='组合').length}}</button>
                <button class="text-xs px-3 py-2 rounded-xl" @click.stop="ui.tag='SQL'" :class="ui.tag==='SQL'?'bg-brand-500 text-white':'bg-slate-100'">SQL {{tags.filter(t=>t.type==='SQL').length}}</button>
              </div>
              <div class="ml-auto flex flex-wrap gap-2">
                <select v-model="level" class="text-xs rounded-xl px-3 bg-canvas/70 h-9" aria-label="等级"><option value="">等级：全部</option><option v-for="n in 4" :key="n">F{{n}}</option></select>
                <select v-model="state" class="text-xs rounded-xl px-3 bg-canvas/70 h-9" aria-label="状态"><option value="">状态：全部</option><option v-for="x in ['草稿','审核中','已发布','已停用']" :key="x">{{x}}</option></select>
                <div class="h-9 px-3 rounded-xl bg-canvas/70 flex items-center gap-2 w-44"><i aria-hidden="true" class="fa-solid fa-magnifying-glass text-[11px] text-slate-400"></i><input v-model="term" class="bg-transparent outline-none text-xs w-full placeholder:text-slate-400" placeholder="名称、编码或负责人"></div>
              </div>
            </div>
            <div class="overflow-x-auto">
              <table class="w-full text-sm min-w-[760px]">
                <thead>
                  <tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100">
                    <th class="font-medium px-5 py-2.5">标签</th>
                    <th class="font-medium px-3 py-2.5">类型</th>
                    <th class="font-medium px-3 py-2.5">等级</th>
                    <th class="font-medium px-3 py-2.5">版本</th>
                    <th class="font-medium px-3 py-2.5">状态</th>
                    <th class="font-medium px-3 py-2.5">负责人</th>
                    <th class="font-medium px-5 py-2.5 text-right">更新时间</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-slate-100">
 <tr v-for="t in filtered.slice((page-1)*5,page*5)" :key="t.id" :id="'tag-row-'+t.id" tabindex="0" class="cursor-pointer hover:bg-brand-50" :class="{'bg-brand-50':selected===t.id}" @click="selected=t.id" @keydown.enter="selected=t.id">
  <td class="px-5 py-3 border-l-4" :class="selected===t.id?'border-brand-500':'border-transparent'"><b>{{t.name}}</b><div class="text-[11px] font-mono text-slate-400">{{t.code}}</div></td>
  <td class="px-3 text-brand-600">{{t.type}}标签</td><td class="px-3"><span class="bg-sky-100 rounded px-2 text-xs">{{t.level}}</span></td><td class="px-3">{{t.version}}</td>
  <td class="px-3" :class="t.status==='已发布'?'text-emerald-600':'text-amber-600'">{{t.status}}</td><td class="px-3">{{t.owner}}</td><td class="px-3">{{t.date}}</td>
 </tr>
</tbody>
              </table>
            </div>
            <div class="flex items-center justify-between px-5 py-3 text-xs text-slate-500">
              <span>共 {{filtered.length}} 个标签</span><button class="minor" @click.stop="page--;selected=filtered[(page-1)*5].id" :disabled="page===1">上一页</button>{{page}}<button class="minor" @click.stop="page++;selected=filtered[(page-1)*5].id" :disabled="page*5>=filtered.length">下一页</button>
            </div>
          </section>
          <section v-if="current && current.id!==1" class="panel">
 <h2 class="font-semibold text-xl">{{current.name}} · {{current.level}}</h2>
 <p class="my-3 text-sm">{{current.description}}</p>
 <button v-if="current.status==='已发布'" @click.stop="use('analysis')" class="primary">用标签分析</button>
 <button v-if="current.status==='已发布'" @click.stop="use('api')" class="minor ml-2">创建 API</button>
 <button @click.stop="use('definition')" class="minor ml-2">查看定义</button>
</section>
<section v-if="current?.id===1" id="tag-detail" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-6">
            <div class="flex flex-col xl:flex-row xl:items-start gap-4 xl:justify-between">
              <div>
                <div class="flex flex-wrap items-center gap-2">
                  <h2 class="text-xl font-semibold text-slate-900">{{current.name}}</h2>
                  <span class="text-[11px] px-2 py-0.5 rounded-full bg-violet-50 text-violet-700">{{current.type}}标签</span>
                  <span class="text-[11px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">{{current.level}}</span>
                  <span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700"><i aria-hidden="true" class="fa-solid fa-circle-check mr-1"></i>{{current.version}} {{current.status}}</span>
                </div>
                <div class="text-xs text-slate-500 mt-1.5 font-mono">{{current.code}} · 来源：{{current.model}} · {{current.description}}</div>
              </div>
              <div class="flex flex-wrap gap-2">
                <button @click.stop="use('definition')" class="h-10 px-4 rounded-2xl bg-canvas/70 text-sm text-slate-700"><i aria-hidden="true" class="fa-solid fa-code-branch mr-2 text-slate-400"></i>编辑新版本</button>
                <button @click.stop="use('analysis')" class="h-10 px-4 rounded-2xl bg-brand-50 text-brand-600 text-sm font-medium"><i aria-hidden="true" class="fa-solid fa-magnifying-glass-chart mr-2"></i>用标签分析</button>
                <button class="h-10 px-4 rounded-2xl bg-brand-500 hover:bg-brand-600 text-white text-sm font-medium shadow-sm shadow-brand-500/30"><i aria-hidden="true" class="fa-solid fa-plug mr-2"></i>创建 API</button>
              </div>
            </div>
            <div class="mt-6 grid grid-cols-1 xl:grid-cols-2 gap-6">
              <div id="definition" class="space-y-4">
                <div>
                  <div class="text-xs font-medium text-slate-500 mb-2">业务口径</div>
                  <p class="text-sm text-slate-700 leading-relaxed">统计周期内<span class="font-semibold text-slate-900">支付成功订单</span>的实付金额合计，不含退款冲减。支付成功为固定口径，PDQ 查询与 PDD 接口均不可通过参数修改。</p>
                </div>
                <div>
                  <div class="text-xs font-medium text-slate-500 mb-2">计算规则</div>
                  <pre class="text-[12px] leading-relaxed font-mono bg-slate-900 text-slate-100 rounded-2xl p-4 overflow-x-auto"><span class="text-brand-200">SUM</span>(o.pay_amt)
<span class="text-aqua-400">FROM</span>  dwd_order_detail o
<span class="text-aqua-400">WHERE</span> o.pay_status = <span class="text-amber-300">'SUCCESS'</span></pre>
                </div>
                <div class="grid grid-cols-2 gap-3">
                  <div class="p-3 rounded-2xl bg-canvas/50"><div class="text-[11px] text-slate-500">单位 / 取值类型</div><div class="text-sm font-medium text-slate-800 mt-0.5">元 · DECIMAL(18,2)</div></div>
                  <div class="p-3 rounded-2xl bg-canvas/50"><div class="text-[11px] text-slate-500">时间口径</div><div class="text-sm font-medium text-slate-800 mt-0.5">支付时间 pay_time</div></div>
                  <div class="p-3 rounded-2xl bg-canvas/50"><div class="text-[11px] text-slate-500">更新周期</div><div class="text-sm font-medium text-slate-800 mt-0.5">每日 06:00 · 增量</div></div>
                  <div class="p-3 rounded-2xl bg-canvas/50"><div class="text-[11px] text-slate-500">最近成功 / 数据截至</div><div class="text-sm font-medium text-slate-800 mt-0.5">06-18 06:04 · 06-17</div></div>
                </div>
                <div>
                  <div class="text-xs font-medium text-slate-500 mb-2">可用维度</div>
                  <div class="flex flex-wrap gap-1.5">
                    <span class="text-xs px-2.5 py-1 rounded-full bg-brand-50 text-brand-600">门店</span>
                    <span class="text-xs px-2.5 py-1 rounded-full bg-brand-50 text-brand-600">城市</span>
                    <span class="text-xs px-2.5 py-1 rounded-full bg-brand-50 text-brand-600">区域</span>
                    <span class="text-xs px-2.5 py-1 rounded-full bg-brand-50 text-brand-600">渠道</span>
                    <span class="text-xs px-2.5 py-1 rounded-full bg-brand-50 text-brand-600">支付日期</span>
                    <span class="text-xs px-2.5 py-1 rounded-full bg-brand-50 text-brand-600">品类</span>
                  </div>
                </div>
              </div>
              <div class="space-y-4">
                <div id="lineage">
                  <div class="flex items-center justify-between mb-2">
                    <div class="text-xs font-medium text-slate-500">资产血缘</div>
                    <a href="#/lineage" class="text-xs text-brand-600 hover:underline">完整血缘图</a>
                  </div>
                  <div class="rounded-2xl border border-slate-100 p-4 grid grid-cols-[1fr_auto_1fr_auto_1fr] items-center gap-2">
                    <div class="space-y-1.5">
                      <div class="text-[10px] text-slate-400">来源字段</div>
                      <div class="text-[11px] font-mono px-2 py-1.5 rounded-lg bg-indigo-50 text-indigo-700 truncate">pay_amt</div>
                      <div class="text-[11px] font-mono px-2 py-1.5 rounded-lg bg-indigo-50 text-indigo-700 truncate">pay_status</div>
                      <div class="text-[11px] font-mono px-2 py-1.5 rounded-lg bg-indigo-50 text-indigo-700 truncate">pay_time</div>
                    </div>
                    <i aria-hidden="true" class="fa-solid fa-arrow-right text-slate-300 text-xs"></i>
                    <div class="text-center">
                      <div class="mx-auto w-full rounded-2xl bg-brand-500 text-white px-2 py-3 shadow-md shadow-brand-500/30">
                        <i aria-hidden="true" class="fa-solid fa-tag text-xs"></i>
                        <div class="text-xs font-semibold mt-1">支付金额合计</div>
                        <div class="text-[10px] text-white/70">v3</div>
                      </div>
                    </div>
                    <i aria-hidden="true" class="fa-solid fa-arrow-right text-slate-300 text-xs"></i>
                    <div class="space-y-1.5">
                      <div class="text-[10px] text-slate-400">下游引用</div>
                      <div class="text-[11px] px-2 py-1.5 rounded-lg bg-aqua-50 text-aqua-500 truncate"><i aria-hidden="true" class="fa-solid fa-tag mr-1"></i>客单价</div>
                      <div class="text-[11px] px-2 py-1.5 rounded-lg bg-sky-50 text-sky-700 truncate"><i aria-hidden="true" class="fa-solid fa-magnifying-glass-chart mr-1"></i>查询方案 ×14</div>
                      <div class="text-[11px] px-2 py-1.5 rounded-lg bg-emerald-50 text-emerald-700 truncate"><i aria-hidden="true" class="fa-solid fa-plug mr-1"></i>API ×2</div>
                    </div>
                  </div>
                  <div class="mt-2 text-[11px] text-amber-700 bg-amber-50 rounded-xl px-3 py-2"><i aria-hidden="true" class="fa-solid fa-circle-info mr-1"></i>变更此标签前将通知 2 个 API 负责人与 14 个查询方案所有者</div>
                </div>
                <div id="quality">
                  <div class="text-xs font-medium text-slate-500 mb-2">质量管理 · 近 7 日</div>
                  <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
                    <div class="p-3 rounded-2xl bg-canvas/50"><div class="text-[11px] text-slate-500">空值率</div><div class="text-base font-semibold text-slate-900 mt-0.5">0.00%</div><div class="text-[10px] text-emerald-600 mt-0.5">正常</div></div>
                    <div class="p-3 rounded-2xl bg-canvas/50"><div class="text-[11px] text-slate-500">重复率</div><div class="text-base font-semibold text-slate-900 mt-0.5">0.02%</div><div class="text-[10px] text-emerald-600 mt-0.5">正常</div></div>
                    <div class="p-3 rounded-2xl bg-coral-50"><div class="text-[11px] text-slate-500">日环比波动</div><div class="text-base font-semibold text-coral-500 mt-0.5">+18.4%</div><div class="text-[10px] text-coral-500 mt-0.5">超阈值 15%</div></div>
                    <div class="p-3 rounded-2xl bg-canvas/50"><div class="text-[11px] text-slate-500">新鲜度</div><div class="text-base font-semibold text-slate-900 mt-0.5">T+1</div><div class="text-[10px] text-emerald-600 mt-0.5">按时产出</div></div>
                  </div>
                </div>
                <div id="versions">
                  <div class="text-xs font-medium text-slate-500 mb-2">版本记录</div>
                  <ul class="space-y-2 text-xs">
                    <li class="flex items-center gap-2"><span class="w-2 h-2 rounded-full bg-emerald-500"></span><span class="font-mono text-slate-700">v3</span><span class="text-slate-500 truncate">剔除退款冲减订单 · 王振宇</span><span class="ml-auto text-slate-400 shrink-0">06-12 已发布</span></li>
                    <li class="flex items-center gap-2"><span class="w-2 h-2 rounded-full bg-slate-300"></span><span class="font-mono text-slate-700">v2</span><span class="text-slate-500 truncate">时间口径改为支付时间</span><span class="ml-auto text-slate-400 shrink-0">04-02 已归档</span></li>
                  </ul>
                </div>
              </div>
            </div>
          </section>
        </div>
      </div>
    </main>
</template>
