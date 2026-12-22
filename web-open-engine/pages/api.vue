<!--
[INPUT]: UX Pilot 的数据服务设计和工作区交互。
[OUTPUT]: 数据服务页面。
[POS]: PDD 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ui} from '../workspace'
</script>
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <section id="page-head" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] px-6 py-5">
        <div class="flex flex-col xl:flex-row xl:items-center gap-4 xl:justify-between">
          <div class="flex items-center gap-4 min-w-0">
            <span class="w-12 h-12 rounded-2xl bg-[#5A8DF0] text-white flex items-center justify-center shadow-md shadow-blue-400/30 shrink-0"><i aria-hidden="true" class="fa-solid fa-plug text-lg"></i></span>
            <div class="min-w-0">
              <div class="text-xs text-slate-400">PDD 数据服务 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> API 目录 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 创建 API</div>
              <div class="flex flex-wrap items-center gap-2 mt-0.5">
                <h1 class="text-xl font-semibold text-slate-900">门店销售汇总接口</h1>
                <span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100 text-slate-600">草稿 · v0.3</span>
                <span class="text-[11px] px-2 py-0.5 rounded-full bg-aqua-50 text-aqua-500"><i aria-hidden="true" class="fa-solid fa-link mr-1"></i>来源：PDQ 查询方案「门店支付金额」</span>
              </div>
              <div class="text-[11px] text-slate-500 mt-0.5">复制查询定义生成草稿，保留来源引用，不复制结果或个人权限 · 引用标签：支付金额合计 v3、支付人数 v2</div>
            </div>
          </div>
          <div class="flex gap-2 shrink-0">
            <button class="h-10 px-4 rounded-2xl bg-canvas/70 text-sm text-slate-700"><i aria-hidden="true" class="fa-regular fa-floppy-disk mr-2 text-slate-400"></i>保存草稿</button>
            <button class="h-10 px-4 rounded-2xl bg-brand-500 hover:bg-brand-600 text-white text-sm font-medium shadow-sm shadow-brand-500/30">下一步：返回配置<i aria-hidden="true" class="fa-solid fa-arrow-right ml-2"></i></button>
          </div>
        </div>
        <div id="stepper" class="mt-5 grid grid-cols-3 md:grid-cols-6 gap-2">
 <a v-for="(text,key,index) in {endpoints:'选择来源',request:'请求配置',api:'参数编排',response:'返回配置',debug:'接口调试',release:'发布'}" :key="key" :href="'#/'+key" class="px-3 py-2 text-sm rounded-xl text-center" :class="key==='api'?'bg-brand-500 text-white':'bg-canvas/60 hover:bg-brand-50'">{{index+1}}　{{text}}</a>
</div>
      </section>
      <div id="layout" class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_340px] gap-5">
        <div id="left-col" class="min-w-0 space-y-5">
          <section id="request-summary" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
            <div class="flex flex-wrap items-center gap-3">
              <span class="h-9 px-3 rounded-xl bg-coral-500 text-white text-xs font-bold font-mono flex items-center">{{ui.method}}</span>
              <div class="flex-1 min-w-[220px] h-9 px-3 rounded-xl bg-canvas/60 font-mono text-sm text-slate-700 flex items-center truncate">/api/v1/sales/store-summary</div>
              <span class="text-[11px] px-2.5 py-1 rounded-full bg-emerald-50 text-emerald-700"><i aria-hidden="true" class="fa-solid fa-network-wired mr-1"></i>内网服务</span>
              <span class="text-[11px] px-2.5 py-1 rounded-full bg-slate-100 text-slate-600">application/json</span>
              <span class="text-[11px] px-2.5 py-1 rounded-full bg-rose-50 text-rose-600"><i aria-hidden="true" class="fa-solid fa-key mr-1"></i>应用凭证认证</span>
            </div>
          </section>
          <section id="params" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] overflow-hidden">
            <div class="flex flex-wrap items-center justify-between gap-3 px-5 pt-5 pb-4">
              <div>
                <h2 class="font-semibold text-slate-900">参数编排</h2>
                <p class="text-xs text-slate-500 mt-0.5">把外部参数映射到指标筛选项与模型条件；固定口径不可由调用方修改</p>
              </div>
              <button class="h-9 px-3 rounded-xl bg-brand-50 text-brand-600 text-xs font-medium"><i aria-hidden="true" class="fa-solid fa-plus mr-1"></i>添加参数</button>
            </div>
            <div class="overflow-x-auto">
              <table class="w-full text-sm min-w-[660px]">
                <thead>
                  <tr class="text-left text-xs text-slate-500 bg-slate-50 border-y border-slate-100 whitespace-nowrap">
                    <th class="font-medium px-5 py-2.5">参数名</th>
                    <th class="font-medium px-3 py-2.5">位置</th>
                    <th class="font-medium px-3 py-2.5">类型</th>
                    <th class="font-medium px-3 py-2.5">必填</th>
                    <th class="font-medium px-3 py-2.5">默认 / 校验</th>
                    <th class="font-medium px-5 py-2.5">映射到</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-slate-100">
                  <tr id="p-storeIds">
                    <td class="px-5 py-3"><div class="font-mono text-[13px] font-medium text-slate-800">storeIds</div><div class="text-[11px] text-slate-400">门店列表</div></td>
                    <td class="px-3 py-3 text-xs text-slate-600">Body</td>
                    <td class="px-3 py-3"><span class="font-mono text-[11px] px-1.5 py-0.5 rounded bg-violet-50 text-violet-700">array&lt;string&gt;</span></td>
                    <td class="px-3 py-3"><span class="w-5 h-5 rounded-md bg-brand-500 text-white inline-flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-check text-[9px]"></i></span></td>
                    <td class="px-3 py-3 text-xs text-slate-600">1 ~ 200 项</td>
                    <td class="px-5 py-3 whitespace-nowrap"><span class="font-mono text-[11px] px-2 py-1 rounded-lg bg-aqua-50 text-aqua-500">store_id</span><span class="mx-1.5 font-mono text-[11px] text-slate-400">IN</span></td>
                  </tr>
                  <tr id="p-dateRange" class="bg-brand-50/50">
                    <td class="px-5 py-3"><div class="font-mono text-[13px] font-medium text-slate-800"><i aria-hidden="true" class="fa-solid fa-chevron-down text-[9px] text-brand-500 mr-1"></i>dateRange</div><div class="text-[11px] text-slate-400">起止日期</div></td>
                    <td class="px-3 py-3 text-xs text-slate-600">Body</td>
                    <td class="px-3 py-3"><span class="font-mono text-[11px] px-1.5 py-0.5 rounded bg-violet-50 text-violet-700">object</span></td>
                    <td class="px-3 py-3"><span class="w-5 h-5 rounded-md bg-brand-500 text-white inline-flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-check text-[9px]"></i></span></td>
                    <td class="px-3 py-3 text-xs text-slate-600">跨度 ≤ 92 天</td>
                    <td class="px-5 py-3 whitespace-nowrap"><span class="font-mono text-[11px] px-2 py-1 rounded-lg bg-aqua-50 text-aqua-500">pay_time</span><span class="mx-1.5 font-mono text-[11px] text-slate-400">BETWEEN</span></td>
                  </tr>
                  <tr class="bg-brand-50/30">
                    <td class="pl-11 pr-5 py-2.5"><span class="font-mono text-xs text-slate-700">└ start</span></td>
                    <td class="px-3 py-2.5 text-xs text-slate-400">—</td>
                    <td class="px-3 py-2.5"><span class="font-mono text-[11px] px-1.5 py-0.5 rounded bg-slate-100 text-slate-600">date</span></td>
                    <td class="px-3 py-2.5"><span class="w-5 h-5 rounded-md bg-brand-500 text-white inline-flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-check text-[9px]"></i></span></td>
                    <td class="px-3 py-2.5 text-xs font-mono text-slate-500">yyyy-MM-dd</td>
                    <td class="px-5 py-2.5 text-xs text-slate-400">≥ start</td>
                  </tr>
                  <tr class="bg-brand-50/30">
                    <td class="pl-11 pr-5 py-2.5"><span class="font-mono text-xs text-slate-700">└ end</span></td>
                    <td class="px-3 py-2.5 text-xs text-slate-400">—</td>
                    <td class="px-3 py-2.5"><span class="font-mono text-[11px] px-1.5 py-0.5 rounded bg-slate-100 text-slate-600">date</span></td>
                    <td class="px-3 py-2.5"><span class="w-5 h-5 rounded-md bg-brand-500 text-white inline-flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-check text-[9px]"></i></span></td>
                    <td class="px-3 py-2.5 text-xs font-mono text-slate-500">≤ 昨天</td>
                    <td class="px-5 py-2.5 text-xs text-slate-400">≤ end</td>
                  </tr>
                  <tr id="p-groupBy">
                    <td class="px-5 py-3"><div class="font-mono text-[13px] font-medium text-slate-800">groupBy</div><div class="text-[11px] text-slate-400">汇总粒度</div></td>
                    <td class="px-3 py-3 text-xs text-slate-600">Body</td>
                    <td class="px-3 py-3"><span class="font-mono text-[11px] px-1.5 py-0.5 rounded bg-violet-50 text-violet-700">enum</span></td>
                    <td class="px-3 py-3"><span class="w-5 h-5 rounded-md border border-slate-300 inline-block"></span></td>
                    <td class="px-3 py-3 text-xs text-slate-600">默认 <span class="font-mono">store</span></td>
                    <td class="px-5 py-3 text-xs text-slate-600">分组维度</td>
                  </tr>
                  <tr id="p-page">
                    <td class="px-5 py-3"><div class="font-mono text-[13px] font-medium text-slate-800 whitespace-nowrap">pageNo/Size</div><div class="text-[11px] text-slate-400">分页</div></td>
                    <td class="px-3 py-3 text-xs text-slate-600">Query</td>
                    <td class="px-3 py-3"><span class="font-mono text-[11px] px-1.5 py-0.5 rounded bg-violet-50 text-violet-700">int</span></td>
                    <td class="px-3 py-3"><span class="w-5 h-5 rounded-md border border-slate-300 inline-block"></span></td>
                    <td class="px-3 py-3 text-xs text-slate-600"><span class="font-mono">1 / 100</span> · size ≤ 500</td>
                    <td class="px-5 py-3 text-xs text-slate-600">分页</td>
                  </tr>
                  <tr id="p-fixed" class="bg-slate-50">
                    <td class="px-5 py-3"><div class="font-mono text-[13px] font-medium text-slate-500"><i aria-hidden="true" class="fa-solid fa-lock text-[10px] mr-1"></i>pay_status</div><div class="text-[11px] text-slate-400">固定条件</div></td>
                    <td class="px-3 py-3 text-xs text-slate-400">—</td>
                    <td class="px-3 py-3"><span class="font-mono text-[11px] px-1.5 py-0.5 rounded bg-slate-200 text-slate-600">const</span></td>
                    <td class="px-3 py-3 text-xs text-slate-400">—</td>
                    <td class="px-3 py-3 text-xs font-mono text-slate-600">= 'SUCCESS'</td>
                    <td class="px-5 py-3 text-xs text-slate-500">指标固定口径，调用方不可修改</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </section>
          <section id="return-fields" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5">
            <div class="flex items-center justify-between mb-4">
              <div>
                <h2 class="font-semibold text-slate-900">返回字段预览</h2>
                <p class="text-xs text-slate-500 mt-0.5">下一步可调整别名、排序与错误响应</p>
              </div>
              <span class="text-[11px] text-slate-400">4 个字段</span>
            </div>
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div class="p-3.5 rounded-2xl bg-canvas/50 flex items-center gap-3"><span class="w-9 h-9 rounded-xl bg-white text-slate-500 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-store text-xs"></i></span><div class="min-w-0"><div class="font-mono text-[13px] text-slate-800">storeId</div><div class="text-[11px] text-slate-500">门店编号 · string</div></div></div>
              <div class="p-3.5 rounded-2xl bg-canvas/50 flex items-center gap-3"><span class="w-9 h-9 rounded-xl bg-white text-slate-500 flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-font text-xs"></i></span><div class="min-w-0"><div class="font-mono text-[13px] text-slate-800">storeName</div><div class="text-[11px] text-slate-500">门店名称 · string</div></div></div>
              <div class="p-3.5 rounded-2xl bg-canvas/50 flex items-center gap-3"><span class="w-9 h-9 rounded-xl bg-brand-500 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-tag text-xs"></i></span><div class="min-w-0 flex-1"><div class="font-mono text-[13px] text-slate-800">payAmount</div><div class="text-[11px] text-slate-500">支付金额合计 v3 · decimal · 元</div></div><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span></div>
              <div class="p-3.5 rounded-2xl bg-canvas/50 flex items-center gap-3"><span class="w-9 h-9 rounded-xl bg-brand-500 text-white flex items-center justify-center"><i aria-hidden="true" class="fa-solid fa-tag text-xs"></i></span><div class="min-w-0 flex-1"><div class="font-mono text-[13px] text-slate-800">payUsers</div><div class="text-[11px] text-slate-500">支付人数 v2 · int · 人</div></div><span class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-sky-100 text-sky-700">F2</span></div>
            </div>
          </section>
        </div>
        <aside id="debug" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-5 self-start space-y-4">
          <div class="flex items-center justify-between">
            <h2 class="font-semibold text-slate-900">接口调试</h2>
            <span class="text-[11px] text-slate-400">开发者身份</span>
          </div>
          <div>
            <div class="flex items-center justify-between mb-1.5"><span class="text-xs font-medium text-slate-500">请求体</span><button class="text-[11px] text-brand-600">生成示例</button></div>
<pre class="text-[11.5px] leading-relaxed font-mono bg-slate-900 text-slate-100 rounded-2xl p-4 overflow-x-auto">{
  <span class="text-brand-200">"storeIds"</span>: [<span class="text-amber-300">"SH001"</span>, <span class="text-amber-300">"HZ014"</span>],
  <span class="text-brand-200">"dateRange"</span>: {
    <span class="text-brand-200">"start"</span>: <span class="text-amber-300">"2025-05-19"</span>,
    <span class="text-brand-200">"end"</span>: <span class="text-amber-300">"2025-06-17"</span>
  },
  <span class="text-brand-200">"groupBy"</span>: <span class="text-amber-300">"store"</span>
}</pre>
          </div>
          <button class="w-full h-11 rounded-2xl bg-brand-500 hover:bg-brand-600 text-white text-sm font-semibold shadow-sm shadow-brand-500/30"><i aria-hidden="true" class="fa-solid fa-paper-plane mr-2"></i>发送测试请求</button>
          <div>
            <div class="flex items-center gap-2 mb-1.5">
              <span class="text-xs font-medium text-slate-500">响应</span>
              <span class="text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700 font-mono">200 OK</span>
              <span class="text-[11px] text-slate-400 font-mono">182 ms</span>
              <span class="ml-auto text-[10px] text-slate-400 font-mono">req-7f3a91c2</span>
            </div>
<pre class="text-[11.5px] leading-relaxed font-mono bg-canvas/60 text-slate-700 rounded-2xl p-4 overflow-x-auto">{
  <span class="text-brand-600">"total"</span>: 2,
  <span class="text-brand-600">"data"</span>: [{
    <span class="text-brand-600">"storeId"</span>: <span class="text-emerald-700">"SH001"</span>,
    <span class="text-brand-600">"storeName"</span>: <span class="text-emerald-700">"南京西路旗舰店"</span>,
    <span class="text-brand-600">"payAmount"</span>: 3862140.50,
    <span class="text-brand-600">"payUsers"</span>: 61204
  }, …]
}</pre>
          </div>
          <div id="checks" class="space-y-2">
            <div class="text-xs font-medium text-slate-500">校验结果</div>
            <div class="flex items-start gap-2 text-xs"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500 mt-0.5"></i><span class="text-slate-600">参数类型与范围校验通过</span></div>
            <div class="flex items-start gap-2 text-xs"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500 mt-0.5"></i><span class="text-slate-600">与 PDQ 方案同快照结果一致（门店汇总金额）</span></div>
            <div class="flex items-start gap-2 text-xs"><i aria-hidden="true" class="fa-solid fa-triangle-exclamation text-amber-500 mt-0.5"></i><span class="text-slate-600">payAmount 为 F2 字段：订阅应用需经 PDS 单独获得调用授权，开发者可调试不代表应用可获取</span></div>
          </div>
          <div class="p-3.5 rounded-2xl bg-brand-50 text-xs text-brand-700 leading-relaxed">
            <i aria-hidden="true" class="fa-solid fa-route mr-1"></i>发布后订阅应用凭有效凭证调用；无权访问的门店不会出现在返回结果中。
          </div>
        </aside>
      </div>
    </main>
</template>
