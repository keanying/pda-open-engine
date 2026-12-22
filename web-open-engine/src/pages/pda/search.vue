<!--
[INPUT]: UX Pilot 的统一搜索设计和工作区交互。
[OUTPUT]: 沿用顶部搜索词，在结果页筛选类型和数据域；横幅说明收进提示图标。
[POS]: PDA 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import { ui } from "../../store/workspace.js"
import SearchResults from "../../components/business/SearchResults.vue"
</script>
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 space-y-4">
      <section id="search-hero" class="relative rounded-card bg-brand-500 px-6 sm:px-8 py-5 text-white">
        <div aria-hidden="true" class="pointer-events-none absolute inset-0 overflow-hidden rounded-card"><div class="absolute -right-12 -bottom-28 w-72 h-72 rounded-full border-[30px] border-white/10"></div></div>
        <div id="type-tabs" class="relative flex flex-wrap items-center gap-2 text-sm">
          <button class="px-4 py-2 rounded-xl text-sm" :class="ui.type==='全部'?'bg-white text-brand-600':'text-white'" @click.stop="ui.type='全部'">全部</button>
          <button class="px-4 py-2 rounded-xl text-sm" :class="ui.type==='标签'?'bg-white text-brand-600':'text-white'" @click.stop="ui.type='标签'">标签</button>
          <button class="px-4 py-2 rounded-xl text-sm" :class="ui.type==='模型'?'bg-white text-brand-600':'text-white'" @click.stop="ui.type='模型'">模型</button>
          <button class="px-4 py-2 rounded-xl text-sm" :class="ui.type==='字段'?'bg-white text-brand-600':'text-white'" @click.stop="ui.type='字段'">字段</button>
          <button class="px-4 py-2 rounded-xl text-sm" :class="ui.type==='API'?'bg-white text-brand-600':'text-white'" @click.stop="ui.type='API'">API</button>
          <span class="h-9 px-4 rounded-xl border border-white/20 text-white/50 flex items-center cursor-not-allowed">知识 <span class="ml-2 text-10">PDK 启用后</span></span>
          <InfoTip class="info-tip-light ml-1" text="统一搜索 · 按名称、编码和说明搜索模型、字段、标签与 API"/>
        </div>
      </section>
      <div id="layout" class="grid grid-cols-1 lg:grid-cols-[240px_minmax(0,1fr)] gap-4">
        <aside id="filters" v-fill class="fill-panel bg-white rounded-card shadow-sm ring-1 ring-slate-900/5 p-5 self-start space-y-4 text-sm">
          <div class="flex items-center justify-between"><h2 class="font-semibold text-slate-900">筛选</h2><button class="text-xs text-brand-600">重置</button></div>
          <div>
            <div class="text-xs font-medium text-slate-500 mb-2.5">所属域</div>
            <label class="flex items-center gap-2 py-1.5"><input type="checkbox" v-model="ui.domains" value="订单数据域">销售 › 订单数据域</label>
            <label class="flex items-center gap-2 py-1.5"><input type="checkbox" v-model="ui.domains" value="支付数据域">销售 › 支付数据域</label>
            <label class="flex items-center gap-2 py-1.5"><input type="checkbox" v-model="ui.domains" value="会员行为域">会员 › 会员行为域</label>
          </div>
          <div>
            <div class="text-xs font-medium text-slate-500 mb-2.5">安全等级</div>
            <div class="grid grid-cols-4 gap-1.5">
              <button class="h-8 rounded-lg bg-emerald-100 text-emerald-700 text-xs font-semibold" :class="{'ring-2 ring-brand-500':ui.level==='F1'}">F1</button>
              <button class="h-8 rounded-lg bg-sky-100 text-sky-700 text-xs font-semibold " :class="{'ring-2 ring-brand-500':ui.level==='F2'}">F2</button>
              <button class="h-8 rounded-lg bg-amber-100 text-amber-700 text-xs font-semibold" :class="{'ring-2 ring-brand-500':ui.level==='F3'}">F3</button>
              <button class="h-8 rounded-lg bg-rose-100 text-rose-700 text-xs font-semibold" :class="{'ring-2 ring-brand-500':ui.level==='F4'}">F4</button>
            </div>
          </div>
          <div>
            <div class="text-xs font-medium text-slate-500 mb-2.5">权限状态</div>
            <label class="flex items-center gap-2 py-1.5"><input type="radio" v-model="ui.access" value="全部">全部</label>
            <label class="flex items-center gap-2 py-1.5"><input type="radio" v-model="ui.access" value="可直接使用">可直接使用</label>
            <label class="flex items-center gap-2 py-1.5"><input type="radio" v-model="ui.access" value="需申请">需申请</label>
            <label class="flex items-center gap-2 py-1.5"><input type="radio" v-model="ui.access" value="审批中">审批中</label>
          </div>
          <div>
            <div class="text-xs font-medium text-slate-500 mb-2.5">负责人</div>
            <input v-model="ui.owner" class="field" placeholder="输入姓名">
          </div>
          <div class="p-3 rounded-2xl bg-canvas/50 text-11 text-slate-500 leading-relaxed"><i aria-hidden="true" class="fa-solid fa-shield-halved mr-1 text-rose-400"></i>无发现权限的受限资产不会出现在结果中。</div>
        </aside>
        <SearchResults />
      </div>
    </main>
</template>
