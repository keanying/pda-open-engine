<!--
[INPUT]: UX Pilot 的接口文档设计和工作区交互。
[OUTPUT]: 接口文档页面。
[POS]: PDD 路由内容，导航和顶部搜索由 App 提供。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed} from 'vue'
import {download} from '../ledger'
import {ui} from '../workspace'
const sections=['概述','调用方式','认证要求','请求参数','返回示例','错误说明','版本差异']
const active=ref(0), version=ref('v2'), copied=ref('')
const api=computed(()=>ui.endpoint||['门店支付金额日汇总','/api/v1/sales/store-daily','POST'])
function jump(i){
 active.value=i
 document.getElementById('chapter-'+i).scrollIntoView({behavior:'smooth'})
}
async function copy(){
 try{await navigator.clipboard.writeText(location.href);copied.value='链接已复制'}
 catch{copied.value=location.href}
}
function save(){
 const [title,path,method]=api.value
 const schema={type:'object',properties:{storeIds:{type:'array',items:{type:'string'}},dateRange:{type:'object',properties:{start:{type:'string'},end:{type:'string'}}},pageNo:{type:'integer'},pageSize:{type:'integer'}},required:['storeIds','dateRange']}
 const operation={summary:title,responses:{200:{description:'成功'}}}
 if(method==='POST')operation.requestBody={content:{'application/json':{schema}}}
 else operation.parameters=Object.entries(schema.properties).map(([name,schema])=>({name,in:'query',schema}))
 download('openapi.json',JSON.stringify({openapi:'3.0.3',info:{title,version:version.value},paths:{[path]:{[method.toLowerCase()]:operation}}},null,2))
}
</script>
<template>
<main id="main" class="flex-1 w-full max-w-[1440px] mx-auto px-4 sm:px-6 pb-8 pt-2 space-y-5">
      <div class="grid grid-cols-1 xl:grid-cols-[220px_minmax(0,1fr)] gap-5">
        <aside id="toc" class="bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-4 self-start xl:sticky xl:top-24 text-sm space-y-1">
          <div class="px-3 pb-2 text-xs text-slate-400">目录</div>
          <button v-for="(name,i) in sections" :key="name" @click.stop="jump(i)" :class="active===i?'bg-brand-50 text-brand-600':'text-slate-600'" class="block xl:w-full text-left px-3 py-2 rounded-xl hover:bg-brand-50">{{name}}</button>
</aside>
        <article id="doc" class="min-w-0 bg-white rounded-[28px] shadow-sm shadow-slate-900/[0.04] p-8 space-y-8">
          <header class="flex flex-col lg:flex-row lg:items-start gap-4 lg:justify-between">
            <div>
              <div class="text-xs text-slate-400">PDD 数据服务 <i aria-hidden="true" class="fa-solid fa-chevron-right text-[9px] mx-1"></i> 接口文档 · 按发布版本自动生成</div>
              <h1 class="text-2xl font-semibold text-slate-900 mt-1">{{api[0]}}</h1>
              <div class="mt-3 flex flex-wrap gap-2 text-[11px]">
                <span class="px-2 py-1 rounded-lg bg-coral-500 text-white font-mono font-bold">{{api[2]}}</span>
                <span class="px-2 py-1 rounded-lg bg-canvas font-mono text-slate-700">{{api[1]}}</span>
                <span class="px-2 py-1 rounded-lg bg-emerald-50 text-emerald-700">内网服务</span>
                <span class="px-2 py-1 rounded-lg bg-brand-50 text-brand-600">引用：支付金额合计 {{version==='v2'?'v3 · 支付人数 v2':'v2'}}</span>
              </div>
            </div>
            <div class="flex flex-wrap gap-2 items-center">
              <select aria-label="文档版本" v-model="version" class="control"><option value="v1">版本 v1</option><option value="v2">版本 v2</option></select><span role="status" v-if="copied" class="pill">{{copied}}</span>
              <button aria-label="复制链接" @click.stop="copy" class="h-10 px-3 rounded-2xl bg-canvas/70 text-sm text-slate-700"><i aria-hidden="true" class="fa-solid fa-link"></i></button>
              <button @click.stop="save" class="h-10 px-4 rounded-2xl bg-brand-500 text-white text-sm font-medium"><i aria-hidden="true" class="fa-solid fa-download mr-2"></i>OpenAPI</button>
            </div>
          </header>
          <section>
            <h2 style="scroll-margin-top:6rem" id="chapter-0" class="text-lg font-semibold text-slate-900">概述</h2>
            <p class="mt-2 text-sm text-slate-600 leading-relaxed">按门店与支付日期返回支付金额合计{{version==='v2'?'与支付人数':''}}。支付成功为固定口径，调用方不可修改；返回结果按调用应用在 PDS 中的授权门店范围过滤。</p>
          </section>
          <section>
            <h2 style="scroll-margin-top:6rem" id="chapter-2" class="text-lg font-semibold text-slate-900">认证要求</h2>
            <div class="mt-3 p-4 rounded-2xl bg-canvas/50 text-sm text-slate-700 space-y-1.5">
              <div><i aria-hidden="true" class="fa-solid fa-key text-coral-500 mr-2"></i>请求头携带 <span class="font-mono text-xs px-1 rounded bg-white">Authorization: Bearer &lt;app_token&gt;</span>，凭证由 PDS 应用认证签发</div>
              <div><i aria-hidden="true" class="fa-solid fa-shield-halved text-brand-500 mr-2"></i>应用须已订阅本接口并获得 F2 调用授权；仅持有地址无法获取数据</div>
            </div>
          </section>
          <section>
            <h2 style="scroll-margin-top:6rem" id="chapter-3" class="text-lg font-semibold text-slate-900">请求参数</h2>
            <div class="mt-3 overflow-x-auto rounded-2xl border border-slate-100">
              <table class="w-full text-sm min-w-[600px]">
                <thead><tr class="text-left text-xs text-slate-500 bg-slate-50"><th class="font-medium px-4 py-2.5">参数</th><th class="font-medium px-3 py-2.5">类型</th><th class="font-medium px-3 py-2.5">必填</th><th class="font-medium px-4 py-2.5">说明</th></tr></thead>
                <tbody class="divide-y divide-slate-100">
                  <tr><td class="px-4 py-3 font-mono text-[13px]">storeIds</td><td class="px-3 py-3 font-mono text-xs text-violet-700">string[]</td><td class="px-3 py-3 text-xs">是</td><td class="px-4 py-3 text-xs text-slate-600">门店编号，1~200 个</td></tr>
                  <tr><td class="px-4 py-3 font-mono text-[13px]">dateRange.start / end</td><td class="px-3 py-3 font-mono text-xs text-violet-700">date</td><td class="px-3 py-3 text-xs">是</td><td class="px-4 py-3 text-xs text-slate-600">支付日期区间，跨度 ≤ 92 天</td></tr>
                  <tr><td class="px-4 py-3 font-mono text-[13px]">pageNo / pageSize</td><td class="px-3 py-3 font-mono text-xs text-violet-700">int</td><td class="px-3 py-3 text-xs">否</td><td class="px-4 py-3 text-xs text-slate-600">默认 1 / 100，pageSize ≤ 500</td></tr>
                </tbody>
              </table>
            </div>
          </section>
          <section class="grid grid-cols-1 2xl:grid-cols-2 gap-5">
            <div>
              <h2 style="scroll-margin-top:6rem" id="chapter-1" class="text-lg font-semibold text-slate-900">请求示例</h2>
<pre class="mt-3 text-[12px] leading-relaxed font-mono bg-slate-900 text-slate-100 rounded-2xl p-4 overflow-x-auto">curl -X {{api[2]}} https://dataapi.intra.corp{{api[1]}} \
  -H "Authorization: Bearer $APP_TOKEN" \
  -d '{"storeIds":["SH001"],
       "dateRange":{"start":"2025-06-01","end":"2025-06-17"}}'</pre>
            </div>
            <div>
              <h2 style="scroll-margin-top:6rem" id="chapter-4" class="text-lg font-semibold text-slate-900">返回示例</h2>
<pre class="mt-3 text-[12px] leading-relaxed font-mono bg-canvas/60 text-slate-700 rounded-2xl p-4 overflow-x-auto">{ "requestId": "req-7f3a91c2", "total": 17,
  "data": [{ "storeId": "SH001", "payDate": "2025-06-17",
             "payAmount": 231840.10<span v-if="version==='v2'">, "payUsers": 2416</span> }] }</pre>
            </div>
          </section>
          <section>
            <h2 style="scroll-margin-top:6rem" id="chapter-5" class="text-lg font-semibold text-slate-900">错误说明</h2>
            <div class="mt-3 grid grid-cols-2 md:grid-cols-5 gap-2 text-xs">
              <div class="p-3 rounded-2xl bg-coral-50"><div class="font-mono font-semibold text-coral-500">400</div><div class="text-slate-600 mt-0.5">参数不合法</div></div>
              <div class="p-3 rounded-2xl bg-coral-50"><div class="font-mono font-semibold text-coral-500">401</div><div class="text-slate-600 mt-0.5">凭证无效</div></div>
              <div class="p-3 rounded-2xl bg-coral-50"><div class="font-mono font-semibold text-coral-500">403</div><div class="text-slate-600 mt-0.5">无调用授权</div></div>
              <div class="p-3 rounded-2xl bg-coral-50"><div class="font-mono font-semibold text-coral-500">429</div><div class="text-slate-600 mt-0.5">超出限流 / 额度</div></div>
              <div class="p-3 rounded-2xl bg-coral-50"><div class="font-mono font-semibold text-coral-500">504</div><div class="text-slate-600 mt-0.5">查询超时</div></div>
            </div>
          </section>
          <section>
            <h2 style="scroll-margin-top:6rem" id="chapter-6" class="text-lg font-semibold text-slate-900">版本差异 · v1 → v2</h2>
            <ul class="mt-3 space-y-2 text-sm">
              <li class="flex gap-3 p-3 rounded-2xl border border-slate-100"><span class="text-[10px] px-1.5 py-0.5 h-fit rounded bg-emerald-50 text-emerald-700">新增</span>返回字段 payUsers（支付人数 v2）</li>
              <li class="flex gap-3 p-3 rounded-2xl border border-slate-100"><span class="text-[10px] px-1.5 py-0.5 h-fit rounded bg-amber-50 text-amber-700">变更</span>payAmount 口径升级为支付金额合计 v3（剔除退款冲减）</li>
            </ul>
          </section>
        </article>
      </div>
    </main>
</template>
