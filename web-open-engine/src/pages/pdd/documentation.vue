<!--
[INPUT]: CodeBlock 渲染代码。CopyButton 复制 curl。当前 API 行、apiService 的规格、请求头名与示例、apiParams 的参数路径和 OpenAPI 结构。v-choice 选择已发布接口。
[OUTPUT]: 空目录引导用户前往 API 目录。按接口定义展示多条件关联、嵌套请求参数、curl、标准输出和错误码。下载的 OpenAPI 声明同一 API Key 请求头，保留数组元素和各层必填字段。
[POS]: PDD 运行与治理 · 接口文档；API 详情的「接口文档」跳到这里。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import CodeBlock from '../../components/editor/CodeBlock.vue'
import CopyButton from '../../components/data/CopyButton.vue'
import {ref,computed} from 'vue'
import ApiDebug from '../../modules/pdd/ApiDebug.vue'
import {download,list} from '../../store/ledger'
import {resources} from '../../mock/resources'
import {ui} from '../../store/workspace'
import {apiSpecOf,API_KEY_HEADER,DEFAULT_PARAMS,CODES,SCHEMA_VERSION,sampleArgs,curlOf,joinText} from '../../mock/apiService'
import {objectSchema,paramRows} from '../../mock/apiParams'
const rows=list('endpoints',resources.endpoints.seed)
const sections=['概述','调用方式','请求参数','请求示例','标准输出','错误码']
const pick=ref((ui.endpoint&&rows.find(r=>r.values[0]===ui.endpoint[0]))?.id||(rows.find(r=>r.values[4]==='已发布')||rows[0])?.id)
const row=computed(()=>rows.find(r=>r.id===pick.value)||rows[0])
const spec=computed(()=>apiSpecOf(row.value))
const SRC={tag:'数据标签',model:'数据模型',sql:'自定义 SQL'}
const params=computed(()=>[...DEFAULT_PARAMS.filter(p=>!p.paging||spec.value.paging),...spec.value.params])
const rowsOfParams=computed(()=>paramRows(params.value))
const args=computed(()=>sampleArgs(spec.value))
const curl=computed(()=>curlOf({apiKey:'<API Key>',method:spec.value.method,path:row.value.values[1],args:args.value}))
const sample=computed(()=>JSON.stringify({traceId:'weq3qw3r32ff32e321de32d32d',code:0,msg:'成功',schemaVersion:SCHEMA_VERSION,data:[Object.fromEntries(spec.value.fields.map(f=>[f.name,'…']))],...(spec.value.paging?{page:1,pageSize:50}:{})},null,2))
const active=ref(0),debugging=ref(false)
function jump(i){active.value=i;document.getElementById('chapter-'+i)?.scrollIntoView({behavior:'smooth'})}
function save(){
 const [title,path,method]=row.value.values
 const schema=objectSchema(params.value)
 const operation={summary:title,operationId:spec.value.id,security:[{apiKey:[]}],responses:{200:{description:'标准输出',content:{'application/json':{example:JSON.parse(sample.value)}}}}}
 if(method==='POST')operation.requestBody={required:true,content:{'application/json':{schema,example:args.value}}}
 else operation.parameters=params.value.map(p=>({name:p.name,in:'query',required:!p.nullable,schema:schema.properties[p.name],description:p.desc}))
 download('openapi.json',JSON.stringify({openapi:'3.0.3',info:{title,version:row.value.values[3]},components:{securitySchemes:{apiKey:{type:'apiKey',in:'header',name:API_KEY_HEADER}}},paths:{[path]:{[method.toLowerCase()]:operation}}},null,2))
}
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="接口文档" desc="按 API 规格自动生成：参数类型、是否可为空、标准输出和错误码与 API 配置保持一致。"/>
 <div v-if="row" class="grid grid-cols-1 xl:grid-cols-[232px_minmax(0,1fr)] gap-4">
  <aside id="toc" class="panel self-start xl:sticky xl:top-24 text-sm space-y-3">
   <label class="block text-xs text-slate-400">API<select v-choice v-model="pick" class="field" aria-label="选择 API"><option v-for="r in rows" :key="r.id" :value="r.id">{{r.values[0]}}</option></select></label>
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
     <template v-for="j in spec.source.joins" :key="j.model"><dt class="text-slate-400">关联条件</dt><dd class="break-words">{{j.model}} <code>ON {{joinText(j)}}</code></dd></template>
     <dt class="text-slate-400">分页</dt><dd>{{spec.paging?'开启，默认 page=1、pageSize=50（最大 500）':'关闭，一次返回全部数据'}}</dd>
     <dt class="text-slate-400">返回字段</dt><dd class="font-mono text-xs leading-6">{{spec.fields.map(f=>f.name).join(', ')}}</dd></dl>
   </section>
   <section>
    <h3 id="chapter-1" class="doc-h">调用方式</h3>
    <ul class="mt-2 space-y-1.5 text-sm text-slate-700 list-disc pl-5">
     <li>在请求头 <code class="text-xs">{{API_KEY_HEADER}}</code> 中传入 API Key。可在「API 目录」或「订阅管理」中创建，全局共用。</li>
     <li>参数 <code class="text-xs">apiId</code> 必填，值为 <code class="text-xs">{{spec.id}}</code>。调用前请确认 API 已上线且已订阅。</li>
     <li>{{spec.method==='POST'?'POST：参数放在 JSON 请求体，Content-Type: application/json，支持 array / object 复杂参数。':'GET：参数放在查询字符串，类型为 number / string / bool。'}}</li>
    </ul>
   </section>
   <section>
    <h3 id="chapter-2" class="doc-h">请求参数</h3>
    <div class="mt-2 overflow-x-auto"><table class="semi-table w-full text-sm">
     <thead><tr><th class="text-left">参数</th><th class="text-left">类型</th><th class="text-left">可为空</th><th class="text-left">说明</th></tr></thead>
      <tbody><tr v-for="p in rowsOfParams" :key="p.path"><td class="font-mono break-all">{{p.path}}</td><td><span class="pill font-mono">{{p.label}}</span></td><td :class="p.nullable?'text-slate-400':'text-coral-500'">{{p.nullable?'是':'否，空值返回 4001'}}</td><td class="text-slate-600">{{p.desc}}</td></tr></tbody>
    </table></div>
   </section>
   <section>
    <h3 id="chapter-3" class="doc-h flex items-center">请求示例<CopyButton class="minor !h-7 !text-xs ml-auto" hint="复制 curl 请求示例" label="复制 curl" :text="curl"/></h3>
     <CodeBlock v-if="spec.method==='POST'" class="sql-block mt-2 !text-xs" language="json" aria-label="请求体 JSON" :text="JSON.stringify(args,null,2)"/>
    <pre class="sql-block mt-2 !text-xs !whitespace-pre-wrap !break-all">{{curl}}</pre>
   </section>
   <section>
    <h3 id="chapter-4" class="doc-h">标准输出<InfoTip :text="spec.paging ? 'data 默认为空数组。分页时返回 page 和 pageSize。' : 'data 默认为空数组。未开启分页，不返回 page 和 pageSize。'"/></h3>

    <CodeBlock class="sql-block mt-2 !text-xs" language="json" :text="sample"/>
   </section>
   <section>
    <h3 id="chapter-5" class="doc-h">错误码</h3>
    <div class="mt-2 overflow-x-auto"><table class="semi-table w-full text-sm"><thead><tr><th class="text-left w-24">code</th><th class="text-left">说明</th></tr></thead>
     <tbody><tr v-for="(m,c) in CODES" :key="c"><td class="font-mono" :class="c==='0'?'text-emerald-600':c==='3001'?'text-amber-600':'text-coral-500'">{{c}}</td><td>{{m}}</td></tr></tbody></table></div>
   </section>
  </article>
 </div>
 <section v-else class="panel">
  <EmptyState text="暂无接口文档" hint="创建 API 后可在此查看接口说明。"><a class="minor" href="#/endpoints">前往 API 目录</a></EmptyState>
 </section>
 <ApiDebug v-if="debugging && row" :row="row" @close="debugging=false"/>
</main>
</template>
