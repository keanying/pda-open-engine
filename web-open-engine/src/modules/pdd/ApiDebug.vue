<!--
[INPUT]: 普通 API 的草稿或线上版本、当前环境和参数树。CodeSample 与 MetricResultTable 展示响应。
[OUTPUT]: 会话试运行和密钥调用分离。请求变化时丢弃旧响应。原文与表格保持相同精度。
[POS]: PDD 的 API 目录、订阅管理、接口文档和 API 详情共用调试弹窗。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import CodeSample from '../../components/data/CodeSample.vue'
import MetricResultTable from '../../components/data/MetricResultTable.vue'
import SqlEditor from '../../components/editor/SqlEditor.vue'
import {ref,computed,onMounted,nextTick,watch} from 'vue'
import {apiSpecOf,apiKey,callApi,sampleArgs,curlOf,API_KEY_HEADER,BASE_URL,CODES} from '../../mock/apiService'
import {directory,endpointKey,isSubscribed,setSubscription,reloadEndpoints} from '../../store/endpoints.js'
import {debugEndpoint,endpointCurl,endpointResult,invokeEndpoint} from '../../api/endpoints.js'
import CopyButton from '../../components/data/CopyButton.vue'
const props=defineProps({row:Object})
const emit=defineEmits(['close'])
const dialog=ref(),output=ref()
const showKey=ref(false),includeKey=ref(false),view=ref('data')
const busy=ref(false),error=ref(''),modified=ref(false)
const remote=!!props.row.endpoint
const online=props.row.values[4]==='已发布'
const live=ref(remote&&online)
const canTry=remote&&props.row.endpoint.editable
const spec=apiSpecOf(props.row)
const sub=ref(isSubscribed(props.row))
const key=ref(remote?'':apiKey())
const generated=ref(false)
const method=ref(spec.method)
const args=sampleArgs(spec)
const body=ref(JSON.stringify(args,null,2))
const query=ref(Object.entries(args).map(([k,v])=>({k,v:v==null?'':String(v)})))
const parsed=computed(()=>{
 if(method.value==='GET'){
  const pairs=query.value.filter(q=>q.k.trim()).map(q=>[q.k.trim(),q.v])
  if(new Set(pairs.map(([k])=>k)).size!==pairs.length)return {ok:false,error:'同名参数只能传一次'}
  return {ok:true,value:Object.fromEntries(pairs)}
 }
 try{
  const value=JSON.parse(body.value)
  return value&&typeof value==='object'&&!Array.isArray(value)?{ok:true,value}:{ok:false,error:'请求体须为 JSON 对象'}
 }catch(e){return {ok:false,error:'JSON 格式错误，'+e.message}}
})
const res=ref(null),ms=ref(0)
const columns=computed(()=>spec.fields.map(f=>f.name))
const label=computed(()=>live.value?'发送请求':remote?'试运行':'本机预览')
const blocked=computed(()=>busy.value||!parsed.value.ok||live.value&&(!key.value.trim()||!sub.value))
let epoch=0
watch([key,live,method,body,query],()=>{
 epoch++
 if(res.value)modified.value=true
 res.value=null
 error.value=''
},{deep:true,flush:'sync'})
watch([view,key,live],()=>{includeKey.value=false;showKey.value=false})
const payload=()=>({path:spec.path,method:method.value,query:parsed.value.value,body:body.value,key:key.value.trim()})
async function run(action){
 if(busy.value)return
 busy.value=true
 error.value=''
 try{await action()}
 catch(e){
  error.value=e.message
  if(remote&&e.status===409)await reloadEndpoints()
 }finally{busy.value=false}
}
function preview(){
 if(blocked.value)return
 run(async()=>{
  const t=performance.now(),at=epoch
  const req=payload()
  let result
  if(remote){
   const raw=live.value?await invokeEndpoint(req):await debugEndpoint(props.row,method.value==='POST'?body.value:req.query)
   result=endpointResult(raw)
  }else{
   result=callApi({headers:{[API_KEY_HEADER]:req.key},method:req.method,body:req.query,query:req.query})
  }
  if(at!==epoch||!dialog.value?.open)return
  res.value=result
  ms.value=Math.round(performance.now()-t)
  modified.value=false
  if(view.value!=='json')view.value='data'
  await nextTick()
  if(!output.value)return
  output.value.scrollTop=0
  if(window.matchMedia('(max-width:770px)').matches)output.value.scrollIntoView({block:'nearest'})
 })
}
const curl=computed(()=>remote?endpointCurl({method:method.value,query:parsed.value.value,path:props.row.values[1],body:body.value}):
 curlOf({apiKey:includeKey.value&&key.value.trim()||'<API Key>',method:method.value,path:props.row.values[1],args:parsed.value.ok?parsed.value.value:{}}))
function makeKey(){
 run(async()=>{
  key.value=await endpointKey('create')
  generated.value=remote
 })
}
function doSub(){run(async()=>{await setSubscription(props.row,true);sub.value=true})}
onMounted(()=>dialog.value.showModal())
</script>
<template>
 <dialog ref="dialog" class="semi-modal api-debug" :aria-label="'调试 '+row.values[0]" @close="emit('close')" @click.stop>
  <header class="semi-modal-h">
   <h2 tabindex="-1" autofocus>调试 · {{row.values[0]}}</h2>
   <span v-tip="spec.id" class="tag">{{remote?directory.engine:'本机'}}</span>
   <div v-if="online&&canTry" class="seg" aria-label="运行方式">
    <button type="button" :class="{on:!live}" :aria-pressed="!live" @click="live=false">试运行</button>
    <button type="button" :class="{on:live}" :aria-pressed="live" @click="live=true">正式调用</button>
   </div>
   <button type="button" class="op-icon ml-auto" aria-label="关闭" @click="dialog.close()"><i aria-hidden="true" class="fa-solid fa-xmark"></i></button>
  </header>
  <div class="debug-grid">
   <section aria-label="请求" class="request">
    <div class="request-form">
     <div class="address">
      <div class="seg" role="radiogroup" aria-label="请求方法">
       <button v-for="m in remote?[method]:['GET','POST']" :key="m" type="button" role="radio" :aria-checked="method===m" :class="{on:method===m}" @click="method=m">{{m}}</button>
      </div>
      <code v-tip="BASE_URL+row.values[1]">{{row.values[1]}}</code>
     </div>
     <template v-if="live||!remote">
      <p v-if="!remote&&!online" class="message">当前状态为「{{row.values[4]}}」，上线后才能调用。</p>
      <p v-else-if="!sub" class="message">订阅后才能调用当前接口。<button type="button" :disabled="busy" class="op" @click="doSub">立即订阅</button></p>
      <template v-else>
       <p v-if="!key&&(!remote||!directory.hasKey)" class="message">当前环境需要 API Key。<button type="button" class="op" :disabled="busy" @click="makeKey">创建 API Key</button></p>
       <div class="key-input">
        <label class="min-w-0 flex-1">API Key <InfoTip :text="'请求头 '+API_KEY_HEADER+'。使用当前环境的密钥，关闭后不会保留新签发的明文。'"/>
         <input v-model="key" class="field font-mono" :type="showKey?'text':'password'" autocomplete="off" placeholder="粘贴当前环境的密钥" aria-label="API Key" @input="generated=false">
        </label>
        <button type="button" class="op-icon mt-5" :aria-label="showKey?'隐藏密钥':'显示密钥'" @click="showKey=!showKey"><i aria-hidden="true" class="fa-regular" :class="showKey?'fa-eye-slash':'fa-eye'"></i></button>
       </div>
       <p v-if="generated" class="message">仅本次显示，请妥善保存。<CopyButton class="op" label="复制密钥" hint="复制密钥" :text="key"/></p>
      </template>
     </template>
     <div><strong>{{method==='POST'?'请求体（JSON）':'查询参数'}}</strong>
      <InfoTip :text="spec.paging?'已填入 apiId、page 和 pageSize。':'已填入 apiId。'"/>
     </div>
     <SqlEditor v-if="method==='POST'" v-model="body" language="json" label="请求体 JSON" class="editor" @run="parsed.ok && preview()"/>
     <div v-else class="space-y-2">
     <div v-for="(q,i) in query" :key="i" class="flex gap-2"><input v-model="q.k" class="field !mt-0 flex-1 min-w-0 sm:flex-none sm:!w-32 font-mono" :aria-label="'参数名 '+(i+1)"><input v-model="q.v" class="field !mt-0 flex-1 min-w-0 font-mono" :aria-label="'参数值 '+(q.k||i+1)"><button type="button" class="op-icon" :aria-label="'删除参数 '+(q.k||i+1)" @click="query.splice(i,1)"><i aria-hidden="true" class="fa-regular fa-trash-can"></i></button></div>
     <button type="button" class="op text-xs" @click="query.push({k:'',v:''})"><i aria-hidden="true" class="fa-solid fa-plus mr-1"></i>添加参数</button>
     </div>
     <p v-if="!parsed.ok" role="alert" class="text-rose-600">{{parsed.error}}</p>
    </div>
    <p v-if="error" role="alert" class="px-5 text-rose-600">{{error}}</p>
    <button class="primary" type="button" :disabled="blocked" @click="preview"><i class="fa-solid fa-play" aria-hidden="true"></i>{{busy?'处理中…':label}}</button>
   </section>
   <section class="debug-output" ref="output" aria-label="响应">
    <div class="semi-tabs" role="group" aria-label="切换结果">
     <button v-for="[k,title] in [['data','数据预览'],['json','响应 JSON'],['curl','cURL']]" :key="k" type="button"
       :aria-pressed="view===k" :class="{on:view===k}" :disabled="k==='json'&&!res&&view!=='json'" @click="view=k">{{title}}</button>
    </div>
    <template v-if="view==='curl'">
     <CodeSample v-if="parsed.ok" label="请求示例" :items="[{name:'cURL 请求示例',text:curl}]">
      <label v-if="key&&!remote" class="inline-flex gap-2 items-center"><input v-model="includeKey" type="checkbox">包含密钥</label>
     </CodeSample>
     <p v-else>请先修正 JSON 格式。</p>
    </template>
    <template v-else-if="res">
     <div role="status" class="outcome" :class="{ok:!res.code}">
      <span>{{res.code}} · {{res.msg||CODES[res.code]}}</span>
      <span class="duration">{{ms}} ms</span>
      <CopyButton v-if="remote&&res.traceId" class="op ml-auto text-xs" label="复制追踪号" hint="复制追踪号" :text="res.traceId"/>
     </div>
     <CodeSample v-if="view==='json'" :items="[{name:'响应 JSON',text:res.json||JSON.stringify(res,null,2),language:'json'}]"/>
     <template v-else-if="res.data.length">
      <MetricResultTable :data="res" :columns="columns"/>
      <div class="duration">共 {{res.total??res.data.length}} 行<span v-if="res.page"> · 第 {{res.page}} 页 · 本页 {{res.data.length}} 行</span></div>
     </template>
     <p v-else-if="res.code===3001&&Number(res.total)>0" class="duration">共 {{res.total}} 行，第 {{res.page}} 页没有数据，请调小页码。</p>
     <p v-else-if="!res.code||res.code===3001" class="duration">没有匹配的数据，请检查筛选条件。</p>
    </template>
    <div v-else class="debug-empty">
     <i aria-hidden="true" class="fa-solid fa-table-list"></i>
     <strong>{{modified?'请求已变更，请重新执行':'点击「'+label+'」查看数据'}}</strong>
     <span>{{live?'使用 API Key 调用已订阅的线上版本':remote?'按当前登录账号的数据权限执行':'仅使用当前环境可见的数据'}}</span>
    </div>
   </section>
  </div>
 </dialog>
</template>

<style scoped>
.api-debug button:disabled{opacity:.5;cursor:not-allowed}
.api-debug .semi-modal-h{flex-wrap:wrap}
.api-debug{width:1060px;font-size:13px;line-height:1.5;color:#202942;overflow-wrap:anywhere}
.semi-modal-h{padding:16px 22px;border-bottom:1px solid #e6e9f0}
h2{white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.tag{font-size:11px;padding:2px 7px;background:#f1f3f7;color:#63718a;border-radius:4px;flex:none}
.debug-grid{display:grid;grid-template-columns:38% minmax(0,1fr);height:clamp(365px,calc(var(--dialog-limit) - 90px),536px)}
.request,.request-form,.debug-output,.debug-empty{display:flex;flex-direction:column;min-height:0;min-width:0;gap:15px}
.request{padding:0 0 20px;background:#f7f8fb;border-right:1px solid #e6e9f0}
.request-form{padding:20px 20px 5px;overflow:auto;flex:1}
.request-form>*{flex:none}
.request-form .editor{min-height:168px;flex:1 1 0;height:auto;border:1px solid #dfe4ef;border-radius:7px;overflow:hidden}
.request-form .field{min-width:0;height:34px;border:1px solid #dfe4ef;border-radius:7px;background:white;font-size:12px}
.request .primary{background:#4c4edb;margin:0 20px;height:38px;display:inline-flex;gap:8px;font-size:13px;align-items:center;justify-content:center;border-radius:7px}
.request .primary:hover{background:#383abd}
.address,.key-input,.outcome{display:flex;align-items:center;gap:11px}
.address code{font-size:12px;overflow-wrap:anywhere;min-width:0}
.address .seg{flex:none}
.outcome{flex-wrap:wrap}
.message,.outcome{color:#965310}
.outcome.ok{color:#087962}
.key-input{align-items:flex-end;margin-top:9px}
.key-input label{flex:1;min-width:0}
details{color:#4b5970;font-size:12px;border-bottom:1px solid #e6e9f0;padding-bottom:13px}
summary{cursor:pointer}
summary span{float:right;color:#63718a}
.debug-output{overflow:auto;padding:8px 23px 20px;--sample-height:min(39dvh,343px)}
.debug-output>*{flex:none}
.debug-output .metrics-grid{max-height:min(46dvh,350px)}
.duration{color:#63718a;font-size:12px}
.semi-tabs button{height:46px;font-size:13px}
.semi-tabs .on{color:#4c4edb}
.debug-output .debug-empty{flex:1;align-items:center;justify-content:center;gap:7px;font-size:12px;color:#63718a;text-align:center}
.debug-empty i{font-size:27px;color:#8589e8;margin-bottom:10px}
.debug-empty strong{font-size:14px;color:#475470;font-weight:500}
@media(max-width:770px){
 .debug-grid{display:block;height:auto}
 .request-form{padding:15px;overflow:visible}
 .request-form .editor{flex:none;height:180px}
 .request .primary{margin:0 15px}
 .debug-output{min-height:256px;padding:0 15px 18px;overflow:visible}
 .address{flex-wrap:wrap}
}
</style>
