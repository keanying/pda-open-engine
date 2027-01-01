<!--
[INPUT]: ApiContract 按章节展示接口说明。当前环境的线上版本、apiService 的规格、请求头名与示例、apiParams 的参数路径和 OpenAPI 结构。v-choice 选择已发布接口。
[OUTPUT]: 文档和页头按工作区宽度对齐。空目录引导用户前往 API 目录。按接口定义展示多条件关联、嵌套请求参数、curl、标准输出和错误码。下载的 OpenAPI 声明环境与 API Key 请求头，保留数组元素和各层必填字段。
[POS]: PDD 运行与治理 · 接口文档；API 详情的「接口文档」跳到这里。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import ApiContract from '../../modules/pdd/ApiContract.vue'
import {ref,computed,watch} from 'vue'
import ApiDebug from '../../modules/pdd/ApiDebug.vue'
import {download} from '../../store/ledger'
import {identity} from '../../store/identity.js'
import {onlineRows,endpointRows,useEndpointDirectory} from '../../store/endpoints.js'
import EndpointStatus from '../../modules/pdd/EndpointStatus.vue'
import {ui} from '../../store/workspace'
import {apiSpecOf,API_KEY_HEADER,DEFAULT_PARAMS,sampleArgs,sampleEnvelope} from '../../mock/apiService'
import {objectSchema} from '../../mock/apiParams'
const directory=useEndpointDirectory()
const rows=computed(()=>directory.engine?onlineRows.value:endpointRows.value)
const pick=ref(ui.endpointId)
watch(rows,value=>{
 if(!value.length)return
 if(!value.some(r=>r.id===pick.value)){
  pick.value=value.find(r=>r.values[0]===ui.endpoint?.[0])?.id??value[0]?.id
 }
},{immediate:true})
const row=computed(()=>rows.value.find(r=>r.id===pick.value)||rows.value[0])
const spec=computed(()=>apiSpecOf(row.value))
const params=computed(()=>[...DEFAULT_PARAMS.filter(p=>!p.paging||spec.value.paging),...spec.value.params])
const args=computed(()=>sampleArgs(spec.value))
const debugging=ref(false)
function save(){
 const [title,path,method]=row.value.values
 const schema=objectSchema(params.value)
 const operation={summary:title,operationId:spec.value.id,security:[{apiKey:[]}],responses:{200:{description:'标准输出',content:{'application/json':{example:sampleEnvelope(spec.value)}}}}}
 if(method==='POST')operation.requestBody={required:true,content:{'application/json':{schema,example:args.value}}}
 else operation.parameters=params.value.map(p=>({name:p.name,in:'query',required:!p.nullable,schema:schema.properties[p.name],description:p.desc}))
 if(directory.engine){
  operation.parameters=[{name:'X-PDA-Environment',in:'header',required:true,schema:{type:'string'},example:identity.environment},...(operation.parameters||[])]
  operation.responses[401]={description:'调用凭据无效'}
 }
 download('openapi.json',JSON.stringify({openapi:'3.0.3',info:{title,version:row.value.values[3]},components:{securitySchemes:{apiKey:{type:'apiKey',in:'header',name:API_KEY_HEADER}}},paths:{[path]:{[method.toLowerCase()]:operation}}},null,2))
}
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="接口文档" desc="选择接口，查看调用方式、参数和示例。">
  <select v-if="row" v-choice v-model="pick" class="field doc-pick" aria-label="选择 API"><option v-for="r in rows" :key="r.id" :value="r.id">{{r.values[0]}}</option></select>
 </PageHeader>
 <EndpointStatus/>
 <article id="doc" v-if="row" class="panel min-w-0 space-y-4">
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
   <ApiContract :key="row.id" :spec="spec" :path="row.values[1]"/>
 </article>
 <section v-else-if="directory.loaded" class="panel">
  <EmptyState text="暂无接口文档" hint="发布 API 后可在此查看线上接口说明。"><a class="minor" href="#/endpoints">前往 API 目录</a></EmptyState>
 </section>
 <ApiDebug v-if="debugging && row" :row="row" @close="debugging=false"/>
</main>
</template>

<style scoped>
.doc-pick{width:clamp(180px,24vw,340px);max-width:100%}
#doc{width:100%;max-width:100%}
#doc header>div:last-child{flex-shrink:0}
</style>
