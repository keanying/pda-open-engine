<!--
[INPUT]: 由同一次请求生成的示例、响应原文、无损表格、导航和预览批次。
[OUTPUT]: 默认显示业务数值，按需切换到调用代码或响应原文。上卷、下钻、换批和翻页交回请求区。
[POS]: PDD 单接口调试结果。复用 PDQ 的列顺序与金额显示。无订阅时仅展示调用示例。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import {computed,ref,watch} from 'vue'
import {labels} from '../../store/catalog.js'
import {groupLabels} from './metricPlan.js'
import {hierarchyColumns} from './hierarchyQuery.js'
import CopyButton from './CopyButton.vue'
import CodeBlock from '../editor/CodeBlock.vue'
import MetricResultTable from './MetricResultTable.vue'

const props=defineProps({item:Object,book:Object,sample:Object,response:Object,previewable:Boolean,pinned:String,canReload:Boolean})
const emit=defineEmits(['visit','page','latest'])
const pane=defineModel('pane',{type:String})
const active=computed(()=>props.previewable?pane.value:'request')
const output=ref()
watch(()=>props.response,result=>{
  if(!result)return
  output.value.scrollTop=0
  if(window.matchMedia('(max-width:740px)').matches)output.value.scrollIntoView({block:'nearest'})
},{flush:'post'})
const json=ref(false)
const requestText=computed(()=>json.value&&props.sample?.body||props.sample?.curl)
const query=computed(()=>props.item.query)
const body=computed(()=>props.response?.body)
const headers=computed(()=>groupLabels(query.value,Object.fromEntries(props.book.concepts.map(c=>[c.code,c])),props.item.timeGrains))
const columns=computed(()=>[...hierarchyColumns(body.value?.hierarchy),...(query.value.group||[]),...query.value.metrics])
const metrics=computed(()=>query.value.metrics.map(k=>labels.find(([,code])=>code===k)?.[0]||k))
const trail=computed(()=>{
  const view=body.value?.hierarchy
  return hierarchyColumns(view).map(key=>view.path?.[key]||view.levels.find(l=>l.code===key)?.name).filter(Boolean)
})
// 超大响应仍可完整复制。避免对超过 128 KiB 的文本逐个生成高亮节点。
const highlightLimit=128*1024
</script>
<template>
 <section ref="output" class="call-output" aria-label="接口结果">
  <div class="output-bar">
   <div role="group" aria-label="切换结果" class="output-tabs">
    <button v-if="previewable" type="button" :aria-pressed="active==='table'" @click="pane='table'">数据预览</button>
    <button type="button" :aria-pressed="active==='request'" @click="pane='request'">请求示例</button>
    <button v-if="previewable" type="button" :aria-pressed="active==='json'" :disabled="!response&&active!=='json'" @click="pane='json'">响应 JSON</button>
   </div>
   <div v-if="active==='request'&&sample" class="tab-actions">
    <button v-if="sample.body" class="tool" type="button" @click="json=!json">{{json?'看 cURL':'看 JSON'}}</button>
    <CopyButton class="tool" :text="requestText" hint="复制调用示例"/>
   </div>
   <CopyButton v-else-if="active==='json'&&response" class="tool" :text="response.json" hint="复制响应 JSON"/>
  </div>
  <template v-if="active==='request'">
   <div class="example-label">{{item.method}}<span>{{json&&sample?.body?'请求体 · JSON':'cURL'}}</span>
    <InfoTip text="由服务端携带调用密钥。示例使用占位符，请勿将密钥写入前端。"/>
   </div>
   <p v-if="!sample" role="status">请核对请求参数。</p>
   <CodeBlock v-else-if="json&&sample.body" class="metric-code sql-block" language="json" aria-label="请求体 JSON" :text="sample.body"/>
   <pre v-else class="metric-code sql-block" aria-label="请求 cURL">{{sample.curl}}</pre>
  </template>
  <template v-else>
   <div v-if="pinned||response?.code===4091" class="batch-line">
    <span v-if="pinned" v-tip="pinned">预览批次 {{pinned.slice(0,10)}}</span>
    <InfoTip text="翻页和钻取沿用当前批次。重读会保留查询条件和层级，从第一页开始。"/>
    <button class="tool" type="button" :disabled="!canReload" @click="emit('latest')">重读最新批次</button>
   </div>
   <div v-if="!response" class="empty">
    <svg width="62" height="54" viewBox="0 0 62 54" fill="none" aria-hidden="true">
     <rect x="5" y="5" width="45" height="38" rx="6" fill="#f5f6ff" stroke="#b2b9ee" stroke-width="1.5"/>
     <path d="M5 16h45M5 25h26M5 34h23M20 16v27" stroke="#c6ccf5" stroke-width="1.5"/>
     <circle cx="44" cy="33" r="10" fill="white" stroke="#777ae5" stroke-width="2.5"/>
     <path d="m51 40 7 7" stroke="#777ae5" stroke-width="3" stroke-linecap="round"/>
    </svg>
    <strong>点击「预览响应」查看{{active==='json'?' JSON':'数据'}}</strong>
    <span v-tip="metrics.join('、')">{{metrics.slice(0,4).join('、')}}{{metrics.length>4?' 等 '+metrics.length+' 项指标':''}}</span>
   </div>
   <template v-else>
    <p v-if="response.warning" class="warning" role="status">{{response.warning}}</p>
    <div v-if="response.code||active==='json'" class="status" role="status" :class="{'warning':response.code}">
     <i class="fa-solid" :class="response.code?'fa-circle-info':'fa-circle-check'" aria-hidden="true"></i>
     {{response.code}} · {{response.msg}}
    </div>
    <nav v-if="response.up||trail.length||response.options?.length" aria-label="响应层级">
     <span v-if="trail.length" class="trail">{{trail.join(' / ')}}</span>
     <button v-if="response.up" class="tool" type="button" @click="emit('visit',response.up)">
      <i class="fa-solid fa-arrow-up" aria-hidden="true"></i> 上卷到{{response.up.name}}
     </button>
     <template v-if="active==='json'&&response.options?.length">
      <template v-if="response.options.length<=3">
       <span>下钻到{{response.down}}</span>
       <button v-for="o in response.options" :key="o.key" class="tool" type="button"
         :aria-label="'下钻 '+o.label+' 的'+response.down" @click="emit('visit',o)">{{o.label}}</button>
      </template>
      <select v-else v-choice class="field" :aria-label="'按当前页下钻到'+response.down" @change="emit('visit',response.options[$event.target.value])">
       <option value="" disabled selected>选择当前页的分组下钻到{{response.down}}</option>
       <option v-for="(o,i) in response.options" :key="o.key" :value="i">{{o.label}}</option>
      </select>
     </template>
    </nav>
    <template v-if="active==='json'">
     <CodeBlock v-if="response.json.length<=highlightLimit" class="metric-code sql-block" language="json" aria-label="响应 JSON" :text="response.json"/>
     <pre v-else class="metric-code sql-block" aria-label="响应 JSON">{{response.json}}</pre>
    </template>
    <MetricResultTable v-else-if="!response.code&&body.data?.length" :data="body" :columns="columns" :headers="headers"
       :metrics="query.metrics" full-path @navigate="emit('visit',$event)"/>
    <p v-else-if="!response.code||response.code===3001" class="empty">当前页没有数据，请调整筛选条件或页码。</p>
    <div v-if="response.pages" class="pager">
     <span class="count" role="status">共 {{response.total}} 行</span>
     <button v-if="response.page>response.pages" type="button" class="tool" @click="emit('page',1)">超出页数，回到首页</button>
     <template v-else-if="response.pages>1">
      <button type="button" class="minor" :disabled="response.page<=1" @click="emit('page',response.page-1)">上一页</button>
      <span>{{response.page}} / {{response.pages}}</span>
      <button type="button" class="minor" :disabled="response.page>=response.pages" @click="emit('page',response.page+1)">下一页</button>
     </template>
    </div>
   </template>
  </template>
 </section>
</template>

<style scoped>
.call-output{
 padding:0 23px 20px;min-width:0;min-height:0;display:flex;flex-direction:column;gap:13px;
 color:var(--metric-muted);font-size:12px;overflow:auto
}
.call-output>*{flex:none;min-width:0}
.output-bar,.output-tabs,.tab-actions,.batch-line,.pager,.example-label,.status,nav{
 display:flex;align-items:center;gap:10px;flex-wrap:wrap
}
.output-bar{justify-content:space-between;border-bottom:1px solid var(--metric-line);gap:0}
.output-tabs{gap:22px}
.output-tabs button{height:52px;font-size:13px;border-bottom:2px solid transparent;margin-bottom:-1px}
.output-tabs [aria-pressed=true]{color:var(--metric-accent);border-color:currentColor;font-weight:600}
.output-tabs button:hover:not(:disabled){color:var(--metric-accent)}
button:disabled{opacity:.52;cursor:not-allowed}
button:focus-visible{outline:2px solid var(--metric-accent);outline-offset:-2px;border-radius:4px}
.tool{color:var(--metric-accent);padding:4px 2px;line-height:20px}
.tool:hover:not(:disabled){text-decoration:underline}
.batch-line{gap:6px}
.batch-line .tool{margin-left:auto}
.trail{color:var(--metric-ink);font-weight:500}
nav select{width:auto;max-width:100%}
.status{gap:6px;color:var(--metric-ok)}
.warning{color:#9b5606}
.call-output .metrics-grid,.call-output .metric-code.sql-block{flex:0 1 auto;min-height:90px;max-height:none}
.call-output .metric-code.sql-block{
 background:var(--metric-surface);border-radius:8px;margin:0;white-space:pre-wrap;overflow-wrap:anywhere;overflow:auto;
 padding:15px 17px;font:12px/1.7 'JetBrains Mono',monospace;color:#354463;overscroll-behavior:contain
}
.call-output .empty{flex:1;display:flex;flex-direction:column;justify-content:center;text-align:center;align-items:center;gap:6px;min-height:155px;padding:0 12px 5%}
.empty strong{font-size:14px;color:#475470;font-weight:500;margin-top:10px}
.count{margin-right:auto}
@media(max-width:740px){
 .call-output{min-height:280px;padding:0 15px 15px;gap:10px}
 .output-tabs{gap:16px}
 .output-tabs button{height:44px;font-size:12px}
 .call-output .metrics-grid,.call-output .metric-code.sql-block{max-height:42dvh}
 .call-output .metric-code.sql-block{padding:12px;font-size:11px}
}
</style>
