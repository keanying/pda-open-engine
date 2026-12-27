<!--
[INPUT]: ui.endpoint 当前 API（缺省为第一个已上线 API）；ledger 的 API 列表；mock/apiService 的规格、默认参数、错误码、sampleArgs、curlOf。
[OUTPUT]: 接口文档：左侧 API 切换与目录，右侧按规格自动生成——概述（API ID、数据来源、分页）、调用方式与认证（全局 API Key + 订阅）、请求参数（默认参数 + 业务参数的类型、可为空）、
         请求示例（curl，POST 为 JSON、GET 为查询参数）、标准输出示例、错误码；可复制 curl、下载 OpenAPI、打开调试弹窗。
[POS]: PDD 运行与治理 · 接口文档；API 详情的「接口文档」跳到这里。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {ref,computed} from 'vue'
import ApiDebug from '../../components/business/ApiDebug.vue'
import {download,list} from '../../store/ledger'
import {resources} from '../../mock/resources'
import {ui} from '../../store/workspace'
import {apiSpecOf,DEFAULT_PARAMS,CODES,SCHEMA_VERSION,sampleArgs,curlOf} from '../../mock/apiService'
const rows=list('endpoints',resources.endpoints.seed)
const sections=['概述','调用方式','请求参数','请求示例','标准输出','错误码']
const pick=ref((ui.endpoint&&rows.find(r=>r.values[0]===ui.endpoint[0]))?.id||(rows.find(r=>r.values[4]==='已发布')||rows[0]).id)
const row=computed(()=>rows.find(r=>r.id===pick.value)||rows[0])
const spec=computed(()=>apiSpecOf(row.value))
const SRC={tag:'数据标签',model:'数据模型',sql:'自定义 SQL'}
const params=computed(()=>[...DEFAULT_PARAMS.filter(p=>!p.paging||spec.value.paging),...spec.value.params])
const curl=computed(()=>curlOf({apiKey:'<API Key>',method:spec.value.method,path:row.value.values[1],args:sampleArgs(spec.value)}))
const sample=computed(()=>JSON.stringify({traceId:'weq3qw3r32ff32e321de32d32d',code:0,msg:'成功',schemaVersion:SCHEMA_VERSION,data:[Object.fromEntries(spec.value.fields.map(f=>[f.name,'…']))],...(spec.value.paging?{page:1,pageSize:50}:{})},null,2))
const active=ref(0),copied=ref(''),debugging=ref(false)
function jump(i){active.value=i;document.getElementById('chapter-'+i)?.scrollIntoView({behavior:'smooth'})}
function copy(what,text){navigator.clipboard?.writeText(text);copied.value=what;setTimeout(()=>copied.value='',1500)}
const T={string:'string',number:'number',bool:'boolean',array:'array',object:'object'}
function save(){
 const [title,path,method]=row.value.values
 const props=Object.fromEntries(params.value.map(p=>[p.name,{type:T[p.type],description:p.desc,nullable:p.nullable}]))
 const required=params.value.filter(p=>!p.nullable).map(p=>p.name)
 const operation={summary:title,operationId:spec.value.id,security:[{apiKey:[]}],responses:{200:{description:'标准输出',content:{'application/json':{example:JSON.parse(sample.value)}}}}}
 if(method==='POST')operation.requestBody={content:{'application/json':{schema:{type:'object',properties:props,required}}}}
 else operation.parameters=params.value.map(p=>({name:p.name,in:'query',required:!p.nullable,schema:{type:T[p.type]},description:p.desc}))
 download('openapi.json',JSON.stringify({openapi:'3.0.3',info:{title,version:row.value.values[3]},components:{securitySchemes:{apiKey:{type:'apiKey',in:'header',name:'X-API-Key'}}},paths:{[path]:{[method.toLowerCase()]:operation}}},null,2))
}
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="接口文档" desc="按 API 规格自动生成：参数类型、是否可为空、标准输出和错误码与 API 配置保持一致。"/>
 <div class="grid grid-cols-1 xl:grid-cols-[232px_minmax(0,1fr)] gap-4">
  <aside id="toc" class="panel self-start xl:sticky xl:top-24 text-sm space-y-3">
   <label class="block text-xs text-slate-400">API<select v-model="pick" class="field" aria-label="选择 API"><option v-for="r in rows" :key="r.id" :value="r.id">{{r.values[0]}}</option></select></label>
   <nav class="space-y-0.5" aria-label="文档目录"><button v-for="(name,i) in sections" :key="name" :class="active===i?'bg-brand-50 text-brand-600':'text-slate-600'" class="block w-full text-left px-3 py-1.5 rounded-md hover:bg-slate-50" @click.stop="jump(i)">{{name}}</button></nav>
  </aside>
  <article id="doc" class="panel min-w-0 space-y-7">
   <header class="flex flex-col lg:flex-row lg:items-start gap-4 lg:justify-between">
    <div class="min-w-0">
     <h2 class="text-xl font-semibold text-slate-900">{{row.values[0]}}</h2>
     <div class="mt-2 flex flex-wrap items-center gap-2 text-xs">
      <span class="px-2 py-0.5 rounded font-mono font-bold text-white" :class="spec.method==='GET'?'bg-aqua-500':'bg-coral-500'">{{spec.method}}</span>
      <code class="px-2 py-0.5 rounded bg-slate-50 text-slate-700">{{row.values[1]}}</code>
      <span class="pill font-mono">{{spec.id}}</span><span class="pill">{{row.values[3]}}</span><StatusTag :text="row.values[4]"/>
     </div>
    </div>
    <div class="flex flex-wrap gap-2">
     <button class="minor" @click.stop="debugging=true"><i aria-hidden="true" class="fa-solid fa-bug text-xs"></i>调试</button>
     <button class="primary" @click.stop="save"><i aria-hidden="true" class="fa-solid fa-download text-xs"></i>OpenAPI</button>
    </div>
   </header>
   <section>
    <h3 id="chapter-0" class="doc-h">概述</h3>
    <dl class="mt-2 grid grid-cols-[6rem_minmax(0,1fr)] gap-y-1.5 text-sm"><dt class="text-slate-400">数据来源</dt><dd>{{SRC[spec.source.kind]}}<template v-if="spec.source.kind==='tag'"> · {{spec.source.tags.join('、')}}</template><template v-else-if="spec.source.kind==='model'"> · {{[spec.source.models[0],...spec.source.joins.map(j=>j.model)].join(' + ')}}</template></dd>
     <dt class="text-slate-400">分页</dt><dd>{{spec.paging?'开启，默认 page=1、pageSize=50（最大 500）':'关闭，一次返回全部数据'}}</dd>
     <dt class="text-slate-400">返回字段</dt><dd class="font-mono text-xs leading-6">{{spec.fields.map(f=>f.name).join(', ')}}</dd></dl>
   </section>
   <section>
    <h3 id="chapter-1" class="doc-h">调用方式</h3>
    <ul class="mt-2 space-y-1.5 text-sm text-slate-700 list-disc pl-5">
     <li>请求头 <code class="text-xs">X-API-Key</code>：全局 API Key，创建一次对全部 API 生效（API 目录 / 订阅管理页头可创建）。</li>
     <li>参数 <code class="text-xs">apiId</code> 必带，值为 <code class="text-xs">{{spec.id}}</code>；API 须已上线且已订阅。</li>
     <li>{{spec.method==='POST'?'POST：参数放在 JSON 请求体，Content-Type: application/json，支持 array / object 复杂参数。':'GET：参数放在查询字符串，类型为 number / string / bool。'}}</li>
    </ul>
   </section>
   <section>
    <h3 id="chapter-2" class="doc-h">请求参数</h3>
    <div class="mt-2 overflow-x-auto"><table class="semi-table w-full text-sm">
     <thead><tr><th class="text-left">参数</th><th class="text-left">类型</th><th class="text-left">可为空</th><th class="text-left">说明</th></tr></thead>
     <tbody><tr v-for="p in params" :key="p.name"><td class="font-mono">{{p.name}}</td><td><span class="pill font-mono">{{p.type}}</span></td><td :class="p.nullable?'text-slate-400':'text-coral-500'">{{p.nullable?'是':'否，空值和空字符串返回 4001'}}</td><td class="text-slate-600">{{p.desc}}</td></tr></tbody>
    </table></div>
   </section>
   <section>
    <h3 id="chapter-3" class="doc-h flex items-center">请求示例<button class="minor !h-7 !text-xs ml-auto" @click="copy('curl',curl)">{{copied==='curl'?'已复制':'复制 curl'}}</button></h3>
    <pre class="sql-block mt-2 !text-xs !whitespace-pre-wrap !break-all">{{curl}}</pre>
   </section>
   <section>
    <h3 id="chapter-4" class="doc-h">标准输出</h3>
    <p class="mt-1 text-xs text-slate-500">data 默认为 []，放查询到的数据；{{spec.paging?'开启分页时返回 page / pageSize':'未开启分页，不返回 page / pageSize'}}。</p>
    <pre class="sql-block mt-2 !text-xs">{{sample}}</pre>
   </section>
   <section>
    <h3 id="chapter-5" class="doc-h">错误码</h3>
    <div class="mt-2 overflow-x-auto"><table class="semi-table w-full text-sm"><thead><tr><th class="text-left w-24">code</th><th class="text-left">说明</th></tr></thead>
     <tbody><tr v-for="(m,c) in CODES" :key="c"><td class="font-mono" :class="c==='0'?'text-emerald-600':c==='3001'?'text-amber-600':'text-coral-500'">{{c}}</td><td>{{m}}</td></tr></tbody></table></div>
   </section>
  </article>
 </div>
 <ApiDebug v-if="debugging" :row="row" @close="debugging=false"/>
</main>
</template>
