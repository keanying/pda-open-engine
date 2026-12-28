<!--
[INPUT]: CodeBlock 渲染代码。row API 行；mock/apiService 的规格、全局 API Key、订阅、callApi、sampleArgs、curlOf。
[OUTPUT]: 按 API 规格填充参数并模拟发送。展示响应、耗时和 curl。请求和响应随可用宽度并排或上下排列。
[POS]: PDD API 目录、API 详情的「调试」。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import CodeBlock from './CodeBlock.vue'
import SqlEditor from './SqlEditor.vue'
import {ref,computed,onMounted} from 'vue'
import {apiSpecOf,apiKey,createApiKey,subscribed,subscribe,callApi,sampleArgs,curlOf,BASE_URL,CODES} from '../../mock/apiService'
const props=defineProps({row:Object})
const emit=defineEmits(['close'])
const dialog=ref()
const spec=computed(()=>apiSpecOf(props.row))
const key=ref(apiKey())
const method=ref(spec.value.method)
const args=sampleArgs(spec.value)
const body=ref(JSON.stringify(args,null,2))
const query=ref(Object.entries(args).map(([k,v])=>({k,v:v==null?'':String(v)})))
const parsed=computed(()=>{
 if(method.value==='GET')return {ok:true,value:Object.fromEntries(query.value.filter(q=>q.k.trim()).map(q=>[q.k.trim(),q.v]))}
 try{return {ok:true,value:JSON.parse(body.value||'{}')}}catch(e){return {ok:false,error:'JSON 格式错误：'+e.message}}
})
const res=ref(null),ms=ref(0),sending=ref(false)
async function send(){
 if(!parsed.value.ok)return
 sending.value=true;const t=Date.now()
 await new Promise(r=>setTimeout(r,220))
 res.value=callApi({apiKey:key.value.trim(),method:method.value,body:parsed.value.value,query:parsed.value.value})
 ms.value=Date.now()-t;sending.value=false
}
const curl=computed(()=>curlOf({apiKey:key.value||'<API Key>',method:method.value,path:props.row.values[1],args:parsed.value.ok?parsed.value.value:{}}))
const copied=ref('')
function copy(what,text){navigator.clipboard?.writeText(text);copied.value=what;setTimeout(()=>copied.value='',1500)}
function makeKey(){key.value=createApiKey()}
const sub=ref(subscribed(spec.value.id))
function doSub(){subscribe(spec.value.id);sub.value=true}
const online=computed(()=>props.row.values[4]==='已发布')
const view=ref('res')
onMounted(()=>dialog.value.showModal())
</script>
<template>
<dialog ref="dialog" class="semi-modal work-modal" :aria-label="'调试 '+row.values[0]" @close="emit('close')" @click.stop>
 <div class="work-body">
  <header class="semi-modal-h !pb-3">
   <h2 tabindex="-1" autofocus>调试 · {{row.values[0]}}</h2>
   <span class="pill font-mono !bg-slate-100 !text-slate-600">{{spec.id}}</span>
   <button type="button" class="op-icon ml-auto" aria-label="关闭" @click="dialog.close()"><i aria-hidden="true" class="fa-solid fa-xmark"></i></button>
  </header>
  <div class="shrink-0 px-4 sm:px-6 space-y-2">
   <div class="flex flex-wrap items-center gap-2">
    <div class="seg" role="radiogroup" aria-label="请求方法"><button v-for="m in ['GET','POST']" :key="m" type="button" role="radio" :aria-checked="method===m" :class="{on:method===m}" @click="method=m">{{m}}</button></div>
    <code class="order-last sm:order-none w-full sm:flex-1 min-w-0 break-all py-2 px-3 rounded-md bg-slate-50 text-sm">{{BASE_URL}}{{row.values[1]}}</code>
    <button class="primary ml-auto !h-9" :disabled="sending||!parsed.ok" @click="send"><i aria-hidden="true" class="fa-solid text-xs" :class="sending?'fa-spinner fa-spin':'fa-paper-plane'"></i>发送</button>
   </div>
   <p v-if="!key" class="text-xs rounded-md bg-amber-50 text-amber-800 px-3 py-2"><i aria-hidden="true" class="fa-solid fa-key mr-1"></i>还没有 API Key。API Key 创建后对全部 API 生效。<button class="op ml-1" @click="makeKey">创建 API Key</button></p>
   <p v-else-if="!online" class="text-xs rounded-md bg-amber-50 text-amber-800 px-3 py-2"><i aria-hidden="true" class="fa-solid fa-circle-info mr-1"></i>API 状态为「{{row.values[4]}}」，上线后才能调用；现在发送会返回 4041。</p>
   <p v-else-if="!sub" class="text-xs rounded-md bg-amber-50 text-amber-800 px-3 py-2"><i aria-hidden="true" class="fa-solid fa-circle-info mr-1"></i>还未订阅这个 API，订阅后才能用 API ID 调用。<button class="op ml-1" @click="doSub">立即订阅</button></p>
  </div>
  <div class="grid flex-1 grid-cols-1 grid-rows-2 min-h-[36rem] lg:grid-cols-2 lg:grid-rows-1 lg:min-h-[19rem] gap-4 px-4 sm:px-6 py-3">
   <section class="flex flex-col min-h-0 gap-2" aria-label="请求">
    <label class="text-sm">X-API-Key<input v-model="key" class="field font-mono" placeholder="pk_…" aria-label="API Key"></label>
    <div class="text-sm flex items-center">{{method==='POST'?'请求体（JSON）':'查询参数'}}<InfoTip :text="spec.paging ? '已按默认格式填好 apiId、page 和 pageSize。' : '已按默认格式填好 apiId。'"/></div>
    <SqlEditor v-if="method==='POST'" v-model="body" language="json" label="请求体 JSON" class="flex-1 !min-h-0" @run="!sending && parsed.ok && send()"/>
    <div v-else class="flex-1 min-h-0 overflow-y-auto space-y-1.5">
     <div v-for="(q,i) in query" :key="i" class="flex gap-2"><input v-model="q.k" class="field !mt-0 flex-1 sm:flex-none sm:!w-36 font-mono" :aria-label="'参数名 '+(i+1)"><input v-model="q.v" class="field !mt-0 flex-1 font-mono" :aria-label="'参数值 '+(q.k||i+1)"><button class="op-icon" :aria-label="'删除参数 '+(q.k||i+1)" @click="query.splice(i,1)"><i aria-hidden="true" class="fa-regular fa-trash-can"></i></button></div>
     <button class="op text-xs" @click="query.push({k:'',v:''})"><i aria-hidden="true" class="fa-solid fa-plus mr-1"></i>添加参数</button>
    </div>
    <p v-if="!parsed.ok" class="text-xs text-rose-600" role="alert">{{parsed.error}}</p>
   </section>
   <section class="flex flex-col min-h-0 gap-2" aria-label="响应">
    <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
     <div class="semi-tabs !border-0" role="tablist"><button type="button" role="tab" :aria-selected="view==='res'" :class="{on:view==='res'}" @click="view='res'">响应</button><button type="button" role="tab" :aria-selected="view==='curl'" :class="{on:view==='curl'}" @click="view='curl'">curl</button></div>
     <template v-if="res&&view==='res'"><span class="pill font-mono" :class="res.code===0?'!bg-emerald-50 !text-emerald-700':res.code===3001?'!bg-amber-50 !text-amber-700':'!bg-rose-50 !text-rose-600'">code {{res.code}}</span><span class="text-xs text-slate-400">{{CODES[res.code]||res.msg}} · {{ms}}ms</span></template>
     <button class="minor !h-7 !text-xs ml-auto" @click="copy('curl',curl)"><i aria-hidden="true" class="fa-regular text-xs" :class="copied==='curl'?'fa-circle-check':'fa-copy'"></i>{{copied==='curl'?'已复制':'复制 curl'}}</button>
    </div>
    <pre v-if="view==='curl'" id="debug-curl" class="sql-block flex-1 min-h-0 !whitespace-pre-wrap !break-all">{{curl}}</pre>
    <CodeBlock v-else-if="res" id="debug-res" class="sql-block flex-1 min-h-0" language="json" :text="JSON.stringify(res,null,2)"/>
    <EmptyState v-else text="还没有发送" hint="修改参数后点「发送」，这里显示标准输出"/>
   </section>
  </div>
 </div>
</dialog>
</template>
