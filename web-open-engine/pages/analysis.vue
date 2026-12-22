<!--
[INPUT]: Vue 响应式状态与即席分析设计和工作区交互。
[OUTPUT]: 即席分析页面：可收起的指标面板和底部固定的查询结果窗口。
[POS]: PDQ 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed,watch} from 'vue'
import {ui} from '../workspace'
import Conditions from '../Conditions.vue'
import {list} from '../ledger'
import {resources} from '../resources'
const pending=computed(()=>ui.records.find(r=>r.kind==='权限申请'&&r.name==='支付金额合计'&&r.status==='审批中'))
const cancel=ref()
const keyword=ref('')
const store=(key,fallback)=>{const v=ref(localStorage.getItem('pda.analysis.'+key)??fallback);watch(v,x=>localStorage.setItem('pda.analysis.'+key,x));return v}
const picker=store('picker','open'), dock=store('dock','open'), height=store('dockHeight','300')
const bar=44
const dockHeight=computed(()=>dock.value==='min'?bar+'px':dock.value==='max'?'calc(100dvh - 5.75rem)':height.value+'px')
const reserve=computed(()=>(dock.value==='open'?Number(height.value):bar)+24+'px')
function resize(e){
 dock.value='open'
 const move=ev=>{height.value=String(Math.round(Math.min(innerHeight-180,Math.max(160,innerHeight-ev.clientY-12))))}
 const up=()=>{removeEventListener('pointermove',move);removeEventListener('pointerup',up);document.body.style.userSelect=''}
 document.body.style.userSelect='none'
 addEventListener('pointermove',move);addEventListener('pointerup',up)
}
const choices=computed(()=>list('definition',resources.definition.seed).filter(r=>r.values[6]==='已发布'&&r.values[0].includes(keyword.value)).map(r=>r.values[0]))
</script>
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 space-y-4" :style="{paddingBottom:reserve}">
      <section id="page-head" class="page-head flex flex-col xl:flex-row xl:items-center gap-4 xl:justify-between">
        <div class="flex items-center gap-4 min-w-0">
          <div class="min-w-0">
            <div class="flex items-center gap-2">
              <h1 class="text-xl font-semibold text-slate-900 truncate">门店支付金额 · 近 30 日</h1>
              <i aria-hidden="true" class="fa-regular fa-pen-to-square text-slate-400 text-sm"></i>
            </div>
            <div class="text-[11px] text-slate-500 mt-0.5 truncate">已保存 10 分钟前 · 所有者 林晓 · 共享范围：销售数据组（仅共享定义）</div>
          </div>
        </div>
        <div class="flex flex-wrap xl:flex-nowrap items-center gap-2 shrink-0">
          <div id="mode-switch" class="flex p-1 rounded-2xl bg-white shadow-sm text-sm">
            <button class="mode px-3 h-9 rounded-xl text-slate-500"><i aria-hidden="true" class="fa-solid fa-terminal mr-1.5 text-xs"></i>SQL 模式</button>
            <button class="mode px-3 h-9 rounded-xl text-slate-500"><i aria-hidden="true" class="fa-solid fa-table-cells mr-1.5 text-xs"></i>模型模式</button>
<span class="primary">标签模式</span>
          </div>
<button class="minor">保存方案</button>
          <button class="h-10 px-4 rounded-2xl bg-brand-50 text-brand-600 text-sm font-medium"><i aria-hidden="true" class="fa-solid fa-recycle mr-2"></i>成果复用<i aria-hidden="true" class="fa-solid fa-chevron-down text-[10px] ml-2"></i></button>

        </div>
      </section>
      <div id="layout" class="grid grid-cols-1 gap-4" :class="picker==='open'?'lg:grid-cols-[260px_minmax(0,1fr)]':'lg:grid-cols-[44px_minmax(0,1fr)]'">
        <button v-if="picker!=='open'" id="picker" type="button" class="self-start flex lg:flex-col items-center gap-2 rounded-card bg-white shadow-sm ring-1 ring-slate-900/5 px-3 py-3 text-sm text-slate-600 hover:text-brand-600" title="展开已发布指标" aria-label="展开已发布指标" :aria-expanded="false" @click.stop="picker='open'">
          <i aria-hidden="true" class="fa-solid fa-angles-right text-xs"></i><span class="flex lg:flex-col items-center lg:leading-[1.35]"><span v-for="c in '已发布指标'" :key="c">{{c}}</span></span><span class="pill">{{ui.metrics.length}}</span>
        </button>
        <aside v-else id="picker" class="bg-white rounded-card shadow-sm ring-1 ring-slate-900/5 p-4 self-start">
<div class="flex items-center justify-between"><h2 class="font-semibold">已发布指标</h2><button type="button" class="grid place-items-center w-7 h-7 rounded-md text-slate-400 hover:bg-slate-100 hover:text-slate-700" title="收起指标面板" aria-label="收起指标面板" :aria-expanded="true" @click.stop="picker='closed'"><i aria-hidden="true" class="fa-solid fa-angles-left text-xs"></i></button></div><input v-model="keyword" type="search" class="field" placeholder="搜索已发布指标"><div class="flex flex-wrap gap-2"><label class="control" v-for="x in choices" :key="x"><input type="checkbox" v-model="ui.metrics" :value="x"> {{x}}</label></div><p v-if="!choices.length">暂无匹配指标</p>

        </aside>
        <div id="content" class="min-w-0 space-y-4">
          <section id="builder" class="bg-white rounded-card shadow-sm shadow-slate-900/[0.04] p-5 space-y-4">
            <div class="grid grid-cols-1 md:grid-cols-[88px_minmax(0,1fr)] gap-2 md:gap-4 items-start">
              <div class="text-xs font-medium text-slate-500 pt-2">输出指标</div>
              <div class="flex flex-wrap gap-2">
<button v-for="(m,i) in ui.metrics" :key="m" class="minor" @click.stop="ui.metrics.splice(i,1)">{{m}} ×</button><a class="pill" href="#/definition">管理指标</a>

              </div>
              <div class="text-xs font-medium text-slate-500 pt-2">分组维度</div>
              <div class="flex flex-wrap gap-2">
                <span class="inline-flex items-center gap-2 h-9 px-3 rounded-xl bg-aqua-50 text-sm text-slate-800"><i aria-hidden="true" class="fa-solid fa-store text-[11px] text-aqua-500"></i>门店</span>
                <span class="inline-flex items-center gap-2 h-9 px-3 rounded-xl bg-aqua-50 text-sm text-slate-800"><i aria-hidden="true" class="fa-regular fa-calendar text-[11px] text-aqua-500"></i>支付日期 · 按日</span>
              </div>
              <div class="text-xs font-medium text-slate-500 pt-2">时间范围</div>
              <div class="flex flex-wrap items-center gap-2">
                <span class="inline-flex items-center gap-2 h-9 px-3 rounded-xl bg-canvas/70 text-sm text-slate-700 font-mono"><i aria-hidden="true" class="fa-regular fa-calendar text-slate-400"></i>2025-05-19 ~ 2025-06-17</span>
                <span class="text-xs px-2.5 py-1 rounded-full bg-brand-500 text-white">近 30 日</span>
                <span class="text-xs px-2.5 py-1 rounded-full bg-canvas/70 text-slate-600">本月</span>
                <span class="text-xs px-2.5 py-1 rounded-full bg-canvas/70 text-slate-600">上季度</span>
              </div>
              <div class="text-xs font-medium text-slate-500 pt-2">筛选条件</div>
<Conditions/>

            </div>
            <div class="flex flex-col md:flex-row md:items-center gap-3 md:justify-between pt-1">
              <div class="text-xs text-slate-500"><i aria-hidden="true" class="fa-solid fa-circle-info text-slate-400 mr-1"></i>已发布指标沿用原口径，按门店 × 支付日期聚合，避免重复聚合</div>
              <div class="flex gap-2">
                <button class="h-10 px-4 rounded-2xl bg-canvas/70 text-sm text-slate-600">查看生成 SQL</button>
                <button class="h-10 px-5 rounded-2xl bg-brand-500 hover:bg-brand-600 text-white text-sm font-semibold shadow-sm shadow-brand-500/30"><i aria-hidden="true" class="fa-solid fa-play mr-2"></i>运行查询</button>
              </div>
            </div>
          </section>
          <section v-if="pending" id="permission-banner" class="rounded-card bg-amber-50 border border-amber-200 px-5 py-4 flex flex-col md:flex-row md:items-center gap-3">
            <span class="w-10 h-10 rounded-2xl bg-amber-400 text-white flex items-center justify-center shrink-0"><i aria-hidden="true" class="fa-solid fa-hourglass-half"></i></span>
            <div class="flex-1 text-sm">
              <div class="font-semibold text-amber-900">「支付金额合计」F2 查询权限审批中 · 当前节点：数据负责人 王振宇</div>
              <div class="text-xs text-amber-800/80 mt-0.5">该列及依赖它的「客单价」暂不返回结果。门店与日期条件已保留，获批后从通知返回即可重跑；已获权的「支付人数」可继续使用。</div>
            </div>
            <div class="flex gap-2 shrink-0">
              <button class="h-9 px-3 rounded-xl bg-white text-xs text-amber-800 font-medium">查看申请</button>
              <button class="minor" @click.stop="cancel.showModal()">撤回</button>
              <dialog class="panel" ref="cancel" @click.stop><p class="mb-4">确认撤回支付金额合计的查询申请？</p><button class="minor" @click="cancel.close()">取消</button> <button class="primary" @click="cancel.close();ui.save({...pending,status:'已撤回'})">确认撤回</button></dialog>
            </div>
          </section>
          <section id="result" class="dock fixed z-10 flex flex-col rounded-card bg-white shadow-[0_-6px_24px_-8px_rgba(15,23,41,.18)] ring-1 ring-slate-900/5" :style="{height:dockHeight}" aria-label="查询结果窗口">
            <div v-if="dock!=='min'" class="absolute -top-1.5 inset-x-6 h-3 cursor-row-resize group" title="拖动调整高度" @pointerdown.prevent="resize"><div class="mx-auto mt-1 h-1 w-10 rounded-full bg-slate-200 group-hover:bg-brand-300"></div></div>
            <div class="flex shrink-0 items-center gap-2 sm:gap-3 h-11 px-3 sm:px-4 border-b border-slate-100 whitespace-nowrap">
              <h2 class="font-semibold text-slate-900">查询结果</h2>
              <span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700"><i aria-hidden="true" class="fa-solid fa-circle-check mr-1"></i>成功</span>
              <div class="hidden md:flex gap-x-4 text-xs text-slate-500 overflow-hidden">
                <span>1,284 行</span><span>数据截至 06-17</span><span>耗时 1.6s</span><span class="text-violet-600"><i aria-hidden="true" class="fa-solid fa-eye-slash mr-1"></i>1 列按策略脱敏</span>
              </div>
              <div class="ml-auto flex items-center gap-1.5 sm:gap-2">
                <div class="hidden sm:flex p-0.5 rounded-lg bg-slate-100 text-xs"><span class="px-2.5 h-7 grid place-items-center rounded-md bg-white shadow-sm text-brand-600 font-medium">表格</span><button class="px-2.5 h-7 rounded-md text-slate-500"><i aria-hidden="true" class="fa-solid fa-chart-column mr-1"></i>图表</button></div>
                <button class="hidden lg:inline-flex minor !py-1.5 !text-xs"><i aria-hidden="true" class="fa-solid fa-plug"></i>转为 API 草稿</button>
                <button class="inline-flex items-center gap-1.5 rounded-lg bg-coral-500 hover:bg-coral-400 px-3 py-1.5 text-xs font-medium text-white"><i aria-hidden="true" class="fa-solid fa-file-export"></i><span class="hidden sm:inline">申请导出 Excel / CSV</span></button>
                <span class="mx-0.5 sm:mx-1 h-5 w-px bg-slate-200"></span>
                <button type="button" class="grid place-items-center w-7 h-7 rounded-md text-slate-400 hover:bg-slate-100 hover:text-slate-700" :title="dock==='min'?'展开结果窗口':'收起结果窗口'" :aria-label="dock==='min'?'展开结果窗口':'收起结果窗口'" @click.stop="dock=dock==='min'?'open':'min'"><i aria-hidden="true" class="fa-solid text-xs" :class="dock==='min'?'fa-chevron-up':'fa-chevron-down'"></i></button>
                <button type="button" class="grid place-items-center w-7 h-7 rounded-md text-slate-400 hover:bg-slate-100 hover:text-slate-700" :title="dock==='max'?'还原结果窗口':'最大化结果窗口'" :aria-label="dock==='max'?'还原结果窗口':'最大化结果窗口'" @click.stop="dock=dock==='max'?'open':'max'"><i aria-hidden="true" class="fa-solid text-xs" :class="dock==='max'?'fa-down-left-and-up-right-to-center':'fa-up-right-and-down-left-from-center'"></i></button>
              </div>
            </div>
            <div v-show="dock!=='min'" class="min-h-0 flex-1 overflow-auto">
              <table class="w-full text-sm min-w-[760px]">
                <thead class="sticky top-0 z-[1]">
                  <tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100">
                    <th class="font-medium px-5 py-2.5">门店</th>
                    <th class="font-medium px-3 py-2.5">支付日期 <i aria-hidden="true" class="fa-solid fa-arrow-down-short-wide text-[10px] ml-1 text-brand-500"></i></th>
                    <th class="font-medium px-3 py-2.5">店长手机号</th>
                    <th class="font-medium px-3 py-2.5 text-right">支付人数</th>
                    <th class="font-medium px-3 py-2.5 text-right bg-amber-50"><i aria-hidden="true" class="fa-solid fa-lock text-[10px] text-amber-600 mr-1"></i>支付金额合计</th>
                    <th class="font-medium px-5 py-2.5 text-right bg-amber-50"><i aria-hidden="true" class="fa-solid fa-lock text-[10px] text-amber-600 mr-1"></i>客单价</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-slate-100 font-mono text-[13px]">
                  <tr><td class="px-5 py-2.5 font-sans text-slate-800">上海 · 南京西路旗舰店</td><td class="px-3 py-2.5 text-slate-600">2025-06-17</td><td class="px-3 py-2.5 text-violet-600">139****2218</td><td class="px-3 py-2.5 text-right text-slate-800">2,416</td><td class="px-3 py-2.5 text-right bg-amber-50/40 text-amber-700/70 font-sans text-xs"><i aria-hidden="true" class="fa-solid fa-lock text-[9px] mr-1"></i>待授权</td><td class="px-5 py-2.5 text-right bg-amber-50/40 text-amber-700/70 font-sans text-xs"><i aria-hidden="true" class="fa-solid fa-lock text-[9px] mr-1"></i>待授权</td></tr>
                  <tr><td class="px-5 py-2.5 font-sans text-slate-800">杭州 · 湖滨银泰店</td><td class="px-3 py-2.5 text-slate-600">2025-06-17</td><td class="px-3 py-2.5 text-violet-600">136****0571</td><td class="px-3 py-2.5 text-right text-slate-800">1,982</td><td class="px-3 py-2.5 text-right bg-amber-50/40 text-amber-700/70 font-sans text-xs"><i aria-hidden="true" class="fa-solid fa-lock text-[9px] mr-1"></i>待授权</td><td class="px-5 py-2.5 text-right bg-amber-50/40 text-amber-700/70 font-sans text-xs"><i aria-hidden="true" class="fa-solid fa-lock text-[9px] mr-1"></i>待授权</td></tr>
                  <tr><td class="px-5 py-2.5 font-sans text-slate-800">苏州 · 观前街店</td><td class="px-3 py-2.5 text-slate-600">2025-06-17</td><td class="px-3 py-2.5 text-violet-600">158****3306</td><td class="px-3 py-2.5 text-right text-slate-800">1,307</td><td class="px-3 py-2.5 text-right bg-amber-50/40 text-amber-700/70 font-sans text-xs"><i aria-hidden="true" class="fa-solid fa-lock text-[9px] mr-1"></i>待授权</td><td class="px-5 py-2.5 text-right bg-amber-50/40 text-amber-700/70 font-sans text-xs"><i aria-hidden="true" class="fa-solid fa-lock text-[9px] mr-1"></i>待授权</td></tr>
                  <tr><td class="px-5 py-2.5 font-sans text-slate-800">上海 · 徐家汇社区店</td><td class="px-3 py-2.5 text-slate-600">2025-06-17</td><td class="px-3 py-2.5 text-violet-600">137****9024</td><td class="px-3 py-2.5 text-right text-slate-800">864</td><td class="px-3 py-2.5 text-right bg-amber-50/40 text-amber-700/70 font-sans text-xs"><i aria-hidden="true" class="fa-solid fa-lock text-[9px] mr-1"></i>待授权</td><td class="px-5 py-2.5 text-right bg-amber-50/40 text-amber-700/70 font-sans text-xs"><i aria-hidden="true" class="fa-solid fa-lock text-[9px] mr-1"></i>待授权</td></tr>
                  <tr><td class="px-5 py-2.5 font-sans text-slate-800">南京 · 新街口店</td><td class="px-3 py-2.5 text-slate-600">2025-06-16</td><td class="px-3 py-2.5 text-violet-600">135****7781</td><td class="px-3 py-2.5 text-right text-slate-800">1,745</td><td class="px-3 py-2.5 text-right bg-amber-50/40 text-amber-700/70 font-sans text-xs"><i aria-hidden="true" class="fa-solid fa-lock text-[9px] mr-1"></i>待授权</td><td class="px-5 py-2.5 text-right bg-amber-50/40 text-amber-700/70 font-sans text-xs"><i aria-hidden="true" class="fa-solid fa-lock text-[9px] mr-1"></i>待授权</td></tr>
                </tbody>
              </table>
              <div class="px-5 py-3 text-xs text-slate-500 border-t border-slate-100"><i aria-hidden="true" class="fa-solid fa-shield-halved text-rose-400 mr-1"></i>所有等级的数据导出均须审批（含 F1）；批准导出不自动解除字段脱敏。</div>
            </div>
          </section>
        </div>
      </div>
    </main>
</template>
