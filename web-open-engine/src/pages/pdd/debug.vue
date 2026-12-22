<!--
[INPUT]: Vue 响应式状态与接口调试设计和工作区交互。
[OUTPUT]: 创建流程第 5 步「接口调试」：调用身份、请求与响应、耗时、权限脱敏对比和校验历史。
[POS]: PDD 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed} from 'vue'
import {ui} from '../../store/workspace'
import ApiSteps from '../../components/business/ApiSteps.vue'
const identity=ref('开发者'),tab=ref('响应体'),response=ref(null),error=ref('')
const input=ref(JSON.stringify({storeIds:['SH001','HZ014'],pageSize:100},null,2))
function send(){
 error.value=''
 response.value=null
 try{
  const data=JSON.parse(input.value)
  if(!Array.isArray(data.storeIds)||!data.storeIds.length||data.storeIds.some(x=>typeof x!=='string'||!x.trim()))throw Error('请输入门店编号数组 storeIds')
  if(data.pageSize!==undefined&&(!Number.isInteger(data.pageSize)||data.pageSize<1||data.pageSize>500))throw Error('pageSize 应为 1 到 500 的整数')
  response.value=data.storeIds.slice(0,data.pageSize||100).map((storeId,i)=>({storeId,payAmount:34002+i*152,identity:identity.value}))
  tab.value='响应体'
 }catch(e){error.value=e.message}
}
</script>
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 space-y-4">
      <ApiSteps current="debug" desc="以开发者或模拟应用身份发送请求，对比权限与脱敏效果。"/>
      <section id="identity" class="bg-white rounded-card shadow-sm shadow-slate-900/[0.04] p-4 flex flex-wrap items-center gap-3">
        <span class="text-xs text-slate-500 pl-2">调用身份</span>
<div class="flex flex-wrap gap-1" @click.stop><button v-for="opt in ['开发者','模拟：运营看板应用']" :key="opt" :class="identity===opt?'primary':'minor'" @click="identity=opt">{{opt}}</button></div>
        <span class="text-xs px-3 py-1.5 rounded-full bg-emerald-50 text-emerald-700"><i aria-hidden="true" class="fa-solid fa-flask mr-1"></i>测试环境 · 内网</span>
<button class="primary ml-auto" @click.stop="send">发送</button>
      </section>
      <div class="grid grid-cols-1 xl:grid-cols-2 gap-4">
        <section id="request" class="bg-white rounded-card shadow-sm shadow-slate-900/[0.04] p-5">
<b class="pill">{{ui.method}}</b> <code>{{ui.path}}</code>
<textarea class="field font-mono" rows="10" v-model="input" aria-label="请求 JSON"></textarea><p role="alert" class="text-rose-600">{{error}}</p>

        </section>
        <section id="response" class="bg-white rounded-card shadow-sm shadow-slate-900/[0.04] p-5">
          <div class="flex flex-wrap items-center gap-2">
<div class="flex flex-wrap gap-1" @click.stop><button v-for="opt in ['响应体','响应头','耗时']" :key="opt" :class="tab===opt?'primary':'minor'" @click="tab=opt">{{opt}}</button></div>
<span v-if="response" class="pill">模拟 · 200 OK</span>
          </div>
<pre class="field whitespace-pre-wrap">{{response ? tab==='响应头'?'Content-Type: application/json':tab==='耗时'?'模拟耗时 182 ms':JSON.stringify(response,null,2):'发送后查看响应'}}</pre>

          <div class="mt-4 space-y-1.5 text-xs">
            <div class="flex items-center gap-2"><span class="w-16 text-slate-500">鉴权</span><div class="flex-1 h-2 rounded-full bg-slate-100"><div class="h-2 rounded-full bg-brand-500 w-[8%]"></div></div><span class="w-12 text-right font-mono">14ms</span></div>
            <div class="flex items-center gap-2"><span class="w-16 text-slate-500">参数校验</span><div class="flex-1 h-2 rounded-full bg-slate-100"><div class="h-2 rounded-full bg-aqua-400 w-[4%]"></div></div><span class="w-12 text-right font-mono">6ms</span></div>
            <div class="flex items-center gap-2"><span class="w-16 text-slate-500">查询</span><div class="flex-1 h-2 rounded-full bg-slate-100"><div class="h-2 rounded-full bg-[#5A8DF0] w-[82%]"></div></div><span class="w-12 text-right font-mono">150ms</span></div>
            <div class="flex items-center gap-2"><span class="w-16 text-slate-500">脱敏</span><div class="flex-1 h-2 rounded-full bg-slate-100"><div class="h-2 rounded-full bg-violet-400 w-[6%]"></div></div><span class="w-12 text-right font-mono">12ms</span></div>
          </div>
        </section>
      </div>
      <div class="grid grid-cols-1 xl:grid-cols-2 gap-4">
        <section class="bg-white rounded-card shadow-sm shadow-slate-900/[0.04] p-5">
          <h2 class="font-semibold text-slate-900">权限与脱敏效果对比</h2>
          <table class="mt-4 w-full text-sm">
            <thead><tr class="text-left text-xs text-slate-500"><th class="font-medium py-2">字段 / 范围</th><th class="font-medium py-2">开发者</th><th class="font-medium py-2">运营看板应用</th></tr></thead>
            <tbody class="divide-y divide-slate-100 text-xs">
              <tr><td class="py-2.5 font-mono">payAmount</td><td class="py-2.5 text-emerald-600">可见</td><td class="py-2.5 text-emerald-600">可见</td></tr>
              <tr><td class="py-2.5 font-mono">managerMobile</td><td class="py-2.5 text-violet-600 font-mono">139****2218</td><td class="py-2.5 text-slate-400">不返回</td></tr>
              <tr><td class="py-2.5">门店 NJ007</td><td class="py-2.5 text-emerald-600">可见</td><td class="py-2.5 text-coral-500">无授权 · 剔除</td></tr>
            </tbody>
          </table>
        </section>
        <section class="bg-white rounded-card shadow-sm shadow-slate-900/[0.04] p-5">
          <h2 class="font-semibold text-slate-900">校验与历史</h2>
          <ul class="mt-4 space-y-2 text-xs">
            <li class="flex gap-2 p-3 rounded-2xl bg-emerald-50"><i aria-hidden="true" class="fa-solid fa-circle-check text-emerald-500 mt-0.5"></i>与 PDQ 方案同快照、同指标版本、同筛选下门店汇总金额一致</li>
            <li class="flex gap-2 p-3 rounded-2xl bg-coral-50"><i aria-hidden="true" class="fa-solid fa-circle-xmark text-coral-500 mt-0.5"></i><span>09:12 · 400 RANGE_TOO_LONG：dateRange 跨度 120 天</span></li>
            <li class="flex gap-2 p-3 rounded-2xl bg-coral-50"><i aria-hidden="true" class="fa-solid fa-circle-xmark text-coral-500 mt-0.5"></i><span>09:08 · 403 NO_PERMISSION：模拟应用未订阅本接口</span></li>
          </ul>
        </section>
      </div>
    </main>
</template>
