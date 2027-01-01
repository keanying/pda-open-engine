<!--
[INPUT]: MetricWorkbench 读取服务端指标订阅。ledger 和 apiService 提供已上线的普通接口、订阅与本机密钥。Pager 提供分页。
[OUTPUT]: 按名称、路径或 ID 搜索。在全部和已订阅之间切换。合并名称与编码，窄屏按条目排列。关闭详情或调试后更新状态。
[POS]: PDD 订阅管理。普通接口在本机订阅，指标接口按服务端版本授权。
[PROTOCOL]: Update this header on change, then check AGENTS.md
-->
<script setup>
import MetricWorkbench from "../../components/data/MetricWorkbench.vue"
import {ref,computed,watch} from 'vue'
import Pager from '../../components/base/Pager.vue'
import ApiDebug from "../../modules/pdd/ApiDebug.vue"
import CopyButton from '../../components/data/CopyButton.vue'
import ApiDetail from "../../modules/pdd/ApiDetail.vue"
import ApiKeyDialog from "../../modules/pdd/ApiKeyDialog.vue"
import VanishingInput from "../../components/base/VanishingInput.vue"
import {list} from "../../store/ledger"
import {ui} from '../../store/workspace.js'
import {resources} from "../../mock/resources"
import {apiSpecOf,subscribed,subscribe,apiKey} from "../../mock/apiService"
const rows=list('endpoints',resources.endpoints.seed)
const online=computed(()=>{
 return rows.filter(r=>r.values[4]==='已发布').map(row=>{
  const spec=apiSpecOf(row)
  return {row,spec,sub:subscribed(spec.id)}
 })
})
const tab=ref('all'),kw=ref(ui.subscriptionTarget)
ui.subscriptionTarget=''
const shown=computed(()=>online.value.filter(x=>(tab.value==='all'||x.sub)&&(!kw.value.trim()||(x.spec.id+x.row.values[0]+x.row.values[1]).toLowerCase().includes(kw.value.trim().toLowerCase()))))
const page=ref(1),size=ref(10)
watch([kw,tab],()=>{page.value=1})
const visible=computed(()=>shown.value.slice((page.value-1)*size.value,page.value*size.value))
const SRC={tag:'数据标签',model:'数据模型',sql:'自定义 SQL'}
function toggle(x){subscribe(x.spec.id,!x.sub)}
const debug=ref(null),detail=ref(null),keyOpen=ref(false),hasKey=ref(!!apiKey())
</script>
<template>
<main id="main" class="px-4 sm:px-6 pb-8 space-y-4">
 <PageHeader title="订阅管理" desc="列表为本机调试订阅。通过「指标 API」查看服务端订阅和调用示例。">
  <MetricWorkbench module="pdd"/>
  <button class="minor" @click.stop="keyOpen=true"><i aria-hidden="true" class="fa-solid fa-key text-xs" :class="hasKey?'text-emerald-500':'text-amber-500'"></i>本机调试 Key<span class="text-xs font-normal text-slate-400">{{hasKey?'已创建':'未创建'}}</span></button>
 </PageHeader>
 <section class="panel ledger flex flex-col p-0 overflow-hidden">
  <div class="flex flex-wrap items-center gap-3 px-4 pt-2 border-b border-slate-100">
   <div class="semi-tabs !border-0" role="tablist" aria-label="订阅范围">
    <button role="tab" :aria-selected="tab==='all'" :class="{on:tab==='all'}" @click="tab='all'">已上线 API<span class="ml-1 text-xs text-slate-400">{{online.length}}</span></button>
    <button role="tab" :aria-selected="tab==='mine'" :class="{on:tab==='mine'}" @click="tab='mine'">我的订阅<span class="ml-1 text-xs text-slate-400">{{online.filter(x=>x.sub).length}}</span></button>
   </div>
   <div class="ml-auto w-72 max-w-full pb-2"><VanishingInput v-model="kw" :placeholders="['输入 API ID 查询','按名称或路径查询']" @submit="v=>kw=v"/></div>
  </div>
  <div class="overflow-x-auto max-[850px]:px-4">
   <table class="semi-table w-full text-sm" aria-label="已上线 API">
    <thead><tr>
     <th class="text-left">接口名称</th><th class="text-left">请求路径</th><th class="text-left">数据来源</th>
     <th class="text-left">订阅状态</th><th class="text-right">操作</th>
    </tr></thead>
    <tbody>
     <tr v-for="x in visible" :key="x.row.id">
      <td data-label="接口名称">
       <div class="flex flex-col items-start gap-1 min-w-0 break-all">
        <button class="font-medium text-slate-900 hover:text-brand-600 text-left" @click="detail=x.row.values">{{x.row.values[0]}}</button>
        <CopyButton class="inline-flex items-center gap-1.5 font-mono text-xs text-slate-500 hover:text-brand-600" :hint="'复制 API ID '+x.spec.id" :text="x.spec.id">{{x.spec.id}}</CopyButton>
       </div>
      </td>
      <td data-label="请求路径">
       <span class="pill font-mono mr-1.5">{{x.row.values[2]}}</span><code class="text-xs text-slate-500 break-all">{{x.row.values[1]}}</code>
      </td>
      <td data-label="数据来源" class="whitespace-nowrap">
       <span>{{SRC[x.spec.source.kind]}}</span>
       <span class="block text-xs text-slate-500">{{x.spec.paging?'支持分页':'不分页'}}</span>
      </td>
      <td data-label="订阅状态" class="whitespace-nowrap"><span :class="x.sub?'text-emerald-700':'text-slate-500'">{{x.sub?'已订阅':'未订阅'}}</span></td>
      <td data-label="操作" class="min-[851px]:text-right whitespace-nowrap"><button class="op" @click="toggle(x)">{{x.sub?'取消订阅':'订阅'}}</button><button class="op ml-3" @click="debug=x.row">调试</button></td>
     </tr>
    </tbody>
   </table>
   <EmptyState v-if="!shown.length" :text="kw?'没有匹配的 API':tab==='mine'?'还没有订阅':'还没有已上线的 API'" :hint="kw?'检查 API ID 是否正确，只有已上线的 API 可以订阅':''"/>
  </div>
  <Pager v-if="shown.length" v-model:page="page" v-model:size="size" :total="shown.length" class="!px-4 !pb-3"/>
 </section>
 <ApiDebug v-if="debug" :row="debug" @close="debug=null;hasKey=!!apiKey()"/>
 <ApiDetail v-if="detail" :row="detail" @close="detail=null;hasKey=!!apiKey()"/>
 <ApiKeyDialog v-if="keyOpen" @close="keyOpen=false;hasKey=!!apiKey()"/>
</main>
</template>
