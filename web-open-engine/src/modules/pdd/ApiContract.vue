<!--
[INPUT]: 普通接口的草稿或线上规格、路径、固定分页参数和动态参数树。示例仅使用密钥占位符。
[OUTPUT]: 宽文档并排展示概述项，窄屏和抽屉保持单列。按页签显示调用方式、字段、嵌套映射、示例和错误码。输出示例与 OpenAPI 采用同一字段清单。
[POS]: API 详情抽屉和接口文档共用。调试、订阅和下载由所在页面发起。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref} from 'vue'
import CodeSample from '../../components/data/CodeSample.vue'
import {API_KEY_HEADER,DEFAULT_PARAMS,CODES,sampleArgs,curlOf,joinText,sampleEnvelope} from '../../mock/apiService'
import {endpointCurl} from '../../api/endpoints.js'
import {identity} from '../../store/identity.js'
import {paramRows} from '../../mock/apiParams'

const props=defineProps({spec:{type:Object,required:true},path:String})
const source=computed(()=>props.spec.source)
const categories={tag:'数据标签',model:'数据模型',sql:'自定义 SQL'}
const tabs=['概述','请求参数','返回字段','调用示例','错误码']
const selected=ref('概述')
const params=computed(()=>paramRows([...DEFAULT_PARAMS.filter(p=>!p.paging||props.spec.paging),...props.spec.params]))
const samples=computed(()=>{
 const args=sampleArgs(props.spec),method=props.spec.method
 const curl=props.spec.path?endpointCurl({method,path:props.path,query:args,body:JSON.stringify(args)}):curlOf({apiKey:'<API Key>',method,path:props.path,args})
 return [
  ...(method==='POST'?[{name:'请求体 JSON',language:'json',text:JSON.stringify(args,null,2)}]:[]),
  {name:'cURL',text:curl},
  {name:'标准输出',language:'json',text:JSON.stringify(sampleEnvelope(props.spec),null,2)}
 ]
})
function mapping(p){
 if(p.fixed||DEFAULT_PARAMS.some(v=>v.name===p.path))return '—'
 if(source.value.kind==='sql')return ':'+p.path
 return p.field?p.field+' '+(p.type==='array'?(p.op==='!='?'NOT IN':'IN'):p.op):'—'
}
</script>
<template>
 <section class="api-contract">
  <nav class="semi-tabs" aria-label="接口说明">
   <button v-for="tab in tabs" :key="tab" type="button" :aria-pressed="tab===selected" :class="{on:tab===selected}" @click.stop="selected=tab">{{tab}}</button>
  </nav>
  <template v-if="selected==='概述'">
   <dl>
    <dt>数据来源</dt><dd>{{categories[source.kind]}}
     <span v-if="source.kind==='tag'"> · {{source.tags.join('、')}}</span></dd>
    <template v-if="source.models?.[0]&&source.kind!=='sql'"><dt>主模型</dt><dd>{{source.models[0]}}</dd></template>
    <template v-for="j in source.joins" :key="j.model"><dt>关联条件</dt><dd>{{j.model}} <code>ON {{joinText(j)}}</code></dd></template>
    <template v-if="source.dimensions?.length"><dt>结果分组</dt><dd>{{source.dimensions.join(' × ')}}</dd></template>
     <dt>分页</dt><dd>{{spec.paging?'默认第 1 页，每页 50 行，最多 500 行':spec.path?'最多 10000 行，响应上限 4 MiB':'一次返回全部数据'}}</dd>
     <template v-if="spec.path"><dt>环境</dt><dd><code>X-PDA-Environment: {{identity.environment}}</code></dd></template>
    <dt>调用方式</dt><dd>上线并订阅后，在请求头 <code>{{API_KEY_HEADER}}</code> 传入当前环境的 API Key。</dd>
    <dt>接口标识</dt><dd><code>apiId = {{spec.id}}</code></dd>
    <dt>参数位置</dt><dd>{{spec.method==='POST'?'JSON 请求体，支持数组和嵌套对象':'URL 查询字符串，支持 number、string 和 bool'}}</dd>
   </dl>
   <details v-if="source.kind==='sql'">
    <summary>查看 SQL</summary>
    <CodeSample :items="[{name:'来源 SQL',language:'sql',text:source.sql||'—'}]"/>
   </details>
  </template>
  <CodeSample v-else-if="selected==='调用示例'" label="调用示例" :items="samples"/>
  <div v-else class="contract-rows">
   <table v-if="selected==='请求参数'" class="semi-table">
    <thead><tr><th>参数名</th><th>类型</th><th>可为空</th><th>映射</th><th>说明</th></tr></thead>
    <tbody><tr v-for="p in params" :key="p.path">
     <td><code>{{p.path}}</code></td><td>{{p.label}}</td><td>{{p.nullable?'是':'否'}}</td>
     <td><code>{{mapping(p)}}</code></td><td>{{p.desc}}</td>
    </tr></tbody>
   </table>
   <table v-else-if="selected==='返回字段'" class="semi-table">
    <thead><tr><th>返回字段</th><th>来源</th></tr></thead>
    <tbody><tr v-for="f in spec.fields" :key="f.name"><td><code>{{f.name}}</code></td><td>{{f.from||'—'}}</td></tr></tbody>
   </table>
   <table v-else class="semi-table">
    <thead><tr><th>错误码</th><th>说明</th></tr></thead>
    <tbody><tr v-for="(message,c) in CODES" :key="c"><td><code>{{c}}</code></td><td>{{message}}</td></tr></tbody>
   </table>
  </div>
 </section>
</template>

<style scoped>
.api-contract{container-type:inline-size;min-width:0;color:#26334c;overflow-wrap:anywhere;font-size:13px;line-height:1.65}
.semi-tabs{margin-bottom:18px}
.semi-tabs button{font-size:13px}
.semi-tabs .on{color:#4c4edb}
dl{display:grid;grid-template-columns:80px minmax(0,1fr);gap:16px}
dt,summary{color:#63718a}
summary{cursor:pointer;margin:16px 0 10px}
.contract-rows{overflow-x:auto}
table{width:100%;text-align:left;font-size:13px}
th{white-space:nowrap;text-align:left}
code{font-size:12px;overflow-wrap:anywhere}
@container (min-width:1080px){
 dl{grid-template-columns:80px minmax(0,1fr) 80px minmax(0,1fr);gap:18px 24px}
}
@media(max-width:580px){
 .semi-tabs{gap:0 15px}
 .semi-tabs button{font-size:12px}
 dl{grid-template-columns:60px minmax(0,1fr);gap:12px}
}
</style>
